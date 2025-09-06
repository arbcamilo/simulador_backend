package application

import (
	"context"
	"simulador/internal/domain/simulation"
	"simulador/internal/interfaces/http/dto"
	"github.com/google/uuid"
	"time"
)
func (s *SimulationService) UpdateSimulation(ctx context.Context, id string, req dto.SimulationUpdateRequest) error {
       sim, err := s.Repo.GetByID(ctx, id)
       if err != nil {
	       return err
       }
       sim.Type = req.Type
       sim.AreaM2 = req.AreaM2
       sim.Floors = req.Floors
       sim.FinishGrade = req.FinishGrade
       sim.Params = req.Params
       sim.UpdatedAt = time.Now()
       return s.Repo.Update(ctx, sim)
}

type SimulationService struct {
	Repo simulation.Repository
}

func NewSimulationService(repo simulation.Repository) *SimulationService {
	return &SimulationService{Repo: repo}
}

type SimulationResponse struct {
	ID string `json:"id"`
}

func (s *SimulationService) CreateSimulation(ctx context.Context, req dto.SimulationCreateRequest) (*SimulationResponse, error) {
	sim := &simulation.Simulation{
		ID:          uuid.NewString(),
		ProjectID:   req.ProjectID,
		Type:        req.Type,
		AreaM2:      req.AreaM2,
		Floors:      req.Floors,
		FinishGrade: req.FinishGrade,
		Params:      req.Params,
		CreatedAt:   time.Now(),
		UpdatedAt:   time.Now(),
	}
	if err := s.Repo.Create(ctx, sim); err != nil {
		return nil, err
	}
	return &SimulationResponse{ID: sim.ID}, nil
}

func (s *SimulationService) GetSimulation(ctx context.Context, id string) (*simulation.Simulation, error) {
	return s.Repo.GetByID(ctx, id)
}
