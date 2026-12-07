// Package task holds the task domain: statuses, request input parsing and
// validation, and the PostgreSQL repository.
package task

import (
	"time"

	"github.com/google/uuid"
)

// Status is the workflow state of a task.
type Status string

// Task statuses, as stored in the database and sent over the API.
const (
	StatusTodo       Status = "TODO"
	StatusInProgress Status = "IN_PROGRESS"
	StatusDone       Status = "DONE"
)

// Statuses lists every status in display order.
var Statuses = []Status{StatusTodo, StatusInProgress, StatusDone}

// Valid reports whether s is one of Statuses.
func (s Status) Valid() bool {
	for _, status := range Statuses {
		if s == status {
			return true
		}
	}
	return false
}

// Task is a stored task.
type Task struct {
	ID          uuid.UUID
	Title       string
	Description *string
	Status      Status
	Priority    string
	DueDate     *time.Time
	CreatedAt   time.Time
	UpdatedAt   time.Time
}
