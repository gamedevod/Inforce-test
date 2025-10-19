.PHONY: build run test clean deps migrate-up migrate-down

# Build the application
build:
	go build -o bin/server cmd/server/main.go

# Run the application
run:
	go run cmd/server/main.go

# Run tests
test:
	go test -v ./...

# Clean build artifacts
clean:
	rm -rf bin/

# Download dependencies
deps:
	go mod download
	go mod tidy

# Run database migrations up
migrate-up:
	@echo "Migration commands will be implemented in task 2.1"

# Run database migrations down
migrate-down:
	@echo "Migration commands will be implemented in task 2.1"

# Format code
fmt:
	go fmt ./...

# Run linter
lint:
	golangci-lint run

# Development setup
dev-setup: deps
	cp .env.example .env
	@echo "Please update .env file with your configuration"

# Docker commands
docker-build:
	docker-compose build

docker-up:
	docker-compose up -d

docker-down:
	docker-compose down

docker-logs:
	docker-compose logs -f

# Development is now handled by docker-compose.override.yml automatically
dev-up:
	docker-compose up -d

dev-down:
	docker-compose down

dev-logs:
	docker-compose logs -f

# Hybrid development (Docker for backend, local React)
hybrid-up:
	docker-compose up -d db api
	@echo "Now run 'cd client && npm install && npm start' in another terminal"

# Troubleshooting
docker-clean:
	docker-compose down --remove-orphans
	docker image prune -f
	docker volume prune -f
	docker network prune -f

# Monitoring commands
monitoring-up:
	docker-compose --profile monitoring up -d

monitoring-down:
	docker-compose down

monitoring-logs:
	docker-compose logs -f prometheus grafana

# Start with monitoring (convenience command)
start-monitoring:
	@if [ -f scripts/start-monitoring.sh ]; then \
		chmod +x scripts/start-monitoring.sh && ./scripts/start-monitoring.sh; \
	else \
		echo "Starting monitoring stack..."; \
		docker-compose --profile monitoring up -d; \
	fi