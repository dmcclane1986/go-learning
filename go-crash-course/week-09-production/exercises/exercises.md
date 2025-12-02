# Week 9 Exercises: Production-Ready Go

## Exercise 9.1: Error Handling System

Create a comprehensive error handling system:

```go
package errors

// Define a hierarchy of errors for a web application
type AppError struct {
    Code       string
    Message    string
    HTTPStatus int
    Cause      error
    Context    map[string]interface{}
}

// Implement:
func (e *AppError) Error() string
func (e *AppError) Unwrap() error
func (e *AppError) WithContext(key string, value interface{}) *AppError

// Pre-defined errors
var (
    ErrNotFound     = &AppError{Code: "NOT_FOUND", HTTPStatus: 404}
    ErrUnauthorized = &AppError{Code: "UNAUTHORIZED", HTTPStatus: 401}
    ErrForbidden    = &AppError{Code: "FORBIDDEN", HTTPStatus: 403}
    ErrBadRequest   = &AppError{Code: "BAD_REQUEST", HTTPStatus: 400}
    ErrInternal     = &AppError{Code: "INTERNAL", HTTPStatus: 500}
)

// Helper functions
func NotFound(message string) *AppError
func BadRequest(message string, cause error) *AppError
func Internal(cause error) *AppError

// Error response handler
func HandleError(w http.ResponseWriter, err error, logger *slog.Logger)
```

Test your error system:
1. Wrap errors with context
2. Convert to HTTP responses
3. Log appropriately based on error type

---

## Exercise 9.2: Logging Middleware

Implement production-quality logging middleware:

```go
package middleware

type LoggingConfig struct {
    SkipPaths     []string          // Paths to skip logging (health checks)
    HeadersToLog  []string          // Headers to include in logs
    MaskHeaders   []string          // Headers to mask (Authorization)
    SlowThreshold time.Duration     // Log slow requests at WARN level
}

func Logging(logger *slog.Logger, config LoggingConfig) func(http.Handler) http.Handler

// The middleware should:
// 1. Generate and inject request ID
// 2. Log request start (DEBUG level)
// 3. Log request completion with:
//    - Status code
//    - Duration
//    - Request size
//    - Response size
//    - Client IP
//    - User agent
// 4. Use WARN level for slow requests
// 5. Use ERROR level for 5xx responses
// 6. Skip configured paths
// 7. Mask sensitive headers
```

---

## Exercise 9.3: Configuration System

Build a complete configuration system:

```go
package config

type Config struct {
    Server   ServerConfig
    Database DatabaseConfig
    Redis    RedisConfig
    Auth     AuthConfig
    Features FeatureFlags
}

type ServerConfig struct {
    Host         string        `env:"HOST" default:"0.0.0.0"`
    Port         int           `env:"PORT" default:"8080"`
    ReadTimeout  time.Duration `env:"READ_TIMEOUT" default:"15s"`
    WriteTimeout time.Duration `env:"WRITE_TIMEOUT" default:"15s"`
}

type DatabaseConfig struct {
    URL          string `env:"DATABASE_URL" required:"true"`
    MaxOpenConns int    `env:"DB_MAX_OPEN_CONNS" default:"25"`
    MaxIdleConns int    `env:"DB_MAX_IDLE_CONNS" default:"5"`
}

// Implement:
func Load() (*Config, error)
func LoadFromFile(path string) (*Config, error)
func (c *Config) Validate() error

// Support:
// 1. Environment variables
// 2. YAML/JSON config files
// 3. Default values
// 4. Required field validation
// 5. Type conversion (string -> duration, etc.)
```

---

## Exercise 9.4: Health Check System

Implement a comprehensive health check system:

```go
package health

type CheckResult struct {
    Status   Status
    Message  string
    Duration time.Duration
    Metadata map[string]interface{}
}

type Status string

const (
    StatusHealthy   Status = "healthy"
    StatusDegraded  Status = "degraded"
    StatusUnhealthy Status = "unhealthy"
)

type Checker interface {
    Name() string
    Check(ctx context.Context) CheckResult
}

type HealthService struct {
    checkers []Checker
}

// Implement:
func (s *HealthService) Register(checker Checker)
func (s *HealthService) Check(ctx context.Context) HealthReport
func (s *HealthService) LivenessHandler() http.HandlerFunc
func (s *HealthService) ReadinessHandler() http.HandlerFunc

type HealthReport struct {
    Status    Status                  `json:"status"`
    Timestamp time.Time               `json:"timestamp"`
    Duration  time.Duration           `json:"duration"`
    Checks    map[string]CheckResult  `json:"checks"`
}

// Built-in checkers:
type DatabaseChecker struct { DB *sql.DB }
type RedisChecker struct { Client *redis.Client }
type HTTPChecker struct { URL string; Timeout time.Duration }
type DiskSpaceChecker struct { Path string; MinFreeBytes int64 }
```

---

## Exercise 9.5: Graceful Shutdown Manager

Create a shutdown manager that coordinates cleanup:

