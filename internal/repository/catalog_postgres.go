
package repository

import (
	"context"
	"simulador/internal/infrastructure/postgres/db"
	"github.com/google/uuid"
)

type CatalogPostgresRepository struct {
	db *db.Queries
}

func NewCatalogPostgresRepository(q *db.Queries) *CatalogPostgresRepository {
	return &CatalogPostgresRepository{db: q}
}

func (r *CatalogPostgresRepository) GetMaterials(ctx context.Context) ([]db.Material, error) {
	return r.db.ListMaterials(ctx)
}

func (r *CatalogPostgresRepository) GetTypologies(ctx context.Context) ([]db.Typology, error) {
	return r.db.ListTypologies(ctx)
}

func (r *CatalogPostgresRepository) GetMaterialByID(ctx context.Context, id string) (db.Material, error) {
       uuidID, err := uuid.Parse(id)
       if err != nil {
	       return db.Material{}, err
       }
       return r.db.GetMaterialByID(ctx, uuidID)
}

func (r *CatalogPostgresRepository) ListMaterialPricesByMaterialIDAndRegion(ctx context.Context, materialID string, region string) ([]db.MaterialPrice, error) {
       uuidID, err := uuid.Parse(materialID)
       if err != nil {
	       return nil, err
       }
       return r.db.ListMaterialPricesByMaterialIDAndRegion(ctx, db.ListMaterialPricesByMaterialIDAndRegionParams{
	       MaterialID: uuid.NullUUID{UUID: uuidID, Valid: true},
	       Column2:    region,
       })
}

func (r *CatalogPostgresRepository) ListServices(ctx context.Context) ([]db.Service, error) {
       return r.db.ListServices(ctx)
}
