package models

import (
	"encoding/json"
	"time"
)

// ActivityEvent represents a user activity event
type ActivityEvent struct {
	ID        int64                  `json:"id" db:"id"`
	UserID    int64                  `json:"user_id" db:"user_id"`
	Action    string                 `json:"action" db:"action"`
	Metadata  map[string]interface{} `json:"metadata" db:"metadata"`
	Timestamp time.Time              `json:"timestamp" db:"timestamp"`
	CreatedAt time.Time              `json:"created_at" db:"created_at"`
}

// UserStatistics represents aggregated user activity statistics
type UserStatistics struct {
	ID         int64     `json:"id" db:"id"`
	UserID     int64     `json:"user_id" db:"user_id"`
	Period     string    `json:"period" db:"period"`
	EventCount int64     `json:"event_count" db:"event_count"`
	StartTime  time.Time `json:"start_time" db:"start_time"`
	EndTime    time.Time `json:"end_time" db:"end_time"`
	CreatedAt  time.Time `json:"created_at" db:"created_at"`
}

// EventFilter represents filtering options for event queries
type EventFilter struct {
	UserID *int64     `json:"user_id,omitempty"`
	From   *time.Time `json:"from,omitempty"`
	To     *time.Time `json:"to,omitempty"`
	Limit  int        `json:"limit,omitempty"`
	Offset int        `json:"offset,omitempty"`
}

// Validate checks if the activity event has required fields
func (e *ActivityEvent) Validate() error {
	if e.UserID == 0 {
		return ErrInvalidUserID
	}
	if e.Action == "" {
		return ErrInvalidAction
	}
	if e.Timestamp.IsZero() {
		return ErrInvalidTimestamp
	}
	return nil
}

// MarshalMetadata converts metadata to JSON bytes for database storage
func (e *ActivityEvent) MarshalMetadata() ([]byte, error) {
	if e.Metadata == nil {
		return []byte("{}"), nil
	}
	return json.Marshal(e.Metadata)
}

// UnmarshalMetadata converts JSON bytes to metadata map
func (e *ActivityEvent) UnmarshalMetadata(data []byte) error {
	if len(data) == 0 {
		e.Metadata = make(map[string]interface{})
		return nil
	}
	return json.Unmarshal(data, &e.Metadata)
}