# Week 4 Exercises: Advanced Concurrency

## Exercise 4.1: Mutex Practice

Create a thread-safe counter that can be incremented by multiple goroutines.

```go
package main

import (
    "fmt"
    "sync"
)

type SafeCounter struct {
    // TODO: Add mutex and value
}

func (c *SafeCounter) Inc() {
    // TODO: Implement thread-safe increment
}

func (c *SafeCounter) Value() int {
    // TODO: Implement thread-safe read
}

func main() {
    counter := &SafeCounter{}
    var wg sync.WaitGroup

    // Spawn 1000 goroutines, each incrementing 100 times
    for i := 0; i < 1000; i++ {
        wg.Add(1)
        go func() {
            defer wg.Done()
            for j := 0; j < 100; j++ {
                counter.Inc()
            }
        }()
    }

    wg.Wait()
    fmt.Println("Final count:", counter.Value()) // Should be 100000
}
```

**Expected Output**: `Final count: 100000`

---

## Exercise 4.2: RWMutex for Read-Heavy Workloads

Implement a cache that uses RWMutex for better read performance:

```go
package main

import (
    "fmt"
    "sync"
    "time"
)

type Cache struct {
    // TODO: Use RWMutex for read-heavy access
    data map[string]string
}

func NewCache() *Cache {
    return &Cache{
        data: make(map[string]string),
    }
}

func (c *Cache) Set(key, value string) {
    // TODO: Use write lock
}

func (c *Cache) Get(key string) (string, bool) {
    // TODO: Use read lock
}

func main() {
    cache := NewCache()
    var wg sync.WaitGroup

    // Writer goroutine
    wg.Add(1)
    go func() {
        defer wg.Done()
        for i := 0; i < 10; i++ {
            cache.Set(fmt.Sprintf("key%d", i), fmt.Sprintf("value%d", i))
            time.Sleep(10 * time.Millisecond)
        }
    }()

    // Multiple reader goroutines
    for i := 0; i < 5; i++ {
        wg.Add(1)
        go func(id int) {
            defer wg.Done()
            for j := 0; j < 20; j++ {
                key := fmt.Sprintf("key%d", j%10)
                if val, ok := cache.Get(key); ok {
                    fmt.Printf("Reader %d: %s = %s\n", id, key, val)
                }
                time.Sleep(5 * time.Millisecond)
            }
        }(i)
    }

    wg.Wait()
}
```

---

## Exercise 4.3: Context with Timeout

Create a function that simulates a slow API call with timeout support:

```go
package main

import (
    "context"
    "fmt"
    "time"
)

func slowAPICall(ctx context.Context, delay time.Duration) (string, error) {
    // TODO: Implement a function that:
    // 1. Simulates work by sleeping for 'delay' duration
    // 2. Returns "success" if completed
    // 3. Returns ctx.Err() if context is cancelled/timed out
    // Hint: Use select with time.After and ctx.Done()
}

func main() {
    // Test 1: Should succeed (2s timeout, 1s work)
    ctx1, cancel1 := context.WithTimeout(context.Background(), 2*time.Second)
    defer cancel1()
    
    result, err := slowAPICall(ctx1, 1*time.Second)
    if err != nil {
        fmt.Println("Test 1 failed:", err)
    } else {
        fmt.Println("Test 1 passed:", result)
    }

    // Test 2: Should timeout (500ms timeout, 2s work)
    ctx2, cancel2 := context.WithTimeout(context.Background(), 500*time.Millisecond)
    defer cancel2()
    
    result, err = slowAPICall(ctx2, 2*time.Second)
    if err != nil {
        fmt.Println("Test 2 correctly timed out:", err)
    } else {
        fmt.Println("Test 2 unexpectedly succeeded:", result)
    }
}
```

---

## Exercise 4.4: Worker Pool Implementation

Build a simple worker pool from scratch:

