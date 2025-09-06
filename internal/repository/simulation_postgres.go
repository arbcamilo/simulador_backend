package repository

import (
	"context"
	"encoding/json"
	"fmt"
	"github.com/google/uuid"
	"simulador/internal/domain/simulation"
	db "simulador/internal/infrastructure/postgres/db"
	"github.com/sqlc-dev/pqtype"
	"strconv"
)

type SimulationPostgresRepository struct {
	db *db.Queries
}

func NewSimulationPostgresRepository(q *db.Queries) *SimulationPostgresRepository {
	return &SimulationPostgresRepository{db: q}
}

func (r *SimulationPostgresRepository) Create(ctx context.Context, s *simulation.Simulation) error {
	// Map domain types to db types
	simID, err := uuid.Parse(s.ID)
	if err != nil {
		return err
	}
	projID, err := uuid.Parse(s.ProjectID)
	if err != nil {
		return err
	}
	paramsBytes, err := json.Marshal(s.Params)
	if err != nil {
		return err
	}
	params := pqtype.NullRawMessage{
		RawMessage: paramsBytes,
		Valid:      true,
	}
	// NullUUID para project_id
	nullProjID := uuid.NullUUID{UUID: projID, Valid: true}
	return r.db.CreateSimulation(ctx, db.CreateSimulationParams{
		ID:          simID,
		ProjectID:   nullProjID,
		Type:        s.Type,
		AreaM2:      fmt.Sprintf("%f", s.AreaM2),
		Floors:      int32(s.Floors),
		FinishGrade: s.FinishGrade,
		ParamsJsonb: params,
		CreatedAt:   s.CreatedAt,
		UpdatedAt:   s.UpdatedAt,
	})
}

func (r *SimulationPostgresRepository) GetByID(ctx context.Context, id string) (*simulation.Simulation, error) {
	uuidID, err := uuid.Parse(id)
	if err != nil {
		return nil, err
	}
	row, err := r.db.GetSimulationByID(ctx, uuidID)
	if err != nil {
		return nil, err
	}
	return &simulation.Simulation{
		ID:          row.ID.String(),
		ProjectID:   row.ProjectID.UUID.String(),
		Type:        row.Type,
		AreaM2:      parseFloat(row.AreaM2),
		Floors:      int(row.Floors),
		FinishGrade: row.FinishGrade,
		Params:      row.ParamsJsonb.RawMessage,
		CreatedAt:   row.CreatedAt,
		UpdatedAt:   row.UpdatedAt,
	}, nil
}

func (r *SimulationPostgresRepository) Update(ctx context.Context, s *simulation.Simulation) error {
	simID, err := uuid.Parse(s.ID)
	if err != nil {
		return err
	}
	paramsBytes, err := json.Marshal(s.Params)
	if err != nil {
		return err
	}
	params := pqtype.NullRawMessage{
		RawMessage: paramsBytes,
		Valid:      true,
	}
	return r.db.UpdateSimulation(ctx, db.UpdateSimulationParams{
		ID:          simID,
		Type:        s.Type,
		AreaM2:      fmt.Sprintf("%f", s.AreaM2),
		Floors:      int32(s.Floors),
		FinishGrade: s.FinishGrade,
		ParamsJsonb: params,
		UpdatedAt:   s.UpdatedAt,
	})
}

func parseFloat(s string) float64 {
	f, _ := strconv.ParseFloat(s, 64)
	return f
}
