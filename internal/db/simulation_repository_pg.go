package db

import (
	"simulador/internal/domain"
	"simulador/internal/repository"
)

type SimulationRepositoryPg struct {}

func NewSimulationRepositoryPg() *SimulationRepositoryPg {
	return &SimulationRepositoryPg{}
}

func (r *SimulationRepositoryPg) Create(sim *domain.Simulation) error {
	// Implementar inserción en base de datos
	return nil
}

func (r *SimulationRepositoryPg) GetByID(id string) (*domain.Simulation, error) {
	// Implementar consulta por ID
	return nil, nil
}

func (r *SimulationRepositoryPg) ListByProject(projectID string) ([]*domain.Simulation, error) {
	// Implementar consulta por proyecto
	return nil, nil
}

var _ repository.SimulationRepository = (*SimulationRepositoryPg)(nil)
