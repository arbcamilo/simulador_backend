-- name: CreateReport :one
INSERT INTO reports (simulation_id, scenario_id, kind, status, storage_key, created_at)
VALUES ($1, $2, $3, $4, $5, now())
RETURNING id, simulation_id, scenario_id, kind, status, storage_key, created_at, done_at;

-- name: GetReportByID :one
SELECT * FROM reports WHERE id = $1;
