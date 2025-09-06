package handlers

import (
	"encoding/json"
	"net/http"
	"simulador/internal/services"
)

type SimulationHandler struct {
	Service *services.SimulationService
}

func NewSimulationHandler(s *services.SimulationService) *SimulationHandler {
	return &SimulationHandler{Service: s}
}

func (h *SimulationHandler) GetSimulation(w http.ResponseWriter, r *http.Request) {
	id := r.URL.Query().Get("id")
	sim, err := h.Service.GetSimulation(id)
	if err != nil {
		w.WriteHeader(http.StatusNotFound)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(sim)
}
