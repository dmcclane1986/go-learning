# Lesson 5: Putting It All Together

## Learning Objectives
By the end of this lesson, you will:
- Combine all concurrency concepts into a working application
- Understand how to structure concurrent Go programs
- Know best practices for concurrent code
- Be ready for the Week 3 project

---

## 1. Comprehensive Example: Task Processor

Let's build a complete task processing system that demonstrates:
- Goroutines for concurrent execution
- Channels for communication
- Select for multiplexing
- Fan-out/fan-in patterns
- Graceful shutdown

### The System

```
┌─────────────┐    ┌─────────────────────────────────────────────┐
│  Producer   │───▶│                  Workers                    │
│  (Source)   │    │   ┌────────┐  ┌────────┐  ┌────────┐       │
└─────────────┘    │   │Worker 1│  │Worker 2│  │Worker 3│       │
                   │   └────────┘  └────────┘  └────────┘       │
                   └───────────────────┬───────────────────────┘
                                       │
                                       ▼
                   ┌─────────────────────────────────────────────┐
                   │              Result Collector               │
                   │         (Fan-in + aggregation)             │
                   └─────────────────────────────────────────────┘
                                       │
                                       ▼
                                  ┌─────────┐
                                  │ Output  │
                                  └─────────┘
```

### Full Implementation

```go
package main

import (
    "context"
    "fmt"
    "math/rand"
    "sync"
    "time"
)

// Task represents work to be done
type Task struct {
    ID       int
    Data     string
    Priority int
}

// Result represents completed work
type Result struct {
    TaskID   int
    Output   string
    Duration time.Duration
    WorkerID int
}

// Producer generates tasks
func producer(ctx context.Context, count int) <-chan Task {
    tasks := make(chan Task)
    
    go func() {
        defer close(tasks)
        
        for i := 1; i <= count; i++ {
            task := Task{
                ID:       i,
                Data:     fmt.Sprintf("task-%d", i),
                Priority: rand.Intn(10),
            }
            
            select {
            case tasks <- task:
                fmt.Printf("📤 Produced task %d\n", task.ID)
            case <-ctx.Done():
                fmt.Println("Producer: context cancelled")
                return
            }
        }
        fmt.Println("Producer: all tasks sent")
    }()
    
    return tasks
}

// Worker processes tasks
func worker(ctx context.Context, id int, tasks <-chan Task, results chan<- Result) {
    for {
        select {
        case task, ok := <-tasks:
            if !ok {
                fmt.Printf("Worker %d: no more tasks\n", id)
                return
            }
            
            // Simulate processing
            start := time.Now()
            processTime := time.Duration(50+rand.Intn(200)) * time.Millisecond
            
            select {
            case <-time.After(processTime):
                // Work completed
            case <-ctx.Done():
                fmt.Printf("Worker %d: cancelled during task %d\n", id, task.ID)
                return
            }
            
            result := Result{
                TaskID:   task.ID,
                Output:   fmt.Sprintf("processed-%s", task.Data),
                Duration: time.Since(start),
                WorkerID: id,
            }
            
            select {
            case results <- result:
                fmt.Printf("✅ Worker %d completed task %d in %v\n", id, task.ID, result.Duration)
            case <-ctx.Done():
                return
            }
            
        case <-ctx.Done():
            fmt.Printf("Worker %d: shutdown\n", id)
            return
        }
    }
}

// Collector aggregates results
func collector(ctx context.Context, results <-chan Result) <-chan []Result {
    collected := make(chan []Result)
    
    go func() {
        defer close(collected)
        
        var all []Result
        for {
            select {
            case result, ok := <-results:
                if !ok {
                    collected <- all
                    return
                }
                all = append(all, result)
            case <-ctx.Done():
                collected <- all
                return
            }
        }
    }()
    
    return collected
}

func main() {
    rand.Seed(time.Now().UnixNano())
    
    // Configuration
    numTasks := 10
    numWorkers := 3
    timeout := 5 * time.Second
    
    // Context for cancellation
    ctx, cancel := context.WithTimeout(context.Background(), timeout)
    defer cancel()
    
    // Create channels
    tasks := producer(ctx, numTasks)
    results := make(chan Result, numTasks)
    
    // Start workers (fan-out)
    var wg sync.WaitGroup
    for i := 1; i <= numWorkers; i++ {
        wg.Add(1)
        go func(workerID int) {
            defer wg.Done()
            worker(ctx, workerID, tasks, results)
        }(i)
    }
    
    // Close results when all workers done
    go func() {
        wg.Wait()
        close(results)
        fmt.Println("All workers finished")
    }()
    
    // Collect results (fan-in)
    collectedCh := collector(ctx, results)
    
    // Wait for collection
    collected := <-collectedCh
    
    // Print summary
    fmt.Println("\n=== Summary ===")
    fmt.Printf("Tasks completed: %d/%d\n", len(collected), numTasks)
    
    var totalDuration time.Duration
    workerStats := make(map[int]int)
    for _, r := range collected {
        totalDuration += r.Duration
        workerStats[r.WorkerID]++
    }
    
    if len(collected) > 0 {
        fmt.Printf("Average duration: %v\n", totalDuration/time.Duration(len(collected)))
    }
    
    fmt.Println("Tasks per worker:")
    for worker, count := range workerStats {
        fmt.Printf("  Worker %d: %d tasks\n", worker, count)
    }
}
```

---

## 2. Best Practices Summary

