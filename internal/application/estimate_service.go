package application

import (
	"context"
	"time"
	"encoding/json"
	"github.com/google/uuid"
	"github.com/sqlc-dev/pqtype"
	"simulador/internal/interfaces/http/dto"
	"simulador/internal/repository"
	"simulador/internal/infrastructure/postgres/db"
)

type EstimateService struct {
	EstimateRepo *repository.EstimatePostgresRepository
}

func NewEstimateService(estimateRepo *repository.EstimatePostgresRepository) *EstimateService {
	return &EstimateService{EstimateRepo: estimateRepo}
}

func (s *EstimateService) CreateEstimate(ctx context.Context, simulationID string, req dto.EstimateCreateRequest) (*dto.EstimateCreateResponse, error) {
	uuidID, err := uuid.Parse(simulationID)
	if err != nil {
		return nil, err
	}
	snapshot, _ := json.Marshal(map[string]interface{}{"mock": true})
	params := db.CreateCostEstimateParams{
		SimulationID: uuid.NullUUID{UUID: uuidID, Valid: true},
		Version:      1,
		Status:       "done",
		Subtotal:     "1000000",
		AiuTotal:     "150000",
		Contingency:  "50000",
		GrandTotal:   "1200000",
		SnapshotJsonb: pqtype.NullRawMessage{
			RawMessage: snapshot,
			Valid:      true,
		},
		CreatedAt: time.Now(),
	}
	id, err := s.EstimateRepo.Create(ctx, params)
	if err != nil {
		return nil, err
	}
	return &dto.EstimateCreateResponse{
		EstimateID:  string(id),
		Subtotal:    1000000,
		GrandTotal:  1200000,
	}, nil
}
