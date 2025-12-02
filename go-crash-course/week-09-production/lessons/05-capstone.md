# Lesson 5: Capstone Project Overview

## Project: Production-Ready Task Management Service

Build a complete microservice that demonstrates everything you've learned in this course.

---

## Project Requirements

### Core Features

1. **REST API** for task management
   - CRUD operations
   - Filtering and pagination
   - User authentication

2. **Background Workers**
   - Send notification for due tasks
   - Cleanup expired tasks
   - Graceful shutdown

3. **Database Integration**
   - PostgreSQL with migrations
   - Connection pooling
   - Transaction support

4. **Production Features**
   - Structured logging
   - Configuration management
   - Health checks
   - Graceful shutdown
   - Docker deployment

---

## API Specification

```yaml
openapi: 3.0.0
info:
  title: Task Management API
  version: 1.0.0

paths:
  /api/v1/tasks:
    get:
      summary: List tasks
      parameters:
        - name: status
          in: query
          schema:
            type: string
            enum: [pending, in_progress, completed]
        - name: priority
          in: query
          schema:
            type: string
            enum: [low, medium, high]
        - name: page
          in: query
          schema:
            type: integer
            default: 1
        - name: page_size
          in: query
          schema:
            type: integer
            default: 20
      responses:
        200:
          description: List of tasks
    post:
      summary: Create task
      requestBody:
        content:
          application/json:
            schema:
              $ref: '#/components/schemas/CreateTask'
      responses:
        201:
          description: Task created

  /api/v1/tasks/{id}:
    get:
      summary: Get task by ID
    put:
      summary: Update task
    delete:
      summary: Delete task

  /health:
    get:
      summary: Health check
      responses:
        200:
          description: Service healthy
        503:
          description: Service unhealthy

components:
  schemas:
    Task:
      type: object
      properties:
        id:
          type: string
        title:
          type: string
        description:
          type: string
        status:
          type: string
        priority:
          type: string
        due_date:
          type: string
          format: date-time
        created_at:
          type: string
          format: date-time
        updated_at:
          type: string
          format: date-time
```

---

## Project Structure

```
capstone/
├── cmd/
│   └── server/
│       └── main.go           # Application entry point
├── internal/
│   ├── config/
│   │   └── config.go         # Configuration loading
│   ├── domain/
│   │   ├── task.go           # Domain models
│   │   └── errors.go         # Domain errors
│   ├── repository/
│   │   ├── interface.go      # Repository interface
│   │   └── postgres/
│   │       └── task.go       # PostgreSQL implementation
│   ├── service/
│   │   └── task.go           # Business logic
│   ├── handler/
│   │   ├── task.go           # HTTP handlers
│   │   └── health.go         # Health check handler
│   ├── middleware/
│   │   ├── logging.go        # Request logging
│   │   ├── recovery.go       # Panic recovery
│   │   └── auth.go           # Authentication
│   └── worker/
│       ├── notifier.go       # Due task notifier
│       └── cleanup.go        # Expired task cleanup
├── migrations/
│   ├── 000001_create_tasks.up.sql
│   └── 000001_create_tasks.down.sql
├── Dockerfile
├── docker-compose.yml
├── go.mod
├── go.sum
└── README.md
```

---

## Implementation Guide

### 1. Domain Layer

