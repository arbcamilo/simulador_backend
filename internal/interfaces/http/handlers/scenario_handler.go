package handlers

import (
	"net/http"
	"encoding/json"
	"strconv"
	"github.com/gin-gonic/gin"
	"simulador/internal/application"
)

type ScenarioHandler struct {
	App *application.ScenarioService
}

func NewScenarioHandler(app *application.ScenarioService) *ScenarioHandler {
	return &ScenarioHandler{App: app}
}

// POST /v1/simulations/:id/scenarios
func (h *ScenarioHandler) CreateScenario(c *gin.Context) {
	simulationID := c.Param("id")
	var req struct {
		Name   string          `json:"name" binding:"required"`
		Params json.RawMessage `json:"params"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	scenario, err := h.App.CreateScenario(c.Request.Context(), simulationID, req.Name, req.Params)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusCreated, scenario)
}

// GET /v1/simulations/:id/scenarios
func (h *ScenarioHandler) ListScenarios(c *gin.Context) {
	simulationID := c.Param("id")
	scenarios, err := h.App.ListScenariosBySimulationID(c.Request.Context(), simulationID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, scenarios)
}

// POST /v1/scenarios/:id/recompute
func (h *ScenarioHandler) RecomputeScenario(c *gin.Context) {
       scenarioID, err := strconv.Atoi(c.Param("id"))
       if err != nil {
	       c.JSON(http.StatusBadRequest, gin.H{"error": "invalid scenario id"})
	       return
       }
       // Requerir body JSON (aunque sea vacío) para evitar error EOF
       var req struct {
	       EstimateSnapshot json.RawMessage `json:"estimate_snapshot"`
	       MRVSnapshot      json.RawMessage `json:"mrv_snapshot"`
       }
       if err := c.ShouldBindJSON(&req); err != nil {
	       c.JSON(http.StatusBadRequest, gin.H{"error": "Debe enviar un body JSON (ejemplo: {}): " + err.Error()})
	       return
       }
       result, err := h.App.RecomputeScenario(c.Request.Context(), int32(scenarioID), req.EstimateSnapshot, req.MRVSnapshot)
       if err != nil {
	       c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
	       return
       }
       c.JSON(http.StatusOK, result)
}
