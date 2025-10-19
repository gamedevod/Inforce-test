package handler

import (
	"encoding/json"
	"net/http"
	"time"
)

// healthHandler implements the HealthHandler interface
type healthHandler struct{}

// NewHealthHandler creates a new health handler
func NewHealthHandler() HealthHandler {
	return &healthHandler{}
}

// RegisterRoutes sets up HTTP routes for health checks
func (h *healthHandler) RegisterRoutes(mux *http.ServeMux) {
	mux.HandleFunc("/api/v1/health", func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodGet {
			h.HealthCheck(w, r)
		} else {
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		}
	})
}

// HealthCheck handles GET /api/v1/health
func (h *healthHandler) HealthCheck(w http.ResponseWriter, r *http.Request) {
	response := map[string]interface{}{
		"status":    "healthy",
		"timestamp": time.Now().UTC(),
		"service":   "user-activity-tracker",
		"version":   "1.0.0",
	}
	
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(response)
}