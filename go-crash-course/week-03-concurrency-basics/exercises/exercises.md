# Week 3 Exercises: Concurrency Basics

Complete these exercises to master goroutines, channels, and concurrent patterns.

---

## Exercise Set 1: Goroutines

### 1.1 Concurrent Counter

Fix this code to correctly count to 1000:

```go
func main() {
    counter := 0
    
    for i := 0; i < 1000; i++ {
        go func() {
            counter++
        }()
    }
    
    time.Sleep(time.Second)
    fmt.Println(counter)  // Should print 1000
}
```

### 1.2 Parallel Summation

Calculate the sum of numbers 1-100 using 10 goroutines, each handling 10 numbers:

```go
func parallelSum() int {
    // Goroutine 1: sum 1-10
    // Goroutine 2: sum 11-20
    // ... etc
    // Combine results
}
```

### 1.3 Goroutine Identification

Print which goroutine is running:

```go
func main() {
    for i := 0; i < 5; i++ {
        go printID(i)
    }
    // Wait for all to complete
}

// Output should show all IDs 0-4 (in any order)
```

---

## Exercise Set 2: Channels

### 2.1 Ping Pong

Implement ping pong between two goroutines:

```go
func main() {
    ping := make(chan int)
    pong := make(chan int)
    
    // Player 1: receive from ping, increment, send to pong
    // Player 2: receive from pong, increment, send to ping
    
    // Start with 0, stop when value reaches 10
    // Print the value at each step
}
```

### 2.2 Pipeline

Create a 3-stage pipeline:
1. Generate numbers 1-10
2. Square each number
3. Sum all squares

```go
func generate() <-chan int { /* TODO */ }
func square(in <-chan int) <-chan int { /* TODO */ }
func sum(in <-chan int) int { /* TODO */ }

func main() {
    total := sum(square(generate()))
    fmt.Println(total)  // Should print 385 (1+4+9+16+25+36+49+64+81+100)
}
```

### 2.3 Buffered Channel Quiz

What will this print? Explain why.

```go
func main() {
    ch := make(chan int, 2)
    ch <- 1
    ch <- 2
    fmt.Println(<-ch)
    ch <- 3
    fmt.Println(<-ch)
    fmt.Println(<-ch)
}
```

---

## Exercise Set 3: Select

### 3.1 Timeout

Implement a function with timeout:

```go
func fetchWithTimeout(timeout time.Duration) (string, error) {
    // Simulate a fetch that takes 1-3 seconds
    // Return error if timeout exceeded
}

// Test with 2 second timeout
result, err := fetchWithTimeout(2 * time.Second)
```

### 3.2 First Result

Get the first result from multiple concurrent operations:

```go
func race(funcs ...func() int) int {
    // Run all functions concurrently
    // Return the first result
}

// Test
first := race(
    func() int { time.Sleep(100*time.Millisecond); return 1 },
    func() int { time.Sleep(200*time.Millisecond); return 2 },
    func() int { time.Sleep(50*time.Millisecond); return 3 },
)
fmt.Println(first)  // Should print 3
```

### 3.3 Non-blocking Send

Implement a logging function that doesn't block:

```go
var logCh = make(chan string, 100)

func log(msg string) {
    // Send to logCh if possible
    // Don't block if channel is full
}

func logProcessor() {
    // Process logs from logCh
}
```

---

## Exercise Set 4: Patterns

### 4.1 Worker Pool

Implement a worker pool:

```go
type Job struct {
    ID int
}

type Result struct {
    JobID  int
    Result int
}

func workerPool(numWorkers int, jobs []Job) []Result {
    // Process jobs using numWorkers concurrent workers
    // Each worker squares the job ID
    // Return all results
}
```

### 4.2 Fan-In

Merge multiple channels:

```go
func fanIn(channels ...<-chan int) <-chan int {
    // Merge all input channels into one output channel
}

// Test
ch1 := make(chan int)
ch2 := make(chan int)
ch3 := make(chan int)

merged := fanIn(ch1, ch2, ch3)

// Send to individual channels
// Receive all values from merged
```

### 4.3 Bounded Parallelism

Download URLs with limited concurrency:

```go
func downloadAll(urls []string, maxConcurrent int) []string {
    // Download all URLs
    // Maximum maxConcurrent downloads at once
    // Return results (or errors) in same order as input
}
```

---

## Exercise Set 5: Coordination

### 5.1 Barrier

Implement a barrier that waits for N goroutines:

```go
type Barrier struct {
    // Your fields
}

func NewBarrier(n int) *Barrier {
    // Create barrier for n goroutines
}

func (b *Barrier) Wait() {
    // Block until all n goroutines have called Wait
}
```

