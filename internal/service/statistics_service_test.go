package service

import (
	"context"
	"errors"
	"testing"
	"time"

	"inforce/internal/models"
)

// Mock implementations for testing
type mockStatisticsRepository struct {
	createStatisticsFunc    func(ctx context.Context, stats *models.UserStatistics) error
	getStatisticsFunc       func(ctx context.Context, userID *int64, period string, start, end time.Time) ([]*models.UserStatistics, error)
	getLatestStatisticsFunc func(ctx context.Context, userID int64, period string) (*models.UserStatistics, error)
}

func (m *mockStatisticsRepository) CreateStatistics(ctx context.Context, stats *models.UserStatistics) error {
	if m.createStatisticsFunc != nil {
		return m.createStatisticsFunc(ctx, stats)
	}
	return nil
}

func (m *mockStatisticsRepository) GetStatistics(ctx context.Context, userID *int64, period string, start, end time.Time) ([]*models.UserStatistics, error) {
	if m.getStatisticsFunc != nil {
		return m.getStatisticsFunc(ctx, userID, period, start, end)
	}
	return []*models.UserStatistics{}, nil
}

func (m *mockStatisticsRepository) GetLatestStatistics(ctx context.Context, userID int64, period string) (*models.UserStatistics, error) {
	if m.getLatestStatisticsFunc != nil {
		return m.getLatestStatisticsFunc(ctx, userID, period)
	}
	return nil, nil
}

type mockEventRepository struct {
	createEventFunc   func(ctx context.Context, event *models.ActivityEvent) error
	getEventsFunc     func(ctx context.Context, filter models.EventFilter) ([]*models.ActivityEvent, error)
	getEventCountFunc func(ctx context.Context, userID int64, start, end time.Time) (int64, error)
	getEventByIDFunc  func(ctx context.Context, id int64) (*models.ActivityEvent, error)
}

func (m *mockEventRepository) CreateEvent(ctx context.Context, event *models.ActivityEvent) error {
	if m.createEventFunc != nil {
		return m.createEventFunc(ctx, event)
	}
	return nil
}

func (m *mockEventRepository) GetEvents(ctx context.Context, filter models.EventFilter) ([]*models.ActivityEvent, error) {
	if m.getEventsFunc != nil {
		return m.getEventsFunc(ctx, filter)
	}
	return []*models.ActivityEvent{}, nil
}

func (m *mockEventRepository) GetEventCount(ctx context.Context, userID int64, start, end time.Time) (int64, error) {
	if m.getEventCountFunc != nil {
		return m.getEventCountFunc(ctx, userID, start, end)
	}
	return 0, nil
}

func (m *mockEventRepository) GetEventByID(ctx context.Context, id int64) (*models.ActivityEvent, error) {
	if m.getEventByIDFunc != nil {
		return m.getEventByIDFunc(ctx, id)
	}
	return nil, nil
}

