# Week 7 Project: Task API with Database Persistence

## Overview

Extend the Week 5 Task API with real database persistence using SQLite:
- Replace in-memory store with SQLite
- Implement database migrations
- Add repository pattern
- Include caching layer

## Learning Objectives

1. Use `database/sql` and `sqlx` for database operations
2. Implement proper migrations
3. Apply the repository pattern
4. Add caching for read operations
5. Handle database errors properly

## Project Structure

```
project/
├── go.mod
├── main.go
├── migrations/
│   ├── 000001_create_tasks.up.sql
│   └── 000001_create_tasks.down.sql
├── domain/
│   ├── task.go           # Task entity
│   └── errors.go         # Domain errors
├── repository/
│   ├── interface.go      # Repository interface
│   ├── sqlite/
│   │   └── task.go       # SQLite implementation
│   └── cached/
│       └── task.go       # Cached repository wrapper
├── handlers/
│   └── tasks.go
├── middleware/
│   └── middleware.go
└── db/
    └── db.go             # Database setup
```

## Implementation Guide

### 1. Database Setup (db/db.go)

```go
package db

import (
    "database/sql"
    "embed"
    
    "github.com/golang-migrate/migrate/v4"
    "github.com/golang-migrate/migrate/v4/database/sqlite3"
    "github.com/golang-migrate/migrate/v4/source/iofs"
    _ "github.com/mattn/go-sqlite3"
)

//go:embed migrations/*.sql
var migrationsFS embed.FS

func New(dbPath string) (*sql.DB, error) {
    db, err := sql.Open("sqlite3", dbPath)
    if err != nil {
        return nil, err
    }
    
    // SQLite optimizations
    db.Exec("PRAGMA journal_mode=WAL")
    db.Exec("PRAGMA foreign_keys=ON")
    
    if err := runMigrations(db); err != nil {
        return nil, err
    }
    
    return db, nil
}

func runMigrations(db *sql.DB) error {
    sourceDriver, err := iofs.New(migrationsFS, "migrations")
    if err != nil {
        return err
    }
    
    dbDriver, err := sqlite3.WithInstance(db, &sqlite3.Config{})
    if err != nil {
        return err
    }
    
    m, err := migrate.NewWithInstance("iofs", sourceDriver, "sqlite3", dbDriver)
    if err != nil {
        return err
    }
    
    if err := m.Up(); err != nil && err != migrate.ErrNoChange {
        return err
    }
    
    return nil
}
```

### 2. Migration (migrations/000001_create_tasks.up.sql)

```sql
CREATE TABLE tasks (
    id TEXT PRIMARY KEY,
    title TEXT NOT NULL,
    description TEXT,
    completed INTEGER DEFAULT 0,
    priority TEXT DEFAULT 'medium',
    due_date DATETIME,
    created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
    updated_at DATETIME DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX idx_tasks_completed ON tasks(completed);
CREATE INDEX idx_tasks_priority ON tasks(priority);
CREATE INDEX idx_tasks_due_date ON tasks(due_date);
```

### 3. Domain (domain/task.go)

```go
package domain

import (
    "context"
    "errors"
    "time"
)

var (
    ErrNotFound = errors.New("task not found")
    ErrInvalidID = errors.New("invalid task ID")
)

type Task struct {
    ID          string     `json:"id" db:"id"`
    Title       string     `json:"title" db:"title"`
    Description string     `json:"description,omitempty" db:"description"`
    Completed   bool       `json:"completed" db:"completed"`
    Priority    string     `json:"priority" db:"priority"`
    DueDate     *time.Time `json:"due_date,omitempty" db:"due_date"`
    CreatedAt   time.Time  `json:"created_at" db:"created_at"`
    UpdatedAt   time.Time  `json:"updated_at" db:"updated_at"`
}

type TaskFilter struct {
    Completed *bool
    Priority  string
    DueBefore *time.Time
    DueAfter  *time.Time
}

type TaskRepository interface {
    Create(ctx context.Context, task *Task) error
    FindByID(ctx context.Context, id string) (*Task, error)
    FindAll(ctx context.Context, filter TaskFilter) ([]Task, error)
    Update(ctx context.Context, task *Task) error
    Delete(ctx context.Context, id string) error
}
```

### 4. SQLite Repository (repository/sqlite/task.go)