```go
package main

import (
    "fmt"
    "sync"
    "time"
)

type Job struct {
    ID   int
    Data string
}

type Result struct {
    JobID  int
    Output string
}

func worker(id int, jobs <-chan Job, results chan<- Result, wg *sync.WaitGroup) {
    // TODO: Implement worker that:
    // 1. Reads jobs from jobs channel
    // 2. Processes each job (simulate with time.Sleep)
    // 3. Sends results to results channel
    // 4. Calls wg.Done() when jobs channel is closed
}

func main() {
    numWorkers := 3
    numJobs := 10

    jobs := make(chan Job, numJobs)
    results := make(chan Result, numJobs)
    var wg sync.WaitGroup

    // Start workers
    for i := 1; i <= numWorkers; i++ {
        wg.Add(1)
        go worker(i, jobs, results, &wg)
    }

    // Send jobs
    for i := 1; i <= numJobs; i++ {
        jobs <- Job{ID: i, Data: fmt.Sprintf("task-%d", i)}
    }
    close(jobs)

    // Wait for workers and close results
    go func() {
        wg.Wait()
        close(results)
    }()

    // Collect results
    for result := range results {
        fmt.Printf("Job %d completed: %s\n", result.JobID, result.Output)
    }
}
```

---

## Exercise 4.5: Graceful Shutdown

Implement a service that gracefully shuts down when signaled:

```go
package main

import (
    "context"
    "fmt"
    "os"
    "os/signal"
    "syscall"
    "time"
)

type Service struct {
    // TODO: Add fields for shutdown coordination
}

func NewService() *Service {
    // TODO: Initialize service
}

func (s *Service) Start(ctx context.Context) {
    // TODO: Start a goroutine that:
    // 1. Does periodic work (print "working..." every second)
    // 2. Stops gracefully when context is cancelled
    // 3. Prints "service stopped" when done
}

func (s *Service) Wait() {
    // TODO: Wait for service to complete shutdown
}

func main() {
    // Create context that cancels on SIGINT/SIGTERM
    ctx, cancel := context.WithCancel(context.Background())
    
    // Handle shutdown signals
    sigCh := make(chan os.Signal, 1)
    signal.Notify(sigCh, syscall.SIGINT, syscall.SIGTERM)
    
    go func() {
        sig := <-sigCh
        fmt.Printf("\nReceived %v, initiating shutdown...\n", sig)
        cancel()
    }()

    // Start service
    svc := NewService()
    svc.Start(ctx)
    
    fmt.Println("Service started. Press Ctrl+C to stop.")
    
    // Wait for graceful shutdown
    svc.Wait()
    fmt.Println("Shutdown complete.")
}
```

---

## Exercise 4.6: Detect Race Conditions

Run your code with the race detector:

```bash
go run -race main.go
```

Create a program with an intentional race condition, then fix it:

```go
package main

import (
    "fmt"
    "time"
)

func main() {
    counter := 0 // Intentional: shared variable without synchronization

    for i := 0; i < 100; i++ {
        go func() {
            counter++ // RACE CONDITION!
        }()
    }

    time.Sleep(time.Second)
    fmt.Println("Counter:", counter) // Undefined behavior!
}
```

**Task**: Fix this race condition using:
1. A Mutex
2. A channel
3. sync/atomic

---

## Solutions

<details>
<summary>Click to reveal Exercise 4.1 Solution</summary>

```go
type SafeCounter struct {
    mu    sync.Mutex
    value int
}

func (c *SafeCounter) Inc() {
    c.mu.Lock()
    defer c.mu.Unlock()
    c.value++
}

func (c *SafeCounter) Value() int {
    c.mu.Lock()
    defer c.mu.Unlock()
    return c.value
}
```
</details>

<details>
<summary>Click to reveal Exercise 4.3 Solution</summary>

```go
func slowAPICall(ctx context.Context, delay time.Duration) (string, error) {
    select {
    case <-time.After(delay):
        return "success", nil
    case <-ctx.Done():
        return "", ctx.Err()
    }
}
```
</details>

<details>
<summary>Click to reveal Exercise 4.4 Solution</summary>

```go
func worker(id int, jobs <-chan Job, results chan<- Result, wg *sync.WaitGroup) {
    defer wg.Done()
    for job := range jobs {
        fmt.Printf("Worker %d processing job %d\n", id, job.ID)
        time.Sleep(100 * time.Millisecond) // Simulate work
        results <- Result{
            JobID:  job.ID,
            Output: fmt.Sprintf("processed: %s", job.Data),
        }
    }
}
```
</details>