func TestStatisticsService_GenerateStatistics(t *testing.T) {
	ctx := context.Background()
	now := time.Now()

	tests := []struct {
		name           string
		period         time.Duration
		mockEvents     []*models.ActivityEvent
		mockEventCount int64
		mockError      error
		wantErr        bool
	}{
		{
			name:   "successful statistics generation",
			period: 4 * time.Hour,
			mockEvents: []*models.ActivityEvent{
				{UserID: 1, Action: "login", Timestamp: now.Add(-2 * time.Hour)},
				{UserID: 2, Action: "view", Timestamp: now.Add(-1 * time.Hour)},
			},
			mockEventCount: 5,
			wantErr:        false,
		},
		{
			name:           "no events in period",
			period:         4 * time.Hour,
			mockEvents:     []*models.ActivityEvent{},
			mockEventCount: 0,
			wantErr:        false,
		},
		{
			name:           "event repository error",
			period:         4 * time.Hour,
			mockEvents:     nil,
			mockEventCount: 0,
			mockError:      errors.New("database error"),
			wantErr:        false, // The service continues processing despite errors
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockStatsRepo := &mockStatisticsRepository{
				getStatisticsFunc: func(ctx context.Context, userID *int64, period string, start, end time.Time) ([]*models.UserStatistics, error) {
					return []*models.UserStatistics{}, nil // No existing stats
				},
				createStatisticsFunc: func(ctx context.Context, stats *models.UserStatistics) error {
					return nil
				},
			}

			mockEventRepo := &mockEventRepository{
				getEventsFunc: func(ctx context.Context, filter models.EventFilter) ([]*models.ActivityEvent, error) {
					if tt.mockError != nil {
						return nil, tt.mockError
					}
					return tt.mockEvents, nil
				},
				getEventCountFunc: func(ctx context.Context, userID int64, start, end time.Time) (int64, error) {
					if tt.mockError != nil {
						return 0, tt.mockError
					}
					return tt.mockEventCount, nil
				},
			}

			service := NewStatisticsService(mockStatsRepo, mockEventRepo)
			err := service.GenerateStatistics(ctx, tt.period)

			if (err != nil) != tt.wantErr {
				t.Errorf("GenerateStatistics() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func TestStatisticsService_GetStatistics(t *testing.T) {
	ctx := context.Background()
	now := time.Now()

	tests := []struct {
		name      string
		userID    *int64
		period    string
		start     time.Time
		end       time.Time
		mockStats []*models.UserStatistics
		wantErr   bool
		errMsg    string
	}{
		{
			name:   "valid request",
			userID: func() *int64 { id := int64(1); return &id }(),
			period: "4h",
			start:  now.Add(-4 * time.Hour),
			end:    now,
			mockStats: []*models.UserStatistics{
				{UserID: 1, Period: "4h", EventCount: 10},
			},
			wantErr: false,
		},
		{
			name:    "invalid period",
			userID:  nil,
			period:  "invalid",
			start:   time.Time{},
			end:     time.Time{},
			wantErr: true,
			errMsg:  "invalid period: invalid",
		},
		{
			name:    "start after end",
			userID:  nil,
			period:  "4h",
			start:   now,
			end:     now.Add(-1 * time.Hour),
			wantErr: true,
			errMsg:  "start time cannot be after end time",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockStatsRepo := &mockStatisticsRepository{
				getStatisticsFunc: func(ctx context.Context, userID *int64, period string, start, end time.Time) ([]*models.UserStatistics, error) {
					return tt.mockStats, nil
				},
			}

			mockEventRepo := &mockEventRepository{}
			service := NewStatisticsService(mockStatsRepo, mockEventRepo)

			stats, err := service.GetStatistics(ctx, tt.userID, tt.period, tt.start, tt.end)

			if (err != nil) != tt.wantErr {
				t.Errorf("GetStatistics() error = %v, wantErr %v", err, tt.wantErr)
				return
			}

			if tt.wantErr && tt.errMsg != "" {
				if err == nil || err.Error() != tt.errMsg {
					t.Errorf("GetStatistics() expected error message '%s', got '%v'", tt.errMsg, err)
				}
			}

			if !tt.wantErr && len(stats) != len(tt.mockStats) {
				t.Errorf("GetStatistics() returned %d stats, want %d", len(stats), len(tt.mockStats))
			}
		})
	}
}

func TestStatisticsService_GetUserStatistics(t *testing.T) {
	ctx := context.Background()

	tests := []struct {
		name      string
		userID    int64
		period    string
		mockStats []*models.UserStatistics
		wantErr   bool
		errMsg    string
	}{
		{
			name:   "valid user request",
			userID: 1,
			period: "4h",
			mockStats: []*models.UserStatistics{
				{UserID: 1, Period: "4h", EventCount: 5},
			},
			wantErr: false,
		},
		{
			name:    "invalid user ID",
			userID:  0,
			period:  "4h",
			wantErr: true,
			errMsg:  "invalid user ID: 0",
		},
		{
			name:    "invalid period",
			userID:  1,
			period:  "invalid",
			wantErr: true,
			errMsg:  "invalid period: invalid",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockStatsRepo := &mockStatisticsRepository{
				getStatisticsFunc: func(ctx context.Context, userID *int64, period string, start, end time.Time) ([]*models.UserStatistics, error) {
					return tt.mockStats, nil
				},
			}

			mockEventRepo := &mockEventRepository{}
			service := NewStatisticsService(mockStatsRepo, mockEventRepo)

			stats, err := service.GetUserStatistics(ctx, tt.userID, tt.period)

			if (err != nil) != tt.wantErr {
				t.Errorf("GetUserStatistics() error = %v, wantErr %v", err, tt.wantErr)
				return
			}

			if tt.wantErr && tt.errMsg != "" {
				if err == nil || err.Error() != tt.errMsg {
					t.Errorf("GetUserStatistics() expected error message '%s', got '%v'", tt.errMsg, err)
				}
			}

			if !tt.wantErr && len(stats) != len(tt.mockStats) {
				t.Errorf("GetUserStatistics() returned %d stats, want %d", len(stats), len(tt.mockStats))
			}
		})
	}
}

func TestStatisticsService_CalculateAggregationWindows(t *testing.T) {
	service := &statisticsService{}

	tests := []struct {
		name           string
		period         time.Duration
		expectedMinLen int
		expectedMaxLen int
	}{
		{
			name:           "4 hour period",
			period:         4 * time.Hour,
			expectedMinLen: 1,
			expectedMaxLen: 3,
		},
		{
			name:           "daily period",
			period:         24 * time.Hour,
			expectedMinLen: 1,
			expectedMaxLen: 3,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			windows := service.calculateAggregationWindows(tt.period)

			if len(windows) < tt.expectedMinLen || len(windows) > tt.expectedMaxLen {
				t.Errorf("calculateAggregationWindows() returned %d windows, expected between %d and %d",
					len(windows), tt.expectedMinLen, tt.expectedMaxLen)
			}

			// Verify windows have valid start/end times (they may not be chronologically ordered)
			for i, window := range windows {
				if !window.Start.Before(window.End) {
					t.Errorf("Window %d has invalid time range: start %v should be before end %v",
						i, window.Start, window.End)
				}
			}
		})
	}
}

func TestStatisticsService_AlignToPeriodBoundary(t *testing.T) {
	service := &statisticsService{}
	testTime := time.Date(2023, 10, 15, 14, 30, 45, 0, time.UTC) // Sunday 14:30:45

	tests := []struct {
		name           string
		period         time.Duration
		expectedHour   int
		expectedMinute int
	}{
		{
			name:           "4 hour alignment",
			period:         4 * time.Hour,
			expectedHour:   12, // Should align to 12:00 (previous 4-hour boundary)
			expectedMinute: 0,
		},
		{
			name:           "daily alignment",
			period:         24 * time.Hour,
			expectedHour:   0, // Should align to 00:00
			expectedMinute: 0,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			aligned := service.alignToPeriodBoundary(testTime, tt.period)

			if aligned.Hour() != tt.expectedHour {
				t.Errorf("alignToPeriodBoundary() hour = %d, want %d", aligned.Hour(), tt.expectedHour)
			}

			if aligned.Minute() != tt.expectedMinute {
				t.Errorf("alignToPeriodBoundary() minute = %d, want %d", aligned.Minute(), tt.expectedMinute)
			}

			if aligned.Second() != 0 || aligned.Nanosecond() != 0 {
				t.Errorf("alignToPeriodBoundary() should zero out seconds and nanoseconds")
			}
		})
	}
}

func TestStatisticsService_IsValidPeriod(t *testing.T) {
	service := &statisticsService{}

	tests := []struct {
		name   string
		period string
		want   bool
	}{
		{"valid 4h", "4h", true},
		{"valid daily", "daily", true},
		{"valid weekly", "weekly", true},
		{"invalid period", "invalid", false},
		{"empty period", "", false},
		{"case sensitive", "4H", false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := service.isValidPeriod(tt.period); got != tt.want {
				t.Errorf("isValidPeriod() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestStatisticsService_FormatPeriod(t *testing.T) {
	service := &statisticsService{}

	tests := []struct {
		name     string
		period   time.Duration
		expected string
	}{
		{"4 hours", 4 * time.Hour, "4h"},
		{"24 hours", 24 * time.Hour, "daily"},
		{"7 days", 7 * 24 * time.Hour, "weekly"},
		{"unknown period", 2 * time.Hour, "4h"}, // defaults to 4h
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := service.formatPeriod(tt.period); got != tt.expected {
				t.Errorf("formatPeriod() = %v, want %v", got, tt.expected)
			}
		})
	}
}