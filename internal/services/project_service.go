package services

import (
	"simulador/internal/domain"
	"simulador/internal/repository"
)

type ProjectService struct {
	repo repository.ProjectRepository
}

func NewProjectService(r repository.ProjectRepository) *ProjectService {
	return &ProjectService{repo: r}
}

func (s *ProjectService) CreateProject(project *domain.Project) error {
	return s.repo.Create(project)
}

func (s *ProjectService) GetProject(id string) (*domain.Project, error) {
	return s.repo.GetByID(id)
}

func (s *ProjectService) ListProjects(userID string) ([]*domain.Project, error) {
	return s.repo.ListByUser(userID)
}
