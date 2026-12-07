package httpapi

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"reflect"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/rhapsody-blue/sandbox-go-nuxtjs/api/internal/task"
	"github.com/rhapsody-blue/sandbox-go-nuxtjs/api/internal/testdb"
)

// Integration tests against PostgreSQL. They mirror sandbox-swift-axum's
// tests/tasks.rs (itself following the Hono backend's handler tests).

const missingID = "0196f0b4-8a4e-7c1a-9b2f-2d1e0c9a7b11"

type testApp struct {
	t       *testing.T
	pool    *pgxpool.Pool
	handler http.Handler
}

type response struct {
	status int
	header http.Header
	raw    string
	body   any
}

func newTestApp(t *testing.T) *testApp {
	t.Helper()
	pool := testdb.New(t)
	return &testApp{t: t, pool: pool, handler: NewHandler(task.NewRepository(pool))}
}

func (app *testApp) request(method, path, body string) response {
	app.t.Helper()
	var reader *strings.Reader
	if body != "" {
		reader = strings.NewReader(body)
	} else {
		reader = strings.NewReader("")
	}
	req := httptest.NewRequest(method, path, reader)
	if body != "" {
		req.Header.Set("Content-Type", "application/json")
	}
	rec := httptest.NewRecorder()
	app.handler.ServeHTTP(rec, req)

	res := response{status: rec.Code, header: rec.Header(), raw: rec.Body.String()}
	if strings.TrimSpace(res.raw) != "" {
		if err := json.Unmarshal(rec.Body.Bytes(), &res.body); err != nil {
			app.t.Fatalf("%s %s: response is not JSON: %q", method, path, res.raw)
		}
	}
	return res
}

func (app *testApp) get(path string) response { return app.request(http.MethodGet, path, "") }

func (app *testApp) delete(path string) response { return app.request(http.MethodDelete, path, "") }

func (app *testApp) post(path string, body any) response {
	return app.request(http.MethodPost, path, mustJSON(app.t, body))
}

func (app *testApp) put(path string, body any) response {
	return app.request(http.MethodPut, path, mustJSON(app.t, body))
}

func (app *testApp) createTask(title string) map[string]any {
	app.t.Helper()
	res := app.post("/api/tasks", map[string]any{"title": title})
	if res.status != http.StatusCreated {
		app.t.Fatalf("create %q: status %d %s", title, res.status, res.raw)
	}
	return res.body.(map[string]any)
}

