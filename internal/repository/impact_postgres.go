// ...existing code...
package repository

import (
	"context"
	"simulador/internal/infrastructure/postgres/db"
	"github.com/google/uuid"
)

type ImpactPostgresRepository struct {
	db *db.Queries
}

func NewImpactPostgresRepository(q *db.Queries) *ImpactPostgresRepository {
	return &ImpactPostgresRepository{db: q}
}

func (r *ImpactPostgresRepository) GetCostItemsBySimulationID(ctx context.Context, simulationID uuid.UUID) ([]db.CostItem, error) {
	return r.db.GetCostItemsBySimulationID(ctx, uuid.NullUUID{UUID: simulationID, Valid: true})
}



// Nuevo método: obtener material por UUID
func (r *ImpactPostgresRepository) GetMaterialByID(ctx context.Context, id uuid.UUID) (*db.Material, error) {
	mat, err := r.db.GetMaterialByID(ctx, id)
	if err != nil {
		return nil, err
	}
	return &mat, nil
}

// Obtener emission factor por refType y refID (UUID)
func (r *ImpactPostgresRepository) GetEmissionFactor(ctx context.Context, refType string, refID uuid.UUID) (*db.EmissionFactor, error) {
	factor, err := r.db.GetEmissionFactor(ctx, db.GetEmissionFactorParams{
		RefType: refType,
		RefID:   uuid.NullUUID{UUID: refID, Valid: true},
	})
	if err != nil {
		return nil, err
	}
	return &factor, nil
}
