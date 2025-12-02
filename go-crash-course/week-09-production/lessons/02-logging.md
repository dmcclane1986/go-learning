# Lesson 2: Structured Logging

## Learning Objectives
- Understand structured logging benefits
- Use Go 1.21+ slog package
- Implement logging best practices
- Configure logging for different environments

---

## Why Structured Logging?

### Traditional Logging (Bad for Production)

```go
log.Printf("User %d logged in from %s", userID, ipAddress)
// Output: 2024/01/15 10:30:45 User 123 logged in from 192.168.1.1
```

Problems:
- Hard to parse programmatically
- Inconsistent formats
- Difficult to search/filter
- Poor for log aggregation

### Structured Logging (Good for Production)

```go
slog.Info("user logged in",
    "user_id", userID,
    "ip_address", ipAddress,
)
// JSON output: {"time":"2024-01-15T10:30:45Z","level":"INFO","msg":"user logged in","user_id":123,"ip_address":"192.168.1.1"}
```

Benefits:
- Machine-parseable
- Easy to filter and search
- Consistent format
- Rich metadata

---

## slog Package (Go 1.21+)

### Basic Usage

```go
import "log/slog"

func main() {
    // Default logger (text format to stderr)
    slog.Info("application started")
    slog.Debug("debug message")  // Not shown by default
    slog.Warn("warning message")
    slog.Error("error occurred", "error", err)
}
```

### Log Levels

```go
slog.Debug("detailed info")     // Level -4
slog.Info("normal operation")   // Level 0
slog.Warn("potential issue")    // Level 4
slog.Error("error occurred")    // Level 8
```

### With Key-Value Pairs

```go
slog.Info("user action",
    "user_id", 123,
    "action", "login",
    "duration_ms", 45,
)
```

---

## Configuring slog

### JSON Handler (Production)

```go
import (
    "log/slog"
    "os"
)

func setupLogger() {
    handler := slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{
        Level: slog.LevelInfo,
        AddSource: true, // Include file:line
    })
    
    logger := slog.New(handler)
    slog.SetDefault(logger)
}
```

### Text Handler (Development)

```go
func setupDevLogger() {
    handler := slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{
        Level: slog.LevelDebug,
    })
    
    logger := slog.New(handler)
    slog.SetDefault(logger)
}
```

### Environment-Based Configuration

```go
func setupLogger() *slog.Logger {
    var handler slog.Handler
    
    opts := &slog.HandlerOptions{
        Level: getLogLevel(),
    }
    
    if os.Getenv("ENV") == "production" {
        opts.AddSource = true
        handler = slog.NewJSONHandler(os.Stdout, opts)
    } else {
        handler = slog.NewTextHandler(os.Stdout, opts)
    }
    
    logger := slog.New(handler)
    slog.SetDefault(logger)
    return logger
}

func getLogLevel() slog.Level {
    switch os.Getenv("LOG_LEVEL") {
    case "DEBUG":
        return slog.LevelDebug
    case "WARN":
        return slog.LevelWarn
    case "ERROR":
        return slog.LevelError
    default:
        return slog.LevelInfo
    }
}
```

---

## Logger with Context

### Creating Child Loggers

```go
// Base logger with app info
logger := slog.Default().With(
    "app", "my-service",
    "version", "1.0.0",
)

// Request-specific logger
requestLogger := logger.With(
    "request_id", requestID,
    "user_id", userID,
)

requestLogger.Info("processing request")
// {"level":"INFO","msg":"processing request","app":"my-service","version":"1.0.0","request_id":"abc123","user_id":456}
```

### Logger Groups

```go
logger.Info("request completed",
    slog.Group("request",
        "method", "GET",
        "path", "/users",
        "status", 200,
    ),
    slog.Group("timing",
        "duration_ms", 45,
        "db_ms", 20,
    ),
)
// {"level":"INFO","msg":"request completed","request":{"method":"GET","path":"/users","status":200},"timing":{"duration_ms":45,"db_ms":20}}
```

---

## Context-Aware Logging

### Store Logger in Context

```go
type ctxKey struct{}

func WithLogger(ctx context.Context, logger *slog.Logger) context.Context {
    return context.WithValue(ctx, ctxKey{}, logger)
}

func FromContext(ctx context.Context) *slog.Logger {
    logger, ok := ctx.Value(ctxKey{}).(*slog.Logger)
    if !ok {
        return slog.Default()
    }
    return logger
}

// Middleware to add request-scoped logger
func LoggingMiddleware(next http.Handler) http.Handler {
    return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
        requestID := uuid.New().String()
        
        logger := slog.Default().With(
            "request_id", requestID,
            "method", r.Method,
            "path", r.URL.Path,
        )
        
        ctx := WithLogger(r.Context(), logger)
        r = r.WithContext(ctx)
        
        w.Header().Set("X-Request-ID", requestID)
        
        next.ServeHTTP(w, r)
    })
}

// In handlers
func HandleGetUser(w http.ResponseWriter, r *http.Request) {
    logger := FromContext(r.Context())
    logger.Info("fetching user", "user_id", userID)
}
```

