package repository

import "simulador/internal/domain"

type ProjectRepository interface {
	Create(project *domain.Project) error
	GetByID(id string) (*domain.Project, error)
	ListByUser(userID string) ([]*domain.Project, error)
}
