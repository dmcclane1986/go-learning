# Lesson 1: Goroutines - Lightweight Concurrency

## Learning Objectives
By the end of this lesson, you will:
- Understand what goroutines are and how they differ from threads
- Launch and manage goroutines effectively
- Know the Go scheduler basics
- Avoid common goroutine pitfalls

---

## 1. What is a Goroutine?

A goroutine is a lightweight thread managed by the Go runtime. They're the foundation of Go's concurrency model.

### Python Comparison

```python
# Python threading - heavyweight OS threads
import threading

def task():
    print("Hello from thread")

thread = threading.Thread(target=task)
thread.start()
thread.join()
```

### Go's Approach

```go
// Go goroutines - lightweight, multiplexed onto OS threads
func task() {
    fmt.Println("Hello from goroutine")
}

go task()  // That's it! The 'go' keyword launches a goroutine
```

### Key Differences

| Feature | OS Threads | Goroutines |
|---------|-----------|------------|
| Stack size | Fixed ~1-2MB | Dynamic, starts ~2KB |
| Creation cost | Expensive | Very cheap |
| Context switch | Slow (kernel) | Fast (user space) |
| Typical count | Hundreds | Hundreds of thousands |
| Management | OS | Go runtime |

---

## 2. Launching Goroutines

### Basic Syntax

```go
// Launch a function as a goroutine
go myFunction()

// Launch with arguments
go myFunction(arg1, arg2)

// Launch anonymous function
go func() {
    fmt.Println("Anonymous goroutine")
}()

// Launch anonymous function with arguments
go func(msg string) {
    fmt.Println(msg)
}("Hello!")
```

### Important: Main Doesn't Wait

```go
func main() {
    go func() {
        fmt.Println("Goroutine executing")
    }()
    
    // Main exits immediately - goroutine may not complete!
    fmt.Println("Main exiting")
}
// Output: "Main exiting" (goroutine message may not appear)
```

### Waiting for Goroutines (Preview)

```go
func main() {
    var wg sync.WaitGroup
    wg.Add(1)  // Tell WaitGroup we're adding 1 goroutine
    
    go func() {
        defer wg.Done()  // Signal completion
        fmt.Println("Goroutine executing")
    }()
    
    wg.Wait()  // Block until all goroutines complete
    fmt.Println("Main exiting")
}
// Output: "Goroutine executing" then "Main exiting"
```

---

## 3. Goroutines Execute Concurrently

```go
func printNumbers(name string) {
    for i := 1; i <= 5; i++ {
        fmt.Printf("%s: %d\n", name, i)
        time.Sleep(100 * time.Millisecond)
    }
}

func main() {
    go printNumbers("A")
    go printNumbers("B")
    go printNumbers("C")
    
    time.Sleep(time.Second)  // Wait for goroutines (bad practice, for demo only)
}

// Output (interleaved - order varies):
// A: 1
// C: 1
// B: 1
// A: 2
// B: 2
// C: 2
// ...
```

### Concurrent vs Parallel

- **Concurrent**: Multiple tasks making progress (can be on one CPU)
- **Parallel**: Multiple tasks executing simultaneously (multiple CPUs)

Go makes concurrency easy. The runtime handles parallelism automatically based on `GOMAXPROCS`.

```go
// Check/set maximum parallel execution
import "runtime"

fmt.Println(runtime.GOMAXPROCS(0))  // Get current value (usually = CPU cores)
runtime.GOMAXPROCS(4)                // Set to 4 OS threads
```

---

## 4. The Go Scheduler

The Go runtime includes a sophisticated scheduler (often called "GMP"):

- **G** = Goroutine
- **M** = Machine (OS thread)
- **P** = Processor (logical processor, limited by GOMAXPROCS)

```
┌─────────────────────────────────────────────────┐
│                   Go Runtime                     │
│                                                  │
│  ┌──────┐  ┌──────┐  ┌──────┐  ... thousands    │
│  │  G1  │  │  G2  │  │  G3  │                   │
│  └──────┘  └──────┘  └──────┘                   │
│       │         │         │                      │
│       └─────────┼─────────┘                      │
│                 ▼                                │
│  ┌──────────────────────────────────┐           │
│  │    Scheduler (P processors)      │           │
│  └──────────────────────────────────┘           │
│                 │                                │
│       ┌─────────┼─────────┐                      │
│       ▼         ▼         ▼                      │
│    ┌────┐    ┌────┐    ┌────┐                   │
│    │ M1 │    │ M2 │    │ M3 │  OS Threads       │
│    └────┘    └────┘    └────┘                   │
└─────────────────────────────────────────────────┘
```

### How It Works

1. Goroutines are scheduled onto a small number of OS threads
2. When a goroutine blocks (I/O, channel, etc.), the scheduler runs another
3. Work stealing: idle processors steal goroutines from busy ones

### Cooperative Scheduling

Goroutines yield at specific points:
- Channel operations
- Function calls (sometimes)
- I/O operations
- `runtime.Gosched()` (explicit yield)

