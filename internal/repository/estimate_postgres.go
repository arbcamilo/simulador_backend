package repository

import (
	"context"
	"simulador/internal/infrastructure/postgres/db"
)

type EstimatePostgresRepository struct {
	db *db.Queries
}

func NewEstimatePostgresRepository(q *db.Queries) *EstimatePostgresRepository {
	return &EstimatePostgresRepository{db: q}
}

func (r *EstimatePostgresRepository) Create(ctx context.Context, params db.CreateCostEstimateParams) (int32, error) {
	id, err := r.db.CreateCostEstimate(ctx, params)
	if err != nil {
		return 0, err
	}
	return id, nil
}
