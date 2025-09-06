package handlers

import (
	"net/http"
	"strconv"
	"github.com/gin-gonic/gin"
	"simulador/internal/application"
	"simulador/internal/infrastructure/postgres/db"
)

type ReportHandler struct {
	service *application.ReportService
}

func NewReportHandler(service *application.ReportService) *ReportHandler {
	return &ReportHandler{service: service}
}

type CreateReportRequest struct {
	SimulationID string `json:"simulation_id"`
	ScenarioID   *int32 `json:"scenario_id"`
	Kind         string `json:"kind"`
	Status       string `json:"status"`
	StorageKey   *string `json:"storage_key"`
}

func (h *ReportHandler) CreateReport(c *gin.Context) {
	var req CreateReportRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	params := db.CreateReportParams{
		Kind:   req.Kind,
		Status: req.Status,
	}
	if req.SimulationID != "" {
		params.SimulationID.Scan(req.SimulationID)
	}
	if req.ScenarioID != nil {
		params.ScenarioID.Valid = true
		params.ScenarioID.Int32 = *req.ScenarioID
	}
	if req.StorageKey != nil {
		params.StorageKey.Valid = true
		params.StorageKey.String = *req.StorageKey
	}
	report, err := h.service.CreateReport(c.Request.Context(), params)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusCreated, report)
}

func (h *ReportHandler) GetReportByID(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid report id"})
		return
	}
	report, err := h.service.GetReportByID(c.Request.Context(), int32(id))
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, report)
}
