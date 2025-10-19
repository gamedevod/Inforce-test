package service

import (
	"time"
	"inforce/internal/repository"
)

// NewServices creates a new services instance with all service implementations
func NewServices(repos *repository.Repository) *Services {
	statisticsService := NewStatisticsService(repos.Statistics, repos.Event)
	
	return &Services{
		Activity:   NewActivityService(repos.Event),
		Statistics: statisticsService,
		Scheduler:  NewSchedulerService(statisticsService, 4*time.Hour),
	}
}