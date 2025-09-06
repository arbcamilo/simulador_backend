package handlers

import (
	"encoding/json"
	"net/http"
	"simulador/internal/services"
)

type ProjectHandler struct {
	Service *services.ProjectService
}

func NewProjectHandler(s *services.ProjectService) *ProjectHandler {
	return &ProjectHandler{Service: s}
}

func (h *ProjectHandler) GetProject(w http.ResponseWriter, r *http.Request) {
	// Aquí se obtendría el ID desde la URL (omitiendo detalles de router por simplicidad)
	id := r.URL.Query().Get("id")
	project, err := h.Service.GetProject(id)
	if err != nil {
		w.WriteHeader(http.StatusNotFound)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(project)
}
