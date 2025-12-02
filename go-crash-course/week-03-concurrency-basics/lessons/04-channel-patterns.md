# Lesson 4: Channel Patterns - Fan-Out, Fan-In, Pipelines

## Learning Objectives
By the end of this lesson, you will:
- Implement fan-out pattern for parallel work distribution
- Implement fan-in pattern for collecting results
- Build data processing pipelines
- Combine patterns for real-world solutions

---

## 1. Pipeline Pattern

A pipeline is a series of stages connected by channels, where each stage:
1. Receives values from upstream via inbound channel
2. Performs some function on that data
3. Sends values downstream via outbound channel

### Simple Pipeline

```go
// Stage 1: Generate numbers
func generate(nums ...int) <-chan int {
    out := make(chan int)
    go func() {
        defer close(out)
        for _, n := range nums {
            out <- n
        }
    }()
    return out
}

// Stage 2: Square numbers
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

// Stage 3: Print results
func print(in <-chan int) {
    for n := range in {
        fmt.Println(n)
    }
}

func main() {
    // Connect the pipeline
    numbers := generate(1, 2, 3, 4, 5)
    squared := square(numbers)
    print(squared)
    
    // Or chained:
    // print(square(generate(1, 2, 3, 4, 5)))
}
// Output: 1, 4, 9, 16, 25
```

### Pipeline Benefits

1. **Separation of concerns** - each stage does one thing
2. **Concurrent execution** - all stages run simultaneously
3. **Bounded memory** - only process what's needed
4. **Composable** - easy to add/remove stages

---

## 2. Fan-Out Pattern

Fan-out: multiple goroutines read from the same channel to distribute work.

### Why Fan-Out?

```
                    ┌─── Worker 1 ───┐
                    │                │
    Jobs ───────────┼─── Worker 2 ───┼──── Results
                    │                │
                    └─── Worker 3 ───┘
```

Good for CPU-bound or I/O-bound work that can be parallelized.

### Implementation

```go
func worker(id int, jobs <-chan int, results chan<- int) {
    for job := range jobs {
        fmt.Printf("Worker %d processing job %d\n", id, job)
        time.Sleep(100 * time.Millisecond)  // Simulate work
        results <- job * 2
    }
}

func main() {
    jobs := make(chan int, 100)
    results := make(chan int, 100)
    
    // Fan-out: start 3 workers
    for w := 1; w <= 3; w++ {
        go worker(w, jobs, results)
    }
    
    // Send jobs
    for j := 1; j <= 9; j++ {
        jobs <- j
    }
    close(jobs)  // No more jobs
    
    // Collect results
    for r := 1; r <= 9; r++ {
        fmt.Println("Result:", <-results)
    }
}
```

### Worker Pool Pattern

```go
type Job struct {
    ID   int
    Data string
}

type Result struct {
    JobID int
    Output string
}

func workerPool(numWorkers int, jobs <-chan Job) <-chan Result {
    results := make(chan Result)
    var wg sync.WaitGroup
    
    for i := 0; i < numWorkers; i++ {
        wg.Add(1)
        go func(workerID int) {
            defer wg.Done()
            for job := range jobs {
                // Process job
                result := Result{
                    JobID:  job.ID,
                    Output: process(job.Data),
                }
                results <- result
            }
        }(i)
    }
    
    // Close results when all workers done
    go func() {
        wg.Wait()
        close(results)
    }()
    
    return results
}
```

---

## 3. Fan-In Pattern

Fan-in: merge multiple channels into one.

### Why Fan-In?

```
    Source 1 ───┐
                │
    Source 2 ───┼──────── Merged Output
                │
    Source 3 ───┘
```

Useful when you have multiple producers and one consumer.

### Implementation

