
package handlers

import (
       "net/http"
       "github.com/gin-gonic/gin"
       "go.uber.org/zap"
       "simulador/internal/interfaces/http/dto"
       "simulador/internal/application"
)

type SimulationHandler struct {
       App    *application.SimulationService
       Logger *zap.Logger
}

func NewSimulationHandler(app *application.SimulationService, logger *zap.Logger) *SimulationHandler {
       return &SimulationHandler{App: app, Logger: logger}
}

func (h *SimulationHandler) CreateSimulation(c *gin.Context) {
       var req dto.SimulationCreateRequest
       if err := c.ShouldBindJSON(&req); err != nil {
	       h.Logger.Warn("invalid request", zap.Error(err))
	       c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
	       return
       }
       if err := req.Validate(); err != nil {
	       h.Logger.Warn("validation failed", zap.Error(err))
	       c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
	       return
       }
       resp, err := h.App.CreateSimulation(c.Request.Context(), req)
       if err != nil {
	       h.Logger.Error("failed to create simulation", zap.Error(err))
	       c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
	       return
       }
       c.JSON(http.StatusCreated, resp)
}

func (h *SimulationHandler) UpdateSimulation(c *gin.Context) {
       id := c.Param("id")
       var req dto.SimulationUpdateRequest
       if err := c.ShouldBindJSON(&req); err != nil {
              if h.Logger != nil {
                     h.Logger.Warn("invalid request", zap.Error(err))
              }
              c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
              return
       }
       if err := h.App.UpdateSimulation(c.Request.Context(), id, req); err != nil {
              if h.Logger != nil {
                     h.Logger.Error("failed to update simulation", zap.Error(err))
              }
              c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
              return
       }
       c.Status(http.StatusNoContent)
}
