# Week 6 Project: Adding Tests to the Task API

## Overview

This project builds on Week 5's Task API by adding comprehensive testing:
- Unit tests for all handlers
- Integration tests for the full API
- Benchmarks for critical paths
- Test coverage reporting

## Objectives

1. Achieve >80% test coverage
2. Write table-driven tests
3. Use mocks for dependencies
4. Add benchmarks for handler performance
5. Set up test fixtures

## Project Structure

```
project/
├── go.mod
├── main.go
├── handlers/
│   ├── tasks.go
│   └── tasks_test.go      # Handler unit tests
├── store/
│   ├── store.go
│   ├── store_test.go      # Store unit tests
│   └── mock_store.go      # Mock implementation
├── middleware/
│   ├── middleware.go
│   └── middleware_test.go
├── integration/
│   └── api_test.go        # Full API tests
└── testutil/
    └── helpers.go         # Test utilities
```

## Getting Started

### Run Tests

```bash
# Run all tests
go test ./...

# Run with verbose output
go test -v ./...

# Run with coverage
go test -cover ./...

# Generate coverage report
go test -coverprofile=coverage.out ./...
go tool cover -html=coverage.out

# Run benchmarks
go test -bench=. ./...

# Run with race detector
go test -race ./...
```

## Implementation Guide

### 1. Store Tests (store/store_test.go)

```go
package store

import (
    "testing"
)

func TestMemoryStore_Create(t *testing.T) {
    store := NewMemoryStore()
    
    task := Task{
        Title:       "Test Task",
        Description: "Test Description",
        Priority:    "high",
    }
    
    created, err := store.Create(task)
    if err != nil {
        t.Fatalf("unexpected error: %v", err)
    }
    
    if created.ID == "" {
        t.Error("expected ID to be set")
    }
    if created.Title != task.Title {
        t.Errorf("title = %q; want %q", created.Title, task.Title)
    }
    if created.CreatedAt.IsZero() {
        t.Error("expected CreatedAt to be set")
    }
}

func TestMemoryStore_Get(t *testing.T) {
    store := NewMemoryStore()
    
    // Create a task
    task, _ := store.Create(Task{Title: "Test"})
    
    tests := []struct {
        name    string
        id      string
        wantErr error
    }{
        {"existing task", task.ID, nil},
        {"non-existent task", "invalid-id", ErrNotFound},
    }
    
    for _, tt := range tests {
        t.Run(tt.name, func(t *testing.T) {
            _, err := store.Get(tt.id)
            if err != tt.wantErr {
                t.Errorf("error = %v; want %v", err, tt.wantErr)
            }
        })
    }
}

// Add tests for List, Update, Delete...
```

### 2. Mock Store (store/mock_store.go)

```go
package store

type MockStore struct {
    tasks      map[string]Task
    CreateFunc func(Task) (Task, error)
    GetFunc    func(string) (Task, error)
    ListFunc   func() ([]Task, error)
    UpdateFunc func(string, Task) (Task, error)
    DeleteFunc func(string) error
}

func NewMockStore() *MockStore {
    return &MockStore{
        tasks: make(map[string]Task),
    }
}

func (m *MockStore) Create(task Task) (Task, error) {
    if m.CreateFunc != nil {
        return m.CreateFunc(task)
    }
    task.ID = "mock-id"
    m.tasks[task.ID] = task
    return task, nil
}

func (m *MockStore) Get(id string) (Task, error) {
    if m.GetFunc != nil {
        return m.GetFunc(id)
    }
    task, ok := m.tasks[id]
    if !ok {
        return Task{}, ErrNotFound
    }
    return task, nil
}

// Implement other methods...
```

### 3. Handler Tests (handlers/tasks_test.go)

```go
package handlers

import (
    "bytes"
    "encoding/json"
    "net/http"
    "net/http/httptest"
    "testing"
    
    "taskapi-tested/store"
)

func TestTaskHandler_Create(t *testing.T) {
    mockStore := store.NewMockStore()
    handler := NewTaskHandler(mockStore)
    
    tests := []struct {
        name       string
        body       string
        wantStatus int
    }{
        {
            name:       "valid task",
            body:       `{"title": "Test Task", "priority": "high"}`,
            wantStatus: http.StatusCreated,
        },
        {
            name:       "missing title",
            body:       `{"priority": "high"}`,
            wantStatus: http.StatusBadRequest,
        },
        {
            name:       "invalid json",
            body:       `{invalid}`,
            wantStatus: http.StatusBadRequest,
        },
    }
    
    for _, tt := range tests {
        t.Run(tt.name, func(t *testing.T) {
            req := httptest.NewRequest("POST", "/api/tasks", bytes.NewBufferString(tt.body))
            req.Header.Set("Content-Type", "application/json")
            
            rr := httptest.NewRecorder()
            handler.Create(rr, req)
            
            if rr.Code != tt.wantStatus {
                t.Errorf("status = %d; want %d", rr.Code, tt.wantStatus)
            }
        })
    }
}

func TestTaskHandler_Get(t *testing.T) {
    mockStore := store.NewMockStore()
    mockStore.tasks["task-1"] = store.Task{
        ID:    "task-1",
        Title: "Existing Task",
    }
    handler := NewTaskHandler(mockStore)
    
    tests := []struct {
        name       string
        taskID     string
        wantStatus int
    }{
        {"existing task", "task-1", http.StatusOK},
        {"non-existent task", "invalid", http.StatusNotFound},
    }
    
    for _, tt := range tests {
        t.Run(tt.name, func(t *testing.T) {
            req := httptest.NewRequest("GET", "/api/tasks/"+tt.taskID, nil)
            req.SetPathValue("id", tt.taskID)
            
            rr := httptest.NewRecorder()
            handler.Get(rr, req)
            
            if rr.Code != tt.wantStatus {
                t.Errorf("status = %d; want %d", rr.Code, tt.wantStatus)
            }
        })
    }
}
```

