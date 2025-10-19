package handler

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"inforce/internal/models"
)

// mockActivityService implements service.ActivityService for testing
type mockActivityService struct {
	events []models.ActivityEvent
	nextID int64
}

func (m *mockActivityService) CreateEvent(ctx context.Context, event *models.ActivityEvent) error {
	if err := event.Validate(); err != nil {
		return err
	}
	
	m.nextID++
	event.ID = m.nextID
	event.CreatedAt = time.Now()
	if event.Timestamp.IsZero() {
		event.Timestamp = time.Now()
	}
	
	m.events = append(m.events, *event)
	return nil
}

func (m *mockActivityService) GetEvents(ctx context.Context, filter models.EventFilter) ([]*models.ActivityEvent, error) {
	var result []*models.ActivityEvent
	
	for i := range m.events {
		event := &m.events[i]
		
		// Apply user_id filter
		if filter.UserID != nil && event.UserID != *filter.UserID {
			continue
		}
		
		// Apply date filters
		if filter.From != nil && event.Timestamp.Before(*filter.From) {
			continue
		}
		if filter.To != nil && event.Timestamp.After(*filter.To) {
			continue
		}
		
		result = append(result, event)
	}
	
	// Apply pagination
	if filter.Offset > 0 && filter.Offset < len(result) {
		result = result[filter.Offset:]
	}
	if filter.Limit > 0 && filter.Limit < len(result) {
		result = result[:filter.Limit]
	}
	
	return result, nil
}

func (m *mockActivityService) GetEventByID(ctx context.Context, id int64) (*models.ActivityEvent, error) {
	for i := range m.events {
		if m.events[i].ID == id {
			return &m.events[i], nil
		}
	}
	return nil, models.ErrEventNotFound
}

func TestEventHandler_CreateEvent(t *testing.T) {
	mockService := &mockActivityService{nextID: 0}
	handler := NewEventHandler(mockService)
	
	// Test valid event creation
	event := models.ActivityEvent{
		UserID:    123,
		Action:    "login",
		Metadata:  map[string]interface{}{"ip": "192.168.1.1"},
		Timestamp: time.Now(),
	}
	
	body, _ := json.Marshal(event)
	req := httptest.NewRequest(http.MethodPost, "/api/v1/events", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	
	w := httptest.NewRecorder()
	handler.CreateEvent(w, req)
	
	if w.Code != http.StatusCreated {
		t.Errorf("Expected status %d, got %d", http.StatusCreated, w.Code)
	}
	
	var response map[string]interface{}
	json.NewDecoder(w.Body).Decode(&response)
	
	if response["id"] == nil {
		t.Error("Expected response to contain event ID")
	}
}

func TestEventHandler_CreateEvent_ValidationError(t *testing.T) {
	mockService := &mockActivityService{nextID: 0}
	handler := NewEventHandler(mockService)
	
	// Test invalid event (missing user_id)
	event := models.ActivityEvent{
		Action:    "login",
		Timestamp: time.Now(),
	}
	
	body, _ := json.Marshal(event)
	req := httptest.NewRequest(http.MethodPost, "/api/v1/events", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	
	w := httptest.NewRecorder()
	handler.CreateEvent(w, req)
	
	if w.Code != http.StatusBadRequest {
		t.Errorf("Expected status %d, got %d", http.StatusBadRequest, w.Code)
	}
}

func TestEventHandler_GetEvents(t *testing.T) {
	mockService := &mockActivityService{
		events: []models.ActivityEvent{
			{ID: 1, UserID: 123, Action: "login", Timestamp: time.Now()},
			{ID: 2, UserID: 456, Action: "logout", Timestamp: time.Now()},
		},
		nextID: 2,
	}
	handler := NewEventHandler(mockService)
	
	req := httptest.NewRequest(http.MethodGet, "/api/v1/events", nil)
	w := httptest.NewRecorder()
	handler.GetEvents(w, req)
	
	if w.Code != http.StatusOK {
		t.Errorf("Expected status %d, got %d", http.StatusOK, w.Code)
	}
	
	var response map[string]interface{}
	json.NewDecoder(w.Body).Decode(&response)
	
	events, ok := response["events"].([]interface{})
	if !ok {
		t.Error("Expected response to contain events array")
	}
	
	if len(events) != 2 {
		t.Errorf("Expected 2 events, got %d", len(events))
	}
}

func TestEventHandler_GetEvents_WithFilter(t *testing.T) {
	mockService := &mockActivityService{
		events: []models.ActivityEvent{
			{ID: 1, UserID: 123, Action: "login", Timestamp: time.Now()},
			{ID: 2, UserID: 456, Action: "logout", Timestamp: time.Now()},
		},
		nextID: 2,
	}
	handler := NewEventHandler(mockService)
	
	req := httptest.NewRequest(http.MethodGet, "/api/v1/events?user_id=123", nil)
	w := httptest.NewRecorder()
	handler.GetEvents(w, req)
	
	if w.Code != http.StatusOK {
		t.Errorf("Expected status %d, got %d", http.StatusOK, w.Code)
	}
	
	var response map[string]interface{}
	json.NewDecoder(w.Body).Decode(&response)
	
	events, ok := response["events"].([]interface{})
	if !ok {
		t.Error("Expected response to contain events array")
	}
	
	if len(events) != 1 {
		t.Errorf("Expected 1 event, got %d", len(events))
	}
}