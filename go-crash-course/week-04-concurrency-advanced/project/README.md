# Week 4 Project: Rate-Limited Parallel API Client

## Overview

Build a production-ready API client that:
- Makes concurrent requests with bounded parallelism
- Respects rate limits
- Handles graceful shutdown
- Retries failed requests
- Provides metrics

## Features

1. **Bounded Concurrency**: Maximum N concurrent requests
2. **Rate Limiting**: Max requests per second
3. **Retries**: Exponential backoff on failure
4. **Graceful Shutdown**: Complete in-flight, cancel pending
5. **Metrics**: Success/failure counts, latencies

## Project Structure

```
project/
├── go.mod
├── main.go
├── client/
│   ├── client.go      # Main client
│   ├── limiter.go     # Rate limiter
│   ├── pool.go        # Worker pool
│   └── retry.go       # Retry logic
├── metrics/
│   └── metrics.go     # Statistics tracking
└── README.md
```

## Core Types

```go
// client/client.go

type Config struct {
    MaxConcurrent   int           // Max parallel requests
    RequestsPerSec  float64       // Rate limit
    Timeout         time.Duration // Per-request timeout
    MaxRetries      int           // Max retry attempts
    RetryBaseDelay  time.Duration // Initial retry delay
}

type Request struct {
    ID     string
    URL    string
    Method string
    Body   []byte
}

type Response struct {
    RequestID  string
    StatusCode int
    Body       []byte
    Duration   time.Duration
    Error      error
    Attempts   int
}

type Client struct {
    config  Config
    client  *http.Client
    metrics *metrics.Metrics
}

func New(config Config) *Client
func (c *Client) Do(ctx context.Context, reqs []Request) []Response
func (c *Client) Metrics() *metrics.Metrics
```

## Implementation Guide

### Rate Limiter

```go
// client/limiter.go
type Limiter struct {
    limiter *rate.Limiter
}

func NewLimiter(rps float64) *Limiter {
    return &Limiter{
        limiter: rate.NewLimiter(rate.Limit(rps), 1),
    }
}

func (l *Limiter) Wait(ctx context.Context) error {
    return l.limiter.Wait(ctx)
}
```

### Worker Pool

```go
// client/pool.go
func (c *Client) processRequests(ctx context.Context, reqs []Request) []Response {
    jobs := make(chan Request, len(reqs))
    results := make(chan Response, len(reqs))
    
    // Create semaphore for bounded concurrency
    sem := make(chan struct{}, c.config.MaxConcurrent)
    
    var wg sync.WaitGroup
    for _, req := range reqs {
        wg.Add(1)
        go func(req Request) {
            defer wg.Done()
            
            // Acquire semaphore
            select {
            case sem <- struct{}{}:
                defer func() { <-sem }()
            case <-ctx.Done():
                results <- Response{RequestID: req.ID, Error: ctx.Err()}
                return
            }
            
            // Wait for rate limiter
            if err := c.limiter.Wait(ctx); err != nil {
                results <- Response{RequestID: req.ID, Error: err}
                return
            }
            
            // Execute with retry
            results <- c.executeWithRetry(ctx, req)
        }(req)
    }
    
    go func() {
        wg.Wait()
        close(results)
    }()
    
    // Collect results
    responses := make([]Response, 0, len(reqs))
    for r := range results {
        responses = append(responses, r)
    }
    return responses
}
```

### Retry Logic

```go
// client/retry.go
func (c *Client) executeWithRetry(ctx context.Context, req Request) Response {
    var lastErr error
    
    for attempt := 0; attempt <= c.config.MaxRetries; attempt++ {
        if attempt > 0 {
            delay := c.config.RetryBaseDelay * time.Duration(1<<(attempt-1))
            select {
            case <-time.After(delay):
            case <-ctx.Done():
                return Response{RequestID: req.ID, Error: ctx.Err(), Attempts: attempt}
            }
        }
        
        resp, err := c.execute(ctx, req)
        resp.Attempts = attempt + 1
        
        if err == nil && resp.StatusCode < 500 {
            return resp
        }
        
        lastErr = err
        if err == nil {
            lastErr = fmt.Errorf("server error: %d", resp.StatusCode)
        }
    }
    
    return Response{RequestID: req.ID, Error: lastErr, Attempts: c.config.MaxRetries + 1}
}
```

