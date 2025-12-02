# Week 9 Capstone: Production-Ready Task Management Service

## Overview

This capstone project brings together everything learned in the 9-week Go crash course. You'll build a complete, production-ready task management microservice.

## Features

- **REST API**: Full CRUD for tasks with filtering and pagination
- **Background Workers**: Due task notifications and cleanup
- **Database**: PostgreSQL with migrations
- **Production Ready**: Logging, configuration, health checks, graceful shutdown
- **Containerized**: Docker with multi-stage build

## Project Structure

```
capstone/
├── cmd/
│   └── server/
│       └── main.go
├── internal/
│   ├── config/
│   │   └── config.go
│   ├── domain/
│   │   ├── task.go
│   │   └── errors.go
│   ├── repository/
│   │   ├── interface.go
│   │   └── postgres/
│   │       └── task.go
│   ├── service/
│   │   └── task.go
│   ├── handler/
│   │   ├── task.go
│   │   └── health.go
│   ├── middleware/
│   │   ├── logging.go
│   │   ├── recovery.go
│   │   └── requestid.go
│   └── worker/
│       ├── notifier.go
│       └── cleanup.go
├── migrations/
│   ├── 000001_create_tasks.up.sql
│   └── 000001_create_tasks.down.sql
├── Dockerfile
├── docker-compose.yml
├── Makefile
├── go.mod
└── README.md
```

## Getting Started

### Prerequisites

- Go 1.22+
- Docker and Docker Compose
- PostgreSQL (or use Docker)

### Running Locally

```bash
# Start dependencies
docker-compose up -d db

# Run migrations
make migrate-up

# Run the server
make run
```

### Running with Docker

```bash
# Build and start everything
docker-compose up --build

# Or build manually
docker build -t capstone:latest .
```

## API Endpoints

### Tasks

| Method | Endpoint | Description |
|--------|----------|-------------|
| GET | /api/v1/tasks | List tasks (with filtering/pagination) |
| POST | /api/v1/tasks | Create a task |
| GET | /api/v1/tasks/{id} | Get task by ID |
| PUT | /api/v1/tasks/{id} | Update a task |
| DELETE | /api/v1/tasks/{id} | Delete a task |
| PATCH | /api/v1/tasks/{id}/complete | Mark task complete |

### Health

| Method | Endpoint | Description |
|--------|----------|-------------|
| GET | /health | Health check |
| GET | /health/live | Liveness probe |
| GET | /health/ready | Readiness probe |

### Examples

```bash
# Create a task
curl -X POST http://localhost:8080/api/v1/tasks \
  -H "Content-Type: application/json" \
  -d '{
    "title": "Complete capstone project",
    "description": "Build the production-ready service",
    "priority": "high",
    "due_date": "2024-12-31T23:59:59Z"
  }'

# List tasks with filtering
curl "http://localhost:8080/api/v1/tasks?status=pending&priority=high&page=1&page_size=10"

# Get a specific task
curl http://localhost:8080/api/v1/tasks/{id}

# Update a task
curl -X PUT http://localhost:8080/api/v1/tasks/{id} \
  -H "Content-Type: application/json" \
  -d '{
    "title": "Updated title",
    "status": "in_progress"
  }'

# Delete a task
curl -X DELETE http://localhost:8080/api/v1/tasks/{id}
```

## Configuration

Environment variables:

| Variable | Description | Default |
|----------|-------------|---------|
| PORT | Server port | 8080 |
| HOST | Server host | 0.0.0.0 |
| DATABASE_URL | PostgreSQL connection URL | required |
| LOG_LEVEL | Logging level | info |
| LOG_FORMAT | Log format (json/text) | json |
| READ_TIMEOUT | HTTP read timeout | 15s |
| WRITE_TIMEOUT | HTTP write timeout | 15s |
| SHUTDOWN_TIMEOUT | Graceful shutdown timeout | 30s |

## Development

### Makefile Commands

```bash
make build        # Build the binary
make run          # Run locally
make test         # Run tests
make test-race    # Run tests with race detector
make lint         # Run linter
make migrate-up   # Run migrations
make migrate-down # Rollback migrations
make docker-build # Build Docker image
make docker-run   # Run in Docker
```

### Testing

```bash
# Run all tests
go test ./...

# Run with coverage
go test -cover ./...

# Run with race detector
go test -race ./...
```

## Evaluation Criteria

### Functionality (40 points)
- [ ] CRUD operations work correctly (15)
- [ ] Filtering and pagination work (10)
- [ ] Background workers function (10)
- [ ] Graceful shutdown works (5)

### Code Quality (30 points)
- [ ] Clean architecture (10)
- [ ] Error handling (10)
- [ ] Code documentation (5)
- [ ] Consistent style (5)

### Production Readiness (20 points)
- [ ] Structured logging (5)
- [ ] Health checks (5)
- [ ] Configuration management (5)
- [ ] Docker deployment (5)

### Testing (10 points)
- [ ] Unit tests (5)
- [ ] Integration tests (3)
- [ ] Race detector passes (2)

## What You've Learned

By completing this capstone, you've demonstrated mastery of:

1. **Go Fundamentals**: Types, interfaces, error handling
2. **Concurrency**: Goroutines, channels, synchronization
3. **Web Development**: HTTP handlers, middleware, REST APIs
4. **Testing**: Unit tests, benchmarks, mocking
5. **Databases**: SQL, transactions, migrations
6. **Advanced Features**: Generics, reflection, code generation
7. **Production Patterns**: Logging, configuration, deployment

## Congratulations!

You've completed the 9-week Go Mastery Crash Course!

Keep building, keep learning, and welcome to the Go community!

