package domain

type Rule struct {
	ID       string `json:"id"`
	Scope    string `json:"scope"`
	Language string `json:"language"`
	ExprText string `json:"expr_text"`
	Severity string `json:"severity"`
	Active   bool   `json:"active"`
}

type CreateRuleRequest struct {
	Scope    string `json:"scope" binding:"required"`
	Language string `json:"language" binding:"required"`
	ExprText string `json:"expr_text" binding:"required"`
	Severity string `json:"severity" binding:"required"`
	Active   bool   `json:"active"`
}
