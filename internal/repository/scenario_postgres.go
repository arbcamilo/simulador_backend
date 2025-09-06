package repository


import (
	"context"
	"database/sql"
	"simulador/internal/infrastructure/postgres/db"
	"github.com/google/uuid"
	"github.com/sqlc-dev/pqtype"
)

type ScenarioRepository struct {
	db *db.Queries
}

func NewScenarioRepository(q *db.Queries) *ScenarioRepository {
	return &ScenarioRepository{db: q}
}


func toNullRawMessage(b []byte) pqtype.NullRawMessage {
       if b == nil {
	       return pqtype.NullRawMessage{Valid: false}
       }
       return pqtype.NullRawMessage{RawMessage: b, Valid: true}
}

func (r *ScenarioRepository) CreateScenario(ctx context.Context, simulationID string, name string, paramsJSONB []byte) (db.Scenario, error) {
       uuidID, err := uuid.Parse(simulationID)
       if err != nil {
	       return db.Scenario{}, err
       }
       params := db.CreateScenarioParams{
	       SimulationID: uuid.NullUUID{UUID: uuidID, Valid: true},
	       Name:         name,
	       ParamsJsonb:  toNullRawMessage(paramsJSONB),
       }
       return r.db.CreateScenario(ctx, params)
}


func (r *ScenarioRepository) ListScenariosBySimulationID(ctx context.Context, simulationID string) ([]db.Scenario, error) {
       uuidID, err := uuid.Parse(simulationID)
       if err != nil {
	       return nil, err
       }
       return r.db.ListScenariosBySimulationID(ctx, uuid.NullUUID{UUID: uuidID, Valid: true})
}


func (r *ScenarioRepository) CreateScenarioResult(ctx context.Context, scenarioID int32, estimateSnapshot, mrvSnapshot []byte) (db.ScenarioResult, error) {
       params := db.CreateScenarioResultParams{
	       ScenarioID:            sql.NullInt32{Int32: scenarioID, Valid: true},
	       EstimateSnapshotJsonb: toNullRawMessage(estimateSnapshot),
	       MrvSnapshotJsonb:      toNullRawMessage(mrvSnapshot),
       }
       return r.db.CreateScenarioResult(ctx, params)
}


func (r *ScenarioRepository) GetScenarioResultByScenarioID(ctx context.Context, scenarioID int32) (db.ScenarioResult, error) {
	return r.db.GetScenarioResultByScenarioID(ctx, sql.NullInt32{Int32: scenarioID, Valid: true})
}


func (r *ScenarioRepository) RecomputeScenario(ctx context.Context, scenarioID int32, estimateSnapshot, mrvSnapshot []byte) (db.ScenarioResult, error) {
       params := db.RecomputeScenarioParams{
	       ScenarioID:            sql.NullInt32{Int32: scenarioID, Valid: true},
	       EstimateSnapshotJsonb: toNullRawMessage(estimateSnapshot),
	       MrvSnapshotJsonb:      toNullRawMessage(mrvSnapshot),
       }
       return r.db.RecomputeScenario(ctx, params)
}
