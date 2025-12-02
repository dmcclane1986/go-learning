# Lesson 4: Docker & Deployment

## Learning Objectives
- Build minimal Docker images for Go applications
- Implement health checks and graceful shutdown
- Configure for Kubernetes deployment
- Handle signals properly

---

## Multi-Stage Docker Build

Go's static binaries make Docker images small:

```dockerfile
# Build stage
FROM golang:1.22-alpine AS builder

WORKDIR /app

# Cache dependencies
COPY go.mod go.sum ./
RUN go mod download

# Build the application
COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -ldflags="-s -w" -o /app/server ./cmd/server

# Final stage
FROM alpine:3.19

# Add CA certificates for HTTPS
RUN apk --no-cache add ca-certificates tzdata

# Create non-root user
RUN adduser -D -g '' appuser
USER appuser

WORKDIR /app

# Copy binary from builder
COPY --from=builder /app/server .

# Expose port
EXPOSE 8080

# Run the application
CMD ["./server"]
```

### Build Arguments for Versioning

```dockerfile
ARG VERSION=dev
ARG COMMIT=unknown
ARG BUILD_TIME=unknown

RUN CGO_ENABLED=0 GOOS=linux go build \
    -ldflags="-s -w \
        -X main.Version=${VERSION} \
        -X main.Commit=${COMMIT} \
        -X main.BuildTime=${BUILD_TIME}" \
    -o /app/server ./cmd/server
```

Build with:
```bash
docker build \
    --build-arg VERSION=1.0.0 \
    --build-arg COMMIT=$(git rev-parse --short HEAD) \
    --build-arg BUILD_TIME=$(date -u +%Y-%m-%dT%H:%M:%SZ) \
    -t myapp:1.0.0 .
```

---

## Graceful Shutdown

Handle termination signals properly:

```go
package main

import (
    "context"
    "log/slog"
    "net/http"
    "os"
    "os/signal"
    "syscall"
    "time"
)

func main() {
    // Create server
    srv := &http.Server{
        Addr:         ":8080",
        Handler:      setupRoutes(),
        ReadTimeout:  15 * time.Second,
        WriteTimeout: 15 * time.Second,
        IdleTimeout:  60 * time.Second,
    }

    // Start server in goroutine
    go func() {
        slog.Info("server starting", "addr", srv.Addr)
        if err := srv.ListenAndServe(); err != http.ErrServerClosed {
            slog.Error("server error", "error", err)
            os.Exit(1)
        }
    }()

    // Wait for shutdown signal
    quit := make(chan os.Signal, 1)
    signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
    sig := <-quit
    
    slog.Info("shutdown signal received", "signal", sig)

    // Create shutdown context with timeout
    ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
    defer cancel()

    // Shutdown server gracefully
    slog.Info("shutting down server...")
    if err := srv.Shutdown(ctx); err != nil {
        slog.Error("shutdown error", "error", err)
    }

    // Cleanup other resources
    slog.Info("closing database connections...")
    // db.Close()

    slog.Info("shutdown complete")
}
```

---

## Health Check Endpoints

```go
package health

import (
    "context"
    "database/sql"
    "encoding/json"
    "net/http"
    "sync"
    "time"
)

type Checker interface {
    Check(ctx context.Context) error
}

type Health struct {
    checkers map[string]Checker
    mu       sync.RWMutex
}

func New() *Health {
    return &Health{
        checkers: make(map[string]Checker),
    }
}

func (h *Health) Register(name string, checker Checker) {
    h.mu.Lock()
    defer h.mu.Unlock()
    h.checkers[name] = checker
}

type Status struct {
    Status    string            `json:"status"`
    Timestamp time.Time         `json:"timestamp"`
    Checks    map[string]string `json:"checks"`
}

func (h *Health) Handler() http.HandlerFunc {
    return func(w http.ResponseWriter, r *http.Request) {
        ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
        defer cancel()

        h.mu.RLock()
        defer h.mu.RUnlock()

        status := Status{
            Status:    "healthy",
            Timestamp: time.Now().UTC(),
            Checks:    make(map[string]string),
        }

        httpStatus := http.StatusOK

        for name, checker := range h.checkers {
            if err := checker.Check(ctx); err != nil {
                status.Status = "unhealthy"
                status.Checks[name] = err.Error()
                httpStatus = http.StatusServiceUnavailable
            } else {
                status.Checks[name] = "ok"
            }
        }

        w.Header().Set("Content-Type", "application/json")
        w.WriteHeader(httpStatus)
        json.NewEncoder(w).Encode(status)
    }
}

// Database checker
type DBChecker struct {
    DB *sql.DB
}

func (c *DBChecker) Check(ctx context.Context) error {
    return c.DB.PingContext(ctx)
}

// Redis checker
type RedisChecker struct {
    Client *redis.Client
}

func (c *RedisChecker) Check(ctx context.Context) error {
    return c.Client.Ping(ctx).Err()
}
```

