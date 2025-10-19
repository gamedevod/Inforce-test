package service

import (
	"context"
	"time"

	"inforce/internal/models"
	"inforce/internal/repository"
)

// activityService implements the ActivityService interface
type activityService struct {
	eventRepo repository.EventRepository
}

// NewActivityService creates a new activity service
func NewActivityService(eventRepo repository.EventRepository) ActivityService {
	return &activityService{
		eventRepo: eventRepo,
	}
}

// CreateEvent validates and creates a new activity event
func (s *activityService) CreateEvent(ctx context.Context, event *models.ActivityEvent) error {
	// Validate the event
	if err := event.Validate(); err != nil {
		return err
	}
	
	// Set created timestamp if not provided
	if event.CreatedAt.IsZero() {
		event.CreatedAt = time.Now()
	}
	
	// Set event timestamp if not provided
	if event.Timestamp.IsZero() {
		event.Timestamp = time.Now()
	}
	
	// Create the event
	return s.eventRepo.CreateEvent(ctx, event)
}

// GetEvents retrieves events with business logic applied
func (s *activityService) GetEvents(ctx context.Context, filter models.EventFilter) ([]*models.ActivityEvent, error) {
	// Apply default pagination if not specified
	if filter.Limit <= 0 {
		filter.Limit = 100 // Default limit
	}
	if filter.Limit > 1000 {
		filter.Limit = 1000 // Maximum limit
	}
	
	return s.eventRepo.GetEvents(ctx, filter)
}

// GetEventByID retrieves a single event by ID
func (s *activityService) GetEventByID(ctx context.Context, id int64) (*models.ActivityEvent, error) {
	if id <= 0 {
		return nil, models.ErrInvalidUserID
	}
	
	return s.eventRepo.GetEventByID(ctx, id)
}