# User Activity Tracker

A comprehensive Go-based REST API service for recording user activity events with React frontend interface and monitoring capabilities.

## 🚀 Quick Start

### Option 1: Full Stack with Monitoring
```bash
# Start all services including Prometheus and Grafana
docker-compose --profile monitoring up -d

# Access points:
# - Web Interface: http://localhost:3000
# - API: http://localhost:8081
# - Grafana: http://localhost:3001 (admin/admin)
# - Prometheus: http://localhost:9090
```

### Option 2: Basic Stack (API + Database)
```bash
# Start core services only
docker-compose up -d

# Access points:
# - API: http://localhost:8081
# - Database: localhost:5432
```

### Option 3: Development Mode
```bash
# Start backend services
docker-compose up -d db api

# Start React client locally (in another terminal)
cd client
npm install
npm start

# Access points:
# - Web Interface: http://localhost:3000
# - API: http://localhost:8081
```

## 🏗️ Architecture

```
┌─────────────────┐    ┌─────────────────┐    ┌─────────────────┐
│   React Client  │───▶│   Go REST API   │───▶│   PostgreSQL    │
│                 │    │                 │    │                 │
│ - Event Creation│    │ - Event CRUD    │    │ - Events Store  │
│ - Event Listing │    │ - Statistics    │    │ - Stats Store   │
│ - Filtering     │    │ - CORS Support  │    │ - Migrations    │
│ - Error Handling│    │ - Health Checks │    │                 │
└─────────────────┘    └─────────────────┘    └─────────────────┘
                               │
                       ┌─────────────────┐    ┌─────────────────┐
                       │  Cron Scheduler │    │   Monitoring    │
                       │                 │    │                 │
                       │ - 4h Intervals  │    │ - Prometheus    │
                       │ - Stats Calc    │    │ - Grafana       │
                       └─────────────────┘    │ - Alerting      │
                                              └─────────────────┘
```

## ✨ Features

- ✅ **Event Management**: Create, read, and filter user activity events
- ✅ **Real-time Statistics**: Automated background aggregation every 4 hours
- ✅ **Web Interface**: Modern React client with event creation and filtering
- ✅ **API Documentation**: OpenAPI/Swagger specification included
- ✅ **Monitoring & Observability**: Prometheus metrics and Grafana dashboards
- ✅ **Health Monitoring**: Comprehensive health check endpoints
- ✅ **Docker Support**: Full containerization with development and production modes
- ✅ **CORS Support**: Cross-origin requests enabled for frontend integration
- ✅ **Error Handling**: Comprehensive error responses with proper HTTP status codes

## 📡 API Endpoints

### Events
```http
# Create a new event
POST /api/v1/events
Content-Type: application/json

{
  "user_id": 123,
  "action": "login",
  "metadata": {"ip": "192.168.1.1", "browser": "Chrome"},
  "timestamp": "2025-10-19T16:30:00Z"
}

# Get events with filtering
GET /api/v1/events?user_id=123&limit=20&offset=0

# Get specific event
GET /api/v1/events/{id}
```

### Statistics
```http
# Get aggregated statistics
GET /api/v1/stats?user_id=123&period=4h

# Get statistics for specific time range
GET /api/v1/stats?start=2025-10-19T00:00:00Z&end=2025-10-19T23:59:59Z
```

### System
```http
# Health check
GET /api/v1/health
```

## 🛠️ Development Commands

### Docker Commands
```bash
# Build services
docker-compose build

# Start all services
docker-compose up -d

# Start with monitoring
docker-compose --profile monitoring up -d

# View logs
docker-compose logs -f api
docker-compose logs -f client

# Stop services
docker-compose down

# Clean up (remove volumes)
docker-compose down -v
```

### Make Commands
```bash
# Development
make dev-up          # Start development environment
make hybrid-up       # Start backend only
make dev-logs        # View development logs

# Monitoring
make monitoring-up   # Start with monitoring
make monitoring-logs # View monitoring logs

# Cleanup
make docker-clean    # Clean up Docker resources
```

### Manual API Testing
```bash
# Windows PowerShell
# Create event
Invoke-RestMethod -Uri "http://localhost:8081/api/v1/events" -Method POST -ContentType "application/json" -Body '{"user_id": 123, "action": "login", "metadata": {"ip": "192.168.1.1"}, "timestamp": "2025-10-19T16:30:00Z"}'

# Get events
Invoke-RestMethod -Uri "http://localhost:8081/api/v1/events" -Method GET

# Linux/Mac
# Create event
curl -X POST http://localhost:8081/api/v1/events \
  -H "Content-Type: application/json" \
  -d '{"user_id": 123, "action": "login", "metadata": {"ip": "192.168.1.1"}, "timestamp": "2025-10-19T16:30:00Z"}'

# Get events
curl http://localhost:8081/api/v1/events
```

