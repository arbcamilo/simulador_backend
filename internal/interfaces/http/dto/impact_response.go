package dto

type ImpactResponse struct {
	CO2eTotal     float64 `json:"co2e_total"`
	CO2eAvoided   float64 `json:"co2e_avoided"`
	RCDPotencial  float64 `json:"rcd_potencial"`
}