```go
func fanIn(channels ...<-chan int) <-chan int {
    out := make(chan int)
    var wg sync.WaitGroup
    
    // Start a goroutine for each input channel
    for _, ch := range channels {
        wg.Add(1)
        go func(c <-chan int) {
            defer wg.Done()
            for value := range c {
                out <- value
            }
        }(ch)
    }
    
    // Close output when all inputs are done
    go func() {
        wg.Wait()
        close(out)
    }()
    
    return out
}

func main() {
    // Create multiple sources
    ch1 := generate(1, 2, 3)
    ch2 := generate(10, 20, 30)
    ch3 := generate(100, 200, 300)
    
    // Merge them
    merged := fanIn(ch1, ch2, ch3)
    
    // Receive all values
    for value := range merged {
        fmt.Println(value)
    }
}
```

### Fan-In with Select (Alternative)

```go
func fanIn2(ch1, ch2 <-chan int) <-chan int {
    out := make(chan int)
    
    go func() {
        defer close(out)
        for ch1 != nil || ch2 != nil {
            select {
            case v, ok := <-ch1:
                if !ok {
                    ch1 = nil
                    continue
                }
                out <- v
            case v, ok := <-ch2:
                if !ok {
                    ch2 = nil
                    continue
                }
                out <- v
            }
        }
    }()
    
    return out
}
```

---

## 4. Fan-Out, Fan-In Combined

The complete pattern: distribute work, then collect results.

```go
func main() {
    // Source
    source := generate(1, 2, 3, 4, 5, 6, 7, 8, 9, 10)
    
    // Fan-out: multiple workers processing the source
    worker1 := square(source)  // But wait! Only one worker gets each value
    
    // Better approach:
    jobs := make(chan int)
    go func() {
        defer close(jobs)
        for n := range generate(1, 2, 3, 4, 5, 6, 7, 8, 9, 10) {
            jobs <- n
        }
    }()
    
    // Fan-out to multiple workers
    results := make([]<-chan int, 3)
    for i := 0; i < 3; i++ {
        results[i] = squareWorker(jobs)
    }
    
    // Fan-in results
    merged := fanIn(results...)
    
    // Consume
    for result := range merged {
        fmt.Println(result)
    }
}

func squareWorker(in <-chan int) <-chan int {
    out := make(chan int)
    go func() {
        defer close(out)
        for n := range in {
            time.Sleep(100 * time.Millisecond)  // Simulate work
            out <- n * n
        }
    }()
    return out
}
```

---

## 5. Pipeline with Cancellation

Real pipelines need graceful shutdown.

### Using Done Channel

```go
func generate(done <-chan struct{}, nums ...int) <-chan int {
    out := make(chan int)
    go func() {
        defer close(out)
        for _, n := range nums {
            select {
            case out <- n:
            case <-done:
                return
            }
        }
    }()
    return out
}

func square(done <-chan struct{}, in <-chan int) <-chan int {
    out := make(chan int)
    go func() {
        defer close(out)
        for n := range in {
            select {
            case out <- n * n:
            case <-done:
                return
            }
        }
    }()
    return out
}

func main() {
    done := make(chan struct{})
    
    numbers := generate(done, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10)
    squared := square(done, numbers)
    
    // Only take first 3 results
    for i := 0; i < 3; i++ {
        fmt.Println(<-squared)
    }
    
    close(done)  // Cancel remaining work
}
```

---

## 6. Real-World Example: URL Fetcher

