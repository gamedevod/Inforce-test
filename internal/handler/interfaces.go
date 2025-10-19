package handler

import (
	"net/http"

	"inforce/internal/service"
)

// Handler defines the interface for HTTP request handlers
type Handler interface {
	// RegisterRoutes sets up HTTP routes with the provided mux
	RegisterRoutes(mux *http.ServeMux)
}

// EventHandler defines the interface for event-related HTTP handlers
type EventHandler interface {
	Handler
	
	// CreateEvent handles POST /api/v1/events
	CreateEvent(w http.ResponseWriter, r *http.Request)
	
	// GetEvents handles GET /api/v1/events
	GetEvents(w http.ResponseWriter, r *http.Request)
	
	// GetEventByID handles GET /api/v1/events/{id}
	GetEventByID(w http.ResponseWriter, r *http.Request)
}

// StatisticsHandler defines the interface for statistics-related HTTP handlers
type StatisticsHandler interface {
	Handler
	
	// GetStatistics handles GET /api/v1/stats
	GetStatistics(w http.ResponseWriter, r *http.Request)
}

// HealthHandler defines the interface for health check handlers
type HealthHandler interface {
	Handler
	
	// HealthCheck handles GET /api/v1/health
	HealthCheck(w http.ResponseWriter, r *http.Request)
}

// Handlers aggregates all handler interfaces
type Handlers struct {
	Event      EventHandler
	Statistics StatisticsHandler
	Health     HealthHandler
	services   *service.Services
}

// NewHandlers creates a new handlers instance
func NewHandlers(services *service.Services) *Handlers {
	return &Handlers{
		Event:      NewEventHandler(services.Activity),
		Statistics: NewStatisticsHandler(services.Statistics),
		Health:     NewHealthHandler(),
		services:   services,
	}
}

// RegisterAllRoutes registers all handler routes
func (h *Handlers) RegisterAllRoutes(mux *http.ServeMux) {
	if h.Event != nil {
		h.Event.RegisterRoutes(mux)
	}
	if h.Statistics != nil {
		h.Statistics.RegisterRoutes(mux)
	}
	if h.Health != nil {
		h.Health.RegisterRoutes(mux)
	}
}