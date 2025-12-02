# Lesson 3: Select Statement - Multiplexing Channels

## Learning Objectives
By the end of this lesson, you will:
- Use select to handle multiple channel operations
- Implement timeouts and cancellation
- Use default case for non-blocking operations
- Apply select patterns in real scenarios

---

## 1. What is Select?

`select` lets you wait on multiple channel operations simultaneously. It's like a `switch` statement, but for channels.

### Basic Syntax

```go
select {
case msg := <-ch1:
    fmt.Println("Received from ch1:", msg)
case msg := <-ch2:
    fmt.Println("Received from ch2:", msg)
case ch3 <- value:
    fmt.Println("Sent to ch3")
}
```

### How It Works

1. All channel operations are evaluated
2. If multiple are ready, one is chosen **randomly**
3. If none are ready, select **blocks** until one is
4. Only one case executes per select

---

## 2. Basic Select Usage

### Receiving from Multiple Channels

```go
func main() {
    ch1 := make(chan string)
    ch2 := make(chan string)
    
    go func() {
        time.Sleep(100 * time.Millisecond)
        ch1 <- "one"
    }()
    
    go func() {
        time.Sleep(200 * time.Millisecond)
        ch2 <- "two"
    }()
    
    // Wait for first result
    select {
    case msg := <-ch1:
        fmt.Println("From ch1:", msg)
    case msg := <-ch2:
        fmt.Println("From ch2:", msg)
    }
}
// Output: "From ch1: one" (ch1 is faster)
```

### Sending to Multiple Channels

```go
select {
case ch1 <- "hello":
    fmt.Println("Sent to ch1")
case ch2 <- "world":
    fmt.Println("Sent to ch2")
}
// Sends to whichever channel is ready to receive first
```

---

## 3. Timeouts with Select

The most common select pattern: implementing timeouts.

### time.After

```go
func fetchData() chan string {
    ch := make(chan string)
    go func() {
        time.Sleep(2 * time.Second)  // Simulate slow operation
        ch <- "data"
    }()
    return ch
}

func main() {
    select {
    case result := <-fetchData():
        fmt.Println("Got:", result)
    case <-time.After(1 * time.Second):
        fmt.Println("Timeout!")
    }
}
// Output: "Timeout!" (fetch takes 2s, timeout is 1s)
```

### Understanding time.After

```go
// time.After returns a channel that receives the current time
// after the specified duration
ch := time.After(5 * time.Second)
t := <-ch  // Blocks for 5 seconds, then receives time.Time
```

### Reusable Timeout

```go
timeout := time.After(5 * time.Second)

for {
    select {
    case msg := <-messages:
        fmt.Println("Got:", msg)
    case <-timeout:
        fmt.Println("No messages for 5 seconds")
        return
    }
}
```

---

## 4. Default Case - Non-Blocking Operations

The `default` case executes immediately if no channel is ready.

### Non-Blocking Receive

```go
select {
case msg := <-ch:
    fmt.Println("Received:", msg)
default:
    fmt.Println("No message available")
}
```

### Non-Blocking Send

```go
select {
case ch <- "message":
    fmt.Println("Sent!")
default:
    fmt.Println("Channel not ready, message dropped")
}
```

### Polling Pattern

```go
func pollChannel(ch <-chan int) {
    for {
        select {
        case value := <-ch:
            fmt.Println("Got value:", value)
        default:
            // Nothing available, do other work
            time.Sleep(100 * time.Millisecond)
        }
    }
}
```

### Warning: Busy Loop

```go
// DANGER: This is a busy loop that wastes CPU
for {
    select {
    case msg := <-ch:
        process(msg)
    default:
        // Spins forever checking ch!
    }
}

// Better: Block when nothing to do
for {
    select {
    case msg := <-ch:
        process(msg)
    case <-done:
        return
    }
    // No default - blocks until something happens
}
```

---

## 5. Select with Done Channel

Graceful shutdown using a "done" channel.

### Basic Done Pattern

```go
func worker(done <-chan struct{}, jobs <-chan int) {
    for {
        select {
        case <-done:
            fmt.Println("Worker shutting down")
            return
        case job := <-jobs:
            fmt.Println("Processing:", job)
        }
    }
}

func main() {
    done := make(chan struct{})
    jobs := make(chan int)
    
    go worker(done, jobs)
    
    // Send some jobs
    for i := 0; i < 5; i++ {
        jobs <- i
    }
    
    // Shutdown
    close(done)  // Closing unblocks all receivers
    time.Sleep(100 * time.Millisecond)
}
```

### Why close(done) Works

```go
// A closed channel:
// - Returns immediately on receive
// - Returns zero value and false
// - All waiting goroutines are unblocked

done := make(chan struct{})
close(done)

// These all return immediately:
<-done  // Returns struct{}{}, but we ignore it
<-done  // Still returns immediately
<-done  // And again - can receive from closed channel forever
```

