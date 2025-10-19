# Activity Tracker - Monitoring and Observability

This document describes the monitoring and observability setup for the Activity Tracker service using Prometheus and Grafana.

## Overview

The monitoring stack includes:
- **Prometheus**: Metrics collection and storage
- **Grafana**: Visualization and alerting dashboards
- **Alert Rules**: Automated alerting for critical service failures

## Quick Start

### Starting the Monitoring Stack

To start the monitoring services along with the main application:

```bash
# Start all services including monitoring
docker-compose --profile monitoring up -d

# Or start only monitoring services
docker-compose --profile monitoring up -d prometheus grafana
```

### Accessing the Dashboards

- **Grafana**: http://localhost:3001
  - Username: `admin`
  - Password: `admin123` (configurable via `GRAFANA_ADMIN_PASSWORD`)
- **Prometheus**: http://localhost:9090

## Dashboards

### 1. Service Overview Dashboard
**URL**: `/d/activity-tracker-overview`

Key metrics:
- Service uptime and health status
- Request rate and response times
- Success rate and error rates
- Basic performance indicators

### 2. Performance Monitoring Dashboard
**URL**: `/d/activity-tracker-performance`

Detailed metrics:
- Memory and CPU usage
- Database connection pool status
- Database query performance
- Background job execution status

### 3. Business Metrics Dashboard
**URL**: `/d/activity-tracker-business`

Business-focused metrics:
- Events created per day
- Active user count
- Event processing rates by action type
- Top active users

## Alerting

### Critical Alerts

1. **API Service Down**
   - Triggers when the API service is unreachable for more than 1 minute
   - Severity: Critical

2. **Database Connection Failure**
   - Triggers when database connections fail
   - Severity: Critical

3. **Aggregation Job Stuck**
   - Triggers when background jobs haven't run successfully for more than 4 hours
   - Severity: Critical

### Warning Alerts

1. **High Error Rate**
   - Triggers when 5xx error rate exceeds 10% for 2 minutes
   - Severity: Warning

2. **High Response Time**
   - Triggers when 95th percentile response time exceeds 1 second for 5 minutes
   - Severity: Warning

3. **High Resource Usage**
   - Memory usage > 500MB or CPU usage > 80% for 5 minutes
   - Severity: Warning

## Metrics Reference

### HTTP Metrics
- `http_requests_total`: Total number of HTTP requests
- `http_request_duration_seconds`: HTTP request duration histogram

### Database Metrics
- `db_connections_active`: Number of active database connections
- `db_connections_max`: Maximum number of database connections
- `db_query_duration_seconds`: Database query duration histogram
- `db_connections_failed_total`: Total number of failed database connections

### Business Metrics
- `events_created_total`: Total number of events created
- `aggregation_job_last_success_timestamp`: Timestamp of last successful aggregation job
- `aggregation_job_failures_total`: Total number of aggregation job failures
- `aggregation_job_processed_events_total`: Total number of events processed by aggregation jobs

### System Metrics
- `process_resident_memory_bytes`: Process memory usage
- `process_cpu_seconds_total`: Process CPU usage
- `up`: Service availability (1 = up, 0 = down)

## Configuration

### Environment Variables

```bash
# Monitoring ports
PROMETHEUS_PORT=9090
GRAFANA_PORT=3001

# Grafana authentication
GRAFANA_ADMIN_USER=admin
GRAFANA_ADMIN_PASSWORD=admin123
```

### Prometheus Configuration

The Prometheus configuration is located at `monitoring/prometheus.yml` and includes:
- Scrape targets for the API service
- Alert rules for critical service failures
- Retention settings (200 hours)

### Grafana Provisioning

Grafana is automatically configured with:
- Prometheus as the default data source
- Pre-built dashboards for service monitoring
- Dashboard provisioning from `monitoring/grafana/dashboards/`

## Customization

### Adding New Metrics

1. Implement metrics in the Go application using the Prometheus client library
2. Update the Prometheus scrape configuration if needed
3. Create or update Grafana dashboards to visualize new metrics

### Adding New Alerts

1. Edit `monitoring/alert_rules.yml`
2. Add new alert rules following the existing pattern
3. Restart Prometheus to reload the configuration

### Custom Dashboards

1. Create new dashboard JSON files in `monitoring/grafana/dashboards/`
2. Restart Grafana to load the new dashboards
3. Alternatively, create dashboards through the Grafana UI

## Troubleshooting

### Common Issues

1. **Metrics not appearing**
   - Verify the API service is exposing metrics on `/metrics` endpoint
   - Check Prometheus targets page: http://localhost:9090/targets

2. **Grafana dashboards empty**
   - Ensure Prometheus is running and accessible
   - Check Grafana data source configuration
   - Verify dashboard queries match available metrics

3. **Alerts not firing**
   - Check alert rules syntax in Prometheus
   - Verify alert conditions are met
   - Check Prometheus alerts page: http://localhost:9090/alerts

### Logs

View service logs:
```bash
# Prometheus logs
docker-compose logs prometheus

# Grafana logs
docker-compose logs grafana
```

## Production Considerations

1. **Security**
   - Change default Grafana admin password
   - Configure proper authentication and authorization
   - Use HTTPS for external access

2. **Data Retention**
   - Configure appropriate retention policies for metrics
   - Set up backup strategies for Grafana dashboards

3. **Scalability**
   - Consider Prometheus federation for multiple instances
   - Use external storage for long-term metrics retention

4. **Alerting**
   - Configure external alerting channels (email, Slack, PagerDuty)
   - Set up alert routing and escalation policies