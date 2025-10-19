package service

import (
	"context"
	"errors"
	"sync"
	"testing"
	"time"

	"inforce/internal/models"
)

// Mock StatisticsService for testing scheduler
type mockStatisticsService struct {
	generateStatisticsFunc func(ctx context.Context, period time.Duration) error
	callCount              int
	mu                     sync.Mutex
}

func (m *mockStatisticsService) GenerateStatistics(ctx context.Context, period time.Duration) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.callCount++
	
	if m.generateStatisticsFunc != nil {
		return m.generateStatisticsFunc(ctx, period)
	}
	return nil
}

func (m *mockStatisticsService) GetStatistics(ctx context.Context, userID *int64, period string, start, end time.Time) ([]*models.UserStatistics, error) {
	return nil, nil
}

func (m *mockStatisticsService) GetUserStatistics(ctx context.Context, userID int64, period string) ([]*models.UserStatistics, error) {
	return nil, nil
}

func (m *mockStatisticsService) GetCallCount() int {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.callCount
}

func (m *mockStatisticsService) ResetCallCount() {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.callCount = 0
}

func TestSchedulerService_StartStop(t *testing.T) {
	ctx := context.Background()
	mockStats := &mockStatisticsService{}
	
	scheduler := NewSchedulerService(mockStats, 100*time.Millisecond)

	// Test starting scheduler
	err := scheduler.Start(ctx)
	if err != nil {
		t.Errorf("Start() error = %v, want nil", err)
	}

	// Verify scheduler is running
	if !scheduler.IsRunning() {
		t.Error("IsRunning() = false, want true after Start()")
	}

	// Test starting already running scheduler
	err = scheduler.Start(ctx)
	if err == nil {
		t.Error("Start() on running scheduler should return error")
	}

	// Wait a bit to ensure at least one execution
	time.Sleep(150 * time.Millisecond)

	// Test stopping scheduler
	err = scheduler.Stop()
	if err != nil {
		t.Errorf("Stop() error = %v, want nil", err)
	}

	// Verify scheduler is stopped
	if scheduler.IsRunning() {
		t.Error("IsRunning() = true, want false after Stop()")
	}

	// Test stopping already stopped scheduler
	err = scheduler.Stop()
	if err == nil {
		t.Error("Stop() on stopped scheduler should return error")
	}

	// Verify statistics service was called at least once
	if mockStats.GetCallCount() == 0 {
		t.Error("Statistics service should have been called at least once")
	}
}

func TestSchedulerService_RunAggregation(t *testing.T) {
	ctx := context.Background()

	tests := []struct {
		name        string
		mockError   error
		wantErr     bool
		description string
	}{
		{
			name:        "successful aggregation",
			mockError:   nil,
			wantErr:     false,
			description: "should complete without error",
		},
		{
			name:        "aggregation failure",
			mockError:   errors.New("database error"),
			wantErr:     true,
			description: "should return error when statistics service fails",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockStats := &mockStatisticsService{
				generateStatisticsFunc: func(ctx context.Context, period time.Duration) error {
					return tt.mockError
				},
			}

			scheduler := NewSchedulerService(mockStats, time.Hour)
			err := scheduler.RunAggregation(ctx)

			if (err != nil) != tt.wantErr {
				t.Errorf("RunAggregation() error = %v, wantErr %v (%s)", err, tt.wantErr, tt.description)
			}

			// Verify statistics service was called exactly once
			if mockStats.GetCallCount() != 1 {
				t.Errorf("Statistics service should have been called exactly once, got %d calls", mockStats.GetCallCount())
			}
		})
	}
}

func TestSchedulerService_ScheduledExecution(t *testing.T) {
	ctx := context.Background()
	mockStats := &mockStatisticsService{}
	
	// Use a very short interval for testing
	scheduler := NewSchedulerService(mockStats, 50*time.Millisecond)

	err := scheduler.Start(ctx)
	if err != nil {
		t.Fatalf("Failed to start scheduler: %v", err)
	}

	// Wait for multiple executions
	time.Sleep(200 * time.Millisecond)

	err = scheduler.Stop()
	if err != nil {
		t.Fatalf("Failed to stop scheduler: %v", err)
	}

	// Verify multiple executions occurred
	callCount := mockStats.GetCallCount()
	if callCount < 2 {
		t.Errorf("Expected at least 2 scheduled executions, got %d", callCount)
	}
}

func TestSchedulerService_ContextCancellation(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	mockStats := &mockStatisticsService{}
	
	scheduler := NewSchedulerService(mockStats, 100*time.Millisecond)

	err := scheduler.Start(ctx)
	if err != nil {
		t.Fatalf("Failed to start scheduler: %v", err)
	}

	// Cancel context after a short delay
	go func() {
		time.Sleep(50 * time.Millisecond)
		cancel()
	}()

	// Wait for scheduler to stop due to context cancellation
	time.Sleep(200 * time.Millisecond)

	// Scheduler should still report as running since Stop() wasn't called
	// but the goroutine should have exited due to context cancellation
	if !scheduler.IsRunning() {
		t.Error("IsRunning() should still return true when context is cancelled but Stop() not called")
	}

	// Clean up
	scheduler.Stop()
}