### Do's

```go
// 1. Always handle channel closing
for value := range ch {
    // process value
}

// 2. Use context for cancellation
func worker(ctx context.Context) {
    select {
    case <-ctx.Done():
        return
    case work := <-jobs:
        // process
    }
}

// 3. Close channels in the sender
func producer(out chan<- int) {
    defer close(out)  // Sender closes
    // ...
}

// 4. Use WaitGroup for coordination
var wg sync.WaitGroup
wg.Add(n)
// ... start n goroutines
wg.Wait()

// 5. Return receive-only channels from generators
func generate() <-chan int {
    out := make(chan int)
    go func() {
        defer close(out)
        // ...
    }()
    return out
}
```

### Don'ts

```go
// 1. Don't close channel from receiver
func consumer(ch <-chan int) {
    // close(ch)  // DON'T DO THIS - might panic sender
}

// 2. Don't let goroutines leak
go func() {
    val := <-ch  // If ch never receives, this goroutine leaks forever
}()

// 3. Don't share memory without synchronization
var counter int
go func() { counter++ }()  // DATA RACE
go func() { counter++ }()

// 4. Don't use unbuffered channel as semaphore
ch := make(chan struct{})
ch <- struct{}{}  // DEADLOCK if nothing receiving

// 5. Don't ignore context cancellation
go func() {
    for {
        // Check ctx.Done() in long loops!
        heavyWork()
    }
}()
```

---

## 3. Debugging Concurrent Code

### Race Detector

```bash
go run -race main.go
go test -race ./...
```

### Detecting Goroutine Leaks

```go
import (
    "runtime"
    "testing"
)

func TestNoGoroutineLeak(t *testing.T) {
    before := runtime.NumGoroutine()
    
    // Run your concurrent code
    runConcurrentOperation()
    
    // Wait for cleanup
    time.Sleep(100 * time.Millisecond)
    
    after := runtime.NumGoroutine()
    if after > before {
        t.Errorf("Goroutine leak: before=%d, after=%d", before, after)
    }
}
```

### Stack Traces

```go
import "runtime/debug"

// Print all goroutine stacks
debug.PrintStack()

// Or use SIGQUIT (Ctrl+\) to dump all goroutines
```

---

## 4. Patterns Reference Card

### Basic Patterns

| Pattern | Use Case | Key Components |
|---------|----------|----------------|
| Generator | Produce values | `func() <-chan T`, close when done |
| Worker Pool | Parallel processing | N goroutines, shared jobs channel |
| Fan-Out | Distribute work | Multiple readers, one channel |
| Fan-In | Merge results | Multiple channels, one output |
| Pipeline | Transform data | Chain of channel-connected stages |
| Semaphore | Limit concurrency | Buffered channel as token pool |
| Done Channel | Cancellation | `chan struct{}`, close to broadcast |

### Select Patterns

```go
// Timeout
select {
case result := <-ch:
    // got result
case <-time.After(5 * time.Second):
    // timeout
}

// Non-blocking
select {
case msg := <-ch:
    // got message
default:
    // channel empty
}

// Multiple channels with cancellation
select {
case <-done:
    return
case job := <-jobs:
    process(job)
case results <- result:
    // sent
}
```

---

## 5. Preparation for Week 3 Project

### Project: Concurrent Link Checker

You'll build a program that:
1. Crawls a website starting from a URL
2. Checks all links concurrently
3. Reports broken links
4. Handles timeouts and limits depth

### Key Concepts You'll Use

- **Goroutines**: For concurrent fetching
- **Channels**: For URLs to check, results to collect
- **Select**: For timeouts on HTTP requests
- **Fan-out**: Multiple fetcher workers
- **Fan-in**: Collecting results from all workers
- **Context**: For overall timeout and cancellation
- **WaitGroup**: For knowing when all work is done

### Architecture Preview

```go
type LinkChecker struct {
    client     *http.Client
    workers    int
    maxDepth   int
    seen       map[string]bool
    seenMu     sync.Mutex
}

type CheckRequest struct {
    URL    string
    Depth  int
    Parent string
}

type CheckResult struct {
    URL        string
    StatusCode int
    Error      error
    Links      []string
}

func (lc *LinkChecker) Check(ctx context.Context, startURL string) []CheckResult {
    // Your implementation using all the patterns we learned!
}
```

---

## 6. Self-Assessment Checklist

Before moving to the project, ensure you can:

- [ ] Launch goroutines and understand their lifecycle
- [ ] Create and use buffered and unbuffered channels
- [ ] Close channels correctly (sender closes)
- [ ] Use select for timeouts and multiplexing
- [ ] Implement fan-out (multiple workers)
- [ ] Implement fan-in (merge channels)
- [ ] Use WaitGroup for coordination
- [ ] Handle cancellation with context
- [ ] Detect and avoid data races
- [ ] Debug goroutine issues

---

## Key Takeaways

1. **Combine patterns** - real programs use multiple patterns together
2. **Context is essential** - always pass context for cancellation
3. **Close in sender** - the producer closes the channel
4. **Use the race detector** - run tests with `-race`
5. **Graceful shutdown matters** - handle cancellation properly
6. **WaitGroup + close** - common pattern for fan-out/fan-in

---

## What's Next?

Time for the Week 3 Project! Build a concurrent link checker that puts all these concepts into practice. You'll create a real tool that can crawl websites and find broken links - concurrently and efficiently.

