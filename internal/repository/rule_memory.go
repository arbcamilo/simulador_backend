
package repository

import (
	"context"
	"simulador/internal/domain"
)
type RuleMemoryRepository struct {
	rules []domain.Rule
}


func NewRuleMemoryRepository() *RuleMemoryRepository {
	return &RuleMemoryRepository{rules: []domain.Rule{}} // inicial vacío
}

func (r *RuleMemoryRepository) GetRules(ctx context.Context) ([]domain.Rule, error) {
	return r.rules, nil
}

func (r *RuleMemoryRepository) CreateRule(ctx context.Context, req domain.CreateRuleRequest) (domain.Rule, error) {
       rule := domain.Rule{
	       ID:       "rule-" + string(len(r.rules)+1),
	       Scope:    req.Scope,
	       Language: req.Language,
	       ExprText: req.ExprText,
	       Severity: req.Severity,
	       Active:   req.Active,
       }
       r.rules = append(r.rules, rule)
       return rule, nil
}
