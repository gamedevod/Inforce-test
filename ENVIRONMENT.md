# Environment Configuration Guide

This document describes all environment variables used by the User Activity Tracker application and how to configure them for different deployment scenarios.

## Quick Start

### Local Development
```bash
cp .env.development .env
```

### Docker Compose
```bash
cp .env .env
docker-compose up -d
```

### Production
```bash
cp .env.production .env
# Edit .env with your production values
docker-compose -f docker-compose.yml -f docker-compose.prod.yml up -d
```

## Environment Variables Reference

### Server Configuration

| Variable | Description | Default | Required |
|----------|-------------|---------|----------|
| `SERVER_PORT` | Port for the Go API server | `8081` | No |
| `READ_TIMEOUT` | HTTP read timeout in seconds | `10` | No |
| `WRITE_TIMEOUT` | HTTP write timeout in seconds | `10` | No |

### Database Configuration

| Variable | Description | Default | Required |
|----------|-------------|---------|----------|
| `DB_HOST` | Database host | `localhost` | Yes |
| `DB_PORT` | Database port | `5432` | No |
| `DB_NAME` | Database name | `activity_tracker` | Yes |
| `DB_USER` | Database username | `postgres` | Yes |
| `DB_PASSWORD` | Database password | - | Yes |
| `DB_SSL_MODE` | SSL mode (disable, require, verify-ca, verify-full) | `disable` | No |

### Background Jobs

| Variable | Description | Default | Required |
|----------|-------------|---------|----------|
| `AGGREGATION_INTERVAL` | Statistics aggregation interval | `4h` | No |

Supported intervals: `1m`, `5m`, `30m`, `1h`, `4h`, `24h`

### Client Configuration

| Variable | Description | Default | Required |
|----------|-------------|---------|----------|
| `CLIENT_PORT` | React client port | `3000` | No |
| `REACT_APP_API_URL` | API URL for React client | `http://localhost:8081` | Yes |

### Redis Configuration (Optional)

| Variable | Description | Default | Required |
|----------|-------------|---------|----------|
| `REDIS_HOST` | Redis host | `localhost` | No |
| `REDIS_PORT` | Redis port | `6379` | No |

### Application Environment

| Variable | Description | Default | Required |
|----------|-------------|---------|----------|
| `GO_ENV` | Application environment | `development` | No |
| `LOG_LEVEL` | Log level (debug, info, warn, error) | `info` | No |

## Environment Files

### `.env.example`
Template file with all available configuration options and documentation.

### `.env.development`
Pre-configured for local development with:
- Local database connection
- Debug logging enabled
- Frequent aggregation intervals for testing

### `.env.docker`
Pre-configured for Docker Compose with:
- Service names as hostnames
- Production-ready timeouts
- Container networking

### `.env.production`
Template for production deployment with:
- Security-focused defaults
- SSL database connections
- Production logging levels

## Docker Compose Profiles

### Default Profile
Runs API, database, and client services.

```bash
docker-compose up -d
```

### With Cache Profile
Includes Redis cache service.

```bash
docker-compose --profile cache up -d
```

## Security Considerations

### Production Checklist

- [ ] Change all default passwords
- [ ] Enable SSL for database connections (`DB_SSL_MODE=require`)
- [ ] Use strong, unique passwords for all services
- [ ] Restrict database access to application services only
- [ ] Enable HTTPS for client-server communication
- [ ] Set appropriate CORS origins
- [ ] Use secrets management for sensitive values

### Environment Variable Security

- Never commit `.env` files to version control
- Use Docker secrets or Kubernetes secrets in production
- Rotate passwords regularly
- Monitor access to environment configuration

## Troubleshooting

### Common Issues

1. **Database Connection Failed**
   - Check `DB_HOST`, `DB_PORT`, `DB_USER`, `DB_PASSWORD`
   - Ensure database service is running
   - Verify network connectivity

2. **Client Cannot Connect to API**
   - Check `REACT_APP_API_URL` matches API service
   - Verify API service is running and healthy
   - Check CORS configuration

3. **Background Jobs Not Running**
   - Verify `AGGREGATION_INTERVAL` format
   - Check application logs for scheduler errors
   - Ensure database connectivity

### Health Checks

All services include health check endpoints:

- API: `http://localhost:8081/api/v1/health`
- Client: `http://localhost:3000/health`
- Database: Built-in PostgreSQL health check

## Examples

### Local Development Setup
```bash
# Copy development environment
cp .env.development .env

# Start local database
docker run -d --name postgres \
  -e POSTGRES_DB=activity_tracker_dev \
  -e POSTGRES_USER=postgres \
  -e POSTGRES_PASSWORD=postgres \
  -p 5432:5432 postgres:15-alpine

# Run migrations
go run cmd/migrate/main.go

# Start API server
go run cmd/server/main.go

# Start client (in another terminal)
cd client && npm start
```

### Docker Compose Development
```bash
# Use development overrides
cp .env .env
docker-compose up -d

# View logs
docker-compose logs -f api
```

### Production Deployment
```bash
# Configure production environment
cp .env.production .env
nano .env  # Edit with production values

# Deploy with production configuration
docker-compose -f docker-compose.yml -f docker-compose.prod.yml up -d

# Monitor services
docker-compose ps
docker-compose logs -f
```