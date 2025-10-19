package service

import (
	"context"
	"time"

	"inforce/internal/models"
)

// ActivityService defines the interface for activity business logic
type ActivityService interface {
	// CreateEvent validates and creates a new activity event
	CreateEvent(ctx context.Context, event *models.ActivityEvent) error
	
	// GetEvents retrieves events with business logic applied
	GetEvents(ctx context.Context, filter models.EventFilter) ([]*models.ActivityEvent, error)
	
	// GetEventByID retrieves a single event by ID
	GetEventByID(ctx context.Context, id int64) (*models.ActivityEvent, error)
}

// StatisticsService defines the interface for statistics business logic
type StatisticsService interface {
	// GenerateStatistics calculates and stores statistics for a time period
	GenerateStatistics(ctx context.Context, period time.Duration) error
	
	// GetStatistics retrieves statistics with business logic applied
	GetStatistics(ctx context.Context, userID *int64, period string, start, end time.Time) ([]*models.UserStatistics, error)
	
	// GetUserStatistics retrieves statistics for a specific user
	GetUserStatistics(ctx context.Context, userID int64, period string) ([]*models.UserStatistics, error)
}

// SchedulerService defines the interface for background job management
type SchedulerService interface {
	// Start begins the scheduled job execution
	Start(ctx context.Context) error
	
	// Stop gracefully stops the scheduler
	Stop() error
	
	// RunAggregation manually triggers statistics aggregation
	RunAggregation(ctx context.Context) error
	
	// IsRunning returns whether the scheduler is currently running
	IsRunning() bool
	
	// GetInterval returns the current scheduling interval
	GetInterval() time.Duration
}

// Services aggregates all service interfaces
type Services struct {
	Activity   ActivityService
	Statistics StatisticsService
	Scheduler  SchedulerService
}