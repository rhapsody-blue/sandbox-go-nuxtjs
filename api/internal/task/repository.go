package task

import (
	"context"
	"errors"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/rhapsody-blue/sandbox-go-nuxtjs/api/internal/dbgen"
)

// ErrNotFound reports a task that does not exist (or an ID that is not a UUID).
var ErrNotFound = errors.New("task not found")

// Repository stores tasks in PostgreSQL through the sqlc queries.
type Repository struct {
	q *dbgen.Queries
}

// NewRepository returns a Repository that runs queries on db (a pgx pool,
// connection, or transaction).
func NewRepository(db dbgen.DBTX) *Repository {
	return &Repository{q: dbgen.New(db)}
}

// List returns every task, newest first.
func (r *Repository) List(ctx context.Context) ([]Task, error) {
	rows, err := r.q.ListTasks(ctx)
	if err != nil {
		return nil, err
	}
	tasks := make([]Task, len(rows))
	for i, row := range rows {
		tasks[i] = fromRow(row)
	}
	return tasks, nil
}

// Get returns the task with the given ID. A malformed ID is ErrNotFound, so
// it never reaches PostgreSQL's uuid parser.
func (r *Repository) Get(ctx context.Context, id string) (Task, error) {
	uid, err := uuid.Parse(id)
	if err != nil {
		return Task{}, ErrNotFound
	}
	row, err := r.q.GetTask(ctx, uid)
	if err != nil {
		return Task{}, notFound(err)
	}
	return fromRow(row), nil
}

// Create stores a new task with the default status and priority.
func (r *Repository) Create(ctx context.Context, in CreateInput) (Task, error) {
	row, err := r.q.CreateTask(ctx, dbgen.CreateTaskParams{
		Title:       in.Title,
		Description: in.Description,
	})
	if err != nil {
		return Task{}, err
	}
	return fromRow(row), nil
}

// Update applies in to the task with the given ID. An empty update returns
// the task unchanged (updated_at included).
func (r *Repository) Update(ctx context.Context, id string, in UpdateInput) (Task, error) {
	if in.IsEmpty() {
		return r.Get(ctx, id)
	}
	uid, err := uuid.Parse(id)
	if err != nil {
		return Task{}, ErrNotFound
	}
	params := dbgen.UpdateTaskParams{
		ID:             uid,
		Title:          in.Title,
		SetDescription: in.SetDescription,
		Description:    in.Description,
	}
	if in.Status != nil {
		status := string(*in.Status)
		params.Status = &status
	}
	row, err := r.q.UpdateTask(ctx, params)
	if err != nil {
		return Task{}, notFound(err)
	}
	return fromRow(row), nil
}

// Delete removes the task with the given ID.
func (r *Repository) Delete(ctx context.Context, id string) error {
	uid, err := uuid.Parse(id)
	if err != nil {
		return ErrNotFound
	}
	n, err := r.q.DeleteTask(ctx, uid)
	if err != nil {
		return err
	}
	if n == 0 {
		return ErrNotFound
	}
	return nil
}

func notFound(err error) error {
	if errors.Is(err, pgx.ErrNoRows) {
		return ErrNotFound
	}
	return err
}

func fromRow(row dbgen.Task) Task {
	return Task{
		ID:          row.ID,
		Title:       row.Title,
		Description: row.Description,
		Status:      Status(row.Status),
		Priority:    row.Priority,
		DueDate:     row.DueDate,
		CreatedAt:   row.CreatedAt,
		UpdatedAt:   row.UpdatedAt,
	}
}
