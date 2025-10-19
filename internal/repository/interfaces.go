package repository

import (
	"context"
	"time"

	"inforce/internal/models"
)

// EventRepository defines the interface for event data operations
type EventRepository interface {
	// CreateEvent stores a new activity event
	CreateEvent(ctx context.Context, event *models.ActivityEvent) error
	
	// GetEvents retrieves events based on filter criteria
	GetEvents(ctx context.Context, filter models.EventFilter) ([]*models.ActivityEvent, error)
	
	// GetEventCount returns the count of events for a user in a time range
	GetEventCount(ctx context.Context, userID int64, start, end time.Time) (int64, error)
	
	// GetEventByID retrieves a single event by its ID
	GetEventByID(ctx context.Context, id int64) (*models.ActivityEvent, error)
}

// StatisticsRepository defines the interface for statistics data operations
type StatisticsRepository interface {
	// CreateStatistics stores aggregated statistics
	CreateStatistics(ctx context.Context, stats *models.UserStatistics) error
	
	// GetStatistics retrieves statistics based on filter criteria
	GetStatistics(ctx context.Context, userID *int64, period string, start, end time.Time) ([]*models.UserStatistics, error)
	
	// GetLatestStatistics retrieves the most recent statistics for a user and period
	GetLatestStatistics(ctx context.Context, userID int64, period string) (*models.UserStatistics, error)
}

// Repository aggregates all repository interfaces
type Repository struct {
	Event      EventRepository
	Statistics StatisticsRepository
}