```go
// internal/domain/task.go
package domain

import (
    "context"
    "time"
)

type TaskStatus string

const (
    TaskStatusPending    TaskStatus = "pending"
    TaskStatusInProgress TaskStatus = "in_progress"
    TaskStatusCompleted  TaskStatus = "completed"
)

type TaskPriority string

const (
    TaskPriorityLow    TaskPriority = "low"
    TaskPriorityMedium TaskPriority = "medium"
    TaskPriorityHigh   TaskPriority = "high"
)

type Task struct {
    ID          string       `json:"id"`
    Title       string       `json:"title"`
    Description string       `json:"description,omitempty"`
    Status      TaskStatus   `json:"status"`
    Priority    TaskPriority `json:"priority"`
    DueDate     *time.Time   `json:"due_date,omitempty"`
    CreatedAt   time.Time    `json:"created_at"`
    UpdatedAt   time.Time    `json:"updated_at"`
}

type TaskFilter struct {
    Status    *TaskStatus
    Priority  *TaskPriority
    DueBefore *time.Time
    DueAfter  *time.Time
}

type Pagination struct {
    Page     int
    PageSize int
}

type TaskRepository interface {
    Create(ctx context.Context, task *Task) error
    GetByID(ctx context.Context, id string) (*Task, error)
    List(ctx context.Context, filter TaskFilter, page Pagination) ([]Task, int, error)
    Update(ctx context.Context, task *Task) error
    Delete(ctx context.Context, id string) error
    GetDueTasks(ctx context.Context, before time.Time) ([]Task, error)
}
```

### 2. Service Layer

```go
// internal/service/task.go
package service

import (
    "context"
    "fmt"
    "time"
    
    "capstone/internal/domain"
)

type TaskService struct {
    repo   domain.TaskRepository
    logger *slog.Logger
}

func NewTaskService(repo domain.TaskRepository, logger *slog.Logger) *TaskService {
    return &TaskService{
        repo:   repo,
        logger: logger,
    }
}

func (s *TaskService) Create(ctx context.Context, input CreateTaskInput) (*domain.Task, error) {
    if err := input.Validate(); err != nil {
        return nil, fmt.Errorf("validation: %w", err)
    }
    
    task := &domain.Task{
        ID:          uuid.New().String(),
        Title:       input.Title,
        Description: input.Description,
        Status:      domain.TaskStatusPending,
        Priority:    input.Priority,
        DueDate:     input.DueDate,
        CreatedAt:   time.Now(),
        UpdatedAt:   time.Now(),
    }
    
    if err := s.repo.Create(ctx, task); err != nil {
        return nil, fmt.Errorf("creating task: %w", err)
    }
    
    s.logger.Info("task created", "task_id", task.ID)
    return task, nil
}

// Implement other methods...
```

### 3. Background Workers

```go
// internal/worker/notifier.go
package worker

import (
    "context"
    "log/slog"
    "time"
    
    "capstone/internal/domain"
)

type DueTaskNotifier struct {
    repo     domain.TaskRepository
    logger   *slog.Logger
    interval time.Duration
    done     chan struct{}
}

func NewDueTaskNotifier(repo domain.TaskRepository, logger *slog.Logger, interval time.Duration) *DueTaskNotifier {
    return &DueTaskNotifier{
        repo:     repo,
        logger:   logger,
        interval: interval,
        done:     make(chan struct{}),
    }
}

func (n *DueTaskNotifier) Start(ctx context.Context) {
    ticker := time.NewTicker(n.interval)
    defer ticker.Stop()
    
    n.logger.Info("due task notifier started", "interval", n.interval)
    
    for {
        select {
        case <-ctx.Done():
            n.logger.Info("due task notifier stopping")
            return
        case <-n.done:
            n.logger.Info("due task notifier stopped")
            return
        case <-ticker.C:
            n.checkDueTasks(ctx)
        }
    }
}

func (n *DueTaskNotifier) Stop() {
    close(n.done)
}

func (n *DueTaskNotifier) checkDueTasks(ctx context.Context) {
    deadline := time.Now().Add(24 * time.Hour)
    
    tasks, err := n.repo.GetDueTasks(ctx, deadline)
    if err != nil {
        n.logger.Error("failed to get due tasks", "error", err)
        return
    }
    
    for _, task := range tasks {
        n.logger.Info("task due soon",
            "task_id", task.ID,
            "title", task.Title,
            "due_date", task.DueDate,
        )
        // In real app: send notification
    }
}
```

### 4. Main Entry Point

