-- name: CreateScenario :one
INSERT INTO scenarios (simulation_id, name, params_jsonb, created_at)
VALUES ($1, $2, $3, now())
RETURNING id, simulation_id, name, params_jsonb, created_at;

-- name: ListScenariosBySimulationID :many
SELECT * FROM scenarios WHERE simulation_id = $1;

-- name: RecomputeScenario :one
UPDATE scenario_results
SET estimate_snapshot_jsonb = $2, mrv_snapshot_jsonb = $3, created_at = now()
WHERE scenario_id = $1
RETURNING id, scenario_id, estimate_snapshot_jsonb, mrv_snapshot_jsonb, created_at;

-- name: CreateScenarioResult :one
INSERT INTO scenario_results (scenario_id, estimate_snapshot_jsonb, mrv_snapshot_jsonb, created_at)
VALUES ($1, $2, $3, now())
RETURNING id, scenario_id, estimate_snapshot_jsonb, mrv_snapshot_jsonb, created_at;

-- name: GetScenarioResultByScenarioID :one
SELECT * FROM scenario_results WHERE scenario_id = $1 ORDER BY created_at DESC LIMIT 1;