```go
type FetchResult struct {
    URL    string
    Status int
    Error  error
}

// Stage 1: Generate URLs
func urlGenerator(done <-chan struct{}, urls []string) <-chan string {
    out := make(chan string)
    go func() {
        defer close(out)
        for _, url := range urls {
            select {
            case out <- url:
            case <-done:
                return
            }
        }
    }()
    return out
}

// Stage 2: Fetch URLs (fan-out workers)
func fetcher(done <-chan struct{}, urls <-chan string) <-chan FetchResult {
    out := make(chan FetchResult)
    go func() {
        defer close(out)
        for url := range urls {
            select {
            case <-done:
                return
            default:
            }
            
            resp, err := http.Get(url)
            result := FetchResult{URL: url}
            if err != nil {
                result.Error = err
            } else {
                result.Status = resp.StatusCode
                resp.Body.Close()
            }
            
            select {
            case out <- result:
            case <-done:
                return
            }
        }
    }()
    return out
}

// Fan-in: merge multiple fetcher results
func merge(done <-chan struct{}, channels ...<-chan FetchResult) <-chan FetchResult {
    out := make(chan FetchResult)
    var wg sync.WaitGroup
    
    for _, ch := range channels {
        wg.Add(1)
        go func(c <-chan FetchResult) {
            defer wg.Done()
            for result := range c {
                select {
                case out <- result:
                case <-done:
                    return
                }
            }
        }(ch)
    }
    
    go func() {
        wg.Wait()
        close(out)
    }()
    
    return out
}

func main() {
    done := make(chan struct{})
    defer close(done)
    
    urls := []string{
        "https://golang.org",
        "https://google.com",
        "https://github.com",
        "https://stackoverflow.com",
    }
    
    // Pipeline
    urlCh := urlGenerator(done, urls)
    
    // Fan-out: 3 concurrent fetchers
    fetchers := make([]<-chan FetchResult, 3)
    for i := 0; i < 3; i++ {
        fetchers[i] = fetcher(done, urlCh)
    }
    
    // Fan-in results
    results := merge(done, fetchers...)
    
    // Process results
    for result := range results {
        if result.Error != nil {
            fmt.Printf("%s: ERROR - %v\n", result.URL, result.Error)
        } else {
            fmt.Printf("%s: %d\n", result.URL, result.Status)
        }
    }
}
```

---

## 7. Bounded Parallelism

Control the number of concurrent operations.

### Semaphore Pattern

```go
func processWithLimit(items []string, limit int) []Result {
    sem := make(chan struct{}, limit)  // Semaphore
    results := make(chan Result, len(items))
    
    var wg sync.WaitGroup
    for _, item := range items {
        wg.Add(1)
        go func(item string) {
            defer wg.Done()
            sem <- struct{}{}        // Acquire
            defer func() { <-sem }() // Release
            
            result := process(item)
            results <- result
        }(item)
    }
    
    wg.Wait()
    close(results)
    
    var output []Result
    for r := range results {
        output = append(output, r)
    }
    return output
}
```

---

## 8. Hands-On Exercises

### Exercise 4.1: Image Pipeline

Build a pipeline for image processing:
1. Stage 1: Read file paths from a slice
2. Stage 2: "Load" images (simulate with sleep)
3. Stage 3: "Process" images (simulate with sleep)
4. Stage 4: "Save" images (simulate with sleep)

Use fan-out for stages 2 and 3.

### Exercise 4.2: Parallel Map

Implement a parallel map function:

```go
func parallelMap(items []int, fn func(int) int, workers int) []int {
    // Process items in parallel using 'workers' goroutines
    // Return results in original order
}

// Test:
squared := parallelMap([]int{1, 2, 3, 4, 5}, func(x int) int {
    return x * x
}, 3)
// squared should be [1, 4, 9, 16, 25] (in order!)
```

### Exercise 4.3: Rate-Limited Fetcher

Implement a URL fetcher that:
- Fetches multiple URLs concurrently
- Limits to maximum 5 concurrent requests
- Has a 5-second overall timeout
- Returns partial results on timeout

---

## Key Takeaways

1. **Pipelines are composable** - chain stages together
2. **Fan-out distributes work** - multiple workers read one channel
3. **Fan-in collects results** - merge multiple channels into one
4. **Always handle cancellation** - use done channel pattern
5. **Bounded parallelism** - use semaphore to limit concurrency
6. **WaitGroup for coordination** - know when all workers are done

---

## What's Next?

In Lesson 5, we'll put everything together with a comprehensive example and prepare for the Week 3 project: building a concurrent web link checker.

