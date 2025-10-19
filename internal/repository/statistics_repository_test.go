package repository

import (
	"context"
	"testing"
	"time"

	"inforce/internal/models"
)

func TestStatisticsRepository_CreateStatistics(t *testing.T) {
	db := setupTestDB(t)
	defer db.Close()

	// Clean up statistics table
	_, err := db.Exec("TRUNCATE TABLE user_statistics RESTART IDENTITY CASCADE")
	if err != nil {
		t.Fatalf("Failed to clean test database: %v", err)
	}

	repo := NewStatisticsRepository(db)
	ctx := context.Background()

	tests := []struct {
		name    string
		stats   *models.UserStatistics
		wantErr bool
	}{
		{
			name: "valid statistics",
			stats: &models.UserStatistics{
				UserID:     1,
				Period:     "4h",
				EventCount: 10,
				StartTime:  time.Now().Add(-4 * time.Hour),
				EndTime:    time.Now(),
			},
			wantErr: false,
		},
		{
			name: "invalid statistics - missing user ID",
			stats: &models.UserStatistics{
				UserID:     0,
				Period:     "4h",
				EventCount: 5,
				StartTime:  time.Now().Add(-4 * time.Hour),
				EndTime:    time.Now(),
			},
			wantErr: true,
		},
		{
			name: "invalid statistics - missing period",
			stats: &models.UserStatistics{
				UserID:     1,
				Period:     "",
				EventCount: 5,
				StartTime:  time.Now().Add(-4 * time.Hour),
				EndTime:    time.Now(),
			},
			wantErr: true,
		},
		{
			name: "invalid statistics - zero start time",
			stats: &models.UserStatistics{
				UserID:     1,
				Period:     "4h",
				EventCount: 5,
				StartTime:  time.Time{},
				EndTime:    time.Now(),
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := repo.CreateStatistics(ctx, tt.stats)
			if (err != nil) != tt.wantErr {
				t.Errorf("CreateStatistics() error = %v, wantErr %v", err, tt.wantErr)
				return
			}

			if !tt.wantErr {
				if tt.stats.ID == 0 {
					t.Error("Expected statistics ID to be set after creation")
				}
				if tt.stats.CreatedAt.IsZero() {
					t.Error("Expected CreatedAt to be set after creation")
				}
			}
		})
	}
}