---

## 6. Common Select Patterns

### Pattern 1: First Response Wins

```go
func queryDatabase(db string) <-chan Result {
    ch := make(chan Result)
    go func() {
        // Query db...
        ch <- result
    }()
    return ch
}

// Query multiple replicas, use first response
func queryAny(dbs []string) Result {
    results := make(chan Result)
    
    for _, db := range dbs {
        go func(db string) {
            select {
            case results <- queryDatabase(db):
            default:
                // Someone else was first, discard
            }
        }(db)
    }
    
    return <-results  // Return first result
}
```

### Pattern 2: Heartbeat

```go
func worker(heartbeat chan<- struct{}) {
    ticker := time.NewTicker(time.Second)
    defer ticker.Stop()
    
    for {
        select {
        case <-ticker.C:
            select {
            case heartbeat <- struct{}{}:
            default:
                // Heartbeat channel full, skip
            }
        default:
            // Do work
        }
    }
}
```

### Pattern 3: Timeout with Retry

```go
func fetchWithRetry(url string, maxRetries int, timeout time.Duration) ([]byte, error) {
    for i := 0; i < maxRetries; i++ {
        result := make(chan []byte)
        errCh := make(chan error)
        
        go func() {
            data, err := fetch(url)
            if err != nil {
                errCh <- err
                return
            }
            result <- data
        }()
        
        select {
        case data := <-result:
            return data, nil
        case err := <-errCh:
            fmt.Printf("Attempt %d failed: %v\n", i+1, err)
        case <-time.After(timeout):
            fmt.Printf("Attempt %d timed out\n", i+1)
        }
    }
    return nil, errors.New("max retries exceeded")
}
```

### Pattern 4: Multiplexed Results

```go
func merge(channels ...<-chan int) <-chan int {
    out := make(chan int)
    var wg sync.WaitGroup
    
    for _, ch := range channels {
        wg.Add(1)
        go func(c <-chan int) {
            defer wg.Done()
            for value := range c {
                out <- value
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

---

## 7. Select Gotchas

### Random Selection

```go
ch1 := make(chan int, 1)
ch2 := make(chan int, 1)
ch1 <- 1
ch2 <- 2

// Which case runs? Random!
select {
case <-ch1:
    fmt.Println("ch1")
case <-ch2:
    fmt.Println("ch2")
}
// Sometimes "ch1", sometimes "ch2"
```

### Nil Channels Block Forever

```go
var ch chan int  // nil channel

select {
case <-ch:  // This case will never be selected
    fmt.Println("Received")
case <-time.After(time.Second):
    fmt.Println("Timeout")
}
// Output: "Timeout" (nil channel case is skipped)
```

### Using Nil to Disable Cases

```go
ch1 := make(chan int)
ch2 := make(chan int)

for {
    select {
    case v, ok := <-ch1:
        if !ok {
            ch1 = nil  // Disable this case
            continue
        }
        fmt.Println("ch1:", v)
    case v, ok := <-ch2:
        if !ok {
            ch2 = nil  // Disable this case
            continue
        }
        fmt.Println("ch2:", v)
    }
    
    if ch1 == nil && ch2 == nil {
        break  // Both channels closed
    }
}
```

---

## 8. Hands-On Exercises

### Exercise 3.1: Racing Fetchers

```go
func fetch(url string) string {
    delay := time.Duration(rand.Intn(3)) * time.Second
    time.Sleep(delay)
    return "Data from " + url
}

// Implement: fetch from 3 URLs, return first result
// Timeout after 2 seconds
func fetchFirst(urls []string, timeout time.Duration) (string, error) {
    // Your code here
}
```

### Exercise 3.2: Ticker with Stop

Implement a ticker that can be stopped:

```go
func ticker(interval time.Duration, stop <-chan struct{}) <-chan time.Time {
    // Return a channel that:
    // - Sends current time every 'interval'
    // - Stops when 'stop' is closed
}
```

### Exercise 3.3: Channel Fan-In

```go
// Merge multiple integer channels into one
func fanIn(channels ...<-chan int) <-chan int {
    // Your implementation
}

// Test:
ch1 := generateNumbers(1, 3)   // 1, 2, 3
ch2 := generateNumbers(10, 3)  // 10, 11, 12
merged := fanIn(ch1, ch2)
// merged should emit all 6 numbers
```

---

## Key Takeaways

1. **select handles multiple channels** - like switch for channels
2. **time.After creates timeout channels** - essential pattern
3. **default makes operations non-blocking** - use carefully (busy loops!)
4. **nil channels block forever** - useful for disabling cases
5. **Random selection when multiple ready** - don't depend on order
6. **close(done) unblocks all receivers** - broadcast shutdown

---

## What's Next?

In Lesson 4, we'll learn channel patterns: fan-out, fan-in, and pipelines. These patterns are the building blocks of concurrent Go programs.

