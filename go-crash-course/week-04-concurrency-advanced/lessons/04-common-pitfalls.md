# Lesson 4: Common Pitfalls - Races, Deadlocks, and Leaks

## Learning Objectives
By the end of this lesson, you will:
- Detect and fix race conditions
- Identify and resolve deadlocks
- Prevent and fix goroutine leaks
- Use Go's race detector effectively

---

## 1. Race Conditions

A race condition occurs when multiple goroutines access shared data and at least one writes.

### Example: Classic Race

```go
// RACE CONDITION
var counter int

func increment() {
    counter++  // Not atomic: read, increment, write
}

func main() {
    for i := 0; i < 1000; i++ {
        go increment()
    }
    time.Sleep(time.Second)
    fmt.Println(counter)  // Likely less than 1000!
}
```

### Detection: Race Detector

```bash
go run -race main.go
go test -race ./...
go build -race -o myapp
```

### Fixes

```go
// Fix 1: Mutex
var mu sync.Mutex
func increment() {
    mu.Lock()
    counter++
    mu.Unlock()
}

// Fix 2: Atomic
var counter int64
func increment() {
    atomic.AddInt64(&counter, 1)
}

// Fix 3: Channel (communicate, don't share)
func main() {
    results := make(chan int, 1000)
    for i := 0; i < 1000; i++ {
        go func() { results <- 1 }()
    }
    
    total := 0
    for i := 0; i < 1000; i++ {
        total += <-results
    }
}
```

### Common Race Patterns

```go
// 1. Closure capture
for i := 0; i < 5; i++ {
    go func() {
        fmt.Println(i)  // RACE: all goroutines share i
    }()
}

// Fix: Pass as argument
for i := 0; i < 5; i++ {
    go func(n int) {
        fmt.Println(n)
    }(i)
}

// 2. Map access
m := make(map[string]int)
go func() { m["a"] = 1 }()  // RACE
go func() { _ = m["a"] }()

// Fix: sync.RWMutex or sync.Map
```

---

## 2. Deadlocks

Deadlock: goroutines wait for each other indefinitely.

### Example: Channel Deadlock

```go
func main() {
    ch := make(chan int)
    ch <- 1  // DEADLOCK: blocks forever, no receiver
}
```

```go
func main() {
    ch := make(chan int)
    <-ch  // DEADLOCK: blocks forever, no sender
}
```

### Circular Wait

```go
func main() {
    ch1 := make(chan int)
    ch2 := make(chan int)
    
    go func() {
        <-ch1
        ch2 <- 2
    }()
    
    <-ch2  // DEADLOCK: waiting for ch2
    ch1 <- 1  // But ch1 send is blocked too
}
```

### Mutex Deadlock

```go
var mu1, mu2 sync.Mutex

// Goroutine 1
go func() {
    mu1.Lock()
    defer mu1.Unlock()
    
    time.Sleep(time.Millisecond)
    
    mu2.Lock()  // Waiting for mu2
    defer mu2.Unlock()
}()

// Goroutine 2
go func() {
    mu2.Lock()
    defer mu2.Unlock()
    
    mu1.Lock()  // Waiting for mu1 - DEADLOCK!
    defer mu1.Unlock()
}()
```

### Prevention

1. **Consistent lock ordering** - always acquire in same order
2. **Avoid nested locks** - simplify locking
3. **Use timeouts** - don't block forever
4. **Use select with default** - non-blocking operations

```go
// Timeout to prevent deadlock
select {
case ch <- value:
    // sent
case <-time.After(time.Second):
    // timeout, handle gracefully
}
```

---

## 3. Goroutine Leaks

Leaked goroutines consume memory and never terminate.

### Example: Blocked Channel

```go
func leak() {
    ch := make(chan int)
    go func() {
        val := <-ch  // Blocks forever - LEAK!
        fmt.Println(val)
    }()
    // Returns without sending to ch
}
```

### Example: Abandoned Work

```go
func process() []int {
    results := make(chan int)
    
    for i := 0; i < 10; i++ {
        go func(n int) {
            results <- n * n  // Some might block forever
        }(i)
    }
    
    // Only reading 3 results
    out := make([]int, 3)
    for i := 0; i < 3; i++ {
        out[i] = <-results
    }
    return out  // 7 goroutines leaked!
}
```

### Detection

```go
import "runtime"

func TestNoLeak(t *testing.T) {
    before := runtime.NumGoroutine()
    
    // Run code
    myFunction()
    
    // Wait for cleanup
    time.Sleep(100 * time.Millisecond)
    
    after := runtime.NumGoroutine()
    if after > before {
        t.Errorf("Goroutine leak: %d -> %d", before, after)
    }
}
```

### Prevention

```go
// 1. Use context for cancellation
func worker(ctx context.Context, ch <-chan int) {
    for {
        select {
        case <-ctx.Done():
            return  // Clean exit
        case val := <-ch:
            process(val)
        }
    }
}

// 2. Buffered channels for fire-and-forget
func noLeak() {
    ch := make(chan int, 1)  // Buffered!
    go func() {
        ch <- 42  // Won't block even if not received
    }()
}

// 3. Use done channel
func worker(done <-chan struct{}, ch <-chan int) {
    for {
        select {
        case <-done:
            return
        case val := <-ch:
            process(val)
        }
    }
}
```

---

## 4. Other Pitfalls

### Closing Channel Multiple Times

```go
ch := make(chan int)
close(ch)
close(ch)  // PANIC!
```

### Sending to Closed Channel

```go
ch := make(chan int)
close(ch)
ch <- 1  // PANIC!
```

### Reading from Nil Channel

```go
var ch chan int  // nil
<-ch  // Blocks forever
```

### Copy of Mutex

```go
type Counter struct {
    mu    sync.Mutex
    count int
}

func bad(c Counter) {  // Copies mutex!
    c.mu.Lock()
    // ...
}

func good(c *Counter) {  // Pointer - no copy
    c.mu.Lock()
    // ...
}
```

---

## 5. Best Practices Checklist

- [ ] Run tests with `-race` flag
- [ ] Use `context` for cancellation
- [ ] Close channels only from sender
- [ ] Don't copy mutexes
- [ ] Use buffered channels when fire-and-forget
- [ ] Always have a way for goroutines to exit
- [ ] Check `runtime.NumGoroutine()` in tests
- [ ] Acquire locks in consistent order
- [ ] Use `defer` for unlock
- [ ] Prefer channels for communication, mutexes for state

---

## Key Takeaways

1. **Race detector is essential** - use `-race` always in testing
2. **Deadlocks are often design issues** - simplify synchronization
3. **Goroutine leaks are memory leaks** - ensure exit paths
4. **Context enables cleanup** - propagate cancellation
5. **Buffered channels prevent some leaks** - but don't hide bugs

---

## What's Next?

Lesson 5: Putting it all together with the Week 4 project - a rate-limited parallel API client.

