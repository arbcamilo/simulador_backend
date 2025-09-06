package application

import (
	"context"
	"simulador/internal/infrastructure/postgres/db"
	"simulador/internal/repository"
)

type ReportService struct {
	repo repository.ReportRepository
}

func NewReportService(repo repository.ReportRepository) *ReportService {
	return &ReportService{repo: repo}
}

func (s *ReportService) CreateReport(ctx context.Context, params db.CreateReportParams) (db.Report, error) {
	return s.repo.CreateReport(ctx, params)
}

func (s *ReportService) GetReportByID(ctx context.Context, id int32) (db.Report, error) {
	return s.repo.GetReportByID(ctx, id)
}
