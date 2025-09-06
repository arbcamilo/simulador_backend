package handlers

import (
	"net/http"
	"github.com/gin-gonic/gin"
	"simulador/internal/application"
)

type ImpactHandler struct {
	App *application.ImpactService
}

func NewImpactHandler(app *application.ImpactService) *ImpactHandler {
	return &ImpactHandler{App: app}
}

func (h *ImpactHandler) GetImpact(c *gin.Context) {
	id := c.Param("id")
	resp, err := h.App.GetImpact(c.Request.Context(), id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, resp)
}
