
package repository

import (
	"context"
	"simulador/internal/domain"
)

type SimulationRepository interface {
	Create(sim *domain.Simulation) error
	GetByID(ctx context.Context, id string) (*domain.Simulation, error)
	ListByProject(projectID string) ([]*domain.Simulation, error)
	Update(ctx context.Context, sim *domain.Simulation) error
}
