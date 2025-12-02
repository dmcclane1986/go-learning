# Lesson 2: Context - Cancellation and Deadlines

## Learning Objectives
By the end of this lesson, you will:
- Understand the purpose of context.Context
- Create contexts with cancellation, deadlines, and timeouts
- Propagate context through your application
- Use context values appropriately

---

## 1. What is Context?

Context carries deadlines, cancellation signals, and request-scoped values across API boundaries and goroutines.

### The Interface

```go
type Context interface {
    Deadline() (deadline time.Time, ok bool)
    Done() <-chan struct{}
    Err() error
    Value(key interface{}) interface{}
}
```

### Why Context?

```go
// Without context - how do you cancel?
func fetchData(url string) ([]byte, error) {
    resp, err := http.Get(url)  // Can't cancel!
    // ...
}

// With context - cancellation supported
func fetchData(ctx context.Context, url string) ([]byte, error) {
    req, _ := http.NewRequestWithContext(ctx, "GET", url, nil)
    resp, err := http.DefaultClient.Do(req)
    // Cancels when ctx is cancelled
}
```

---

## 2. Creating Contexts

### context.Background() and context.TODO()

```go
// Root context - use at main, init, tests
ctx := context.Background()

// Placeholder when unsure - temporary during refactoring
ctx := context.TODO()
```

### context.WithCancel

```go
func main() {
    ctx, cancel := context.WithCancel(context.Background())
    
    go worker(ctx)
    
    time.Sleep(time.Second)
    cancel()  // Signal cancellation
    
    time.Sleep(100 * time.Millisecond)  // Let worker clean up
}

func worker(ctx context.Context) {
    for {
        select {
        case <-ctx.Done():
            fmt.Println("Cancelled:", ctx.Err())
            return
        default:
            fmt.Println("Working...")
            time.Sleep(200 * time.Millisecond)
        }
    }
}
```

### context.WithTimeout

```go
func fetchWithTimeout(url string) error {
    ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
    defer cancel()  // Always call cancel to release resources
    
    req, _ := http.NewRequestWithContext(ctx, "GET", url, nil)
    resp, err := http.DefaultClient.Do(req)
    if err != nil {
        if ctx.Err() == context.DeadlineExceeded {
            return fmt.Errorf("request timed out")
        }
        return err
    }
    defer resp.Body.Close()
    return nil
}
```

### context.WithDeadline

```go
func processUntil(deadline time.Time) {
    ctx, cancel := context.WithDeadline(context.Background(), deadline)
    defer cancel()
    
    // Work until deadline
    for {
        select {
        case <-ctx.Done():
            fmt.Println("Deadline reached")
            return
        default:
            doWork()
        }
    }
}
```

---

## 3. Propagating Context

### Rule: First Parameter

```go
// Convention: context is always first parameter
func DoSomething(ctx context.Context, arg string) error {
    // ...
}

// Never store in struct (usually)
type Bad struct {
    ctx context.Context  // DON'T DO THIS
}
```

### Through the Call Stack

```go
func handleRequest(w http.ResponseWriter, r *http.Request) {
    ctx := r.Context()  // Get request context
    
    user, err := getUser(ctx, userID)
    if err != nil {
        // Handle error
    }
    
    data, err := fetchData(ctx, user.ID)
    if err != nil {
        // Handle error
    }
    
    // ...
}

func getUser(ctx context.Context, id string) (*User, error) {
    // Context propagated
    return db.QueryUser(ctx, id)
}

func fetchData(ctx context.Context, userID string) ([]byte, error) {
    // Context propagated
    return api.Fetch(ctx, userID)
}
```

### In Goroutines

```go
func processItems(ctx context.Context, items []Item) error {
    g, ctx := errgroup.WithContext(ctx)
    
    for _, item := range items {
        item := item  // Capture for goroutine
        g.Go(func() error {
            return processItem(ctx, item)  // Propagate ctx
        })
    }
    
    return g.Wait()
}
```

---

## 4. Context Values

Store request-scoped data (use sparingly!).

### Setting Values

```go
type contextKey string

const (
    userIDKey    contextKey = "userID"
    requestIDKey contextKey = "requestID"
)

func WithUserID(ctx context.Context, userID string) context.Context {
    return context.WithValue(ctx, userIDKey, userID)
}

func WithRequestID(ctx context.Context, reqID string) context.Context {
    return context.WithValue(ctx, requestIDKey, reqID)
}
```

### Getting Values

```go
func GetUserID(ctx context.Context) (string, bool) {
    userID, ok := ctx.Value(userIDKey).(string)
    return userID, ok
}

func GetRequestID(ctx context.Context) string {
    if reqID, ok := ctx.Value(requestIDKey).(string); ok {
        return reqID
    }
    return ""
}
```

