package handler

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"time"

	"inforce/internal/middleware"
	"inforce/internal/models"
	"inforce/internal/service"
)

// eventHandler implements the EventHandler interface
type eventHandler struct {
	activityService service.ActivityService
}

// NewEventHandler creates a new event handler
func NewEventHandler(activityService service.ActivityService) EventHandler {
	return &eventHandler{
		activityService: activityService,
	}
}

// RegisterRoutes sets up HTTP routes for event operations
func (h *eventHandler) RegisterRoutes(mux *http.ServeMux) {
	mux.HandleFunc("/api/v1/events", func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodPost:
			h.CreateEvent(w, r)
		case http.MethodGet:
			// Check if this is a request for a specific event ID
			if len(r.URL.Path) > len("/api/v1/events/") && r.URL.Path != "/api/v1/events" {
				h.GetEventByID(w, r)
			} else {
				h.GetEvents(w, r)
			}
		default:
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		}
	})
	
	// Handle specific event ID paths
	mux.HandleFunc("/api/v1/events/", func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodGet {
			h.GetEventByID(w, r)
		} else {
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		}
	})
}

// CreateEvent handles POST /api/v1/events
func (h *eventHandler) CreateEvent(w http.ResponseWriter, r *http.Request) {
	var event models.ActivityEvent
	
	// Parse JSON request body
	if err := json.NewDecoder(r.Body).Decode(&event); err != nil {
		h.writeErrorResponse(w, http.StatusBadRequest, "INVALID_JSON", err, nil)
		return
	}
	
	// Create the event
	if err := h.activityService.CreateEvent(r.Context(), &event); err != nil {
		switch err {
		case models.ErrInvalidUserID, models.ErrInvalidAction, models.ErrInvalidTimestamp:
			details := map[string]string{
				"field": getFieldFromError(err),
			}
			h.writeErrorResponse(w, http.StatusBadRequest, "VALIDATION_ERROR", err, details)
		default:
			h.writeErrorResponse(w, http.StatusInternalServerError, "INTERNAL_ERROR", err, nil)
		}
		return
	}
	
	// Record metrics
	middleware.RecordEventCreated(event.Action, event.UserID)
	
	// Return success response
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(map[string]interface{}{
		"id":      event.ID,
		"message": "Event created successfully",
	})
}

// GetEvents handles GET /api/v1/events
func (h *eventHandler) GetEvents(w http.ResponseWriter, r *http.Request) {
	// Parse query parameters
	filter, err := h.parseEventFilter(r)
	if err != nil {
		h.writeErrorResponse(w, http.StatusBadRequest, "INVALID_PARAMETERS", err, nil)
		return
	}
	
	// Get events
	events, err := h.activityService.GetEvents(r.Context(), filter)
	if err != nil {
		h.writeErrorResponse(w, http.StatusInternalServerError, "INTERNAL_ERROR", err, nil)
		return
	}
	
	// Return events
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string]interface{}{
		"events": events,
		"count":  len(events),
	})
}

// GetEventByID handles GET /api/v1/events/{id}
func (h *eventHandler) GetEventByID(w http.ResponseWriter, r *http.Request) {
	// Extract ID from path - remove /api/v1/events/ prefix
	path := r.URL.Path
	idStr := path[len("/api/v1/events/"):]
	
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		h.writeErrorResponse(w, http.StatusBadRequest, "INVALID_ID", fmt.Errorf("invalid event ID"), nil)
		return
	}
	
	// Get event
	event, err := h.activityService.GetEventByID(r.Context(), id)
	if err != nil {
		if err == models.ErrEventNotFound {
			h.writeErrorResponse(w, http.StatusNotFound, "EVENT_NOT_FOUND", err, nil)
		} else {
			h.writeErrorResponse(w, http.StatusInternalServerError, "INTERNAL_ERROR", err, nil)
		}
		return
	}
	
	// Return event
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(event)
}

// parseEventFilter parses query parameters into an EventFilter
func (h *eventHandler) parseEventFilter(r *http.Request) (models.EventFilter, error) {
	var filter models.EventFilter
	
	// Parse user_id
	if userIDStr := r.URL.Query().Get("user_id"); userIDStr != "" {
		userID, err := strconv.ParseInt(userIDStr, 10, 64)
		if err != nil {
			return filter, fmt.Errorf("invalid user_id parameter")
		}
		filter.UserID = &userID
	}
	
	// Parse from date
	if fromStr := r.URL.Query().Get("from"); fromStr != "" {
		from, err := time.Parse(time.RFC3339, fromStr)
		if err != nil {
			return filter, fmt.Errorf("invalid from parameter, expected RFC3339 format")
		}
		filter.From = &from
	}
	
	// Parse to date
	if toStr := r.URL.Query().Get("to"); toStr != "" {
		to, err := time.Parse(time.RFC3339, toStr)
		if err != nil {
			return filter, fmt.Errorf("invalid to parameter, expected RFC3339 format")
		}
		filter.To = &to
	}
	
	// Parse limit
	if limitStr := r.URL.Query().Get("limit"); limitStr != "" {
		limit, err := strconv.Atoi(limitStr)
		if err != nil || limit < 0 {
			return filter, fmt.Errorf("invalid limit parameter")
		}
		filter.Limit = limit
	}
	
	// Parse offset
	if offsetStr := r.URL.Query().Get("offset"); offsetStr != "" {
		offset, err := strconv.Atoi(offsetStr)
		if err != nil || offset < 0 {
			return filter, fmt.Errorf("invalid offset parameter")
		}
		filter.Offset = offset
	}
	
	return filter, nil
}

// writeErrorResponse writes a standardized error response
func (h *eventHandler) writeErrorResponse(w http.ResponseWriter, statusCode int, code string, err error, details map[string]string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)
	
	errorResp := models.NewErrorResponse(err, code, details)
	json.NewEncoder(w).Encode(errorResp)
}

// getFieldFromError maps domain errors to field names
func getFieldFromError(err error) string {
	switch err {
	case models.ErrInvalidUserID:
		return "user_id"
	case models.ErrInvalidAction:
		return "action"
	case models.ErrInvalidTimestamp:
		return "timestamp"
	default:
		return "unknown"
	}
}