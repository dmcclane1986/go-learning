# Lesson 3: Worker Pools

## Learning Objectives
By the end of this lesson, you will:
- Build production-quality worker pools
- Handle graceful shutdown
- Implement backpressure
- Use errgroup for coordinated work

---

## 1. Basic Worker Pool

```go
type Job struct {
    ID   int
    Data string
}

type Result struct {
    JobID  int
    Output string
    Error  error
}

func WorkerPool(ctx context.Context, numWorkers int, jobs <-chan Job) <-chan Result {
    results := make(chan Result)
    var wg sync.WaitGroup
    
    for i := 0; i < numWorkers; i++ {
        wg.Add(1)
        go func(workerID int) {
            defer wg.Done()
            for job := range jobs {
                select {
                case <-ctx.Done():
                    return
                default:
                }
                
                result := process(job)
                
                select {
                case results <- result:
                case <-ctx.Done():
                    return
                }
            }
        }(i)
    }
    
    go func() {
        wg.Wait()
        close(results)
    }()
    
    return results
}
```

---

## 2. Semaphore for Bounded Concurrency

```go
type Semaphore struct {
    sem chan struct{}
}

func NewSemaphore(size int) *Semaphore {
    return &Semaphore{
        sem: make(chan struct{}, size),
    }
}

func (s *Semaphore) Acquire(ctx context.Context) error {
    select {
    case s.sem <- struct{}{}:
        return nil
    case <-ctx.Done():
        return ctx.Err()
    }
}

func (s *Semaphore) Release() {
    <-s.sem
}

// Usage
func processWithLimit(ctx context.Context, items []Item, limit int) error {
    sem := NewSemaphore(limit)
    var wg sync.WaitGroup
    
    for _, item := range items {
        if err := sem.Acquire(ctx); err != nil {
            return err
        }
        
        wg.Add(1)
        go func(item Item) {
            defer wg.Done()
            defer sem.Release()
            processItem(ctx, item)
        }(item)
    }
    
    wg.Wait()
    return nil
}
```

---

## 3. errgroup - Coordinated Goroutines

The `golang.org/x/sync/errgroup` package provides synchronized error handling.

```go
import "golang.org/x/sync/errgroup"

func fetchAll(ctx context.Context, urls []string) ([]string, error) {
    g, ctx := errgroup.WithContext(ctx)
    results := make([]string, len(urls))
    
    for i, url := range urls {
        i, url := i, url  // Capture
        g.Go(func() error {
            data, err := fetch(ctx, url)
            if err != nil {
                return err
            }
            results[i] = data
            return nil
        })
    }
    
    if err := g.Wait(); err != nil {
        return nil, err  // First error
    }
    return results, nil
}
```

### errgroup Benefits

1. **First error cancels all** - automatic via context
2. **Waits for all** - or until error
3. **Clean API** - just `g.Go()` and `g.Wait()`

### With Limit (Go 1.20+)

```go
g, ctx := errgroup.WithContext(ctx)
g.SetLimit(10)  // Maximum 10 concurrent

for _, url := range urls {
    url := url
    g.Go(func() error {
        return fetch(ctx, url)
    })
}
```

---

## 4. Producer-Consumer with Backpressure

```go
func Pipeline(ctx context.Context) error {
    // Buffered channel provides backpressure
    jobs := make(chan Job, 100)
    
    // Producer
    g, ctx := errgroup.WithContext(ctx)
    g.Go(func() error {
        defer close(jobs)
        for i := 0; i < 1000; i++ {
            select {
            case jobs <- Job{ID: i}:
            case <-ctx.Done():
                return ctx.Err()
            }
        }
        return nil
    })
    
    // Consumers
    results := make(chan Result, 100)
    for i := 0; i < 5; i++ {
        g.Go(func() error {
            for job := range jobs {
                result := process(job)
                select {
                case results <- result:
                case <-ctx.Done():
                    return ctx.Err()
                }
            }
            return nil
        })
    }
    
    // Close results when done
    go func() {
        g.Wait()
        close(results)
    }()
    
    // Collect
    for result := range results {
        fmt.Println(result)
    }
    
    return g.Wait()
}
```

---

## 5. Graceful Shutdown Pattern

