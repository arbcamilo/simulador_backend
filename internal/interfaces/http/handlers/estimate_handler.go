package handlers

import (
	"net/http"
	"github.com/gin-gonic/gin"
	"simulador/internal/interfaces/http/dto"
	"simulador/internal/application"
)

type EstimateHandler struct {
	App *application.EstimateService
}

func NewEstimateHandler(app *application.EstimateService) *EstimateHandler {
	return &EstimateHandler{App: app}
}

func (h *EstimateHandler) CreateEstimate(c *gin.Context) {
	var req dto.EstimateCreateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	id := c.Param("id")
	resp, err := h.App.CreateEstimate(c.Request.Context(), id, req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusCreated, resp)
}