---

## Request Logging Middleware

```go
type responseWriter struct {
    http.ResponseWriter
    status int
    size   int
}

func (rw *responseWriter) WriteHeader(status int) {
    rw.status = status
    rw.ResponseWriter.WriteHeader(status)
}

func (rw *responseWriter) Write(b []byte) (int, error) {
    size, err := rw.ResponseWriter.Write(b)
    rw.size += size
    return size, err
}

func RequestLoggingMiddleware(logger *slog.Logger) func(http.Handler) http.Handler {
    return func(next http.Handler) http.Handler {
        return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
            start := time.Now()
            requestID := uuid.New().String()
            
            wrapped := &responseWriter{ResponseWriter: w, status: 200}
            
            // Add logger to context
            reqLogger := logger.With(
                "request_id", requestID,
            )
            ctx := WithLogger(r.Context(), reqLogger)
            r = r.WithContext(ctx)
            
            // Set response header
            w.Header().Set("X-Request-ID", requestID)
            
            // Process request
            next.ServeHTTP(wrapped, r)
            
            // Log completed request
            duration := time.Since(start)
            
            level := slog.LevelInfo
            if wrapped.status >= 500 {
                level = slog.LevelError
            } else if wrapped.status >= 400 {
                level = slog.LevelWarn
            }
            
            reqLogger.Log(r.Context(), level, "request completed",
                "method", r.Method,
                "path", r.URL.Path,
                "status", wrapped.status,
                "size", wrapped.size,
                "duration_ms", duration.Milliseconds(),
                "user_agent", r.UserAgent(),
            )
        })
    }
}
```

---

## Logging Best Practices

### 1. Log at the Right Level

```go
// DEBUG: Detailed troubleshooting info
slog.Debug("cache lookup", "key", key, "hit", hit)

// INFO: Normal operations
slog.Info("order processed", "order_id", orderID, "total", total)

// WARN: Something unexpected but recoverable
slog.Warn("rate limit approaching", "current", current, "limit", limit)

// ERROR: Something failed
slog.Error("payment failed", "error", err, "order_id", orderID)
```

### 2. Include Context

```go
// Bad: No context
slog.Error("failed", "error", err)

// Good: Rich context
slog.Error("payment processing failed",
    "error", err,
    "order_id", orderID,
    "user_id", userID,
    "amount", amount,
    "retry_count", retryCount,
)
```

### 3. Use Consistent Field Names

```go
// Define constants for common fields
const (
    FieldUserID    = "user_id"
    FieldRequestID = "request_id"
    FieldError     = "error"
    FieldDuration  = "duration_ms"
)

slog.Info("operation completed",
    FieldUserID, userID,
    FieldDuration, duration.Milliseconds(),
)
```

### 4. Don't Log Sensitive Data

```go
// BAD: Logging credentials
slog.Info("login attempt", "password", password) // Never!

// GOOD: Log safe data only
slog.Info("login attempt", 
    "user_id", userID, 
    "ip_address", ipAddress,
)
```

### 5. Structure Error Logging

```go
if err != nil {
    slog.Error("operation failed",
        "error", err,
        "operation", "create_user",
        "user_email", email,
        slog.Group("context",
            "retry_count", retries,
            "last_attempt", lastAttempt,
        ),
    )
    return err
}
```

---

## Log Aggregation

### Output Format for Aggregators

```json
{
    "time": "2024-01-15T10:30:45.123Z",
    "level": "INFO",
    "msg": "request completed",
    "request_id": "abc-123",
    "method": "GET",
    "path": "/api/users",
    "status": 200,
    "duration_ms": 45,
    "service": "user-api",
    "version": "1.2.3",
    "host": "pod-xyz-123"
}
```

### Common Aggregators

- **Loki** + Grafana
- **Elasticsearch** + Kibana
- **Datadog**
- **CloudWatch**
- **Splunk**

---

## Exercises

### Exercise 2.1: Structured Logger Setup

Create a logger configuration that:
1. Uses JSON in production, text in development
2. Includes app name and version
3. Sets level from environment variable

### Exercise 2.2: Request Logging

Implement middleware that logs:
1. Request start with method, path, headers
2. Request completion with status, duration, size
3. Different log levels for different status codes

### Exercise 2.3: Sensitive Data Filter

Create a custom slog handler that:
1. Redacts fields named "password", "token", "secret"
2. Masks credit card numbers
3. Truncates long values

---

## Key Takeaways

1. **Use slog**: Go 1.21+ built-in structured logging
2. **JSON for production**: Machine-parseable format
3. **Context is king**: Always include relevant context
4. **Consistent naming**: Use constants for field names
5. **Never log secrets**: Sanitize sensitive data

---

## Next Lesson
[Configuration Management →](./03-configuration.md)

