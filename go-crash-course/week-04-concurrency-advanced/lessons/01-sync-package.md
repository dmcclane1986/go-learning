# Lesson 1: The sync Package

## Learning Objectives
By the end of this lesson, you will:
- Use Mutex and RWMutex for safe shared state
- Use WaitGroup for coordination
- Understand Once, Pool, Cond, and Map
- Know when to use sync primitives vs channels

---

## 1. sync.Mutex - Mutual Exclusion

Mutex protects shared data from concurrent access.

### Basic Usage

```go
type SafeCounter struct {
    mu    sync.Mutex
    count int
}

func (c *SafeCounter) Increment() {
    c.mu.Lock()
    defer c.mu.Unlock()  // Always unlock, even on panic
    c.count++
}

func (c *SafeCounter) Value() int {
    c.mu.Lock()
    defer c.mu.Unlock()
    return c.count
}
```

### Rules

1. **Always use defer** for unlock - prevents forgetting
2. **Keep critical sections small** - minimize locked time
3. **Don't copy mutexes** - pass by pointer
4. **Lock before access, unlock after** - no exceptions

### Common Mistake: Forgetting Unlock

```go
// BAD - early return leaves mutex locked
func (c *SafeCounter) IncrementIf(condition bool) {
    c.mu.Lock()
    if !condition {
        return  // MUTEX STILL LOCKED!
    }
    c.count++
    c.mu.Unlock()
}

// GOOD - defer handles all paths
func (c *SafeCounter) IncrementIf(condition bool) {
    c.mu.Lock()
    defer c.mu.Unlock()
    if !condition {
        return  // Unlock will happen
    }
    c.count++
}
```

---

## 2. sync.RWMutex - Reader/Writer Lock

When reads are frequent and writes are rare, RWMutex allows concurrent reads.

```go
type SafeMap struct {
    mu   sync.RWMutex
    data map[string]int
}

// Write - exclusive lock
func (m *SafeMap) Set(key string, value int) {
    m.mu.Lock()
    defer m.mu.Unlock()
    m.data[key] = value
}

// Read - shared lock (multiple readers allowed)
func (m *SafeMap) Get(key string) (int, bool) {
    m.mu.RLock()
    defer m.mu.RUnlock()
    v, ok := m.data[key]
    return v, ok
}
```

### When to Use

| Scenario | Use |
|----------|-----|
| Write-heavy | Mutex |
| Read-heavy | RWMutex |
| Simple counter | atomic package |
| Message passing | channels |

---

## 3. sync.WaitGroup - Waiting for Goroutines

WaitGroup waits for a collection of goroutines to finish.

```go
func main() {
    var wg sync.WaitGroup
    
    for i := 0; i < 5; i++ {
        wg.Add(1)  // Increment counter
        go func(id int) {
            defer wg.Done()  // Decrement counter
            doWork(id)
        }(i)
    }
    
    wg.Wait()  // Block until counter is 0
    fmt.Println("All goroutines complete")
}
```

### Important Rules

```go
// Add() MUST be called before goroutine starts
// BAD
go func() {
    wg.Add(1)  // Race condition!
    // ...
}()

// GOOD
wg.Add(1)
go func() {
    // ...
}()
```

---

## 4. sync.Once - Run Once

Guarantees a function runs exactly once, even with concurrent calls.

```go
var (
    instance *Database
    once     sync.Once
)

func GetDatabase() *Database {
    once.Do(func() {
        // This runs exactly once, even if called concurrently
        instance = &Database{}
        instance.Connect()
    })
    return instance
}
```

### Use Cases

- Singleton initialization
- One-time setup
- Lazy initialization

---

## 5. sync.Pool - Object Reuse

Pool manages a set of temporary objects for reuse, reducing allocations.

```go
var bufferPool = sync.Pool{
    New: func() interface{} {
        return new(bytes.Buffer)
    },
}

func processData(data []byte) {
    buf := bufferPool.Get().(*bytes.Buffer)
    defer func() {
        buf.Reset()
        bufferPool.Put(buf)
    }()
    
    // Use buffer...
    buf.Write(data)
}
```

### When to Use

- Frequent allocation/deallocation of same type
- Performance-critical paths
- Objects that are expensive to create

