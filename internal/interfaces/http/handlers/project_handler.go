package handlers

import (
	"net/http"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"simulador/internal/infrastructure/postgres/db"
)

type ProjectHandler struct {
	Queries *db.Queries
}

func NewProjectHandler(q *db.Queries) *ProjectHandler {
	return &ProjectHandler{Queries: q}
}

// POST /v1/projects
func (h *ProjectHandler) CreateProject(c *gin.Context) {
	var req struct {
		Name     string `json:"name" binding:"required"`
		Currency string `json:"currency" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	id := uuid.New()
	project, err := h.Queries.CreateProject(c, db.CreateProjectParams{
		ID:       id,
		Name:     req.Name,
		Currency: req.Currency,
	})
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusCreated, project)
}

// GET /v1/projects/:id
func (h *ProjectHandler) GetProject(c *gin.Context) {
	idStr := c.Param("id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "ID inválido"})
		return
	}
	project, err := h.Queries.GetProjectByID(c, id)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Proyecto no encontrado"})
		return
	}
	c.JSON(http.StatusOK, project)
}