func mustJSON(t *testing.T, v any) string {
	t.Helper()
	b, err := json.Marshal(v)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

// jsonValue normalizes v through JSON, so expectations compare like decoded bodies.
func jsonValue(t *testing.T, v any) any {
	t.Helper()
	var out any
	if err := json.Unmarshal([]byte(mustJSON(t, v)), &out); err != nil {
		t.Fatal(err)
	}
	return out
}

func assertBody(t *testing.T, res response, want any) {
	t.Helper()
	if got, want := res.body, jsonValue(t, want); !reflect.DeepEqual(got, want) {
		t.Errorf("body = %s, want %s", res.raw, mustJSON(t, want))
	}
}

func assertStatus(t *testing.T, res response, want int) {
	t.Helper()
	if res.status != want {
		t.Fatalf("status = %d, want %d (body %s)", res.status, want, res.raw)
	}
}

func issue(path, message string) map[string]string {
	return map[string]string{"path": path, "message": message}
}

func taskPath(task map[string]any) string { return "/api/tasks/" + task["id"].(string) }

func isISOMillis(v any) bool {
	// e.g. 2026-12-02T12:00:00.123Z
	s, ok := v.(string)
	if !ok || len(s) != 24 || !strings.HasSuffix(s, "Z") {
		return false
	}
	_, err := time.Parse(time.RFC3339Nano, s)
	return err == nil
}

func TestCreateReturns201WithTheFullTaskShape(t *testing.T) {
	app := newTestApp(t)
	res := app.post("/api/tasks", map[string]any{"title": "  Write docs  ", "description": "First draft"})

	assertStatus(t, res, http.StatusCreated)
	body := res.body.(map[string]any)
	keys := make([]string, 0, len(body))
	for key := range body {
		keys = append(keys, key)
	}
	slices.Sort(keys)
	if want := []string{"createdAt", "description", "dueDate", "id", "priority", "status", "title", "updatedAt"}; !slices.Equal(keys, want) {
		t.Errorf("keys = %v, want %v", keys, want)
	}
	if _, err := uuid.Parse(body["id"].(string)); err != nil {
		t.Errorf("id = %v", body["id"])
	}
	for key, want := range map[string]any{
		"title": "Write docs", "description": "First draft", "status": "TODO", "priority": "MEDIUM", "dueDate": nil,
	} {
		if body[key] != want {
			t.Errorf("%s = %v, want %v", key, body[key], want)
		}
	}
	if !isISOMillis(body["createdAt"]) || !isISOMillis(body["updatedAt"]) {
		t.Errorf("timestamps = %v / %v", body["createdAt"], body["updatedAt"])
	}
}

func TestCreateWithoutDescriptionStoresNullAndIgnoresStatus(t *testing.T) {
	app := newTestApp(t)
	res := app.post("/api/tasks", map[string]any{"title": "A", "status": "DONE", "priority": "HIGH"})

	assertStatus(t, res, http.StatusCreated)
	body := res.body.(map[string]any)
	if body["description"] != nil || body["status"] != "TODO" || body["priority"] != "MEDIUM" {
		t.Errorf("body = %s", res.raw)
	}
}

func TestCreateRejectsInvalidBodiesWithEveryIssue(t *testing.T) {
	app := newTestApp(t)
	res := app.post("/api/tasks", map[string]any{"title": " ", "description": strings.Repeat("x", 2001)})

	assertStatus(t, res, http.StatusBadRequest)
	assertBody(t, res, map[string]any{
		"error": "Request validation failed",
		"issues": []any{
			issue("title", "Title is required"),
			issue("description", "Description must be 2000 characters or fewer"),
		},
	})
	assertBody(t, app.get("/api/tasks"), []any{})

	res = app.request(http.MethodPost, "/api/tasks", `[]`)
	assertStatus(t, res, http.StatusBadRequest)
	assertBody(t, res, map[string]any{
		"error":  "Request validation failed",
		"issues": []any{issue("", "Expected an object")},
	})
}

func TestMalformedJSONReturns400(t *testing.T) {
	app := newTestApp(t)
	created := app.createTask("A")

	for _, tc := range []struct{ method, path string }{
		{http.MethodPost, "/api/tasks"},
		{http.MethodPut, taskPath(created)},
	} {
		res := app.request(tc.method, tc.path, `{"title":`)
		assertStatus(t, res, http.StatusBadRequest)
		assertBody(t, res, map[string]string{"error": "Malformed JSON in request body"})
	}
}

func TestBodiesOver1MiBReturn413(t *testing.T) {
	app := newTestApp(t)
	body := `{"title":"A","description":"` + strings.Repeat("x", maxBodyBytes) + `"}`

	res := app.request(http.MethodPost, "/api/tasks", body)
	assertStatus(t, res, http.StatusRequestEntityTooLarge)
	assertBody(t, res, map[string]string{"error": "Request body too large"})
}

func TestListReturnsTasksNewestFirst(t *testing.T) {
	app := newTestApp(t)
	assertBody(t, app.get("/api/tasks"), []any{})

	app.createTask("First")
	app.createTask("Second")
	app.createTask("Third")

	res := app.get("/api/tasks")
	assertStatus(t, res, http.StatusOK)
	var titles []any
	for _, item := range res.body.([]any) {
		titles = append(titles, item.(map[string]any)["title"])
	}
	if want := []any{"Third", "Second", "First"}; !reflect.DeepEqual(titles, want) {
		t.Errorf("titles = %v, want %v", titles, want)
	}
}

func TestGetReturnsTheTaskOr404(t *testing.T) {
	app := newTestApp(t)
	created := app.createTask("Find me")

	res := app.get(taskPath(created))
	assertStatus(t, res, http.StatusOK)
	assertBody(t, res, created)

	for _, id := range []string{missingID, "not-a-uuid"} {
		res := app.get("/api/tasks/" + id)
		assertStatus(t, res, http.StatusNotFound)
		assertBody(t, res, map[string]string{"error": "Task not found"})
	}
}

func TestUpdateChangesOnlyTheGivenFields(t *testing.T) {
	app := newTestApp(t)
	created := app.post("/api/tasks", map[string]any{"title": "Original", "description": "Keep me"}).body.(map[string]any)
	path := taskPath(created)
	time.Sleep(2 * time.Millisecond) // updatedAt has millisecond precision

	res := app.put(path, map[string]any{"status": "IN_PROGRESS"})
	assertStatus(t, res, http.StatusOK)
	body := res.body.(map[string]any)
	if body["title"] != "Original" || body["description"] != "Keep me" || body["status"] != "IN_PROGRESS" {
		t.Errorf("body = %s", res.raw)
	}
	if body["createdAt"] != created["createdAt"] || body["updatedAt"] == created["updatedAt"] {
		t.Errorf("timestamps: created %v/%v, updated %v/%v", created["createdAt"], created["updatedAt"], body["createdAt"], body["updatedAt"])
	}

	res = app.put(path, map[string]any{"title": "  Renamed ", "description": nil})
	assertStatus(t, res, http.StatusOK)
	body = res.body.(map[string]any)
	if body["title"] != "Renamed" || body["description"] != nil || body["status"] != "IN_PROGRESS" {
		t.Errorf("body = %s", res.raw)
	}

	// The response matches what was stored.
	assertBody(t, app.get(path), body)

	// An empty body changes nothing, not even updatedAt.
	unchanged := app.put(path, map[string]any{})
	assertStatus(t, unchanged, http.StatusOK)
	assertBody(t, unchanged, body)
}

func TestUpdateValidatesBeforeLookingUpTheTask(t *testing.T) {
	app := newTestApp(t)
	created := app.createTask("A")
	path := taskPath(created)

	res := app.put(path, map[string]any{"title": "", "status": "ARCHIVED"})
	assertStatus(t, res, http.StatusBadRequest)
	assertBody(t, res, map[string]any{
		"error": "Request validation failed",
		"issues": []any{
			issue("title", "Title is required"),
			issue("status", "Status must be one of TODO, IN_PROGRESS, DONE"),
		},
	})
	assertBody(t, app.get(path), created)

	res = app.put("/api/tasks/"+missingID, map[string]any{"title": 1})
	assertStatus(t, res, http.StatusBadRequest)

	for _, id := range []string{missingID, "not-a-uuid"} {
		for _, body := range []map[string]any{{"title": "B"}, {}} {
			res := app.put("/api/tasks/"+id, body)
			assertStatus(t, res, http.StatusNotFound)
			assertBody(t, res, map[string]string{"error": "Task not found"})
		}
	}
}

func TestDeleteReturns204Then404(t *testing.T) {
	app := newTestApp(t)
	created := app.createTask("Remove me")
	path := taskPath(created)

	res := app.delete(path)
	assertStatus(t, res, http.StatusNoContent)
	if res.raw != "" {
		t.Errorf("body = %q, want empty", res.raw)
	}

	assertStatus(t, app.get(path), http.StatusNotFound)
	again := app.delete(path)
	assertStatus(t, again, http.StatusNotFound)
	assertBody(t, again, map[string]string{"error": "Task not found"})
	assertStatus(t, app.delete("/api/tasks/not-a-uuid"), http.StatusNotFound)
}

func TestDatabaseCheckConstraintsBackUpTheValidation(t *testing.T) {
	app := newTestApp(t)
	ctx := context.Background()

	// Bypass the API's validation: the CHECK constraints still reject these.
	for _, sql := range []string{
		`INSERT INTO tasks (title) VALUES (repeat('x', 201))`,
		`INSERT INTO tasks (title) VALUES ('')`,
		`INSERT INTO tasks (title, description) VALUES ('A', repeat('x', 2001))`,
		`INSERT INTO tasks (title, status) VALUES ('A', 'ARCHIVED')`,
		`INSERT INTO tasks (title, priority) VALUES ('A', 'URGENT')`,
	} {
		if _, err := app.pool.Exec(ctx, sql); err == nil {
			t.Errorf("%s: want a CHECK violation", sql)
		}
	}
}

func TestResponsesCarrySecurityHeaders(t *testing.T) {
	app := newTestApp(t)
	for _, res := range []response{app.get("/api/tasks"), app.get("/api/unknown")} {
		for header, want := range map[string]string{
			"X-Content-Type-Options":  "nosniff",
			"X-Frame-Options":         "DENY",
			"Referrer-Policy":         "no-referrer",
			"Content-Security-Policy": "default-src 'none'; frame-ancestors 'none'",
		} {
			if got := res.header.Get(header); got != want {
				t.Errorf("%s = %q, want %q", header, got, want)
			}
		}
	}
}

// failingStore makes every storage call fail or panic, without a database.
type failingStore struct {
	panics bool
}

func (s failingStore) fail() error {
	if s.panics {
		panic("boom")
	}
	return errors.New("connection refused")
}

func (s failingStore) List(context.Context) ([]task.Task, error) { return nil, s.fail() }
func (s failingStore) Get(context.Context, string) (task.Task, error) {
	return task.Task{}, s.fail()
}
func (s failingStore) Create(context.Context, task.CreateInput) (task.Task, error) {
	return task.Task{}, s.fail()
}
func (s failingStore) Update(context.Context, string, task.UpdateInput) (task.Task, error) {
	return task.Task{}, s.fail()
}
func (s failingStore) Delete(context.Context, string) error { return s.fail() }

func TestStorageErrorsAndPanicsReturnAGeneric500(t *testing.T) {
	for _, store := range []failingStore{{panics: false}, {panics: true}} {
		rec := httptest.NewRecorder()
		NewHandler(store).ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/api/tasks", bytes.NewBufferString(`{"title":"A"}`)))

		if rec.Code != http.StatusInternalServerError {
			t.Errorf("panics=%v: status = %d", store.panics, rec.Code)
		}
		if got := strings.TrimSpace(rec.Body.String()); got != `{"error":"Internal Server Error"}` {
			t.Errorf("panics=%v: body = %s", store.panics, got)
		}
	}
}
