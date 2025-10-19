package service

import (
	"context"
	"fmt"
	"log"
	"time"

	"inforce/internal/models"
	"inforce/internal/repository"
)

// statisticsService implements StatisticsService interface
type statisticsService struct {
	statsRepo repository.StatisticsRepository
	eventRepo repository.EventRepository
}

// NewStatisticsService creates a new statistics service
func NewStatisticsService(statsRepo repository.StatisticsRepository, eventRepo repository.EventRepository) StatisticsService {
	return &statisticsService{
		statsRepo: statsRepo,
		eventRepo: eventRepo,
	}
}

// GenerateStatistics calculates and stores statistics for a time period
func (s *statisticsService) GenerateStatistics(ctx context.Context, period time.Duration) error {
	log.Printf("Starting statistics generation for period: %v", period)
	
	// Calculate aligned time windows for aggregation to handle overlapping periods
	timeWindows := s.calculateAggregationWindows(period)
	
	if len(timeWindows) == 0 {
		log.Printf("No time windows to process")
		return nil
	}
	
	log.Printf("Processing %d time windows", len(timeWindows))
	
	// Process each time window
	for _, window := range timeWindows {
		err := s.processTimeWindow(ctx, window, period)
		if err != nil {
			log.Printf("Failed to process time window %s to %s: %v", 
				window.Start.Format(time.RFC3339), 
				window.End.Format(time.RFC3339), 
				err)
			// Continue with other windows instead of failing completely
			continue
		}
	}
	
	log.Printf("Completed statistics generation for all time windows")
	return nil
}

// GetStatistics retrieves statistics with business logic applied
func (s *statisticsService) GetStatistics(ctx context.Context, userID *int64, period string, start, end time.Time) ([]*models.UserStatistics, error) {
	// Apply business logic validation
	if period != "" && !s.isValidPeriod(period) {
		return nil, fmt.Errorf("invalid period: %s", period)
	}
	
	if !start.IsZero() && !end.IsZero() && start.After(end) {
		return nil, fmt.Errorf("start time cannot be after end time")
	}
	
	// Delegate to repository
	return s.statsRepo.GetStatistics(ctx, userID, period, start, end)
}

// GetUserStatistics retrieves statistics for a specific user
func (s *statisticsService) GetUserStatistics(ctx context.Context, userID int64, period string) ([]*models.UserStatistics, error) {
	if userID <= 0 {
		return nil, fmt.Errorf("invalid user ID: %d", userID)
	}
	
	if period != "" && !s.isValidPeriod(period) {
		return nil, fmt.Errorf("invalid period: %s", period)
	}
	
	// Get statistics for the specific user
	return s.statsRepo.GetStatistics(ctx, &userID, period, time.Time{}, time.Time{})
}

// getUsersWithEventsInPeriod gets all unique user IDs that have events in the given time period
func (s *statisticsService) getUsersWithEventsInPeriod(ctx context.Context, start, end time.Time) ([]int64, error) {
	// Use event repository to get events in the period and extract unique user IDs
	filter := models.EventFilter{
		From: &start,
		To:   &end,
		// We'll get all events and extract unique user IDs
		// This could be optimized with a dedicated repository method
	}
	
	events, err := s.eventRepo.GetEvents(ctx, filter)
	if err != nil {
		return nil, fmt.Errorf("failed to get events: %w", err)
	}
	
	// Extract unique user IDs
	userIDMap := make(map[int64]bool)
	for _, event := range events {
		userIDMap[event.UserID] = true
	}
	
	userIDs := make([]int64, 0, len(userIDMap))
	for userID := range userIDMap {
		userIDs = append(userIDs, userID)
	}
	
	return userIDs, nil
}