### 5.2 Rate Limiter

Create a rate limiter:

```go
type RateLimiter struct {
    // Your fields
}

func NewRateLimiter(rate int, per time.Duration) *RateLimiter {
    // Allow 'rate' operations per 'per' duration
}

func (r *RateLimiter) Allow() bool {
    // Return true if operation is allowed
    // Return false if rate limit exceeded
}
```

### 5.3 Graceful Shutdown

Implement graceful shutdown for multiple workers:

```go
type Server struct {
    workers  int
    shutdown chan struct{}
    done     chan struct{}
}

func (s *Server) Start() {
    // Start workers
}

func (s *Server) Shutdown() {
    // Signal shutdown
    // Wait for all workers to finish
}
```

---

## Solutions

<details>
<summary>Click to reveal solutions</summary>

### Solution 1.1

```go
func main() {
    var counter int64
    var wg sync.WaitGroup
    
    for i := 0; i < 1000; i++ {
        wg.Add(1)
        go func() {
            defer wg.Done()
            atomic.AddInt64(&counter, 1)
        }()
    }
    
    wg.Wait()
    fmt.Println(counter)
}
```

### Solution 2.1

```go
func main() {
    ping := make(chan int)
    pong := make(chan int)
    done := make(chan bool)
    
    // Player 1
    go func() {
        for {
            v := <-ping
            fmt.Println("Ping:", v)
            if v >= 10 {
                done <- true
                return
            }
            pong <- v + 1
        }
    }()
    
    // Player 2
    go func() {
        for {
            v := <-pong
            fmt.Println("Pong:", v)
            if v >= 10 {
                done <- true
                return
            }
            ping <- v + 1
        }
    }()
    
    ping <- 0
    <-done
}
```

### Solution 2.2

```go
func generate() <-chan int {
    out := make(chan int)
    go func() {
        defer close(out)
        for i := 1; i <= 10; i++ {
            out <- i
        }
    }()
    return out
}

func square(in <-chan int) <-chan int {
    out := make(chan int)
    go func() {
        defer close(out)
        for n := range in {
            out <- n * n
        }
    }()
    return out
}

func sum(in <-chan int) int {
    total := 0
    for n := range in {
        total += n
    }
    return total
}
```

### Solution 3.1

```go
func fetchWithTimeout(timeout time.Duration) (string, error) {
    result := make(chan string)
    
    go func() {
        // Simulate 1-3 second fetch
        delay := time.Duration(1+rand.Intn(3)) * time.Second
        time.Sleep(delay)
        result <- "data"
    }()
    
    select {
    case data := <-result:
        return data, nil
    case <-time.After(timeout):
        return "", errors.New("timeout")
    }
}
```

### Solution 3.2

```go
func race(funcs ...func() int) int {
    result := make(chan int, len(funcs))
    
    for _, f := range funcs {
        go func(fn func() int) {
            result <- fn()
        }(f)
    }
    
    return <-result
}
```

### Solution 4.1

```go
func workerPool(numWorkers int, jobs []Job) []Result {
    jobsCh := make(chan Job, len(jobs))
    resultsCh := make(chan Result, len(jobs))
    
    // Start workers
    var wg sync.WaitGroup
    for i := 0; i < numWorkers; i++ {
        wg.Add(1)
        go func() {
            defer wg.Done()
            for job := range jobsCh {
                resultsCh <- Result{
                    JobID:  job.ID,
                    Result: job.ID * job.ID,
                }
            }
        }()
    }
    
    // Send jobs
    for _, job := range jobs {
        jobsCh <- job
    }
    close(jobsCh)
    
    // Wait and close results
    go func() {
        wg.Wait()
        close(resultsCh)
    }()
    
    // Collect results
    var results []Result
    for r := range resultsCh {
        results = append(results, r)
    }
    return results
}
```

### Solution 4.2

```go
func fanIn(channels ...<-chan int) <-chan int {
    out := make(chan int)
    var wg sync.WaitGroup
    
    for _, ch := range channels {
        wg.Add(1)
        go func(c <-chan int) {
            defer wg.Done()
            for v := range c {
                out <- v
            }
        }(ch)
    }
    
    go func() {
        wg.Wait()
        close(out)
    }()
    
    return out
}
```

</details>

---

## Self-Assessment

After completing these exercises, you should be able to:

- [ ] Create and manage goroutines safely
- [ ] Use channels for communication
- [ ] Implement timeouts with select
- [ ] Build worker pools
- [ ] Implement fan-out/fan-in patterns
- [ ] Handle graceful shutdown
- [ ] Avoid data races

Ready for the Week 3 Project: Concurrent Link Checker!