### Best Practices for Values

```go
// DO: Use custom key types
type contextKey string
const myKey contextKey = "myKey"

// DON'T: Use built-in types as keys
ctx = context.WithValue(ctx, "key", "value")  // Collision risk!

// DO: Store request-scoped data
// - Request ID
// - User/Auth info
// - Trace ID

// DON'T: Store optional parameters
// Pass them as function arguments instead
```

---

## 5. Handling Cancellation

### Check Done Channel

```go
func longOperation(ctx context.Context) error {
    for i := 0; i < 1000; i++ {
        select {
        case <-ctx.Done():
            return ctx.Err()
        default:
            // Continue work
        }
        
        doPartOfWork(i)
    }
    return nil
}
```

### Check Err()

```go
func process(ctx context.Context) error {
    // Quick check without blocking
    if ctx.Err() != nil {
        return ctx.Err()
    }
    
    // Do work...
}
```

### Context Errors

```go
if err := ctx.Err(); err != nil {
    switch err {
    case context.Canceled:
        fmt.Println("Context was cancelled")
    case context.DeadlineExceeded:
        fmt.Println("Context deadline exceeded")
    }
}
```

---

## 6. Common Patterns

### HTTP Handler with Timeout

```go
func handler(w http.ResponseWriter, r *http.Request) {
    ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
    defer cancel()
    
    result, err := slowOperation(ctx)
    if err != nil {
        if errors.Is(err, context.DeadlineExceeded) {
            http.Error(w, "Request timed out", http.StatusGatewayTimeout)
            return
        }
        http.Error(w, err.Error(), http.StatusInternalServerError)
        return
    }
    
    json.NewEncoder(w).Encode(result)
}
```

### Graceful Shutdown

```go
func main() {
    ctx, cancel := context.WithCancel(context.Background())
    
    // Handle shutdown signals
    sigCh := make(chan os.Signal, 1)
    signal.Notify(sigCh, syscall.SIGINT, syscall.SIGTERM)
    
    go func() {
        <-sigCh
        fmt.Println("Shutdown signal received")
        cancel()
    }()
    
    // Run server
    if err := runServer(ctx); err != nil && err != context.Canceled {
        log.Fatal(err)
    }
}
```

### Parallel Operations with Single Timeout

```go
func fetchAll(ctx context.Context, urls []string) ([]Result, error) {
    ctx, cancel := context.WithTimeout(ctx, 30*time.Second)
    defer cancel()
    
    results := make([]Result, len(urls))
    var wg sync.WaitGroup
    
    for i, url := range urls {
        wg.Add(1)
        go func(i int, url string) {
            defer wg.Done()
            results[i] = fetch(ctx, url)
        }(i, url)
    }
    
    wg.Wait()
    return results, ctx.Err()
}
```

---

## 7. Context Anti-Patterns

### Don't Store Context in Struct

```go
// BAD
type Service struct {
    ctx context.Context
}

// GOOD - pass per-call
func (s *Service) Process(ctx context.Context) error {
    // ...
}
```

### Don't Pass Nil Context

```go
// BAD
result, err := DoSomething(nil, arg)

// GOOD
result, err := DoSomething(context.Background(), arg)
```

### Don't Ignore Cancellation

```go
// BAD
func work(ctx context.Context) {
    for {
        // Never checks ctx.Done()!
        doExpensiveWork()
    }
}

// GOOD
func work(ctx context.Context) {
    for {
        select {
        case <-ctx.Done():
            return
        default:
            doExpensiveWork()
        }
    }
}
```

---

## 8. Hands-On Exercises

### Exercise 2.1: Timeout Wrapper

```go
func WithTimeout(fn func() error, timeout time.Duration) error {
    // Run fn with timeout
    // Return error if timeout exceeded
}
```

### Exercise 2.2: Request Context

Create middleware that adds request ID to context:

```go
func RequestIDMiddleware(next http.Handler) http.Handler {
    // Generate unique ID
    // Add to context
    // Call next handler
}
```

### Exercise 2.3: Cascading Cancellation

```go
// When parent cancels, all children should cancel
func processWithSubtasks(ctx context.Context) error {
    // Start 3 subtasks
    // If any fails, cancel others
    // Return first error
}
```

---

## Key Takeaways

1. **Context first parameter** - always first, never in struct
2. **Always call cancel** - use defer to avoid leaks
3. **Check Done() in loops** - enable cancellation
4. **Use values sparingly** - only for request-scoped data
5. **Propagate through calls** - don't break the chain
6. **Background() at boundaries** - main, init, tests

---

## What's Next?

Lesson 3: Worker pools and practical concurrency patterns.

