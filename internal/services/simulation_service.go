package services

import (
	"simulador/internal/domain"
	"simulador/internal/repository"
)

type SimulationService struct {
	repo repository.SimulationRepository
}

func NewSimulationService(r repository.SimulationRepository) *SimulationService {
	return &SimulationService{repo: r}
}

func (s *SimulationService) CreateSimulation(sim *domain.Simulation) error {
	return s.repo.Create(sim)
}

func (s *SimulationService) GetSimulation(id string) (*domain.Simulation, error) {
	return s.repo.GetByID(id)
}

func (s *SimulationService) ListSimulations(projectID string) ([]*domain.Simulation, error) {
	return s.repo.ListByProject(projectID)
}
