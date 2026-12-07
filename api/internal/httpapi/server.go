package httpapi

import (
	"context"
	"errors"

	"github.com/rhapsody-blue/sandbox-go-nuxtjs/api/internal/apigen"
)

// Server implements apigen.StrictServerInterface.
type Server struct{}

var _ apigen.StrictServerInterface = (*Server)(nil)

// errNotImplemented marks the task operations that Phase 1 implements.
var errNotImplemented = errors.New("not implemented")

// GetHealth reports that the API is up.
func (s *Server) GetHealth(context.Context, apigen.GetHealthRequestObject) (apigen.GetHealthResponseObject, error) {
	return apigen.GetHealth200JSONResponse{Status: apigen.Ok}, nil
}

// ListTasks returns every task, newest first.
func (s *Server) ListTasks(context.Context, apigen.ListTasksRequestObject) (apigen.ListTasksResponseObject, error) {
	return nil, errNotImplemented
}

// CreateTask creates a task.
func (s *Server) CreateTask(context.Context, apigen.CreateTaskRequestObject) (apigen.CreateTaskResponseObject, error) {
	return nil, errNotImplemented
}

// GetTask returns one task.
func (s *Server) GetTask(context.Context, apigen.GetTaskRequestObject) (apigen.GetTaskResponseObject, error) {
	return nil, errNotImplemented
}

// UpdateTask updates the fields that are sent.
func (s *Server) UpdateTask(context.Context, apigen.UpdateTaskRequestObject) (apigen.UpdateTaskResponseObject, error) {
	return nil, errNotImplemented
}

// DeleteTask deletes a task.
func (s *Server) DeleteTask(context.Context, apigen.DeleteTaskRequestObject) (apigen.DeleteTaskResponseObject, error) {
	return nil, errNotImplemented
}