```go
// Tight loop without yielding - can starve other goroutines
go func() {
    for {
        // Infinite loop with no I/O or channel ops
        // Other goroutines may not run!
    }
}()

// Better: Add explicit yield point if needed
go func() {
    for {
        runtime.Gosched()  // Let other goroutines run
    }
}()
```

---

## 5. Common Patterns

### Fire and Forget

```go
// Launch a goroutine and don't wait for it
go logRequest(request)
go sendAnalytics(event)
```

### Worker Pattern (Preview)

```go
func worker(id int, jobs <-chan int) {
    for job := range jobs {
        fmt.Printf("Worker %d processing job %d\n", id, job)
    }
}

// Launch multiple workers
for i := 1; i <= 3; i++ {
    go worker(i, jobs)
}
```

### Timeout Pattern (Preview)

```go
go func() {
    select {
    case result := <-doWork():
        fmt.Println("Got result:", result)
    case <-time.After(5 * time.Second):
        fmt.Println("Timeout!")
    }
}()
```

---

## 6. Common Mistakes

### Mistake 1: Closure Variable Capture

```go
// WRONG - all goroutines see the same value of i
for i := 0; i < 5; i++ {
    go func() {
        fmt.Println(i)  // Probably prints "5" five times
    }()
}

// CORRECT - pass i as argument
for i := 0; i < 5; i++ {
    go func(n int) {
        fmt.Println(n)  // Prints 0, 1, 2, 3, 4 (in some order)
    }(i)
}

// ALSO CORRECT (Go 1.22+) - loop vars are per-iteration
for i := 0; i < 5; i++ {
    go func() {
        fmt.Println(i)  // Works correctly in Go 1.22+
    }()
}
```

### Mistake 2: Goroutine Leak

```go
// WRONG - goroutine runs forever if channel never receives
func leaky() {
    ch := make(chan int)
    go func() {
        val := <-ch  // Blocks forever if nothing sends to ch
        fmt.Println(val)
    }()
    // Returns without sending to ch - goroutine leaked!
}

// CORRECT - use context for cancellation
func notLeaky(ctx context.Context) {
    ch := make(chan int)
    go func() {
        select {
        case val := <-ch:
            fmt.Println(val)
        case <-ctx.Done():
            return  // Clean exit on cancellation
        }
    }()
}
```

### Mistake 3: Race Condition

```go
// WRONG - multiple goroutines accessing shared variable
counter := 0
for i := 0; i < 1000; i++ {
    go func() {
        counter++  // DATA RACE!
    }()
}
// counter might be less than 1000 due to race

// CORRECT - use synchronization (mutex or atomic)
var counter int64
for i := 0; i < 1000; i++ {
    go func() {
        atomic.AddInt64(&counter, 1)  // Thread-safe
    }()
}
```

---

## 7. Debugging Goroutines

### Detecting Data Races

```bash
# Run with race detector
go run -race main.go
go test -race ./...
```

### Viewing Goroutine Stack Traces

```go
import "runtime/pprof"

// Dump all goroutine stacks to stderr
pprof.Lookup("goroutine").WriteTo(os.Stderr, 1)
```

### Runtime Stats

```go
fmt.Printf("Number of goroutines: %d\n", runtime.NumGoroutine())
```

---

## 8. Hands-On Exercises

### Exercise 1.1: Basic Goroutines

Write a program that:
1. Launches 5 goroutines
2. Each prints its ID and a message
3. Main waits for all to complete using `time.Sleep` (we'll learn better ways later)

### Exercise 1.2: Concurrent Downloads (Simulated)

```go
func downloadFile(url string) {
    fmt.Printf("Starting download: %s\n", url)
    time.Sleep(time.Duration(rand.Intn(3)) * time.Second)  // Simulate download
    fmt.Printf("Finished download: %s\n", url)
}

// Launch concurrent downloads for these URLs:
urls := []string{
    "http://example.com/file1.txt",
    "http://example.com/file2.txt",
    "http://example.com/file3.txt",
}
```

### Exercise 1.3: Fix the Bug

Find and fix the race condition:

```go
func main() {
    results := make([]int, 0)
    
    for i := 0; i < 10; i++ {
        go func(n int) {
            results = append(results, n*n)  // Bug!
        }(i)
    }
    
    time.Sleep(time.Second)
    fmt.Println(results)
}
```

---

## Key Takeaways

1. **`go func()`** launches a goroutine - that's all it takes
2. **Goroutines are cheap** - create thousands without worry
3. **Main doesn't wait** - you need synchronization
4. **Closure captures are tricky** - pass values as arguments
5. **Shared state = danger** - we'll learn proper synchronization next
6. **Use `-race` flag** to detect data races

---

## What's Next?

Goroutines alone aren't very useful - they need to communicate. In Lesson 2, we'll learn about channels: Go's primary mechanism for goroutine communication and synchronization.

