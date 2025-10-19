package app

import (
	"context"
	"fmt"
	"net/http"
	"time"

	"inforce/internal/config"
	"inforce/internal/handler"
	"inforce/internal/middleware"
	"inforce/internal/repository"
	"inforce/internal/service"
	
	"github.com/prometheus/client_golang/prometheus/promhttp"
)

// App represents the main application
type App struct {
	config   *config.Config
	server   *http.Server
	handlers *handler.Handlers
	services *service.Services
	repos    *repository.Repository
}

// New creates a new application instance
func New(cfg *config.Config) (*App, error) {
	app := &App{
		config: cfg,
	}

	// Initialize database connection
	db, err := repository.NewDatabase(&cfg.Database)
	if err != nil {
		return nil, fmt.Errorf("failed to initialize database: %w", err)
	}

	// Initialize repositories
	app.repos = db.NewRepository()

	// Initialize services
	app.services = service.NewServices(app.repos)

	// Initialize handlers
	app.handlers = handler.NewHandlers(app.services)

	// Setup HTTP server
	mux := http.NewServeMux()
	app.handlers.RegisterAllRoutes(mux)
	
	// Add metrics endpoint
	mux.Handle("/metrics", promhttp.Handler())

	// Wrap with middlewares (order matters: CORS -> Metrics -> handlers)
	handler := middleware.CORS(middleware.Metrics(mux))

	app.server = &http.Server{
		Addr:         fmt.Sprintf(":%d", cfg.Server.Port),
		Handler:      handler,
		ReadTimeout:  cfg.Server.ReadTimeout,
		WriteTimeout: cfg.Server.WriteTimeout,
	}

	return app, nil
}

// Run starts the application
func (a *App) Run(ctx context.Context) error {
	// Start background services (when implemented)
	// if a.services.Scheduler != nil {
	//     go a.services.Scheduler.Start(ctx)
	// }

	// Start HTTP server
	errChan := make(chan error, 1)
	go func() {
		fmt.Printf("Server starting on port %d\n", a.config.Server.Port)
		if err := a.server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			errChan <- err
		}
	}()

	// Wait for context cancellation or server error
	select {
	case <-ctx.Done():
		return a.shutdown()
	case err := <-errChan:
		return err
	}
}

// shutdown gracefully shuts down the application
func (a *App) shutdown() error {
	fmt.Println("Shutting down server...")

	// Create shutdown context with timeout
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	// Stop background services
	// if a.services.Scheduler != nil {
	//     a.services.Scheduler.Stop()
	// }

	// Shutdown HTTP server
	return a.server.Shutdown(ctx)
}