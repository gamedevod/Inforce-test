package handler

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"time"

	"inforce/internal/models"
	"inforce/internal/service"
)

// statisticsHandler implements the StatisticsHandler interface
type statisticsHandler struct {
	statisticsService service.StatisticsService
}

// NewStatisticsHandler creates a new statistics handler
func NewStatisticsHandler(statisticsService service.StatisticsService) StatisticsHandler {
	return &statisticsHandler{
		statisticsService: statisticsService,
	}
}

// RegisterRoutes sets up HTTP routes for statistics operations
func (h *statisticsHandler) RegisterRoutes(mux *http.ServeMux) {
	mux.HandleFunc("/api/v1/stats", func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodGet {
			h.GetStatistics(w, r)
		} else {
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		}
	})
}

// GetStatistics handles GET /api/v1/stats
func (h *statisticsHandler) GetStatistics(w http.ResponseWriter, r *http.Request) {
	// Parse query parameters
	filter, err := h.parseStatisticsFilter(r)
	if err != nil {
		h.writeErrorResponse(w, http.StatusBadRequest, "INVALID_PARAMETERS", err, nil)
		return
	}
	
	// Get statistics
	stats, err := h.statisticsService.GetStatistics(r.Context(), filter.UserID, filter.Period, filter.StartTime, filter.EndTime)
	if err != nil {
		h.writeErrorResponse(w, http.StatusInternalServerError, "INTERNAL_ERROR", err, nil)
		return
	}
	
	// Return statistics
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string]interface{}{
		"statistics": stats,
		"count":      len(stats),
	})
}

// StatisticsFilter represents filtering options for statistics queries
type StatisticsFilter struct {
	UserID    *int64
	Period    string
	StartTime time.Time
	EndTime   time.Time
}

// parseStatisticsFilter parses query parameters into a StatisticsFilter
func (h *statisticsHandler) parseStatisticsFilter(r *http.Request) (StatisticsFilter, error) {
	var filter StatisticsFilter
	
	// Parse user_id (optional)
	if userIDStr := r.URL.Query().Get("user_id"); userIDStr != "" {
		userID, err := strconv.ParseInt(userIDStr, 10, 64)
		if err != nil {
			return filter, fmt.Errorf("invalid user_id parameter")
		}
		filter.UserID = &userID
	}
	
	// Parse period (optional, defaults to "4h")
	filter.Period = r.URL.Query().Get("period")
	if filter.Period == "" {
		filter.Period = "4h"
	}
	
	// Validate period
	validPeriods := map[string]bool{
		"4h":     true,
		"daily":  true,
		"weekly": true,
	}
	if !validPeriods[filter.Period] {
		return filter, fmt.Errorf("invalid period parameter, must be one of: 4h, daily, weekly")
	}
	
	// Parse start time (optional, defaults to 24 hours ago)
	if startStr := r.URL.Query().Get("start"); startStr != "" {
		start, err := time.Parse(time.RFC3339, startStr)
		if err != nil {
			return filter, fmt.Errorf("invalid start parameter, expected RFC3339 format")
		}
		filter.StartTime = start
	} else {
		filter.StartTime = time.Now().Add(-24 * time.Hour)
	}
	
	// Parse end time (optional, defaults to now)
	if endStr := r.URL.Query().Get("end"); endStr != "" {
		end, err := time.Parse(time.RFC3339, endStr)
		if err != nil {
			return filter, fmt.Errorf("invalid end parameter, expected RFC3339 format")
		}
		filter.EndTime = end
	} else {
		filter.EndTime = time.Now()
	}
	
	// Validate time range
	if filter.StartTime.After(filter.EndTime) {
		return filter, fmt.Errorf("start time cannot be after end time")
	}
	
	return filter, nil
}

// writeErrorResponse writes a standardized error response
func (h *statisticsHandler) writeErrorResponse(w http.ResponseWriter, statusCode int, code string, err error, details map[string]string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)
	
	errorResp := models.NewErrorResponse(err, code, details)
	json.NewEncoder(w).Encode(errorResp)
}