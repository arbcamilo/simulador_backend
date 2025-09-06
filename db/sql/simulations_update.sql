-- name: UpdateSimulation :exec
UPDATE simulations
SET type = $2, area_m2 = $3, floors = $4, finish_grade = $5, params_jsonb = $6, updated_at = $7
WHERE id = $1;
