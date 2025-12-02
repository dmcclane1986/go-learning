# Lesson 2: Channels - Communication Between Goroutines

## Learning Objectives
By the end of this lesson, you will:
- Understand what channels are and how they work
- Use channels to communicate between goroutines
- Know the difference between buffered and unbuffered channels
- Close channels properly

---

## 1. What is a Channel?

A channel is a typed conduit through which goroutines communicate. Think of it as a pipe: one goroutine sends data in, another receives it out.

### The Go Proverb

> "Don't communicate by sharing memory; share memory by communicating."

Instead of multiple goroutines accessing shared variables (error-prone), they send data through channels (safe).

### Basic Operations

```go
// Create a channel
ch := make(chan int)  // Channel that transmits ints

// Send a value INTO the channel
ch <- 42  // Send 42 into ch

// Receive a value FROM the channel
value := <-ch  // Receive from ch into value

// Receive and discard
<-ch  // Receive but ignore the value
```

### The Arrow Direction

```go
ch <- value   // Arrow points INTO channel = SEND
value := <-ch // Arrow points OUT OF channel = RECEIVE
```

---

## 2. Unbuffered Channels

By default, channels are **unbuffered**. They block until both sender and receiver are ready.

### Blocking Behavior

```go
ch := make(chan int)  // Unbuffered

// This blocks forever! No one is receiving
ch <- 42  // Deadlock!

// Similarly, this blocks forever
value := <-ch  // Deadlock! No one is sending
```

### Synchronous Communication

```go
func main() {
    ch := make(chan string)
    
    // Sender goroutine
    go func() {
        fmt.Println("Sender: about to send")
        ch <- "hello"  // Blocks until receiver is ready
        fmt.Println("Sender: sent!")
    }()
    
    time.Sleep(time.Second)  // Delay receiver
    
    fmt.Println("Receiver: about to receive")
    msg := <-ch  // Unblocks the sender
    fmt.Println("Received:", msg)
}

// Output:
// Sender: about to send
// (1 second pause)
// Receiver: about to receive
// Sender: sent!
// Received: hello
```

### Unbuffered = Synchronization Point

```go
ch := make(chan struct{})  // struct{} takes zero bytes

go func() {
    // Do work...
    ch <- struct{}{}  // Signal completion
}()

<-ch  // Wait for completion
fmt.Println("Work done!")
```

---

## 3. Buffered Channels

Buffered channels have capacity to hold values without a receiver being ready.

### Creating Buffered Channels

```go
ch := make(chan int, 3)  // Buffer size 3

// Can send up to 3 values without blocking
ch <- 1  // Doesn't block
ch <- 2  // Doesn't block
ch <- 3  // Doesn't block
ch <- 4  // NOW it blocks (buffer full)
```

### Behavior Comparison

| Unbuffered (`make(chan T)`) | Buffered (`make(chan T, n)`) |
|-----------------------------|------------------------------|
| Send blocks until receive | Send blocks only when full |
| Receive blocks until send | Receive blocks only when empty |
| Synchronous | Asynchronous (to a point) |
| Like a handoff | Like a mailbox |

### When to Use Buffered Channels

```go
// Good: Known number of producers
results := make(chan Result, numWorkers)
for i := 0; i < numWorkers; i++ {
    go func() {
        results <- doWork()
    }()
}

// Good: Rate limiting
semaphore := make(chan struct{}, maxConcurrent)

// Be careful: Buffer doesn't prevent deadlocks
// It just delays them if you're not careful
```

### Checking Buffer Status

```go
ch := make(chan int, 10)
ch <- 1
ch <- 2

fmt.Println(len(ch))  // 2 - current items in buffer
fmt.Println(cap(ch))  // 10 - buffer capacity
```

---

## 4. Closing Channels

Channels can be closed to signal no more values will be sent.

### How to Close

```go
ch := make(chan int)

// Only the sender should close
close(ch)

// Sending to closed channel = panic!
ch <- 1  // panic: send on closed channel

// Receiving from closed channel = returns zero value
value := <-ch       // Returns 0 (zero value for int)
value, ok := <-ch   // Returns 0, false (ok=false means closed)
```

### The Two-Value Receive

```go
ch := make(chan int)
close(ch)

// Check if channel is closed
value, ok := <-ch
if !ok {
    fmt.Println("Channel is closed")
}
```

### Range Over Channel

```go
ch := make(chan int)

go func() {
    for i := 1; i <= 5; i++ {
        ch <- i
    }
    close(ch)  // Must close or range blocks forever!
}()

// Range automatically stops when channel is closed
for value := range ch {
    fmt.Println(value)
}
// Prints: 1, 2, 3, 4, 5
```

### Closing Rules

