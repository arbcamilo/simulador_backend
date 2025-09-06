-- name: GetSimulationByID :one
SELECT * FROM simulations WHERE id = $1;