```go
// cmd/server/main.go
package main

import (
    "context"
    "log/slog"
    "net/http"
    "os"
    "os/signal"
    "syscall"
    "time"
    
    "capstone/internal/config"
    "capstone/internal/handler"
    "capstone/internal/middleware"
    "capstone/internal/repository/postgres"
    "capstone/internal/service"
    "capstone/internal/worker"
)

var (
    Version   = "dev"
    Commit    = "unknown"
    BuildTime = "unknown"
)

func main() {
    // Load configuration
    cfg, err := config.Load()
    if err != nil {
        slog.Error("failed to load config", "error", err)
        os.Exit(1)
    }
    
    // Setup logger
    logger := setupLogger(cfg)
    logger.Info("starting application",
        "version", Version,
        "commit", Commit,
    )
    
    // Setup database
    db, err := setupDatabase(cfg)
    if err != nil {
        logger.Error("failed to setup database", "error", err)
        os.Exit(1)
    }
    defer db.Close()
    
    // Create dependencies
    taskRepo := postgres.NewTaskRepository(db)
    taskService := service.NewTaskService(taskRepo, logger)
    taskHandler := handler.NewTaskHandler(taskService)
    healthHandler := handler.NewHealthHandler(db)
    
    // Setup routes
    mux := http.NewServeMux()
    mux.HandleFunc("GET /health", healthHandler.Check)
    mux.HandleFunc("GET /api/v1/tasks", taskHandler.List)
    mux.HandleFunc("POST /api/v1/tasks", taskHandler.Create)
    mux.HandleFunc("GET /api/v1/tasks/{id}", taskHandler.Get)
    mux.HandleFunc("PUT /api/v1/tasks/{id}", taskHandler.Update)
    mux.HandleFunc("DELETE /api/v1/tasks/{id}", taskHandler.Delete)
    
    // Apply middleware
    handler := middleware.Chain(mux,
        middleware.RequestID,
        middleware.Logging(logger),
        middleware.Recovery(logger),
    )
    
    // Create server
    srv := &http.Server{
        Addr:         cfg.Server.Addr(),
        Handler:      handler,
        ReadTimeout:  cfg.Server.ReadTimeout,
        WriteTimeout: cfg.Server.WriteTimeout,
    }
    
    // Start background workers
    ctx, cancel := context.WithCancel(context.Background())
    notifier := worker.NewDueTaskNotifier(taskRepo, logger, time.Hour)
    go notifier.Start(ctx)
    
    // Start server
    go func() {
        logger.Info("server starting", "addr", srv.Addr)
        if err := srv.ListenAndServe(); err != http.ErrServerClosed {
            logger.Error("server error", "error", err)
        }
    }()
    
    // Wait for shutdown signal
    quit := make(chan os.Signal, 1)
    signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
    <-quit
    
    logger.Info("shutdown signal received")
    
    // Graceful shutdown
    shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), 30*time.Second)
    defer shutdownCancel()
    
    // Stop workers
    cancel()
    notifier.Stop()
    
    // Shutdown server
    if err := srv.Shutdown(shutdownCtx); err != nil {
        logger.Error("server shutdown error", "error", err)
    }
    
    logger.Info("shutdown complete")
}
```

---

## Evaluation Criteria

### Functionality (40%)
- [ ] All CRUD operations work correctly
- [ ] Filtering and pagination work
- [ ] Background workers function properly
- [ ] Graceful shutdown completes in-flight requests

### Code Quality (30%)
- [ ] Clean architecture with clear separation
- [ ] Comprehensive error handling
- [ ] Well-documented code
- [ ] Consistent coding style

### Production Readiness (20%)
- [ ] Structured logging throughout
- [ ] Health checks implemented
- [ ] Configuration externalized
- [ ] Docker deployment works

### Testing (10%)
- [ ] Unit tests for service layer
- [ ] Integration tests for handlers
- [ ] Tests pass with race detector

---

## Submission

1. Complete the implementation
2. Ensure all tests pass
3. Build and run with Docker
4. Document any design decisions in README

---

## Congratulations!

You've completed the 9-week Go crash course. You now have the skills to:

- Write idiomatic Go code
- Build concurrent applications
- Create production-ready web services
- Test and profile Go programs
- Work with databases
- Use advanced features like generics
- Deploy Go applications

**Keep building and learning!**

