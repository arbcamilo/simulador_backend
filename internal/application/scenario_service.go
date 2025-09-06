package application

import (
	"context"
	"simulador/internal/infrastructure/postgres/db"
	"simulador/internal/repository"
)

type ScenarioService struct {
	repo *repository.ScenarioRepository
}

func NewScenarioService(repo *repository.ScenarioRepository) *ScenarioService {
	return &ScenarioService{repo: repo}
}

func (s *ScenarioService) CreateScenario(ctx context.Context, simulationID, name string, paramsJSONB []byte) (db.Scenario, error) {
	return s.repo.CreateScenario(ctx, simulationID, name, paramsJSONB)
}

func (s *ScenarioService) ListScenariosBySimulationID(ctx context.Context, simulationID string) ([]db.Scenario, error) {
	return s.repo.ListScenariosBySimulationID(ctx, simulationID)
}

func (s *ScenarioService) CreateScenarioResult(ctx context.Context, scenarioID int32, estimateSnapshot, mrvSnapshot []byte) (db.ScenarioResult, error) {
	return s.repo.CreateScenarioResult(ctx, scenarioID, estimateSnapshot, mrvSnapshot)
}

func (s *ScenarioService) GetScenarioResultByScenarioID(ctx context.Context, scenarioID int32) (db.ScenarioResult, error) {
	return s.repo.GetScenarioResultByScenarioID(ctx, scenarioID)
}

func (s *ScenarioService) RecomputeScenario(ctx context.Context, scenarioID int32, estimateSnapshot, mrvSnapshot []byte) (db.ScenarioResult, error) {
	return s.repo.RecomputeScenario(ctx, scenarioID, estimateSnapshot, mrvSnapshot)
}
