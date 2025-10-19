package repository

import (
	"context"
	"database/sql"
	"fmt"
	"strings"
	"time"

	"inforce/internal/models"
)

// eventRepository implements EventRepository interface
type eventRepository struct {
	db *sql.DB
}

// NewEventRepository creates a new event repository
func NewEventRepository(db *sql.DB) EventRepository {
	return &eventRepository{db: db}
}

// CreateEvent stores a new activity event
func (r *eventRepository) CreateEvent(ctx context.Context, event *models.ActivityEvent) error {
	if err := event.Validate(); err != nil {
		return err
	}

	metadataJSON, err := event.MarshalMetadata()
	if err != nil {
		return fmt.Errorf("failed to marshal metadata: %w", err)
	}

	query := `
		INSERT INTO activity_events (user_id, action, metadata, timestamp, created_at)
		VALUES ($1, $2, $3, $4, NOW())
		RETURNING id, created_at`

	err = r.db.QueryRowContext(ctx, query,
		event.UserID,
		event.Action,
		metadataJSON,
		event.Timestamp,
	).Scan(&event.ID, &event.CreatedAt)

	if err != nil {
		return fmt.Errorf("failed to create event: %w", err)
	}

	return nil
}

// GetEvents retrieves events based on filter criteria
func (r *eventRepository) GetEvents(ctx context.Context, filter models.EventFilter) ([]*models.ActivityEvent, error) {
	query := "SELECT id, user_id, action, metadata, timestamp, created_at FROM activity_events"
	args := []interface{}{}
	conditions := []string{}
	argIndex := 1

	// Build WHERE conditions
	if filter.UserID != nil {
		conditions = append(conditions, fmt.Sprintf("user_id = $%d", argIndex))
		args = append(args, *filter.UserID)
		argIndex++
	}

	if filter.From != nil {
		conditions = append(conditions, fmt.Sprintf("timestamp >= $%d", argIndex))
		args = append(args, *filter.From)
		argIndex++
	}

	if filter.To != nil {
		conditions = append(conditions, fmt.Sprintf("timestamp <= $%d", argIndex))
		args = append(args, *filter.To)
		argIndex++
	}

	if len(conditions) > 0 {
		query += " WHERE " + strings.Join(conditions, " AND ")
	}

	// Add ordering
	query += " ORDER BY timestamp DESC"

	// Add pagination
	if filter.Limit > 0 {
		query += fmt.Sprintf(" LIMIT $%d", argIndex)
		args = append(args, filter.Limit)
		argIndex++
	}

	if filter.Offset > 0 {
		query += fmt.Sprintf(" OFFSET $%d", argIndex)
		args = append(args, filter.Offset)
	}

	rows, err := r.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("failed to query events: %w", err)
	}
	defer rows.Close()

	var events []*models.ActivityEvent
	for rows.Next() {
		event := &models.ActivityEvent{}
		var metadataJSON []byte

		err := rows.Scan(
			&event.ID,
			&event.UserID,
			&event.Action,
			&metadataJSON,
			&event.Timestamp,
			&event.CreatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan event: %w", err)
		}

		if err := event.UnmarshalMetadata(metadataJSON); err != nil {
			return nil, fmt.Errorf("failed to unmarshal metadata: %w", err)
		}

		events = append(events, event)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("error iterating rows: %w", err)
	}

	return events, nil
}

// GetEventCount returns the count of events for a user in a time range
func (r *eventRepository) GetEventCount(ctx context.Context, userID int64, start, end time.Time) (int64, error) {
	query := `
		SELECT COUNT(*) 
		FROM activity_events 
		WHERE user_id = $1 AND timestamp >= $2 AND timestamp <= $3`

	var count int64
	err := r.db.QueryRowContext(ctx, query, userID, start, end).Scan(&count)
	if err != nil {
		return 0, fmt.Errorf("failed to count events: %w", err)
	}

	return count, nil
}

// GetEventByID retrieves a single event by its ID
func (r *eventRepository) GetEventByID(ctx context.Context, id int64) (*models.ActivityEvent, error) {
	query := `
		SELECT id, user_id, action, metadata, timestamp, created_at 
		FROM activity_events 
		WHERE id = $1`

	event := &models.ActivityEvent{}
	var metadataJSON []byte

	err := r.db.QueryRowContext(ctx, query, id).Scan(
		&event.ID,
		&event.UserID,
		&event.Action,
		&metadataJSON,
		&event.Timestamp,
		&event.CreatedAt,
	)

	if err != nil {
		if err == sql.ErrNoRows {
			return nil, models.ErrEventNotFound
		}
		return nil, fmt.Errorf("failed to get event: %w", err)
	}

	if err := event.UnmarshalMetadata(metadataJSON); err != nil {
		return nil, fmt.Errorf("failed to unmarshal metadata: %w", err)
	}

	return event, nil
}