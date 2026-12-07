package httpapi

import (
	"encoding/json"
	"log/slog"
	"net/http"
	"time"

	"github.com/rhapsody-blue/sandbox-go-nuxtjs/api/internal/apigen"
	"github.com/rhapsody-blue/sandbox-go-nuxtjs/api/internal/task"
)

// Error messages shared with sandbox-bun-hono-react-router and sandbox-swift-axum.
const (
	msgValidationFailed = "Request validation failed"
	msgMalformedJSON    = "Malformed JSON in request body"
	msgBodyTooLarge     = "Request body too large"
	msgTaskNotFound     = "Task not found"
	msgNotFound         = "Not Found"
	msgInternalServer   = "Internal Server Error"
)

// taskResponse is the contract's Task. Only the fields listed here are
// serialized, so columns added later are never exposed implicitly. It is not
// apigen.Task because timestamps use a fixed format (see formatTimestamp).
type taskResponse struct {
	ID          string            `json:"id"`
	Title       string            `json:"title"`
	Description *string           `json:"description"`
	Status      apigen.TaskStatus `json:"status"`
	Priority    string            `json:"priority"`
	DueDate     *string           `json:"dueDate"`
	CreatedAt   string            `json:"createdAt"`
	UpdatedAt   string            `json:"updatedAt"`
}

// validationErrorResponse is the contract's ValidationError. Unlike
// apigen.ValidationIssue (fields in alphabetical order), issues serialize
// "path" before "message", like the Hono and axum backends.
type validationErrorResponse struct {
	Error  string            `json:"error"`
	Issues []validationIssue `json:"issues"`
}

type validationIssue struct {
	Path    string `json:"path"`
	Message string `json:"message"`
}

func newTaskResponse(t task.Task) taskResponse {
	res := taskResponse{
		ID:          t.ID.String(),
		Title:       t.Title,
		Description: t.Description,
		Status:      apigen.TaskStatus(t.Status),
		Priority:    t.Priority,
		CreatedAt:   formatTimestamp(t.CreatedAt),
		UpdatedAt:   formatTimestamp(t.UpdatedAt),
	}
	if t.DueDate != nil {
		due := formatTimestamp(*t.DueDate)
		res.DueDate = &due
	}
	return res
}

// formatTimestamp renders RFC 3339 in UTC with millisecond precision
// (2026-12-02T12:00:00.123Z), like JavaScript's toISOString() in the other
// sandboxes. Go's default time.Time encoding drops trailing zeros instead.
func formatTimestamp(t time.Time) string {
	return t.UTC().Format("2006-01-02T15:04:05.000Z")
}

func writeError(w http.ResponseWriter, status int, message string) {
	writeJSON(w, status, apigen.Error{Error: message})
}

func writeJSON(w http.ResponseWriter, status int, body any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(body); err != nil {
		slog.Error("failed to write response", "error", err)
	}
}
