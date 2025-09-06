
package application

import (
	"context"
	"fmt"
	"encoding/json"
	"simulador/internal/interfaces/http/dto"
	"simulador/internal/repository"
	"github.com/google/uuid"
	"strconv"
)

type ImpactService struct {
	repo *repository.ImpactPostgresRepository
}

func NewImpactService(repo *repository.ImpactPostgresRepository) *ImpactService {
	return &ImpactService{repo: repo}
}

func (s *ImpactService) GetImpact(ctx context.Context, simulationID string) (*dto.ImpactResponse, error) {
	simID, err := uuid.Parse(simulationID)
	if err != nil {
		return nil, fmt.Errorf("UUID inválido: %w", err)
	}
	items, err := s.repo.GetCostItemsBySimulationID(ctx, simID)
	if err != nil {
		return nil, fmt.Errorf("No se pudieron obtener cost_items: %w", err)
	}
	if len(items) == 0 {
		return nil, fmt.Errorf("No hay cost_items para la simulación")
	}
	var co2eTotal, co2eAvoided, rcdPotencial float64
	for _, item := range items {
		if !item.RefID.Valid {
			continue
		}
		refUUID, err := uuid.Parse(item.RefID.UUID.String())
		if err != nil {
			continue
		}
		factor, err := s.repo.GetEmissionFactor(ctx, item.RefType, refUUID)
		if err != nil || factor == nil {
			continue
		}
		var co2ePerUnit, qty float64
		if v, err := strconv.ParseFloat(factor.Co2ePerUnit, 64); err == nil {
			co2ePerUnit = v
		} else {
			continue
		}
		if q, err := strconv.ParseFloat(item.Quantity, 64); err == nil {
			qty = q
		} else {
			continue
		}
		co2e := qty * co2ePerUnit
		co2eTotal += co2e

		// Lógica de reciclado y RCD potencial
		if item.RefType == "material" {
			mat, err := s.repo.GetMaterialByID(ctx, refUUID)
			if err == nil && mat != nil {
				if mat.Recycled {
					// co2e_avoided = co2e * 0.5 (ejemplo)
					co2eAvoided += co2e * 0.5
				}
				// rcd_potencial: qty * rcd_kg_per_unit si existe en specs_jsonb
				if mat.SpecsJsonb.Valid {
					var specs map[string]interface{}
					err := json.Unmarshal(mat.SpecsJsonb.RawMessage, &specs)
					if err == nil {
						if rcdVal, ok := specs["rcd_kg_per_unit"]; ok {
							switch v := rcdVal.(type) {
							case float64:
								rcdPotencial += qty * v
							case int:
								rcdPotencial += qty * float64(v)
							}
						}
					}
				}
			}
		}
	}
	return &dto.ImpactResponse{
		CO2eTotal:    co2eTotal,
		CO2eAvoided:  co2eAvoided,
		RCDPotencial: rcdPotencial,
	}, nil
}
