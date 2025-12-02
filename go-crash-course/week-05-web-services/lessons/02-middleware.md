# Lesson 2: Middleware Patterns

## Learning Objectives
- Understand middleware architecture
- Create logging, auth, and recovery middleware
- Chain middleware elegantly
- Use middleware in production

---

## 1. What is Middleware?

Middleware wraps handlers to add functionality:

```
Request → Middleware A → Middleware B → Handler → Response
                ↓              ↓           ↓
             Logging       Auth Check   Business Logic
```

## 2. Basic Middleware Pattern

```go
func middleware(next http.Handler) http.Handler {
    return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
        // Before handler
        log.Println("Before")
        
        next.ServeHTTP(w, r)  // Call next handler
        
        // After handler
        log.Println("After")
    })
}
```

## 3. Logging Middleware

```go
func LoggingMiddleware(next http.Handler) http.Handler {
    return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
        start := time.Now()
        
        // Wrap ResponseWriter to capture status
        wrapped := &responseWriter{ResponseWriter: w, status: 200}
        
        next.ServeHTTP(wrapped, r)
        
        log.Printf(
            "%s %s %d %v",
            r.Method,
            r.URL.Path,
            wrapped.status,
            time.Since(start),
        )
    })
}

type responseWriter struct {
    http.ResponseWriter
    status int
}

func (w *responseWriter) WriteHeader(status int) {
    w.status = status
    w.ResponseWriter.WriteHeader(status)
}
```

## 4. Authentication Middleware

```go
func AuthMiddleware(next http.Handler) http.Handler {
    return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
        token := r.Header.Get("Authorization")
        
        if token == "" {
            http.Error(w, "Unauthorized", http.StatusUnauthorized)
            return
        }
        
        user, err := validateToken(token)
        if err != nil {
            http.Error(w, "Invalid token", http.StatusUnauthorized)
            return
        }
        
        // Add user to context
        ctx := context.WithValue(r.Context(), userKey, user)
        next.ServeHTTP(w, r.WithContext(ctx))
    })
}
```

## 5. Recovery Middleware

```go
func RecoveryMiddleware(next http.Handler) http.Handler {
    return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
        defer func() {
            if err := recover(); err != nil {
                log.Printf("panic: %v\n%s", err, debug.Stack())
                http.Error(w, "Internal Server Error", http.StatusInternalServerError)
            }
        }()
        
        next.ServeHTTP(w, r)
    })
}
```

## 6. CORS Middleware

```go
func CORSMiddleware(next http.Handler) http.Handler {
    return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
        w.Header().Set("Access-Control-Allow-Origin", "*")
        w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
        w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")
        
        if r.Method == "OPTIONS" {
            w.WriteHeader(http.StatusOK)
            return
        }
        
        next.ServeHTTP(w, r)
    })
}
```

## 7. Chaining Middleware

```go
// Manual chaining
handler := RecoveryMiddleware(LoggingMiddleware(AuthMiddleware(myHandler)))

// Chain helper
type Middleware func(http.Handler) http.Handler

func Chain(h http.Handler, middlewares ...Middleware) http.Handler {
    for i := len(middlewares) - 1; i >= 0; i-- {
        h = middlewares[i](h)
    }
    return h
}

// Usage
handler := Chain(myHandler, 
    RecoveryMiddleware,
    LoggingMiddleware,
    AuthMiddleware,
)
```

## 8. Request-Scoped Data

```go
type contextKey string
const userKey contextKey = "user"

// Set in middleware
ctx := context.WithValue(r.Context(), userKey, user)
r = r.WithContext(ctx)

// Get in handler
func handler(w http.ResponseWriter, r *http.Request) {
    user, ok := r.Context().Value(userKey).(*User)
    if !ok {
        http.Error(w, "No user", http.StatusUnauthorized)
        return
    }
    // Use user...
}
```

## Key Takeaways

1. **Middleware wraps handlers** - before and after execution
2. **Chain order matters** - recovery should be outermost
3. **Use context for request data** - user, request ID, etc.
4. **Wrap ResponseWriter** to capture status
5. **Always handle panics** in production

