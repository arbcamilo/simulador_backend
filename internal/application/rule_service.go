package application

import (
	"context"
	"simulador/internal/domain"
)

// Usar los tipos de domain
type Rule = domain.Rule
type CreateRuleRequest = domain.CreateRuleRequest

type RuleService struct {
	repo RuleRepository
}

type RuleRepository interface {
	GetRules(ctx context.Context) ([]Rule, error)
	CreateRule(ctx context.Context, req CreateRuleRequest) (Rule, error)
}

func NewRuleService(repo RuleRepository) *RuleService {
	return &RuleService{repo: repo}
}

func (s *RuleService) GetRules(ctx context.Context) ([]Rule, error) {
	return s.repo.GetRules(ctx)
}

func (s *RuleService) CreateRule(ctx context.Context, req CreateRuleRequest) (Rule, error) {
	return s.repo.CreateRule(ctx, req)
}