### Metrics

```go
// metrics/metrics.go
type Metrics struct {
    mu           sync.RWMutex
    TotalRequests int64
    Successful    int64
    Failed        int64
    Retried       int64
    TotalLatency  time.Duration
    MinLatency    time.Duration
    MaxLatency    time.Duration
}

func (m *Metrics) Record(resp Response) {
    m.mu.Lock()
    defer m.mu.Unlock()
    
    m.TotalRequests++
    m.TotalLatency += resp.Duration
    
    if resp.Error != nil {
        m.Failed++
    } else {
        m.Successful++
    }
    
    if resp.Attempts > 1 {
        m.Retried++
    }
    
    if m.MinLatency == 0 || resp.Duration < m.MinLatency {
        m.MinLatency = resp.Duration
    }
    if resp.Duration > m.MaxLatency {
        m.MaxLatency = resp.Duration
    }
}

func (m *Metrics) Summary() string {
    m.mu.RLock()
    defer m.mu.RUnlock()
    
    avgLatency := time.Duration(0)
    if m.TotalRequests > 0 {
        avgLatency = m.TotalLatency / time.Duration(m.TotalRequests)
    }
    
    return fmt.Sprintf(
        "Total: %d, Success: %d, Failed: %d, Retried: %d\n"+
        "Latency: min=%v, avg=%v, max=%v",
        m.TotalRequests, m.Successful, m.Failed, m.Retried,
        m.MinLatency, avgLatency, m.MaxLatency,
    )
}
```

## CLI Usage

```bash
# Fetch multiple URLs
apiclient -urls urls.txt -workers 10 -rps 5

# With timeout
apiclient -timeout 5s -urls urls.txt

# With retries
apiclient -retries 3 -urls urls.txt
```

## Testing

Create a test server and verify:

```go
func TestClient(t *testing.T) {
    // Create test server
    server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
        time.Sleep(10 * time.Millisecond)
        w.WriteHeader(200)
    }))
    defer server.Close()
    
    // Create client
    client := New(Config{
        MaxConcurrent:  5,
        RequestsPerSec: 100,
        Timeout:        time.Second,
    })
    
    // Create requests
    reqs := make([]Request, 100)
    for i := range reqs {
        reqs[i] = Request{ID: fmt.Sprint(i), URL: server.URL}
    }
    
    // Execute
    ctx := context.Background()
    responses := client.Do(ctx, reqs)
    
    // Verify
    for _, r := range responses {
        if r.Error != nil {
            t.Errorf("Request %s failed: %v", r.RequestID, r.Error)
        }
    }
    
    t.Log(client.Metrics().Summary())
}
```

## Stretch Goals

1. **Circuit Breaker**: Stop requests when error rate is high
2. **Priority Queues**: Process important requests first  
3. **Request Deduplication**: Don't repeat identical requests
4. **Persistent Retry Queue**: Resume after restart
5. **Prometheus Metrics**: Export for monitoring

## Submission Checklist

- [ ] Bounded concurrency works correctly
- [ ] Rate limiting is accurate
- [ ] Retries use exponential backoff
- [ ] Graceful shutdown completes in-flight requests
- [ ] Metrics are accurate
- [ ] No race conditions (`go test -race` passes)
- [ ] No goroutine leaks
- [ ] Context cancellation is respected

## Learning Outcomes

By completing this project:

1. **sync primitives**: Mutex, WaitGroup, semaphore
2. **Rate limiting**: golang.org/x/time/rate
3. **Context**: Cancellation and timeouts
4. **Graceful shutdown**: Completing in-flight work
5. **Metrics**: Thread-safe statistics
6. **Retry patterns**: Exponential backoff