```go
type Pool struct {
    jobs     chan Job
    results  chan Result
    workers  int
    wg       sync.WaitGroup
    shutdown chan struct{}
    done     chan struct{}
}

func NewPool(workers, queueSize int) *Pool {
    return &Pool{
        jobs:     make(chan Job, queueSize),
        results:  make(chan Result, queueSize),
        workers:  workers,
        shutdown: make(chan struct{}),
        done:     make(chan struct{}),
    }
}

func (p *Pool) Start() {
    for i := 0; i < p.workers; i++ {
        p.wg.Add(1)
        go p.worker(i)
    }
    
    go func() {
        p.wg.Wait()
        close(p.results)
        close(p.done)
    }()
}

func (p *Pool) worker(id int) {
    defer p.wg.Done()
    
    for {
        select {
        case <-p.shutdown:
            // Drain remaining jobs
            for job := range p.jobs {
                p.results <- process(job)
            }
            return
        case job, ok := <-p.jobs:
            if !ok {
                return
            }
            p.results <- process(job)
        }
    }
}

func (p *Pool) Submit(job Job) {
    p.jobs <- job
}

func (p *Pool) Shutdown() {
    close(p.shutdown)  // Signal shutdown
    close(p.jobs)      // No more jobs
    <-p.done           // Wait for completion
}

func (p *Pool) Results() <-chan Result {
    return p.results
}
```

---

## 6. Rate-Limited Worker Pool

```go
type RateLimitedPool struct {
    jobs    chan Job
    results chan Result
    limiter *rate.Limiter
}

func NewRateLimitedPool(workers int, rps float64) *RateLimitedPool {
    return &RateLimitedPool{
        jobs:    make(chan Job, 100),
        results: make(chan Result, 100),
        limiter: rate.NewLimiter(rate.Limit(rps), 1),
    }
}

func (p *RateLimitedPool) worker(ctx context.Context) {
    for job := range p.jobs {
        // Wait for rate limiter
        if err := p.limiter.Wait(ctx); err != nil {
            p.results <- Result{Error: err}
            continue
        }
        
        p.results <- process(job)
    }
}
```

---

## 7. Dynamic Worker Scaling

```go
type DynamicPool struct {
    jobs       chan Job
    results    chan Result
    minWorkers int
    maxWorkers int
    workers    int32
    mu         sync.Mutex
}

func (p *DynamicPool) scaleUp() {
    p.mu.Lock()
    defer p.mu.Unlock()
    
    current := atomic.LoadInt32(&p.workers)
    if int(current) >= p.maxWorkers {
        return
    }
    
    atomic.AddInt32(&p.workers, 1)
    go p.worker()
}

func (p *DynamicPool) worker() {
    defer atomic.AddInt32(&p.workers, -1)
    
    idle := time.NewTimer(30 * time.Second)
    defer idle.Stop()
    
    for {
        select {
        case job, ok := <-p.jobs:
            if !ok {
                return
            }
            idle.Reset(30 * time.Second)
            p.results <- process(job)
        case <-idle.C:
            // Scale down if above minimum
            if atomic.LoadInt32(&p.workers) > int32(p.minWorkers) {
                return
            }
            idle.Reset(30 * time.Second)
        }
    }
}
```

---

## 8. Hands-On Exercises

### Exercise 3.1: Retry Worker Pool

```go
// Workers that retry failed jobs
type RetryPool struct {
    maxRetries int
    // ...
}

func (p *RetryPool) Submit(job Job)
func (p *RetryPool) Results() <-chan Result
```

### Exercise 3.2: Priority Queue Pool

```go
// Workers that process high-priority jobs first
type PriorityPool struct {
    // High, Normal, Low priority queues
}
```

### Exercise 3.3: Circuit Breaker Pool

```go
// Workers with circuit breaker pattern
// Stop processing if error rate too high
```

---

## Key Takeaways

1. **Bounded channels for backpressure** - prevent memory issues
2. **errgroup for coordination** - first error cancels all
3. **Graceful shutdown** - drain queues, wait for completion
4. **Rate limiting protects downstream** - use rate.Limiter
5. **Context everywhere** - enables cancellation
6. **WaitGroup + close** - standard completion pattern

---

## What's Next?

Lesson 4: Common pitfalls - race conditions, deadlocks, and goroutine leaks.

