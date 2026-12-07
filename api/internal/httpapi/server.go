package httpapi

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"net/http"

	"github.com/rhapsody-blue/sandbox-go-nuxtjs/api/internal/apigen"
	"github.com/rhapsody-blue/sandbox-go-nuxtjs/api/internal/task"
)

// TaskStore is the storage the handlers need; *task.Repository implements it.
type TaskStore interface {
	List(ctx context.Context) ([]task.Task, error)
	Get(ctx context.Context, id string) (task.Task, error)
	Create(ctx context.Context, in task.CreateInput) (task.Task, error)
	Update(ctx context.Context, id string, in task.UpdateInput) (task.Task, error)
	Delete(ctx context.Context, id string) error
}

// Server implements apigen.ServerInterface. The generated wrapper handles
// routing and path parameters; the handlers parse bodies themselves so field
// type errors become validation issues (see task.ParseCreate).
type Server struct {
	tasks TaskStore
}

var _ apigen.ServerInterface = (*Server)(nil)

// GetHealth reports that the API is up. It does not touch the database.
func (s *Server) GetHealth(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, apigen.Health{Status: apigen.Ok})
}

// ListTasks returns every task, newest first.
func (s *Server) ListTasks(w http.ResponseWriter, r *http.Request) {
	tasks, err := s.tasks.List(r.Context())
	if err != nil {
		writeFailure(w, r, err)
		return
	}
	body := make([]taskResponse, len(tasks))
	for i, t := range tasks {
		body[i] = newTaskResponse(t)
	}
	writeJSON(w, http.StatusOK, body)
}

// CreateTask creates a task with status TODO.
func (s *Server) CreateTask(w http.ResponseWriter, r *http.Request) {
	body, err := readBody(r)
	if err != nil {
		writeFailure(w, r, err)
		return
	}
	in, err := task.ParseCreate(body)
	if err != nil {
		writeFailure(w, r, err)
		return
	}
	created, err := s.tasks.Create(r.Context(), in)
	if err != nil {
		writeFailure(w, r, err)
		return
	}
	writeJSON(w, http.StatusCreated, newTaskResponse(created))
}

// GetTask returns one task.
func (s *Server) GetTask(w http.ResponseWriter, r *http.Request, id string) {
	t, err := s.tasks.Get(r.Context(), id)
	if err != nil {
		writeFailure(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, newTaskResponse(t))
}

// UpdateTask updates the fields that are sent. The body is validated before
// the task is looked up, so an invalid body is 400 even for a missing task.
func (s *Server) UpdateTask(w http.ResponseWriter, r *http.Request, id string) {
	body, err := readBody(r)
	if err != nil {
		writeFailure(w, r, err)
		return
	}
	in, err := task.ParseUpdate(body)
	if err != nil {
		writeFailure(w, r, err)
		return
	}
	updated, err := s.tasks.Update(r.Context(), id, in)
	if err != nil {
		writeFailure(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, newTaskResponse(updated))
}

// DeleteTask deletes a task.
func (s *Server) DeleteTask(w http.ResponseWriter, r *http.Request, id string) {
	if err := s.tasks.Delete(r.Context(), id); err != nil {
		writeFailure(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// errBodyTooLarge reports a body over maxBodyBytes (see limitBody).
var errBodyTooLarge = errors.New("request body too large")

func readBody(r *http.Request) ([]byte, error) {
	body, err := io.ReadAll(r.Body)
	if err != nil {
		if _, ok := errors.AsType[*http.MaxBytesError](err); ok {
			return nil, errBodyTooLarge
		}
		return nil, task.ErrMalformedJSON
	}
	return body, nil
}

// writeFailure maps domain errors to the contract's error responses. Anything
// unexpected is logged and hidden behind a generic 500.
func writeFailure(w http.ResponseWriter, r *http.Request, err error) {
	if validation, ok := errors.AsType[*task.ValidationError](err); ok {
		issues := make([]validationIssue, len(validation.Issues))
		for i, issue := range validation.Issues {
			issues[i] = validationIssue{Path: issue.Path, Message: issue.Message}
		}
		writeJSON(w, http.StatusBadRequest, validationErrorResponse{Error: msgValidationFailed, Issues: issues})
		return
	}
	switch {
	case errors.Is(err, task.ErrMalformedJSON):
		writeError(w, http.StatusBadRequest, msgMalformedJSON)
	case errors.Is(err, errBodyTooLarge):
		writeError(w, http.StatusRequestEntityTooLarge, msgBodyTooLarge)
	case errors.Is(err, task.ErrNotFound):
		writeError(w, http.StatusNotFound, msgTaskNotFound)
	default:
		slog.ErrorContext(r.Context(), "request failed", "method", r.Method, "path", r.URL.Path, "error", err)
		writeError(w, http.StatusInternalServerError, msgInternalServer)
	}
}
