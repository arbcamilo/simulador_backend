package db

import (
	"simulador/internal/domain"
	"simulador/internal/repository"
)

type ProjectRepositoryPg struct {
	// Aquí iría la conexión a la base de datos (pgx, sqlc, etc.)
}

func NewProjectRepositoryPg() *ProjectRepositoryPg {
	return &ProjectRepositoryPg{}
}

func (r *ProjectRepositoryPg) Create(project *domain.Project) error {
	// Implementar inserción en base de datos
	return nil
}

func (r *ProjectRepositoryPg) GetByID(id string) (*domain.Project, error) {
	// Implementar consulta por ID
	return nil, nil
}

func (r *ProjectRepositoryPg) ListByUser(userID string) ([]*domain.Project, error) {
	// Implementar consulta por usuario
	return nil, nil
}

var _ repository.ProjectRepository = (*ProjectRepositoryPg)(nil)
