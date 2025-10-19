package repository

import (
	"context"
	"database/sql"
	"fmt"
	"strings"
	"time"

	"inforce/internal/models"
)

// statisticsRepository implements StatisticsRepository interface
type statisticsRepository struct {
	db *sql.DB
}

// NewStatisticsRepository creates a new statistics repository
func NewStatisticsRepository(db *sql.DB) StatisticsRepository {
	return &statisticsRepository{db: db}
}

// CreateStatistics stores aggregated statistics
func (r *statisticsRepository) CreateStatistics(ctx context.Context, stats *models.UserStatistics) error {
	if stats.UserID == 0 {
		return fmt.Errorf("invalid user ID")
	}
	if stats.Period == "" {
		return fmt.Errorf("invalid period")
	}
	if stats.StartTime.IsZero() || stats.EndTime.IsZero() {
		return fmt.Errorf("invalid time range")
	}

	query := `
		INSERT INTO user_statistics (user_id, period, event_count, start_time, end_time, created_at)
		VALUES ($1, $2, $3, $4, $5, NOW())
		RETURNING id, created_at`

	err := r.db.QueryRowContext(ctx, query,
		stats.UserID,
		stats.Period,
		stats.EventCount,
		stats.StartTime,
		stats.EndTime,
	).Scan(&stats.ID, &stats.CreatedAt)

	if err != nil {
		return fmt.Errorf("failed to create statistics: %w", err)
	}

	return nil
}

// GetStatistics retrieves statistics based on filter criteria
func (r *statisticsRepository) GetStatistics(ctx context.Context, userID *int64, period string, start, end time.Time) ([]*models.UserStatistics, error) {
	query := `
		SELECT id, user_id, period, event_count, start_time, end_time, created_at 
		FROM user_statistics`
	
	args := []interface{}{}
	conditions := []string{}
	argIndex := 1

	// Build WHERE conditions
	if userID != nil {
		conditions = append(conditions, fmt.Sprintf("user_id = $%d", argIndex))
		args = append(args, *userID)
		argIndex++
	}

	if period != "" {
		conditions = append(conditions, fmt.Sprintf("period = $%d", argIndex))
		args = append(args, period)
		argIndex++
	}

	if !start.IsZero() {
		conditions = append(conditions, fmt.Sprintf("start_time >= $%d", argIndex))
		args = append(args, start)
		argIndex++
	}

	if !end.IsZero() {
		conditions = append(conditions, fmt.Sprintf("end_time <= $%d", argIndex))
		args = append(args, end)
		argIndex++
	}

	if len(conditions) > 0 {
		query += " WHERE " + strings.Join(conditions, " AND ")
	}

	// Add ordering
	query += " ORDER BY start_time DESC"

	rows, err := r.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("failed to query statistics: %w", err)
	}
	defer rows.Close()

	var statistics []*models.UserStatistics
	for rows.Next() {
		stat := &models.UserStatistics{}

		err := rows.Scan(
			&stat.ID,
			&stat.UserID,
			&stat.Period,
			&stat.EventCount,
			&stat.StartTime,
			&stat.EndTime,
			&stat.CreatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan statistics: %w", err)
		}

		statistics = append(statistics, stat)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("error iterating rows: %w", err)
	}

	return statistics, nil
}

// GetLatestStatistics retrieves the most recent statistics for a user and period
func (r *statisticsRepository) GetLatestStatistics(ctx context.Context, userID int64, period string) (*models.UserStatistics, error) {
	query := `
		SELECT id, user_id, period, event_count, start_time, end_time, created_at 
		FROM user_statistics 
		WHERE user_id = $1 AND period = $2 
		ORDER BY start_time DESC 
		LIMIT 1`

	stat := &models.UserStatistics{}

	err := r.db.QueryRowContext(ctx, query, userID, period).Scan(
		&stat.ID,
		&stat.UserID,
		&stat.Period,
		&stat.EventCount,
		&stat.StartTime,
		&stat.EndTime,
		&stat.CreatedAt,
	)

	if err != nil {
		if err == sql.ErrNoRows {
			return nil, nil // No statistics found, not an error
		}
		return nil, fmt.Errorf("failed to get latest statistics: %w", err)
	}

	return stat, nil
}