// generateUserStatistics generates and stores statistics for a specific user and time period
func (s *statisticsService) generateUserStatistics(ctx context.Context, userID int64, period string, start, end time.Time) error {
	// Check if statistics already exist for this period to avoid duplicates
	existing, err := s.statsRepo.GetStatistics(ctx, &userID, period, start, end)
	if err != nil {
		return fmt.Errorf("failed to check existing statistics: %w", err)
	}
	
	if len(existing) > 0 {
		log.Printf("Statistics already exist for user %d, period %s, skipping", userID, period)
		return nil
	}
	
	// Get event count for the user in this period
	eventCount, err := s.eventRepo.GetEventCount(ctx, userID, start, end)
	if err != nil {
		return fmt.Errorf("failed to get event count: %w", err)
	}
	
	// Create statistics record
	stats := &models.UserStatistics{
		UserID:     userID,
		Period:     period,
		EventCount: eventCount,
		StartTime:  start,
		EndTime:    end,
	}
	
	// Store the statistics
	err = s.statsRepo.CreateStatistics(ctx, stats)
	if err != nil {
		return fmt.Errorf("failed to create statistics: %w", err)
	}
	
	log.Printf("Generated statistics for user %d: %d events in period %s", userID, eventCount, period)
	return nil
}

// formatPeriod converts a time.Duration to a period string
func (s *statisticsService) formatPeriod(period time.Duration) string {
	switch period {
	case 4 * time.Hour:
		return "4h"
	case 24 * time.Hour:
		return "daily"
	case 7 * 24 * time.Hour:
		return "weekly"
	default:
		// Default to 4h for any other duration
		return "4h"
	}
}

// isValidPeriod checks if a period string is valid
func (s *statisticsService) isValidPeriod(period string) bool {
	validPeriods := []string{"4h", "daily", "weekly"}
	for _, valid := range validPeriods {
		if period == valid {
			return true
		}
	}
	return false
}

// TimeWindow represents a time period for aggregation
type TimeWindow struct {
	Start time.Time
	End   time.Time
}

// calculateAggregationWindows calculates the time windows that need to be processed
// This handles overlapping periods and ensures data consistency
func (s *statisticsService) calculateAggregationWindows(period time.Duration) []TimeWindow {
	now := time.Now()
	
	// Align to period boundaries to ensure consistent windows
	currentPeriodEnd := s.alignToPeriodBoundary(now, period)
	currentPeriodStart := currentPeriodEnd.Add(-period)
	
	// Check if we need to process the current period
	// We process if we're past the period boundary or if no recent statistics exist
	windows := []TimeWindow{}
	
	// Always process the most recent completed period
	if now.After(currentPeriodEnd) {
		windows = append(windows, TimeWindow{
			Start: currentPeriodStart,
			End:   currentPeriodEnd,
		})
	}
	
	// Also check for any gaps in historical data (up to 24 hours back)
	// This handles cases where the scheduler was down
	gapWindows := s.findMissingPeriods(period, 24*time.Hour)
	windows = append(windows, gapWindows...)
	
	return windows
}

// alignToPeriodBoundary aligns a timestamp to the nearest period boundary
func (s *statisticsService) alignToPeriodBoundary(t time.Time, period time.Duration) time.Time {
	switch period {
	case 4 * time.Hour:
		// Align to 4-hour boundaries: 00:00, 04:00, 08:00, 12:00, 16:00, 20:00
		hour := t.Hour()
		alignedHour := (hour / 4) * 4
		return time.Date(t.Year(), t.Month(), t.Day(), alignedHour, 0, 0, 0, t.Location())
	case 24 * time.Hour:
		// Align to daily boundaries: 00:00
		return time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, t.Location())
	case 7 * 24 * time.Hour:
		// Align to weekly boundaries: Monday 00:00
		weekday := int(t.Weekday())
		if weekday == 0 { // Sunday
			weekday = 7
		}
		daysToMonday := weekday - 1
		monday := t.AddDate(0, 0, -daysToMonday)
		return time.Date(monday.Year(), monday.Month(), monday.Day(), 0, 0, 0, 0, t.Location())
	default:
		// For other periods, truncate to the period
		return t.Truncate(period)
	}
}

// findMissingPeriods identifies time periods that don't have statistics yet
func (s *statisticsService) findMissingPeriods(period, lookbackDuration time.Duration) []TimeWindow {
	// This is a simplified implementation
	// In a production system, you might query the database to find actual gaps
	windows := []TimeWindow{}
	
	now := time.Now()
	lookbackStart := now.Add(-lookbackDuration)
	
	// Check the previous period to see if it needs processing
	currentEnd := s.alignToPeriodBoundary(now, period)
	previousEnd := currentEnd.Add(-period)
	previousStart := previousEnd.Add(-period)
	
	if previousStart.After(lookbackStart) {
		windows = append(windows, TimeWindow{
			Start: previousStart,
			End:   previousEnd,
		})
	}
	
	return windows
}

