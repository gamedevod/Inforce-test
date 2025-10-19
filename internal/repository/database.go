package repository

import (
	"database/sql"
	"fmt"
	"time"

	"inforce/internal/config"

	_ "github.com/lib/pq"
)

// Database wraps the database connection and provides repository implementations
type Database struct {
	db *sql.DB
}

// NewDatabase creates a new database connection with proper configuration
func NewDatabase(cfg *config.DatabaseConfig) (*Database, error) {
	db, err := sql.Open("postgres", cfg.DatabaseURL())
	if err != nil {
		return nil, fmt.Errorf("failed to open database: %w", err)
	}

	// Configure connection pool
	db.SetMaxOpenConns(25)
	db.SetMaxIdleConns(5)
	db.SetConnMaxLifetime(5 * time.Minute)

	// Test the connection with retry logic
	maxRetries := 30
	retryDelay := 2 * time.Second
	
	for i := 0; i < maxRetries; i++ {
		if err := db.Ping(); err == nil {
			fmt.Printf("Database connection established after %d attempts\n", i+1)
			return &Database{db: db}, nil
		}
		
		if i < maxRetries-1 {
			fmt.Printf("Database connection attempt %d failed, retrying in %v...\n", i+1, retryDelay)
			time.Sleep(retryDelay)
		}
	}

	return nil, fmt.Errorf("failed to connect to database after %d attempts", maxRetries)
}

// Close closes the database connection
func (d *Database) Close() error {
	return d.db.Close()
}

// GetDB returns the underlying database connection
func (d *Database) GetDB() *sql.DB {
	return d.db
}

// NewRepository creates a new repository with all implementations
func (d *Database) NewRepository() *Repository {
	return &Repository{
		Event:      NewEventRepository(d.db),
		Statistics: NewStatisticsRepository(d.db),
	}
}