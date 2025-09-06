package usecase

import "simulador/internal/domain"

type SimulationUsecase interface {
	CreateSimulation(sim *domain.Simulation) error
	GetSimulation(id string) (*domain.Simulation, error)
	ListSimulations(projectID string) ([]*domain.Simulation, error)
}
