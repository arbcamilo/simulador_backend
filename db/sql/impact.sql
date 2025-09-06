-- name: ListMaterials :many
SELECT * FROM materials;

-- name: ListTypologies :many
SELECT * FROM typologies;
-- name: GetEmissionFactor :one
SELECT * FROM emission_factors
WHERE ref_type = $1 AND ref_id = $2
LIMIT 1;
-- name: GetCostItemsBySimulationID :many
SELECT ci.*
FROM cost_items ci
JOIN cost_estimates ce ON ci.estimate_id = ce.id
WHERE ce.simulation_id = $1;

SELECT * FROM emission_factors
WHERE ref_type = $1 AND (ref_id = $2 OR ref_id IS NULL)
ORDER BY ref_id DESC
LIMIT 1;

-- name: GetMaterialByID :one
SELECT * FROM materials
WHERE id = $1;

SELECT * FROM emission_factors
WHERE ref_type = $1 AND ref_id = $2
LIMIT 1;
