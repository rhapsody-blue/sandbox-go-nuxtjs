-- +goose Up
-- Limits mirror internal/task/validation.go, so the database backs up the API
-- validation.
CREATE TABLE tasks (
    id          uuid        PRIMARY KEY DEFAULT gen_random_uuid(),
    title       text        NOT NULL,
    description text,
    status      varchar(20) NOT NULL DEFAULT 'TODO',
    priority    varchar(20) NOT NULL DEFAULT 'MEDIUM',
    due_date    timestamptz,
    created_at  timestamptz NOT NULL DEFAULT now(),
    updated_at  timestamptz NOT NULL DEFAULT now(),
    CONSTRAINT tasks_title_length CHECK (char_length(title) BETWEEN 1 AND 200),
    CONSTRAINT tasks_description_length CHECK (char_length(description) <= 2000),
    CONSTRAINT tasks_status CHECK (status IN ('TODO', 'IN_PROGRESS', 'DONE')),
    CONSTRAINT tasks_priority CHECK (priority IN ('LOW', 'MEDIUM', 'HIGH'))
);

-- The list endpoint returns the newest tasks first.
CREATE INDEX index_tasks_by_created_at ON tasks (created_at DESC);

-- +goose Down
DROP TABLE tasks;
