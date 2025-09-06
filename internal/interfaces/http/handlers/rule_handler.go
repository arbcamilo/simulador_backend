package handlers

import (
	"net/http"
	"github.com/gin-gonic/gin"
	"simulador/internal/application"
)

type RuleHandler struct {
	app *application.RuleService
}

func NewRuleHandler(app *application.RuleService) *RuleHandler {
	return &RuleHandler{app: app}
}

func (h *RuleHandler) GetRules(c *gin.Context) {
	rules, err := h.app.GetRules(c.Request.Context())
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, rules)
}

func (h *RuleHandler) CreateRule(c *gin.Context) {
	var req application.CreateRuleRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	rule, err := h.app.CreateRule(c.Request.Context(), req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusCreated, rule)
}