1. **Only sender should close** - receiver doesn't know if more values are coming
2. **Never close from receiver** - can cause panic in sender
3. **Never close twice** - causes panic
4. **Closing is optional** - GC handles unclosed channels (if unreferenced)

```go
// Good: Single sender, closes when done
func producer(ch chan<- int) {
    defer close(ch)  // Guarantees close
    for i := 0; i < 10; i++ {
        ch <- i
    }
}

// Problem: Multiple senders, who closes?
// Solution: sync.WaitGroup + separate closer goroutine
```

---

## 5. Channel Direction (Constraints)

You can restrict channel operations in function signatures:

```go
// Receive-only channel
func receiver(ch <-chan int) {
    value := <-ch  // OK
    // ch <- 1     // Compile error: cannot send
}

// Send-only channel
func sender(ch chan<- int) {
    ch <- 42       // OK
    // value := <-ch  // Compile error: cannot receive
}

// Bidirectional (normal)
func both(ch chan int) {
    ch <- 1
    <-ch
}

// Conversion is automatic
ch := make(chan int)
go sender(ch)    // Converts to chan<- int
go receiver(ch)  // Converts to <-chan int
```

### Why Use Direction Constraints?

1. **Documents intent** - clear who sends and who receives
2. **Prevents bugs** - compiler catches mistakes
3. **Enables closing** - only sender should close

```go
// Clear contract: producer sends, consumers receive
func producer(out chan<- int) {
    defer close(out)  // Only producer closes
    // ...
}

func consumer(in <-chan int) {
    for v := range in {
        // ...
    }
}
```

---

## 6. Common Patterns

### Pattern 1: Done Channel

```go
func doWork(done chan struct{}) {
    for {
        select {
        case <-done:
            fmt.Println("Work cancelled")
            return
        default:
            // Do work
        }
    }
}

done := make(chan struct{})
go doWork(done)

time.Sleep(time.Second)
close(done)  // Signal all workers to stop
```

### Pattern 2: Result Channel

```go
func compute(x int) chan int {
    result := make(chan int)
    go func() {
        // Heavy computation
        result <- x * x
    }()
    return result
}

future := compute(10)
// ... do other work ...
answer := <-future  // Get result when needed
```

### Pattern 3: Generator

```go
func fibonacci(n int) <-chan int {
    ch := make(chan int)
    go func() {
        defer close(ch)
        a, b := 0, 1
        for i := 0; i < n; i++ {
            ch <- a
            a, b = b, a+b
        }
    }()
    return ch
}

for num := range fibonacci(10) {
    fmt.Println(num)
}
```

---

## 7. Deadlock Detection

Go detects when all goroutines are blocked:

```go
func main() {
    ch := make(chan int)
    ch <- 1  // Deadlock! Main is blocked, no other goroutines
}
// fatal error: all goroutines are asleep - deadlock!
```

### Common Deadlock Causes

```go
// 1. Unbuffered channel with no receiver
ch := make(chan int)
ch <- 1  // Blocks forever

// 2. Receiving with no sender
ch := make(chan int)
<-ch  // Blocks forever

// 3. Circular wait
ch1 := make(chan int)
ch2 := make(chan int)
go func() { ch1 <- <-ch2 }()  // Waits for ch2
ch2 <- <-ch1                   // Waits for ch1
// Deadlock!
```

---

## 8. Hands-On Exercises

### Exercise 2.1: Ping Pong

Create two goroutines that pass a value back and forth 10 times:

```go
func main() {
    ping := make(chan int)
    pong := make(chan int)
    
    // Player 1: receives from ping, sends to pong
    // Player 2: receives from pong, sends to ping
    
    // Start with ping <- 0
    // After 10 rounds, print final value
}
```

### Exercise 2.2: Producer-Consumer

```go
func producer(ch chan<- int, count int) {
    // Send 'count' numbers, then close channel
}

func consumer(ch <-chan int, id int) {
    // Print received values with consumer ID
}

// Launch 1 producer sending 20 items
// Launch 3 consumers
```

### Exercise 2.3: Timeout

Use channels to implement a timeout:

```go
func slowOperation() int {
    time.Sleep(2 * time.Second)
    return 42
}

func withTimeout(timeout time.Duration) (int, error) {
    // Return result if slowOperation completes in time
    // Return error if timeout exceeded
}
```

---

## Key Takeaways

1. **Channels are typed** - `chan int` only carries ints
2. **Unbuffered = synchronization** - send/receive are paired
3. **Buffered = mailbox** - can hold values without receiver
4. **Arrow direction matters** - `<-ch` receive, `ch<-` send
5. **Only sender closes** - prevents panics
6. **Range works on channels** - until closed
7. **Deadlocks are detected** - at runtime

---

## What's Next?

In Lesson 3, we'll learn about the `select` statement - the tool for handling multiple channels simultaneously and implementing timeouts, cancellation, and multiplexing.

