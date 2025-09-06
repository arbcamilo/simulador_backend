package usecase

import "simulador/internal/domain"

// ProjectUsecase define los casos de uso para proyectos
// (solo la interfaz, implementación después)
type ProjectUsecase interface {
	CreateProject(project *domain.Project) error
	GetProject(id string) (*domain.Project, error)
	ListProjects(userID string) ([]*domain.Project, error)
}
