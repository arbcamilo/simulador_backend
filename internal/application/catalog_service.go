
package application

import (
	"context"
	"simulador/internal/infrastructure/postgres/db"
	"simulador/internal/repository"
)

type CatalogService struct {
	repo *repository.CatalogPostgresRepository
}

func NewCatalogService(repo *repository.CatalogPostgresRepository) *CatalogService {
	return &CatalogService{repo: repo}
}

func (s *CatalogService) GetMaterials(ctx context.Context) ([]db.Material, error) {
	return s.repo.GetMaterials(ctx)
}

func (s *CatalogService) GetTypologies(ctx context.Context) ([]db.Typology, error) {
	return s.repo.GetTypologies(ctx)
}

func (s *CatalogService) GetMaterialByID(ctx context.Context, id string) (db.Material, error) {
	return s.repo.GetMaterialByID(ctx, id)
}

func (s *CatalogService) ListMaterialPricesByMaterialIDAndRegion(ctx context.Context, materialID string, region string) ([]db.MaterialPrice, error) {
	return s.repo.ListMaterialPricesByMaterialIDAndRegion(ctx, materialID, region)
}

func (s *CatalogService) ListServices(ctx context.Context) ([]db.Service, error) {
	return s.repo.ListServices(ctx)
}
