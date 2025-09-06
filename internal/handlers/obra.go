package handlers

import (
	"encoding/json"
	"net/http"
	"simulador/internal/obra"
)

// Handler para obtener información de una obra (ejemplo básico)
func GetObra(w http.ResponseWriter, r *http.Request) {
	// Simulación de respuesta
	ob := obra.Obra{ID: "1", Nombre: "Obra de ejemplo"}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(ob)
}
