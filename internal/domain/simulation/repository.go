package simulation

import (
	"context"
)

type Repository interface {
	Create(ctx context.Context, s *Simulation) error
	GetByID(ctx context.Context, id string) (*Simulation, error)
	Update(ctx context.Context, s *Simulation) error
}
