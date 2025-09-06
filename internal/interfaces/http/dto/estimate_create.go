package dto

type EstimateCreateRequest struct {
	// Puede incluir parámetros opcionales para el cálculo futuro
}

type EstimateCreateResponse struct {
	EstimateID string  `json:"estimate_id"`
	Subtotal   float64 `json:"subtotal"`
	GrandTotal float64 `json:"grand_total"`
}
