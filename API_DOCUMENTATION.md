# API Documentation

This document provides comprehensive API documentation for the User Activity Tracker REST API, including endpoint specifications, request/response examples, and error handling.

## Table of Contents

- [Base URL](#base-url)
- [Authentication](#authentication)
- [Content Type](#content-type)
- [Error Handling](#error-handling)
- [Rate Limiting](#rate-limiting)
- [API Endpoints](#api-endpoints)
  - [Health Check](#health-check)
  - [Events](#events)
  - [Statistics](#statistics)
- [Data Models](#data-models)
- [OpenAPI Specification](#openapi-specification)

## Base URL

```
Development: http://localhost:8081
Production:  https://your-domain.com
```

## Authentication

Currently, the API does not require authentication. All endpoints are publicly accessible.

> **Note**: In a production environment, you should implement proper authentication and authorization mechanisms.

## Content Type

All API requests and responses use JSON format:

```
Content-Type: application/json
```

## Error Handling

The API returns standardized error responses with appropriate HTTP status codes.

### Error Response Format

```json
{
  "error": "Human-readable error message",
  "code": "MACHINE_READABLE_ERROR_CODE",
  "details": {
    "field": "field_name",
    "additional_info": "value"
  }
}
```

### HTTP Status Codes

| Status Code | Description |
|-------------|-------------|
| 200 | OK - Request successful |
| 201 | Created - Resource created successfully |
| 400 | Bad Request - Invalid request data |
| 404 | Not Found - Resource not found |
| 405 | Method Not Allowed - HTTP method not supported |
| 500 | Internal Server Error - Server-side error |

### Common Error Codes

| Error Code | HTTP Status | Description |
|------------|-------------|-------------|
| `INVALID_JSON` | 400 | Request body contains invalid JSON |
| `VALIDATION_ERROR` | 400 | Required fields missing or invalid |
| `INVALID_PARAMETERS` | 400 | Invalid query parameters |
| `INVALID_ID` | 400 | Invalid resource ID format |
| `EVENT_NOT_FOUND` | 404 | Requested event does not exist |
| `INTERNAL_ERROR` | 500 | Server-side processing error |

## Rate Limiting

Currently, no rate limiting is implemented. In production, consider implementing rate limiting to prevent abuse.

## API Endpoints

### Health Check

#### Get Service Health

Check the health status of the API service.

**Endpoint:** `GET /api/v1/health`

**Response:**

```json
{
  "status": "healthy",
  "timestamp": "2024-01-15T10:30:00Z",
  "service": "user-activity-tracker",
  "version": "1.0.0"
}
```

**Example:**

```bash
curl -X GET http://localhost:8081/api/v1/health
```

---

### Events

#### Create Event

Create a new user activity event.

**Endpoint:** `POST /api/v1/events`

**Request Body:**

```json
{
  "user_id": 123,
  "action": "login",
  "metadata": {
    "ip_address": "192.168.1.1",
    "user_agent": "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36",
    "session_id": "abc123def456"
  },
  "timestamp": "2024-01-15T10:30:00Z"
}
```

**Request Fields:**

| Field | Type | Required | Description |
|-------|------|----------|-------------|
| `user_id` | integer | Yes | Unique identifier for the user |
| `action` | string | Yes | Action performed by the user |
| `metadata` | object | No | Additional event metadata |
| `timestamp` | string | Yes | Event timestamp in RFC3339 format |

**Response (201 Created):**

```json
{
  "id": 456,
  "message": "Event created successfully"
}
```

**Example:**

```bash
curl -X POST http://localhost:8081/api/v1/events \
  -H "Content-Type: application/json" \
  -d '{
    "user_id": 123,
    "action": "login",
    "metadata": {
      "ip_address": "192.168.1.1",
      "user_agent": "Mozilla/5.0..."
    },
    "timestamp": "2024-01-15T10:30:00Z"
  }'
```

**Error Examples:**

```json
// Missing required field
{
  "error": "invalid user ID",
  "code": "VALIDATION_ERROR",
  "details": {
    "field": "user_id"
  }
}

// Invalid JSON
{
  "error": "invalid character '}' looking for beginning of object key string",
  "code": "INVALID_JSON"
}
```

#### Get Events

Retrieve activity events with optional filtering and pagination.

**Endpoint:** `GET /api/v1/events`

**Query Parameters:**

| Parameter | Type | Required | Description |
|-----------|------|----------|-------------|
| `user_id` | integer | No | Filter events by user ID |
| `from` | string | No | Start date in RFC3339 format |
| `to` | string | No | End date in RFC3339 format |
| `limit` | integer | No | Maximum number of events to return |
| `offset` | integer | No | Number of events to skip (pagination) |

**Response (200 OK):**

```json
{
  "events": [
    {
      "id": 456,
      "user_id": 123,
      "action": "login",
      "metadata": {
        "ip_address": "192.168.1.1",
        "user_agent": "Mozilla/5.0..."
      },
      "timestamp": "2024-01-15T10:30:00Z",
      "created_at": "2024-01-15T10:30:01Z"
    },
    {
      "id": 457,
      "user_id": 123,
      "action": "page_view",
      "metadata": {
        "page": "/dashboard",
        "referrer": "/login"
      },
      "timestamp": "2024-01-15T10:31:00Z",
      "created_at": "2024-01-15T10:31:01Z"
    }
  ],
  "count": 2
}
```

**Examples:**

```bash
# Get all events
curl -X GET http://localhost:8081/api/v1/events

# Get events for specific user
curl -X GET "http://localhost:8081/api/v1/events?user_id=123"

# Get events with date range
curl -X GET "http://localhost:8081/api/v1/events?from=2024-01-15T00:00:00Z&to=2024-01-15T23:59:59Z"

# Get events with pagination
curl -X GET "http://localhost:8081/api/v1/events?limit=10&offset=20"

# Combined filters
curl -X GET "http://localhost:8081/api/v1/events?user_id=123&from=2024-01-15T00:00:00Z&limit=50"
```

#### Get Event by ID

Retrieve a specific event by its ID.

**Endpoint:** `GET /api/v1/events/{id}`

**Path Parameters:**

| Parameter | Type | Required | Description |
|-----------|------|----------|-------------|
| `id` | integer | Yes | Event ID |

**Response (200 OK):**

```json
{
  "id": 456,
  "user_id": 123,
  "action": "login",
  "metadata": {
    "ip_address": "192.168.1.1",
    "user_agent": "Mozilla/5.0..."
  },
  "timestamp": "2024-01-15T10:30:00Z",
  "created_at": "2024-01-15T10:30:01Z"
}
```

**Example:**

```bash
curl -X GET http://localhost:8081/api/v1/events/456
```

**Error Example:**

```json
// Event not found
{
  "error": "event not found",
  "code": "EVENT_NOT_FOUND"
}
```

---

### Statistics

#### Get Statistics

Retrieve aggregated user activity statistics.

**Endpoint:** `GET /api/v1/stats`

**Query Parameters:**

| Parameter | Type | Required | Description |
|-----------|------|----------|-------------|
| `user_id` | integer | No | Filter statistics by user ID |
| `period` | string | No | Statistics period: `4h`, `daily`, `weekly` (default: `4h`) |
| `start` | string | No | Start time in RFC3339 format (default: 24 hours ago) |
| `end` | string | No | End time in RFC3339 format (default: now) |

**Response (200 OK):**

```json
{
  "statistics": [
    {
      "id": 789,
      "user_id": 123,
      "period": "4h",
      "event_count": 25,
      "start_time": "2024-01-15T08:00:00Z",
      "end_time": "2024-01-15T12:00:00Z",
      "created_at": "2024-01-15T12:00:01Z"
    },
    {
      "id": 790,
      "user_id": 123,
      "period": "4h",
      "event_count": 18,
      "start_time": "2024-01-15T12:00:00Z",
      "end_time": "2024-01-15T16:00:00Z",
      "created_at": "2024-01-15T16:00:01Z"
    }
  ],
  "count": 2
}
```

**Examples:**

```bash
# Get all statistics (default 4h period, last 24 hours)
curl -X GET http://localhost:8081/api/v1/stats

# Get statistics for specific user
curl -X GET "http://localhost:8081/api/v1/stats?user_id=123"

# Get daily statistics
curl -X GET "http://localhost:8081/api/v1/stats?period=daily"

# Get statistics for specific time range
curl -X GET "http://localhost:8081/api/v1/stats?start=2024-01-15T00:00:00Z&end=2024-01-15T23:59:59Z"

# Combined filters
curl -X GET "http://localhost:8081/api/v1/stats?user_id=123&period=daily&start=2024-01-01T00:00:00Z"
```

## Data Models

### ActivityEvent

Represents a user activity event.

```json
{
  "id": 456,
  "user_id": 123,
  "action": "login",
  "metadata": {
    "ip_address": "192.168.1.1",
    "user_agent": "Mozilla/5.0...",
    "session_id": "abc123def456"
  },
  "timestamp": "2024-01-15T10:30:00Z",
  "created_at": "2024-01-15T10:30:01Z"
}
```

**Fields:**

| Field | Type | Description |
|-------|------|-------------|
| `id` | integer | Unique event identifier (auto-generated) |
| `user_id` | integer | User identifier |
| `action` | string | Action performed (e.g., "login", "logout", "page_view") |
| `metadata` | object | Additional event data (flexible JSON object) |
| `timestamp` | string | When the event occurred (RFC3339 format) |
| `created_at` | string | When the event was stored (RFC3339 format) |

### UserStatistics

Represents aggregated user activity statistics.

```json
{
  "id": 789,
  "user_id": 123,
  "period": "4h",
  "event_count": 25,
  "start_time": "2024-01-15T08:00:00Z",
  "end_time": "2024-01-15T12:00:00Z",
  "created_at": "2024-01-15T12:00:01Z"
}
```

**Fields:**

| Field | Type | Description |
|-------|------|-------------|
| `id` | integer | Unique statistics record identifier |
| `user_id` | integer | User identifier |
| `period` | string | Aggregation period ("4h", "daily", "weekly") |
| `event_count` | integer | Number of events in the period |
| `start_time` | string | Period start time (RFC3339 format) |
| `end_time` | string | Period end time (RFC3339 format) |
| `created_at` | string | When the statistics were calculated (RFC3339 format) |

### ErrorResponse

Represents an API error response.

```json
{
  "error": "Human-readable error message",
  "code": "MACHINE_READABLE_ERROR_CODE",
  "details": {
    "field": "field_name",
    "additional_info": "value"
  }
}
```

**Fields:**

| Field | Type | Description |
|-------|------|-------------|
| `error` | string | Human-readable error description |
| `code` | string | Machine-readable error code |
| `details` | object | Additional error context (optional) |

## OpenAPI Specification

Below is the complete OpenAPI 3.0 specification for the User Activity Tracker API:

```yaml
openapi: 3.0.3
info:
  title: User Activity Tracker API
  description: REST API for recording user activity events and generating statistics
  version: 1.0.0
  contact:
    name: API Support
    email: support@example.com
  license:
    name: MIT
    url: https://opensource.org/licenses/MIT

servers:
  - url: http://localhost:8081
    description: Development server
  - url: https://api.your-domain.com
    description: Production server

paths:
  /api/v1/health:
    get:
      summary: Health Check
      description: Check the health status of the API service
      operationId: healthCheck
      tags:
        - Health
      responses:
        '200':
          description: Service is healthy
          content:
            application/json:
              schema:
                $ref: '#/components/schemas/HealthResponse'

  /api/v1/events:
    post:
      summary: Create Event
      description: Create a new user activity event
      operationId: createEvent
      tags:
        - Events
      requestBody:
        required: true
        content:
          application/json:
            schema:
              $ref: '#/components/schemas/CreateEventRequest'
            examples:
              login:
                summary: User login event
                value:
                  user_id: 123
                  action: "login"
                  metadata:
                    ip_address: "192.168.1.1"
                    user_agent: "Mozilla/5.0..."
                  timestamp: "2024-01-15T10:30:00Z"
              page_view:
                summary: Page view event
                value:
                  user_id: 456
                  action: "page_view"
                  metadata:
                    page: "/dashboard"
                    referrer: "/login"
                  timestamp: "2024-01-15T10:31:00Z"
      responses:
        '201':
          description: Event created successfully
          content:
            application/json:
              schema:
                $ref: '#/components/schemas/CreateEventResponse'
        '400':
          description: Invalid request data
          content:
            application/json:
              schema:
                $ref: '#/components/schemas/ErrorResponse'
        '500':
          description: Internal server error
          content:
            application/json:
              schema:
                $ref: '#/components/schemas/ErrorResponse'

    get:
      summary: Get Events
      description: Retrieve activity events with optional filtering and pagination
      operationId: getEvents
      tags:
        - Events
      parameters:
        - name: user_id
          in: query
          description: Filter events by user ID
          required: false
          schema:
            type: integer
            format: int64
            example: 123
        - name: from
          in: query
          description: Start date in RFC3339 format
          required: false
          schema:
            type: string
            format: date-time
            example: "2024-01-15T00:00:00Z"
        - name: to
          in: query
          description: End date in RFC3339 format
          required: false
          schema:
            type: string
            format: date-time
            example: "2024-01-15T23:59:59Z"
        - name: limit
          in: query
          description: Maximum number of events to return
          required: false
          schema:
            type: integer
            minimum: 1
            maximum: 1000
            example: 50
        - name: offset
          in: query
          description: Number of events to skip for pagination
          required: false
          schema:
            type: integer
            minimum: 0
            example: 0
      responses:
        '200':
          description: Events retrieved successfully
          content:
            application/json:
              schema:
                $ref: '#/components/schemas/GetEventsResponse'
        '400':
          description: Invalid query parameters
          content:
            application/json:
              schema:
                $ref: '#/components/schemas/ErrorResponse'
        '500':
          description: Internal server error
          content:
            application/json:
              schema:
                $ref: '#/components/schemas/ErrorResponse'

  /api/v1/events/{id}:
    get:
      summary: Get Event by ID
      description: Retrieve a specific event by its ID
      operationId: getEventById
      tags:
        - Events
      parameters:
        - name: id
          in: path
          description: Event ID
          required: true
          schema:
            type: integer
            format: int64
            example: 456
      responses:
        '200':
          description: Event retrieved successfully
          content:
            application/json:
              schema:
                $ref: '#/components/schemas/ActivityEvent'
        '400':
          description: Invalid event ID
          content:
            application/json:
              schema:
                $ref: '#/components/schemas/ErrorResponse'
        '404':
          description: Event not found
          content:
            application/json:
              schema:
                $ref: '#/components/schemas/ErrorResponse'
        '500':
          description: Internal server error
          content:
            application/json:
              schema:
                $ref: '#/components/schemas/ErrorResponse'

  /api/v1/stats:
    get:
      summary: Get Statistics
      description: Retrieve aggregated user activity statistics
      operationId: getStatistics
      tags:
        - Statistics
      parameters:
        - name: user_id
          in: query
          description: Filter statistics by user ID
          required: false
          schema:
            type: integer
            format: int64
            example: 123
        - name: period
          in: query
          description: Statistics period
          required: false
          schema:
            type: string
            enum: ["4h", "daily", "weekly"]
            default: "4h"
            example: "4h"
        - name: start
          in: query
          description: Start time in RFC3339 format
          required: false
          schema:
            type: string
            format: date-time
            example: "2024-01-15T00:00:00Z"
        - name: end
          in: query
          description: End time in RFC3339 format
          required: false
          schema:
            type: string
            format: date-time
            example: "2024-01-15T23:59:59Z"
      responses:
        '200':
          description: Statistics retrieved successfully
          content:
            application/json:
              schema:
                $ref: '#/components/schemas/GetStatisticsResponse'
        '400':
          description: Invalid query parameters
          content:
            application/json:
              schema:
                $ref: '#/components/schemas/ErrorResponse'
        '500':
          description: Internal server error
          content:
            application/json:
              schema:
                $ref: '#/components/schemas/ErrorResponse'

components:
  schemas:
    HealthResponse:
      type: object
      properties:
        status:
          type: string
          example: "healthy"
        timestamp:
          type: string
          format: date-time
          example: "2024-01-15T10:30:00Z"
        service:
          type: string
          example: "user-activity-tracker"
        version:
          type: string
          example: "1.0.0"
      required:
        - status
        - timestamp
        - service
        - version

    CreateEventRequest:
      type: object
      properties:
        user_id:
          type: integer
          format: int64
          description: User identifier
          example: 123
        action:
          type: string
          description: Action performed by the user
          example: "login"
        metadata:
          type: object
          description: Additional event metadata
          additionalProperties: true
          example:
            ip_address: "192.168.1.1"
            user_agent: "Mozilla/5.0..."
        timestamp:
          type: string
          format: date-time
          description: Event timestamp in RFC3339 format
          example: "2024-01-15T10:30:00Z"
      required:
        - user_id
        - action
        - timestamp

    CreateEventResponse:
      type: object
      properties:
        id:
          type: integer
          format: int64
          description: Created event ID
          example: 456
        message:
          type: string
          description: Success message
          example: "Event created successfully"
      required:
        - id
        - message

    ActivityEvent:
      type: object
      properties:
        id:
          type: integer
          format: int64
          description: Unique event identifier
          example: 456
        user_id:
          type: integer
          format: int64
          description: User identifier
          example: 123
        action:
          type: string
          description: Action performed
          example: "login"
        metadata:
          type: object
          description: Additional event data
          additionalProperties: true
          example:
            ip_address: "192.168.1.1"
            user_agent: "Mozilla/5.0..."
        timestamp:
          type: string
          format: date-time
          description: When the event occurred
          example: "2024-01-15T10:30:00Z"
        created_at:
          type: string
          format: date-time
          description: When the event was stored
          example: "2024-01-15T10:30:01Z"
      required:
        - id
        - user_id
        - action
        - timestamp
        - created_at

    GetEventsResponse:
      type: object
      properties:
        events:
          type: array
          items:
            $ref: '#/components/schemas/ActivityEvent'
        count:
          type: integer
          description: Number of events returned
          example: 2
      required:
        - events
        - count

    UserStatistics:
      type: object
      properties:
        id:
          type: integer
          format: int64
          description: Unique statistics record identifier
          example: 789
        user_id:
          type: integer
          format: int64
          description: User identifier
          example: 123
        period:
          type: string
          description: Aggregation period
          enum: ["4h", "daily", "weekly"]
          example: "4h"
        event_count:
          type: integer
          format: int64
          description: Number of events in the period
          example: 25
        start_time:
          type: string
          format: date-time
          description: Period start time
          example: "2024-01-15T08:00:00Z"
        end_time:
          type: string
          format: date-time
          description: Period end time
          example: "2024-01-15T12:00:00Z"
        created_at:
          type: string
          format: date-time
          description: When the statistics were calculated
          example: "2024-01-15T12:00:01Z"
      required:
        - id
        - user_id
        - period
        - event_count
        - start_time
        - end_time
        - created_at

    GetStatisticsResponse:
      type: object
      properties:
        statistics:
          type: array
          items:
            $ref: '#/components/schemas/UserStatistics'
        count:
          type: integer
          description: Number of statistics records returned
          example: 2
      required:
        - statistics
        - count

    ErrorResponse:
      type: object
      properties:
        error:
          type: string
          description: Human-readable error message
          example: "invalid user ID"
        code:
          type: string
          description: Machine-readable error code
          example: "VALIDATION_ERROR"
        details:
          type: object
          description: Additional error context
          additionalProperties:
            type: string
          example:
            field: "user_id"
      required:
        - error
        - code

tags:
  - name: Health
    description: Health check operations
  - name: Events
    description: User activity event operations
  - name: Statistics
    description: Activity statistics operations
```

## Usage Examples

### Complete Workflow Example

Here's a complete example demonstrating the typical API usage workflow:

```bash
#!/bin/bash

# 1. Check API health
echo "Checking API health..."
curl -X GET http://localhost:8081/api/v1/health

# 2. Create some events
echo -e "\n\nCreating events..."

# User login
curl -X POST http://localhost:8081/api/v1/events \
  -H "Content-Type: application/json" \
  -d '{
    "user_id": 123,
    "action": "login",
    "metadata": {
      "ip_address": "192.168.1.1",
      "user_agent": "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36"
    },
    "timestamp": "2024-01-15T10:30:00Z"
  }'

# Page view
curl -X POST http://localhost:8081/api/v1/events \
  -H "Content-Type: application/json" \
  -d '{
    "user_id": 123,
    "action": "page_view",
    "metadata": {
      "page": "/dashboard",
      "referrer": "/login"
    },
    "timestamp": "2024-01-15T10:31:00Z"
  }'

# User logout
curl -X POST http://localhost:8081/api/v1/events \
  -H "Content-Type: application/json" \
  -d '{
    "user_id": 123,
    "action": "logout",
    "metadata": {
      "session_duration": 300
    },
    "timestamp": "2024-01-15T10:35:00Z"
  }'

# 3. Retrieve events
echo -e "\n\nRetrieving events for user 123..."
curl -X GET "http://localhost:8081/api/v1/events?user_id=123"

# 4. Get statistics
echo -e "\n\nRetrieving statistics..."
curl -X GET "http://localhost:8081/api/v1/stats?user_id=123&period=4h"
```

### Python Client Example

```python
import requests
import json
from datetime import datetime, timezone

class ActivityTrackerClient:
    def __init__(self, base_url="http://localhost:8081"):
        self.base_url = base_url
        self.session = requests.Session()
        self.session.headers.update({"Content-Type": "application/json"})
    
    def health_check(self):
        """Check API health"""
        response = self.session.get(f"{self.base_url}/api/v1/health")
        return response.json()
    
    def create_event(self, user_id, action, metadata=None, timestamp=None):
        """Create a new activity event"""
        if timestamp is None:
            timestamp = datetime.now(timezone.utc).isoformat()
        
        data = {
            "user_id": user_id,
            "action": action,
            "metadata": metadata or {},
            "timestamp": timestamp
        }
        
        response = self.session.post(f"{self.base_url}/api/v1/events", json=data)
        response.raise_for_status()
        return response.json()
    
    def get_events(self, user_id=None, from_time=None, to_time=None, limit=None, offset=None):
        """Retrieve events with optional filtering"""
        params = {}
        if user_id:
            params["user_id"] = user_id
        if from_time:
            params["from"] = from_time
        if to_time:
            params["to"] = to_time
        if limit:
            params["limit"] = limit
        if offset:
            params["offset"] = offset
        
        response = self.session.get(f"{self.base_url}/api/v1/events", params=params)
        response.raise_for_status()
        return response.json()
    
    def get_event_by_id(self, event_id):
        """Retrieve a specific event by ID"""
        response = self.session.get(f"{self.base_url}/api/v1/events/{event_id}")
        response.raise_for_status()
        return response.json()
    
    def get_statistics(self, user_id=None, period="4h", start=None, end=None):
        """Retrieve activity statistics"""
        params = {"period": period}
        if user_id:
            params["user_id"] = user_id
        if start:
            params["start"] = start
        if end:
            params["end"] = end
        
        response = self.session.get(f"{self.base_url}/api/v1/stats", params=params)
        response.raise_for_status()
        return response.json()

# Usage example
if __name__ == "__main__":
    client = ActivityTrackerClient()
    
    # Check health
    health = client.health_check()
    print(f"API Status: {health['status']}")
    
    # Create events
    event1 = client.create_event(
        user_id=123,
        action="login",
        metadata={"ip_address": "192.168.1.1"}
    )
    print(f"Created event: {event1['id']}")
    
    # Get events
    events = client.get_events(user_id=123)
    print(f"Found {events['count']} events")
    
    # Get statistics
    stats = client.get_statistics(user_id=123)
    print(f"Found {stats['count']} statistics records")
```

This comprehensive API documentation provides all the information needed to integrate with the User Activity Tracker API, including detailed endpoint specifications, request/response examples, error handling, and complete OpenAPI specification.