```go
package sqlite

import (
    "context"
    "database/sql"
    "time"
    
    "taskapi-db/domain"
    "github.com/google/uuid"
)

type TaskRepository struct {
    db *sql.DB
}

func NewTaskRepository(db *sql.DB) *TaskRepository {
    return &TaskRepository{db: db}
}

func (r *TaskRepository) Create(ctx context.Context, task *domain.Task) error {
    task.ID = uuid.New().String()
    task.CreatedAt = time.Now()
    task.UpdatedAt = time.Now()
    
    if task.Priority == "" {
        task.Priority = "medium"
    }
    
    _, err := r.db.ExecContext(ctx, `
        INSERT INTO tasks (id, title, description, completed, priority, due_date, created_at, updated_at)
        VALUES (?, ?, ?, ?, ?, ?, ?, ?)
    `, task.ID, task.Title, task.Description, task.Completed, task.Priority, task.DueDate, task.CreatedAt, task.UpdatedAt)
    
    return err
}

func (r *TaskRepository) FindByID(ctx context.Context, id string) (*domain.Task, error) {
    var task domain.Task
    err := r.db.QueryRowContext(ctx, `
        SELECT id, title, description, completed, priority, due_date, created_at, updated_at
        FROM tasks WHERE id = ?
    `, id).Scan(
        &task.ID, &task.Title, &task.Description, &task.Completed,
        &task.Priority, &task.DueDate, &task.CreatedAt, &task.UpdatedAt,
    )
    
    if err == sql.ErrNoRows {
        return nil, domain.ErrNotFound
    }
    return &task, err
}

func (r *TaskRepository) FindAll(ctx context.Context, filter domain.TaskFilter) ([]domain.Task, error) {
    query := "SELECT id, title, description, completed, priority, due_date, created_at, updated_at FROM tasks WHERE 1=1"
    args := []interface{}{}
    
    if filter.Completed != nil {
        query += " AND completed = ?"
        args = append(args, *filter.Completed)
    }
    if filter.Priority != "" {
        query += " AND priority = ?"
        args = append(args, filter.Priority)
    }
    if filter.DueBefore != nil {
        query += " AND due_date <= ?"
        args = append(args, filter.DueBefore)
    }
    if filter.DueAfter != nil {
        query += " AND due_date >= ?"
        args = append(args, filter.DueAfter)
    }
    
    query += " ORDER BY created_at DESC"
    
    rows, err := r.db.QueryContext(ctx, query, args...)
    if err != nil {
        return nil, err
    }
    defer rows.Close()
    
    var tasks []domain.Task
    for rows.Next() {
        var task domain.Task
        err := rows.Scan(
            &task.ID, &task.Title, &task.Description, &task.Completed,
            &task.Priority, &task.DueDate, &task.CreatedAt, &task.UpdatedAt,
        )
        if err != nil {
            return nil, err
        }
        tasks = append(tasks, task)
    }
    
    return tasks, rows.Err()
}

func (r *TaskRepository) Update(ctx context.Context, task *domain.Task) error {
    task.UpdatedAt = time.Now()
    
    result, err := r.db.ExecContext(ctx, `
        UPDATE tasks 
        SET title = ?, description = ?, completed = ?, priority = ?, due_date = ?, updated_at = ?
        WHERE id = ?
    `, task.Title, task.Description, task.Completed, task.Priority, task.DueDate, task.UpdatedAt, task.ID)
    
    if err != nil {
        return err
    }
    
    rows, _ := result.RowsAffected()
    if rows == 0 {
        return domain.ErrNotFound
    }
    
    return nil
}

func (r *TaskRepository) Delete(ctx context.Context, id string) error {
    result, err := r.db.ExecContext(ctx, "DELETE FROM tasks WHERE id = ?", id)
    if err != nil {
        return err
    }
    
    rows, _ := result.RowsAffected()
    if rows == 0 {
        return domain.ErrNotFound
    }
    
    return nil
}
```

### 5. Cached Repository (repository/cached/task.go)

```go
package cached

import (
    "context"
    "sync"
    "time"
    
    "taskapi-db/domain"
)

type CachedTaskRepository struct {
    repo  domain.TaskRepository
    cache map[string]*cachedTask
    mu    sync.RWMutex
    ttl   time.Duration
}

type cachedTask struct {
    task      *domain.Task
    expiresAt time.Time
}

func NewCachedTaskRepository(repo domain.TaskRepository, ttl time.Duration) *CachedTaskRepository {
    return &CachedTaskRepository{
        repo:  repo,
        cache: make(map[string]*cachedTask),
        ttl:   ttl,
    }
}

func (r *CachedTaskRepository) FindByID(ctx context.Context, id string) (*domain.Task, error) {
    r.mu.RLock()
    if cached, ok := r.cache[id]; ok && time.Now().Before(cached.expiresAt) {
        r.mu.RUnlock()
        return cached.task, nil
    }
    r.mu.RUnlock()
    
    task, err := r.repo.FindByID(ctx, id)
    if err != nil {
        return nil, err
    }
    
    r.mu.Lock()
    r.cache[id] = &cachedTask{task: task, expiresAt: time.Now().Add(r.ttl)}
    r.mu.Unlock()
    
    return task, nil
}

func (r *CachedTaskRepository) Create(ctx context.Context, task *domain.Task) error {
    return r.repo.Create(ctx, task)
}

func (r *CachedTaskRepository) FindAll(ctx context.Context, filter domain.TaskFilter) ([]domain.Task, error) {
    // Don't cache list operations
    return r.repo.FindAll(ctx, filter)
}

func (r *CachedTaskRepository) Update(ctx context.Context, task *domain.Task) error {
    err := r.repo.Update(ctx, task)
    if err == nil {
        r.invalidate(task.ID)
    }
    return err
}

func (r *CachedTaskRepository) Delete(ctx context.Context, id string) error {
    err := r.repo.Delete(ctx, id)
    if err == nil {
        r.invalidate(id)
    }
    return err
}

func (r *CachedTaskRepository) invalidate(id string) {
    r.mu.Lock()
    delete(r.cache, id)
    r.mu.Unlock()
}
```

## Testing

```bash
# Run all tests
go test ./...

# Run with coverage
go test -cover ./...

# Test specific package
go test ./repository/sqlite/...
```

## Running the API

```bash
# Run with default SQLite database
go run main.go

# API endpoints
curl http://localhost:8080/api/tasks
curl -X POST http://localhost:8080/api/tasks -d '{"title":"New Task"}'
```

## Stretch Goals

1. **Connection Pooling**: Add proper pool configuration
2. **Query Logging**: Log slow queries
3. **Metrics**: Add database operation metrics
4. **Read Replicas**: Implement read/write splitting
5. **Full-text Search**: Add SQLite FTS5 for task search

## Submission Checklist

- [ ] Database migrations work correctly
- [ ] All CRUD operations work
- [ ] Repository pattern properly implemented
- [ ] Caching improves read performance
- [ ] Proper error handling for all cases
- [ ] No SQL injection vulnerabilities
- [ ] Tests pass with good coverage

