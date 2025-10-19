package service

import (
	"context"
	"fmt"
	"log"
	"sync"
	"time"
)

// schedulerService implements SchedulerService interface
type schedulerService struct {
	statisticsService StatisticsService
	interval          time.Duration
	ticker            *time.Ticker
	stopChan          chan struct{}
	wg                sync.WaitGroup
	running           bool
	mu                sync.RWMutex
}

// NewSchedulerService creates a new scheduler service
func NewSchedulerService(statisticsService StatisticsService, interval time.Duration) SchedulerService {
	return &schedulerService{
		statisticsService: statisticsService,
		interval:          interval,
		stopChan:          make(chan struct{}),
	}
}

// Start begins the scheduled job execution
func (s *schedulerService) Start(ctx context.Context) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	
	if s.running {
		return fmt.Errorf("scheduler is already running")
	}
	
	log.Printf("Starting scheduler with interval: %v", s.interval)
	
	s.ticker = time.NewTicker(s.interval)
	s.running = true
	
	// Start the scheduler goroutine
	s.wg.Add(1)
	go s.run(ctx)
	
	log.Printf("Scheduler started successfully")
	return nil
}

// Stop gracefully stops the scheduler
func (s *schedulerService) Stop() error {
	s.mu.Lock()
	defer s.mu.Unlock()
	
	if !s.running {
		return fmt.Errorf("scheduler is not running")
	}
	
	log.Printf("Stopping scheduler...")
	
	// Signal stop
	close(s.stopChan)
	
	// Stop ticker
	if s.ticker != nil {
		s.ticker.Stop()
	}
	
	// Wait for goroutine to finish
	s.wg.Wait()
	
	s.running = false
	
	// Reset channels for potential restart
	s.stopChan = make(chan struct{})
	
	log.Printf("Scheduler stopped successfully")
	return nil
}

// RunAggregation manually triggers statistics aggregation
func (s *schedulerService) RunAggregation(ctx context.Context) error {
	log.Printf("Manually triggering statistics aggregation")
	
	start := time.Now()
	err := s.executeAggregation(ctx)
	duration := time.Since(start)
	
	if err != nil {
		log.Printf("Manual aggregation failed after %v: %v", duration, err)
		return fmt.Errorf("aggregation failed: %w", err)
	}
	
	log.Printf("Manual aggregation completed successfully in %v", duration)
	return nil
}

// run is the main scheduler loop
func (s *schedulerService) run(ctx context.Context) {
	defer s.wg.Done()
	
	log.Printf("Scheduler loop started")
	
	// Run initial aggregation
	if err := s.executeAggregation(ctx); err != nil {
		log.Printf("Initial aggregation failed: %v", err)
	}
	
	for {
		select {
		case <-s.stopChan:
			log.Printf("Scheduler received stop signal")
			return
		case <-s.ticker.C:
			log.Printf("Scheduler tick - executing aggregation")
			if err := s.executeAggregation(ctx); err != nil {
				log.Printf("Scheduled aggregation failed: %v", err)
			}
		case <-ctx.Done():
			log.Printf("Scheduler context cancelled")
			return
		}
	}
}

// executeAggregation performs the statistics aggregation with error handling and logging
func (s *schedulerService) executeAggregation(ctx context.Context) error {
	start := time.Now()
	
	// Create a timeout context for the aggregation
	aggregationCtx, cancel := context.WithTimeout(ctx, 5*time.Minute)
	defer cancel()
	
	log.Printf("Starting statistics aggregation at %s", start.Format(time.RFC3339))
	
	// Execute the aggregation for the configured period
	err := s.statisticsService.GenerateStatistics(aggregationCtx, s.interval)
	
	duration := time.Since(start)
	
	if err != nil {
		log.Printf("Statistics aggregation failed after %v: %v", duration, err)
		return err
	}
	
	log.Printf("Statistics aggregation completed successfully in %v", duration)
	return nil
}

// IsRunning returns whether the scheduler is currently running
func (s *schedulerService) IsRunning() bool {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.running
}

// GetInterval returns the current scheduling interval
func (s *schedulerService) GetInterval() time.Duration {
	return s.interval
}