### Kubernetes Probes

```go
func setupRoutes() http.Handler {
    mux := http.NewServeMux()
    
    health := health.New()
    health.Register("database", &health.DBChecker{DB: db})
    health.Register("redis", &health.RedisChecker{Client: redis})
    
    // Kubernetes probes
    mux.HandleFunc("/healthz", health.Handler())  // Liveness
    mux.HandleFunc("/readyz", health.Handler())   // Readiness
    
    // Application routes
    mux.Handle("/api/", apiHandler)
    
    return mux
}
```

---

## Kubernetes Deployment

```yaml
# deployment.yaml
apiVersion: apps/v1
kind: Deployment
metadata:
  name: myapp
  labels:
    app: myapp
spec:
  replicas: 3
  selector:
    matchLabels:
      app: myapp
  template:
    metadata:
      labels:
        app: myapp
    spec:
      containers:
        - name: myapp
          image: myapp:1.0.0
          ports:
            - containerPort: 8080
          env:
            - name: DATABASE_URL
              valueFrom:
                secretKeyRef:
                  name: myapp-secrets
                  key: database-url
            - name: LOG_LEVEL
              value: "info"
          resources:
            requests:
              memory: "64Mi"
              cpu: "100m"
            limits:
              memory: "256Mi"
              cpu: "500m"
          livenessProbe:
            httpGet:
              path: /healthz
              port: 8080
            initialDelaySeconds: 5
            periodSeconds: 10
          readinessProbe:
            httpGet:
              path: /readyz
              port: 8080
            initialDelaySeconds: 5
            periodSeconds: 5
          lifecycle:
            preStop:
              exec:
                command: ["sh", "-c", "sleep 10"]
---
apiVersion: v1
kind: Service
metadata:
  name: myapp
spec:
  selector:
    app: myapp
  ports:
    - port: 80
      targetPort: 8080
  type: ClusterIP
```

---

## Docker Compose for Development

```yaml
# docker-compose.yml
version: '3.8'

services:
  app:
    build:
      context: .
      dockerfile: Dockerfile
    ports:
      - "8080:8080"
    environment:
      - DATABASE_URL=postgres://postgres:password@db:5432/myapp?sslmode=disable
      - REDIS_URL=redis://redis:6379
      - LOG_LEVEL=debug
      - DEBUG=true
    depends_on:
      db:
        condition: service_healthy
      redis:
        condition: service_started
    volumes:
      - .:/app  # For development with hot reload

  db:
    image: postgres:16-alpine
    environment:
      POSTGRES_USER: postgres
      POSTGRES_PASSWORD: password
      POSTGRES_DB: myapp
    ports:
      - "5432:5432"
    volumes:
      - postgres_data:/var/lib/postgresql/data
    healthcheck:
      test: ["CMD-SHELL", "pg_isready -U postgres"]
      interval: 5s
      timeout: 5s
      retries: 5

  redis:
    image: redis:7-alpine
    ports:
      - "6379:6379"

volumes:
  postgres_data:
```

---

## Production Checklist

### Security

```dockerfile
# Run as non-root
RUN adduser -D -g '' appuser
USER appuser

# Minimal base image
FROM scratch
# or
FROM alpine:3.19

# No shell access needed? Use scratch
FROM scratch
COPY --from=builder /etc/ssl/certs/ca-certificates.crt /etc/ssl/certs/
COPY --from=builder /app/server /server
ENTRYPOINT ["/server"]
```

### Observability

```go
// Version endpoint
func versionHandler(w http.ResponseWriter, r *http.Request) {
    json.NewEncoder(w).Encode(map[string]string{
        "version":    Version,
        "commit":     Commit,
        "build_time": BuildTime,
    })
}
```

### Resource Limits

```yaml
resources:
  requests:
    memory: "64Mi"   # Start small
    cpu: "100m"
  limits:
    memory: "256Mi"  # Based on profiling
    cpu: "500m"
```

---

## Exercises

### Exercise 4.1: Multi-Stage Build

Create a Dockerfile that:
1. Uses multi-stage build
2. Injects version info at build time
3. Runs as non-root user
4. Produces image under 20MB

### Exercise 4.2: Graceful Shutdown

Implement an application that:
1. Handles SIGTERM gracefully
2. Completes in-flight requests
3. Closes database connections
4. Has configurable shutdown timeout

### Exercise 4.3: Health Checks

Create a health check system that:
1. Checks database connectivity
2. Checks external API availability
3. Has separate liveness and readiness endpoints
4. Returns detailed status information

---

## Key Takeaways

1. **Multi-stage builds**: Keep images small and secure
2. **Graceful shutdown**: Handle signals, complete requests
3. **Health checks**: Separate liveness and readiness
4. **Non-root user**: Security best practice
5. **Resource limits**: Prevent runaway containers

---

## Next Lesson
[Capstone Project →](./05-capstone.md)

