package repository

import (
	"context"
	"database/sql"
	"testing"
	"time"

	"inforce/internal/models"

	_ "github.com/lib/pq"
)

func setupTestDB(t *testing.T) *sql.DB {
	// Use environment variable for test database URL or default
	dbURL := "postgres://postgres:password@localhost:5432/activity_tracker_test?sslmode=disable"
	
	db, err := sql.Open("postgres", dbURL)
	if err != nil {
		t.Skipf("Skipping database tests: %v", err)
	}

	if err := db.Ping(); err != nil {
		t.Skipf("Skipping database tests: database not available: %v", err)
	}

	// Clean up tables before tests
	_, err = db.Exec("TRUNCATE TABLE activity_events RESTART IDENTITY CASCADE")
	if err != nil {
		t.Fatalf("Failed to clean test database: %v", err)
	}

	return db
}

func TestEventRepository_CreateEvent(t *testing.T) {
	db := setupTestDB(t)
	defer db.Close()

	repo := NewEventRepository(db)
	ctx := context.Background()

	tests := []struct {
		name    string
		event   *models.ActivityEvent
		wantErr bool
	}{
		{
			name: "valid event",
			event: &models.ActivityEvent{
				UserID:    1,
				Action:    "login",
				Metadata:  map[string]interface{}{"ip": "192.168.1.1"},
				Timestamp: time.Now(),
			},
			wantErr: false,
		},
		{
			name: "event with empty metadata",
			event: &models.ActivityEvent{
				UserID:    2,
				Action:    "logout",
				Metadata:  nil,
				Timestamp: time.Now(),
			},
			wantErr: false,
		},
		{
			name: "invalid event - missing user ID",
			event: &models.ActivityEvent{
				UserID:    0,
				Action:    "login",
				Timestamp: time.Now(),
			},
			wantErr: true,
		},
		{
			name: "invalid event - missing action",
			event: &models.ActivityEvent{
				UserID:    1,
				Action:    "",
				Timestamp: time.Now(),
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := repo.CreateEvent(ctx, tt.event)
			if (err != nil) != tt.wantErr {
				t.Errorf("CreateEvent() error = %v, wantErr %v", err, tt.wantErr)
				return
			}

			if !tt.wantErr {
				if tt.event.ID == 0 {
					t.Error("Expected event ID to be set after creation")
				}
				if tt.event.CreatedAt.IsZero() {
					t.Error("Expected CreatedAt to be set after creation")
				}
			}
		})
	}
}

func TestEventRepository_GetEvents(t *testing.T) {
	db := setupTestDB(t)
	defer db.Close()

	repo := NewEventRepository(db)
	ctx := context.Background()

	// Create test events
	testEvents := []*models.ActivityEvent{
		{
			UserID:    1,
			Action:    "login",
			Metadata:  map[string]interface{}{"ip": "192.168.1.1"},
			Timestamp: time.Now().Add(-2 * time.Hour),
		},
		{
			UserID:    1,
			Action:    "view_page",
			Metadata:  map[string]interface{}{"page": "/dashboard"},
			Timestamp: time.Now().Add(-1 * time.Hour),
		},
		{
			UserID:    2,
			Action:    "login",
			Metadata:  map[string]interface{}{"ip": "192.168.1.2"},
			Timestamp: time.Now().Add(-30 * time.Minute),
		},
	}

	for _, event := range testEvents {
		if err := repo.CreateEvent(ctx, event); err != nil {
			t.Fatalf("Failed to create test event: %v", err)
		}
	}

	tests := []struct {
		name        string
		filter      models.EventFilter
		wantCount   int
		description string
	}{
		{
			name:        "get all events",
			filter:      models.EventFilter{},
			wantCount:   3,
			description: "should return all events",
		},
		{
			name: "filter by user ID",
			filter: models.EventFilter{
				UserID: func() *int64 { id := int64(1); return &id }(),
			},
			wantCount:   2,
			description: "should return events for user 1",
		},
		{
			name: "filter by time range",
			filter: models.EventFilter{
				From: func() *time.Time { t := time.Now().Add(-90 * time.Minute); return &t }(),
				To:   func() *time.Time { t := time.Now(); return &t }(),
			},
			wantCount:   2,
			description: "should return events in last 90 minutes",
		},
		{
			name: "filter with limit",
			filter: models.EventFilter{
				Limit: 2,
			},
			wantCount:   2,
			description: "should return limited number of events",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			events, err := repo.GetEvents(ctx, tt.filter)
			if err != nil {
				t.Errorf("GetEvents() error = %v", err)
				return
			}

			if len(events) != tt.wantCount {
				t.Errorf("GetEvents() returned %d events, want %d (%s)", len(events), tt.wantCount, tt.description)
			}

			// Verify events are ordered by timestamp DESC
			for i := 1; i < len(events); i++ {
				if events[i-1].Timestamp.Before(events[i].Timestamp) {
					t.Error("Events should be ordered by timestamp DESC")
					break
				}
			}
		})
	}
}

