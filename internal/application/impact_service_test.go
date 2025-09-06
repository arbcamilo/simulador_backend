package application_test

import (
	"context"
	"testing"
	"github.com/stretchr/testify/assert"
	"simulador/internal/application"
	"simulador/internal/interfaces/http/dto"
)

func TestImpactService_GetImpact_NoItems(t *testing.T) {
	repo := &MockImpactRepo{}
	service := application.NewImpactService(repo)
	resp, err := service.GetImpact(context.Background(), "00000000-0000-0000-0000-000000000000")
	assert.Error(t, err)
	assert.Nil(t, resp)
	assert.Contains(t, err.Error(), "No hay cost_items")
}

// Mock repo for testing

type MockImpactRepo struct{}

func (m *MockImpactRepo) GetCostItemsBySimulationID(ctx context.Context, simulationID interface{}) ([]interface{}, error) {
	return []interface{}{}, nil
}

func (m *MockImpactRepo) GetEmissionFactor(ctx context.Context, refType string, refID *int32) (*interface{}, error) {
	return nil, nil
}
