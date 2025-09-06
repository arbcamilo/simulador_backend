-- name: CreateProject :one
INSERT INTO projects (id, name, currency, created_at)
VALUES ($1, $2, $3, now())
RETURNING id, name, currency, created_at;

-- name: GetProjectByID :one
SELECT id, name, currency, created_at
FROM projects
WHERE id = $1;