func TestEventRepository_GetEventCount(t *testing.T) {
	db := setupTestDB(t)
	defer db.Close()

	repo := NewEventRepository(db)
	ctx := context.Background()

	// Create test events
	userID := int64(1)
	now := time.Now()
	
	testEvents := []*models.ActivityEvent{
		{
			UserID:    userID,
			Action:    "login",
			Timestamp: now.Add(-3 * time.Hour),
		},
		{
			UserID:    userID,
			Action:    "view_page",
			Timestamp: now.Add(-2 * time.Hour),
		},
		{
			UserID:    userID,
			Action:    "logout",
			Timestamp: now.Add(-1 * time.Hour),
		},
		{
			UserID:    2, // Different user
			Action:    "login",
			Timestamp: now.Add(-2 * time.Hour),
		},
	}

	for _, event := range testEvents {
		if err := repo.CreateEvent(ctx, event); err != nil {
			t.Fatalf("Failed to create test event: %v", err)
		}
	}

	// Test count for user 1 in last 4 hours
	start := now.Add(-4 * time.Hour)
	end := now
	
	count, err := repo.GetEventCount(ctx, userID, start, end)
	if err != nil {
		t.Errorf("GetEventCount() error = %v", err)
		return
	}

	expectedCount := int64(3)
	if count != expectedCount {
		t.Errorf("GetEventCount() = %d, want %d", count, expectedCount)
	}
}

func TestEventRepository_GetEventByID(t *testing.T) {
	db := setupTestDB(t)
	defer db.Close()

	repo := NewEventRepository(db)
	ctx := context.Background()

	// Create a test event
	testEvent := &models.ActivityEvent{
		UserID:    1,
		Action:    "test_action",
		Metadata:  map[string]interface{}{"key": "value"},
		Timestamp: time.Now(),
	}

	err := repo.CreateEvent(ctx, testEvent)
	if err != nil {
		t.Fatalf("Failed to create test event: %v", err)
	}

	// Test getting existing event
	retrievedEvent, err := repo.GetEventByID(ctx, testEvent.ID)
	if err != nil {
		t.Errorf("GetEventByID() error = %v", err)
		return
	}

	if retrievedEvent.ID != testEvent.ID {
		t.Errorf("GetEventByID() ID = %d, want %d", retrievedEvent.ID, testEvent.ID)
	}
	if retrievedEvent.UserID != testEvent.UserID {
		t.Errorf("GetEventByID() UserID = %d, want %d", retrievedEvent.UserID, testEvent.UserID)
	}
	if retrievedEvent.Action != testEvent.Action {
		t.Errorf("GetEventByID() Action = %s, want %s", retrievedEvent.Action, testEvent.Action)
	}

	// Test getting non-existent event
	_, err = repo.GetEventByID(ctx, 99999)
	if err != models.ErrEventNotFound {
		t.Errorf("GetEventByID() with non-existent ID should return ErrEventNotFound, got %v", err)
	}
}