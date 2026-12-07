-- name: ListTasks :many
SELECT * FROM tasks
ORDER BY created_at DESC, id DESC;

-- name: GetTask :one
SELECT * FROM tasks
WHERE id = $1;

-- name: CreateTask :one
INSERT INTO tasks (title, description)
VALUES ($1, $2)
RETURNING *;

-- Partial update in one statement: NULL title / status keep the stored value;
-- set_description decides whether description (which may be NULL) is written.
-- name: UpdateTask :one
UPDATE tasks
SET title       = COALESCE(sqlc.narg('title'), title),
    description = CASE WHEN sqlc.arg('set_description')::boolean
                       THEN sqlc.narg('description')
                       ELSE description END,
    status      = COALESCE(sqlc.narg('status'), status),
    updated_at  = now()
WHERE id = sqlc.arg('id')
RETURNING *;

-- name: DeleteTask :execrows
DELETE FROM tasks
WHERE id = $1;