### Caveats

- Objects may be garbage collected at any time
- Don't assume objects are cleared
- Reset state before putting back

---

## 6. sync.Map - Concurrent Map

For maps with concurrent access, especially when keys are stable.

```go
var cache sync.Map

// Store
cache.Store("key", "value")

// Load
if val, ok := cache.Load("key"); ok {
    fmt.Println(val.(string))
}

// LoadOrStore - return existing or store new
actual, loaded := cache.LoadOrStore("key", "default")

// Delete
cache.Delete("key")

// Range - iterate
cache.Range(func(key, value interface{}) bool {
    fmt.Printf("%v: %v\n", key, value)
    return true  // Continue iteration
})
```

### When to Use sync.Map

Good for:
- Keys are written once, read many times
- Different goroutines access disjoint sets of keys

Better with Mutex:
- Frequent writes
- Need to check-then-act atomically
- Need all map operations (len, clear, etc.)

---

## 7. sync.Cond - Condition Variables

For waiting on conditions to be met.

```go
type Queue struct {
    mu    sync.Mutex
    cond  *sync.Cond
    items []int
}

func NewQueue() *Queue {
    q := &Queue{}
    q.cond = sync.NewCond(&q.mu)
    return q
}

func (q *Queue) Put(item int) {
    q.mu.Lock()
    defer q.mu.Unlock()
    q.items = append(q.items, item)
    q.cond.Signal()  // Wake one waiter
}

func (q *Queue) Get() int {
    q.mu.Lock()
    defer q.mu.Unlock()
    for len(q.items) == 0 {
        q.cond.Wait()  // Release lock and wait
    }
    item := q.items[0]
    q.items = q.items[1:]
    return item
}
```

### Methods

- `Wait()` - Release lock, wait for signal, reacquire lock
- `Signal()` - Wake one waiter
- `Broadcast()` - Wake all waiters

---

## 8. sync/atomic - Atomic Operations

For lock-free operations on simple types.

```go
import "sync/atomic"

var counter int64

// Atomic add
atomic.AddInt64(&counter, 1)

// Atomic load
value := atomic.LoadInt64(&counter)

// Atomic store
atomic.StoreInt64(&counter, 100)

// Compare and swap
swapped := atomic.CompareAndSwapInt64(&counter, 100, 200)

// Swap
old := atomic.SwapInt64(&counter, 300)
```

### atomic.Value - Store Any Type

```go
var config atomic.Value

// Store config
config.Store(Config{Debug: true})

// Load config
cfg := config.Load().(Config)
```

---

## 9. Channels vs Mutexes

### Use Channels When:
- Passing ownership of data
- Coordinating goroutines
- Distributing work
- Communicating results

### Use Mutexes When:
- Protecting shared state
- Critical sections
- Caching
- Counters/metrics

```go
// Channel: ownership transfer
func producer(out chan<- *Task) {
    task := &Task{}
    out <- task  // Transfer ownership
    // Don't use task after this!
}

// Mutex: shared state
type Cache struct {
    mu sync.RWMutex
    data map[string]string
}
// Multiple goroutines can access cache
```

---

## 10. Hands-On Exercises

### Exercise 1.1: Thread-Safe Cache

Implement a cache with expiration:

```go
type Cache struct {
    // Your fields
}

func (c *Cache) Set(key string, value interface{}, ttl time.Duration)
func (c *Cache) Get(key string) (interface{}, bool)
func (c *Cache) Delete(key string)
```

### Exercise 1.2: Connection Pool

```go
type ConnPool struct {
    // Manage a pool of connections
    // Max 10 connections
    // Block if none available
}

func (p *ConnPool) Get() *Conn
func (p *ConnPool) Put(c *Conn)
```

---

## Key Takeaways

1. **Mutex for exclusive access** - one goroutine at a time
2. **RWMutex for read-heavy** - multiple readers, single writer
3. **WaitGroup for waiting** - coordinate goroutine completion
4. **Once for single execution** - initialization patterns
5. **Pool for reuse** - reduce allocations
6. **atomic for simple ops** - lock-free counters

---

## What's Next?

Lesson 2: Context for cancellation, timeouts, and request-scoped values.

