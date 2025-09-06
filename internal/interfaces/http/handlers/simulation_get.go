package handlers

import (
	"net/http"
	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
	"simulador/internal/application"
)

type SimulationGetHandler struct {
	App    *application.SimulationService
	Logger *zap.Logger
}

func NewSimulationGetHandler(app *application.SimulationService, logger *zap.Logger) *SimulationGetHandler {
	return &SimulationGetHandler{App: app, Logger: logger}
}

func (h *SimulationGetHandler) GetSimulation(c *gin.Context) {
	id := c.Param("id")
	resp, err := h.App.GetSimulation(c.Request.Context(), id)
	if err != nil {
		h.Logger.Error("failed to get simulation", zap.Error(err))
		c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, resp)
}
