-- name: CreateCostEstimate :one
INSERT INTO cost_estimates (
    simulation_id, version, status, subtotal, aiu_total, contingency, grand_total, snapshot_jsonb, created_at
) VALUES (
    $1, $2, $3, $4, $5, $6, $7, $8, $9
) RETURNING id;