```go
package shutdown

type ShutdownManager struct {
    timeout   time.Duration
    callbacks []ShutdownCallback
    logger    *slog.Logger
}

type ShutdownCallback struct {
    Name     string
    Priority int  // Lower = earlier
    Timeout  time.Duration
    Fn       func(ctx context.Context) error
}

// Implement:
func NewManager(timeout time.Duration, logger *slog.Logger) *ShutdownManager
func (m *ShutdownManager) Register(cb ShutdownCallback)
func (m *ShutdownManager) Wait() // Blocks until shutdown signal
func (m *ShutdownManager) Shutdown() error // Execute all callbacks

// Usage:
manager := shutdown.NewManager(30*time.Second, logger)

manager.Register(shutdown.ShutdownCallback{
    Name:     "http-server",
    Priority: 1,
    Timeout:  10 * time.Second,
    Fn:       server.Shutdown,
})

manager.Register(shutdown.ShutdownCallback{
    Name:     "database",
    Priority: 2, // After HTTP server
    Timeout:  5 * time.Second,
    Fn:       func(ctx context.Context) error { return db.Close() },
})

manager.Register(shutdown.ShutdownCallback{
    Name:     "background-workers",
    Priority: 0, // First
    Timeout:  15 * time.Second,
    Fn:       workers.Shutdown,
})

manager.Wait() // Blocks until SIGINT/SIGTERM
```

---

## Exercise 9.6: Docker Optimization

Optimize a Dockerfile for production:

Starting point:
```dockerfile
FROM golang:1.22

WORKDIR /app
COPY . .
RUN go build -o server .

EXPOSE 8080
CMD ["./server"]
```

Requirements:
1. Multi-stage build (final image < 20MB)
2. Non-root user
3. Build arguments for version info
4. Health check instruction
5. Proper layer caching
6. Security best practices

---

## Solutions

<details>
<summary>Click to reveal Exercise 9.1 Solution (partial)</summary>

```go
package errors

import (
    "encoding/json"
    "fmt"
    "log/slog"
    "net/http"
)

type AppError struct {
    Code       string                 `json:"code"`
    Message    string                 `json:"message"`
    HTTPStatus int                    `json:"-"`
    Cause      error                  `json:"-"`
    Context    map[string]interface{} `json:"context,omitempty"`
}

func (e *AppError) Error() string {
    if e.Cause != nil {
        return fmt.Sprintf("%s: %v", e.Message, e.Cause)
    }
    return e.Message
}

func (e *AppError) Unwrap() error {
    return e.Cause
}

func (e *AppError) WithContext(key string, value interface{}) *AppError {
    if e.Context == nil {
        e.Context = make(map[string]interface{})
    }
    e.Context[key] = value
    return e
}

func NotFound(message string) *AppError {
    return &AppError{
        Code:       "NOT_FOUND",
        Message:    message,
        HTTPStatus: http.StatusNotFound,
    }
}

func BadRequest(message string, cause error) *AppError {
    return &AppError{
        Code:       "BAD_REQUEST",
        Message:    message,
        HTTPStatus: http.StatusBadRequest,
        Cause:      cause,
    }
}

func Internal(cause error) *AppError {
    return &AppError{
        Code:       "INTERNAL_ERROR",
        Message:    "An internal error occurred",
        HTTPStatus: http.StatusInternalServerError,
        Cause:      cause,
    }
}

func HandleError(w http.ResponseWriter, err error, logger *slog.Logger) {
    var appErr *AppError
    if !errors.As(err, &appErr) {
        appErr = Internal(err)
    }
    
    // Log based on severity
    if appErr.HTTPStatus >= 500 {
        logger.Error("request error",
            "error", err,
            "code", appErr.Code,
            "context", appErr.Context,
        )
    } else {
        logger.Info("client error",
            "code", appErr.Code,
            "message", appErr.Message,
        )
    }
    
    w.Header().Set("Content-Type", "application/json")
    w.WriteHeader(appErr.HTTPStatus)
    json.NewEncoder(w).Encode(appErr)
}
```
</details>

<details>
<summary>Click to reveal Exercise 9.6 Solution</summary>

```dockerfile
# Build stage
FROM golang:1.22-alpine AS builder

# Build arguments
ARG VERSION=dev
ARG COMMIT=unknown
ARG BUILD_TIME=unknown

# Install certificates for HTTPS
RUN apk --no-cache add ca-certificates

WORKDIR /app

# Cache dependencies
COPY go.mod go.sum ./
RUN go mod download

# Copy source
COPY . .

# Build with optimizations
RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build \
    -ldflags="-s -w \
        -X main.Version=${VERSION} \
        -X main.Commit=${COMMIT} \
        -X main.BuildTime=${BUILD_TIME}" \
    -o server .

# Final stage
FROM scratch

# Copy CA certificates
COPY --from=builder /etc/ssl/certs/ca-certificates.crt /etc/ssl/certs/

# Copy binary
COPY --from=builder /app/server /server

# Expose port
EXPOSE 8080

# Health check
HEALTHCHECK --interval=30s --timeout=5s --start-period=5s --retries=3 \
    CMD ["/server", "-health-check"]

# Run as non-root (UID 1000)
USER 1000

ENTRYPOINT ["/server"]
```
</details>

