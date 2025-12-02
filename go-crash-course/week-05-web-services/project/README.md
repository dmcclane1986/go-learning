# Week 5 Project: Task Manager REST API

## Overview

Build a complete REST API for task management with:
- CRUD operations
- Authentication
- Input validation
- Proper error handling
- Middleware stack

## API Endpoints

```
POST   /api/register        - Register new user
POST   /api/login           - Get auth token
GET    /api/tasks           - List user's tasks
POST   /api/tasks           - Create task
GET    /api/tasks/{id}      - Get task
PUT    /api/tasks/{id}      - Update task
DELETE /api/tasks/{id}      - Delete task
```

## Data Models

```go
type User struct {
    ID        int       `json:"id"`
    Email     string    `json:"email"`
    Password  string    `json:"-"`  // Never expose
    CreatedAt time.Time `json:"created_at"`
}

type Task struct {
    ID          int        `json:"id"`
    UserID      int        `json:"user_id"`
    Title       string     `json:"title"`
    Description string     `json:"description,omitempty"`
    Status      string     `json:"status"`
    DueDate     *time.Time `json:"due_date,omitempty"`
    CreatedAt   time.Time  `json:"created_at"`
    UpdatedAt   time.Time  `json:"updated_at"`
}
```

## Project Structure

```
project/
├── go.mod
├── main.go
├── api/
│   ├── server.go     # Server setup
│   ├── routes.go     # Route definitions
│   ├── handlers.go   # Request handlers
│   └── middleware.go # Middleware stack
├── models/
│   ├── user.go
│   └── task.go
├── storage/
│   └── memory.go     # In-memory storage
└── auth/
    └── jwt.go        # JWT handling
```

## Implementation Requirements

### Server

```go
type Server struct {
    router  *http.ServeMux
    storage *storage.Store
    auth    *auth.JWTAuth
}

func NewServer() *Server
func (s *Server) Run(addr string) error
```

### Middleware Stack

1. **Recovery** - Catch panics
2. **Logging** - Log requests
3. **CORS** - Cross-origin requests
4. **Auth** - JWT validation (protected routes)

### Handlers

```go
func (s *Server) handleRegister(w http.ResponseWriter, r *http.Request)
func (s *Server) handleLogin(w http.ResponseWriter, r *http.Request)
func (s *Server) handleListTasks(w http.ResponseWriter, r *http.Request)
func (s *Server) handleCreateTask(w http.ResponseWriter, r *http.Request)
func (s *Server) handleGetTask(w http.ResponseWriter, r *http.Request)
func (s *Server) handleUpdateTask(w http.ResponseWriter, r *http.Request)
func (s *Server) handleDeleteTask(w http.ResponseWriter, r *http.Request)
```

### JSON Responses

```go
// Success
{
    "data": { ... },
    "meta": {
        "total": 10,
        "page": 1
    }
}

// Error
{
    "error": {
        "code": "VALIDATION_ERROR",
        "message": "Title is required",
        "details": { ... }
    }
}
```

## Testing

```bash
# Register
curl -X POST http://localhost:8080/api/register \
  -H "Content-Type: application/json" \
  -d '{"email":"user@example.com","password":"secret123"}'

# Login
curl -X POST http://localhost:8080/api/login \
  -H "Content-Type: application/json" \
  -d '{"email":"user@example.com","password":"secret123"}'

# Create task
curl -X POST http://localhost:8080/api/tasks \
  -H "Authorization: Bearer <token>" \
  -H "Content-Type: application/json" \
  -d '{"title":"Learn Go","status":"pending"}'

# List tasks
curl http://localhost:8080/api/tasks \
  -H "Authorization: Bearer <token>"
```

## Stretch Goals

1. **Pagination** - Limit/offset or cursor
2. **Filtering** - By status, date range
3. **Sorting** - By multiple fields
4. **Rate Limiting** - Per-user limits
5. **Request ID** - Trace requests
6. **OpenAPI Spec** - Documentation

## Submission Checklist

- [ ] All endpoints work correctly
- [ ] Authentication protects routes
- [ ] Validation provides clear errors
- [ ] Middleware stack complete
- [ ] JSON responses consistent
- [ ] Proper HTTP status codes
- [ ] Graceful shutdown