// processTimeWindow processes a single time window for statistics generation
func (s *statisticsService) processTimeWindow(ctx context.Context, window TimeWindow, period time.Duration) error {
	log.Printf("Processing time window: %s to %s", 
		window.Start.Format(time.RFC3339), 
		window.End.Format(time.RFC3339))
	
	// Get all unique users who had events in this period
	userIDs, err := s.getUsersWithEventsInPeriod(ctx, window.Start, window.End)
	if err != nil {
		return fmt.Errorf("failed to get users with events: %w", err)
	}
	
	if len(userIDs) == 0 {
		log.Printf("No users with events in this time window")
		return nil
	}
	
	log.Printf("Found %d users with events in the time window", len(userIDs))
	
	// Generate statistics for each user with data consistency checks
	periodStr := s.formatPeriod(period)
	successCount := 0
	
	for _, userID := range userIDs {
		err := s.generateUserStatisticsWithConsistency(ctx, userID, periodStr, window.Start, window.End)
		if err != nil {
			log.Printf("Failed to generate statistics for user %d: %v", userID, err)
			// Continue with other users instead of failing completely
			continue
		}
		successCount++
	}
	
	log.Printf("Successfully generated statistics for %d/%d users in time window", successCount, len(userIDs))
	return nil
}

// generateUserStatisticsWithConsistency generates statistics with enhanced consistency checks
func (s *statisticsService) generateUserStatisticsWithConsistency(ctx context.Context, userID int64, period string, start, end time.Time) error {
	// Enhanced duplicate check with exact time matching
	existing, err := s.statsRepo.GetStatistics(ctx, &userID, period, start, end)
	if err != nil {
		return fmt.Errorf("failed to check existing statistics: %w", err)
	}
	
	// Check for exact time window match to prevent duplicates
	for _, stat := range existing {
		if stat.StartTime.Equal(start) && stat.EndTime.Equal(end) {
			log.Printf("Statistics already exist for user %d, period %s, exact time window, skipping", userID, period)
			return nil
		}
	}
	
	// Get event count for the user in this period with enhanced accuracy
	eventCount, err := s.eventRepo.GetEventCount(ctx, userID, start, end)
	if err != nil {
		return fmt.Errorf("failed to get event count: %w", err)
	}
	
	// Only create statistics if there are events (optional: could create zero-count records)
	if eventCount == 0 {
		log.Printf("No events found for user %d in period, skipping statistics creation", userID)
		return nil
	}
	
	// Create statistics record with enhanced metadata
	stats := &models.UserStatistics{
		UserID:     userID,
		Period:     period,
		EventCount: eventCount,
		StartTime:  start,
		EndTime:    end,
	}
	
	// Store the statistics with retry logic for consistency
	err = s.createStatisticsWithRetry(ctx, stats, 3)
	if err != nil {
		return fmt.Errorf("failed to create statistics after retries: %w", err)
	}
	
	log.Printf("Generated statistics for user %d: %d events in period %s (%s to %s)", 
		userID, eventCount, period, start.Format("15:04"), end.Format("15:04"))
	return nil
}

// createStatisticsWithRetry attempts to create statistics with retry logic
func (s *statisticsService) createStatisticsWithRetry(ctx context.Context, stats *models.UserStatistics, maxRetries int) error {
	var lastErr error
	
	for attempt := 1; attempt <= maxRetries; attempt++ {
		err := s.statsRepo.CreateStatistics(ctx, stats)
		if err == nil {
			return nil
		}
		
		lastErr = err
		log.Printf("Attempt %d/%d to create statistics failed: %v", attempt, maxRetries, err)
		
		if attempt < maxRetries {
			// Wait before retry with exponential backoff
			waitTime := time.Duration(attempt) * 100 * time.Millisecond
			time.Sleep(waitTime)
		}
	}
	
	return lastErr
}