func TestStatisticsRepository_GetStatistics(t *testing.T) {
	db := setupTestDB(t)
	defer db.Close()

	// Clean up statistics table
	_, err := db.Exec("TRUNCATE TABLE user_statistics RESTART IDENTITY CASCADE")
	if err != nil {
		t.Fatalf("Failed to clean test database: %v", err)
	}

	repo := NewStatisticsRepository(db)
	ctx := context.Background()

	// Create test statistics
	now := time.Now()
	testStats := []*models.UserStatistics{
		{
			UserID:     1,
			Period:     "4h",
			EventCount: 10,
			StartTime:  now.Add(-8 * time.Hour),
			EndTime:    now.Add(-4 * time.Hour),
		},
		{
			UserID:     1,
			Period:     "4h",
			EventCount: 15,
			StartTime:  now.Add(-4 * time.Hour),
			EndTime:    now,
		},
		{
			UserID:     2,
			Period:     "4h",
			EventCount: 5,
			StartTime:  now.Add(-4 * time.Hour),
			EndTime:    now,
		},
		{
			UserID:     1,
			Period:     "daily",
			EventCount: 25,
			StartTime:  now.Add(-24 * time.Hour),
			EndTime:    now,
		},
	}

	for _, stat := range testStats {
		if err := repo.CreateStatistics(ctx, stat); err != nil {
			t.Fatalf("Failed to create test statistics: %v", err)
		}
	}

	tests := []struct {
		name        string
		userID      *int64
		period      string
		start       time.Time
		end         time.Time
		wantCount   int
		description string
	}{
		{
			name:        "get all statistics",
			userID:      nil,
			period:      "",
			start:       time.Time{},
			end:         time.Time{},
			wantCount:   4,
			description: "should return all statistics",
		},
		{
			name:        "filter by user ID",
			userID:      func() *int64 { id := int64(1); return &id }(),
			period:      "",
			start:       time.Time{},
			end:         time.Time{},
			wantCount:   3,
			description: "should return statistics for user 1",
		},
		{
			name:        "filter by period",
			userID:      nil,
			period:      "4h",
			start:       time.Time{},
			end:         time.Time{},
			wantCount:   3,
			description: "should return 4h period statistics",
		},
		{
			name:        "filter by user and period",
			userID:      func() *int64 { id := int64(1); return &id }(),
			period:      "4h",
			start:       time.Time{},
			end:         time.Time{},
			wantCount:   2,
			description: "should return 4h statistics for user 1",
		},
		{
			name:        "filter by time range",
			userID:      nil,
			period:      "",
			start:       now.Add(-6 * time.Hour),
			end:         now,
			wantCount:   3,
			description: "should return statistics in last 6 hours",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			stats, err := repo.GetStatistics(ctx, tt.userID, tt.period, tt.start, tt.end)
			if err != nil {
				t.Errorf("GetStatistics() error = %v", err)
				return
			}

			if len(stats) != tt.wantCount {
				t.Errorf("GetStatistics() returned %d statistics, want %d (%s)", len(stats), tt.wantCount, tt.description)
			}

			// Verify statistics are ordered by start_time DESC
			for i := 1; i < len(stats); i++ {
				if stats[i-1].StartTime.Before(stats[i].StartTime) {
					t.Error("Statistics should be ordered by start_time DESC")
					break
				}
			}
		})
	}
}

func TestStatisticsRepository_GetLatestStatistics(t *testing.T) {
	db := setupTestDB(t)
	defer db.Close()

	// Clean up statistics table
	_, err := db.Exec("TRUNCATE TABLE user_statistics RESTART IDENTITY CASCADE")
	if err != nil {
		t.Fatalf("Failed to clean test database: %v", err)
	}

	repo := NewStatisticsRepository(db)
	ctx := context.Background()

	// Create test statistics for user 1
	userID := int64(1)
	period := "4h"
	now := time.Now()

	testStats := []*models.UserStatistics{
		{
			UserID:     userID,
			Period:     period,
			EventCount: 10,
			StartTime:  now.Add(-8 * time.Hour),
			EndTime:    now.Add(-4 * time.Hour),
		},
		{
			UserID:     userID,
			Period:     period,
			EventCount: 15, // This should be the latest
			StartTime:  now.Add(-4 * time.Hour),
			EndTime:    now,
		},
		{
			UserID:     userID,
			Period:     "daily", // Different period
			EventCount: 25,
			StartTime:  now.Add(-24 * time.Hour),
			EndTime:    now,
		},
	}

	for _, stat := range testStats {
		if err := repo.CreateStatistics(ctx, stat); err != nil {
			t.Fatalf("Failed to create test statistics: %v", err)
		}
	}

	// Test getting latest statistics for existing user and period
	latest, err := repo.GetLatestStatistics(ctx, userID, period)
	if err != nil {
		t.Errorf("GetLatestStatistics() error = %v", err)
		return
	}

	if latest == nil {
		t.Error("GetLatestStatistics() returned nil, expected statistics")
		return
	}

	expectedEventCount := int64(15)
	if latest.EventCount != expectedEventCount {
		t.Errorf("GetLatestStatistics() EventCount = %d, want %d", latest.EventCount, expectedEventCount)
	}

	// Test getting latest statistics for non-existent user/period combination
	latest, err = repo.GetLatestStatistics(ctx, 999, period)
	if err != nil {
		t.Errorf("GetLatestStatistics() with non-existent user should not return error, got %v", err)
		return
	}

	if latest != nil {
		t.Error("GetLatestStatistics() with non-existent user should return nil")
	}
}