### 4. Integration Tests (integration/api_test.go)

```go
package integration

import (
    "bytes"
    "encoding/json"
    "net/http"
    "net/http/httptest"
    "testing"
    
    "taskapi-tested/handlers"
    "taskapi-tested/middleware"
    "taskapi-tested/store"
)

func setupTestServer() *httptest.Server {
    taskStore := store.NewMemoryStore()
    taskHandler := handlers.NewTaskHandler(taskStore)
    
    mux := http.NewServeMux()
    mux.HandleFunc("GET /api/tasks", taskHandler.List)
    mux.HandleFunc("POST /api/tasks", taskHandler.Create)
    mux.HandleFunc("GET /api/tasks/{id}", taskHandler.Get)
    mux.HandleFunc("PUT /api/tasks/{id}", taskHandler.Update)
    mux.HandleFunc("DELETE /api/tasks/{id}", taskHandler.Delete)
    
    handler := middleware.Chain(mux, middleware.Logging, middleware.Recovery)
    
    return httptest.NewServer(handler)
}

func TestAPI_TaskCRUD(t *testing.T) {
    server := setupTestServer()
    defer server.Close()
    
    client := server.Client()
    
    // Create a task
    createBody := `{"title": "Integration Test Task", "priority": "high"}`
    resp, err := client.Post(
        server.URL+"/api/tasks",
        "application/json",
        bytes.NewBufferString(createBody),
    )
    if err != nil {
        t.Fatalf("create request failed: %v", err)
    }
    defer resp.Body.Close()
    
    if resp.StatusCode != http.StatusCreated {
        t.Errorf("create status = %d; want %d", resp.StatusCode, http.StatusCreated)
    }
    
    var created store.Task
    json.NewDecoder(resp.Body).Decode(&created)
    
    if created.ID == "" {
        t.Error("expected task ID")
    }
    
    // Get the task
    resp, err = client.Get(server.URL + "/api/tasks/" + created.ID)
    if err != nil {
        t.Fatalf("get request failed: %v", err)
    }
    defer resp.Body.Close()
    
    if resp.StatusCode != http.StatusOK {
        t.Errorf("get status = %d; want %d", resp.StatusCode, http.StatusOK)
    }
    
    // Delete the task
    req, _ := http.NewRequest("DELETE", server.URL+"/api/tasks/"+created.ID, nil)
    resp, err = client.Do(req)
    if err != nil {
        t.Fatalf("delete request failed: %v", err)
    }
    defer resp.Body.Close()
    
    if resp.StatusCode != http.StatusNoContent {
        t.Errorf("delete status = %d; want %d", resp.StatusCode, http.StatusNoContent)
    }
}
```

### 5. Benchmarks

```go
// handlers/tasks_benchmark_test.go
package handlers

import (
    "bytes"
    "net/http/httptest"
    "testing"
    
    "taskapi-tested/store"
)

func BenchmarkTaskHandler_Create(b *testing.B) {
    mockStore := store.NewMemoryStore()
    handler := NewTaskHandler(mockStore)
    body := []byte(`{"title": "Benchmark Task", "priority": "medium"}`)
    
    b.ResetTimer()
    for i := 0; i < b.N; i++ {
        req := httptest.NewRequest("POST", "/api/tasks", bytes.NewReader(body))
        req.Header.Set("Content-Type", "application/json")
        rr := httptest.NewRecorder()
        handler.Create(rr, req)
    }
}

func BenchmarkTaskHandler_List(b *testing.B) {
    mockStore := store.NewMemoryStore()
    
    // Add some tasks
    for i := 0; i < 100; i++ {
        mockStore.Create(store.Task{Title: "Task"})
    }
    
    handler := NewTaskHandler(mockStore)
    
    b.ResetTimer()
    for i := 0; i < b.N; i++ {
        req := httptest.NewRequest("GET", "/api/tasks", nil)
        rr := httptest.NewRecorder()
        handler.List(rr, req)
    }
}
```

## Stretch Goals

1. **Fuzz Testing**: Use Go's built-in fuzzing for input validation
2. **Property-Based Testing**: Test invariants with random inputs
3. **Load Testing**: Use `vegeta` or `hey` for performance testing
4. **Mutation Testing**: Use `go-mutesting` to verify test quality

## Submission Checklist

- [ ] All handler functions have tests
- [ ] Store operations are fully tested
- [ ] Middleware tests cover edge cases
- [ ] Integration tests verify full workflows
- [ ] Benchmarks exist for critical paths
- [ ] Coverage is >80%
- [ ] All tests pass with `-race` flag
- [ ] No linting errors

## Learning Outcomes

By completing this project, you've practiced:

1. **Table-driven tests** for comprehensive coverage
2. **Mocking** with interface-based design
3. **httptest** for handler testing
4. **Integration testing** for end-to-end verification
5. **Benchmarking** for performance measurement

