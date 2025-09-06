-- name: CreateSimulation :exec
INSERT INTO simulations (
    id, project_id, type, area_m2, floors, finish_grade, params_jsonb, created_at, updated_at
) VALUES (
    $1, $2, $3, $4, $5, $6, $7, $8, $9
);