## 📊 Monitoring and Observability

### Grafana Dashboards
Access Grafana at http://localhost:3001 (admin/admin) to view:

1. **Service Overview**: General health, request rates, response times
2. **Performance Monitoring**: Resource usage, database performance, background jobs
3. **Business Metrics**: Event creation rates, active users, processing statistics

### Prometheus Metrics
Access Prometheus at http://localhost:9090 to view raw metrics:
- HTTP request rates and response times
- Database connection pool status
- Background job execution status
- System resource usage

### Key Metrics
- `http_requests_total`: Total HTTP requests
- `http_request_duration_seconds`: Request duration histogram
- `db_connections_active`: Active database connections
- `events_created_total`: Total events created
- `aggregation_job_last_success_timestamp`: Last successful aggregation

## 🗂️ Project Structure

```
├── cmd/
│   └── server/           # Application entry point
├── internal/
│   ├── app/             # Application setup and initialization
│   ├── config/          # Configuration management
│   ├── handler/         # HTTP handlers and routing
│   ├── middleware/      # HTTP middleware (CORS, etc.)
│   ├── models/          # Data models and domain objects
│   ├── repository/      # Data access layer
│   └── service/         # Business logic layer
├── client/              # React frontend application
├── migrations/          # Database migration files
├── monitoring/          # Prometheus and Grafana configuration
│   ├── prometheus.yml   # Prometheus configuration
│   ├── alert_rules.yml  # Alerting rules
│   └── grafana/         # Grafana dashboards and provisioning
├── scripts/             # Utility scripts
├── docker-compose.yml   # Docker orchestration
├── Dockerfile          # Go service container
├── Makefile            # Build and development commands
└── .env.example        # Environment configuration template
```

## 🔧 Configuration

### Environment Variables
```bash
# Server Configuration
SERVER_PORT=8081
READ_TIMEOUT=10
WRITE_TIMEOUT=10

# Database Configuration
DB_HOST=db              # Use 'localhost' for local development
DB_PORT=5432
DB_NAME=activity_tracker
DB_USER=postgres
DB_PASSWORD=postgres
DB_SSL_MODE=disable

# Background Jobs
AGGREGATION_INTERVAL=4h

# Client Configuration
CLIENT_PORT=3000
REACT_APP_API_URL=http://localhost:8081

# Monitoring (Optional)
PROMETHEUS_PORT=9090
GRAFANA_PORT=3001
GRAFANA_ADMIN_USER=admin
GRAFANA_ADMIN_PASSWORD=admin
```

## 🚨 Troubleshooting

### Common Issues

1. **Docker Build Errors**:
   ```bash
   # Clean Docker cache
   docker system prune -f
   
   # Rebuild without cache
   docker-compose build --no-cache
   ```

2. **Port Conflicts**:
   ```bash
   # Check what's using the ports
   netstat -ano | findstr :8081
   netstat -ano | findstr :3000
   
   # Change ports in .env file if needed
   ```

3. **Database Connection Issues**:
   ```bash
   # Check database logs
   docker-compose logs db
   
   # Restart database
   docker-compose restart db
   ```

4. **CORS Issues**:
   - Ensure API is running on http://localhost:8081
   - Check that CORS middleware is properly configured
   - Verify React app is accessing the correct API URL

### Development Tips

1. **Hybrid Development** (recommended):
   ```bash
   # Start backend in Docker
   docker-compose up -d db api
   
   # Run React locally for hot reload
   cd client && npm start
   ```

2. **API Testing**:
   - Use the included `test-api.bat` script
   - Access OpenAPI docs at http://localhost:8081/docs (if implemented)
   - Use Postman or similar tools for advanced testing

3. **Monitoring Setup**:
   ```bash
   # Start with monitoring
   docker-compose --profile monitoring up -d
   
   # Wait for services to be ready (30-60 seconds)
   # Then access Grafana at http://localhost:3001
   ```

## 📚 Additional Documentation

- [API Documentation](API_DOCUMENTATION.md) - Detailed API reference
- [Docker Deployment](DOCKER_DEPLOYMENT.md) - Production deployment guide
- [Monitoring Setup](MONITORING.md) - Detailed monitoring configuration
- [Environment Setup](ENVIRONMENT.md) - Development environment setup

## 🤝 Contributing

1. Fork the repository
2. Create a feature branch (`git checkout -b feature/amazing-feature`)
3. Make your changes
4. Add tests for new functionality
5. Run tests (`make test`)
6. Format code (`make fmt`)
7. Commit your changes (`git commit -m 'Add amazing feature'`)
8. Push to the branch (`git push origin feature/amazing-feature`)
9. Open a Pull Request

## 📄 License

This project is licensed under the MIT License - see the LICENSE file for details.