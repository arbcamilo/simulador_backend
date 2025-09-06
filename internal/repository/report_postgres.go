package repository

import (
	"context"
	"simulador/internal/infrastructure/postgres/db"
)

type ReportRepository interface {
	CreateReport(ctx context.Context, params db.CreateReportParams) (db.Report, error)
	GetReportByID(ctx context.Context, id int32) (db.Report, error)
}

type ReportPostgresRepository struct {
	queries *db.Queries
}

func NewReportPostgresRepository(q *db.Queries) *ReportPostgresRepository {
	return &ReportPostgresRepository{queries: q}
}

func (r *ReportPostgresRepository) CreateReport(ctx context.Context, params db.CreateReportParams) (db.Report, error) {
	return r.queries.CreateReport(ctx, params)
}

func (r *ReportPostgresRepository) GetReportByID(ctx context.Context, id int32) (db.Report, error) {
	return r.queries.GetReportByID(ctx, id)
}