func TestSchedulerService_GetInterval(t *testing.T) {
	expectedInterval := 4 * time.Hour
	mockStats := &mockStatisticsService{}
	
	scheduler := NewSchedulerService(mockStats, expectedInterval)

	if scheduler.GetInterval() != expectedInterval {
		t.Errorf("GetInterval() = %v, want %v", scheduler.GetInterval(), expectedInterval)
	}
}

func TestSchedulerService_ConcurrentStartStop(t *testing.T) {
	ctx := context.Background()
	mockStats := &mockStatisticsService{}
	
	scheduler := NewSchedulerService(mockStats, 100*time.Millisecond)

	// Test concurrent start/stop operations
	var wg sync.WaitGroup
	errors := make(chan error, 10)

	// Start multiple goroutines trying to start/stop
	for i := 0; i < 5; i++ {
		wg.Add(2)
		
		go func() {
			defer wg.Done()
			err := scheduler.Start(ctx)
			if err != nil {
				errors <- err
			}
		}()
		
		go func() {
			defer wg.Done()
			time.Sleep(10 * time.Millisecond) // Small delay
			err := scheduler.Stop()
			if err != nil {
				errors <- err
			}
		}()
	}

	wg.Wait()
	close(errors)

	// Count errors - we expect some since multiple starts/stops will conflict
	errorCount := 0
	for err := range errors {
		if err != nil {
			errorCount++
		}
	}

	// We should have some errors due to concurrent access, but not all operations should fail
	if errorCount == 0 {
		t.Error("Expected some errors due to concurrent start/stop operations")
	}
	if errorCount == 10 {
		t.Error("All operations failed, expected some to succeed")
	}

	// Ensure scheduler is in a consistent state
	scheduler.Stop() // Final cleanup
}

func TestSchedulerService_LongRunningAggregation(t *testing.T) {
	ctx := context.Background()
	
	// Mock that takes longer than the interval
	mockStats := &mockStatisticsService{
		generateStatisticsFunc: func(ctx context.Context, period time.Duration) error {
			time.Sleep(100 * time.Millisecond)
			return nil
		},
	}
	
	scheduler := NewSchedulerService(mockStats, 50*time.Millisecond) // Shorter than aggregation time

	err := scheduler.Start(ctx)
	if err != nil {
		t.Fatalf("Failed to start scheduler: %v", err)
	}

	// Wait for multiple intervals
	time.Sleep(300 * time.Millisecond)

	err = scheduler.Stop()
	if err != nil {
		t.Fatalf("Failed to stop scheduler: %v", err)
	}

	// Even with overlapping executions, the service should handle it gracefully
	callCount := mockStats.GetCallCount()
	if callCount == 0 {
		t.Error("Expected at least one aggregation call")
	}
}

func TestSchedulerService_AggregationTimeout(t *testing.T) {
	ctx := context.Background()
	
	// Mock that simulates a timeout scenario
	mockStats := &mockStatisticsService{
		generateStatisticsFunc: func(ctx context.Context, period time.Duration) error {
			// Check if context has timeout
			select {
			case <-ctx.Done():
				return ctx.Err()
			case <-time.After(10 * time.Millisecond):
				return nil
			}
		},
	}
	
	scheduler := NewSchedulerService(mockStats, 100*time.Millisecond)

	// Test manual aggregation with timeout handling
	err := scheduler.RunAggregation(ctx)
	if err != nil {
		t.Errorf("RunAggregation() should handle timeout gracefully, got error: %v", err)
	}
}

func TestSchedulerService_ErrorRecovery(t *testing.T) {
	ctx := context.Background()
	mockStats := &mockStatisticsService{}
	
	// First few calls will fail, then succeed
	callCount := 0
	mockStats.generateStatisticsFunc = func(ctx context.Context, period time.Duration) error {
		callCount++
		if callCount <= 2 {
			return errors.New("temporary error")
		}
		return nil
	}
	
	scheduler := NewSchedulerService(mockStats, 50*time.Millisecond)

	err := scheduler.Start(ctx)
	if err != nil {
		t.Fatalf("Failed to start scheduler: %v", err)
	}

	// Wait for multiple executions including failures and recovery
	time.Sleep(200 * time.Millisecond)

	err = scheduler.Stop()
	if err != nil {
		t.Fatalf("Failed to stop scheduler: %v", err)
	}

	// Verify that scheduler continued running despite errors
	totalCalls := mockStats.GetCallCount()
	if totalCalls < 3 {
		t.Errorf("Expected at least 3 calls (including failures and recovery), got %d", totalCalls)
	}
}