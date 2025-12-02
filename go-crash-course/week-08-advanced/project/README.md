# Week 8 Project: Generic Concurrent Cache with TTL

## Overview

Build a production-ready, generic, thread-safe cache with:
- TTL (Time To Live) support
- LRU eviction when max size is reached
- Background cleanup of expired items
- Eviction callbacks
- Statistics tracking

## Learning Objectives

1. Apply generics to real-world data structures
2. Handle concurrency safely
3. Implement cache eviction policies
4. Use goroutines for background tasks

## Project Structure

```
project/
├── go.mod
├── main.go              # Example usage
├── cache/
│   ├── cache.go         # Main cache implementation
│   ├── item.go          # Cache item struct
│   ├── lru.go           # LRU eviction logic
│   ├── stats.go         # Statistics tracking
│   └── cache_test.go    # Tests
└── README.md
```

## Implementation

### Cache Interface

```go
package cache

type Cache[K comparable, V any] interface {
    // Basic operations
    Get(key K) (V, bool)
    Set(key K, value V)
    SetWithTTL(key K, value V, ttl time.Duration)
    Delete(key K)
    Clear()
    
    // Query operations
    Len() int
    Has(key K) bool
    Keys() []K
    
    // Advanced operations
    GetOrSet(key K, loader func() V) V
    GetOrSetWithTTL(key K, loader func() V, ttl time.Duration) V
    
    // Lifecycle
    Close()
    
    // Statistics
    Stats() Stats
}
```

### Configuration

```go
type Config struct {
    // Maximum number of items
    MaxSize int
    
    // Default TTL for items (0 = no expiry)
    DefaultTTL time.Duration
    
    // How often to clean expired items
    CleanupInterval time.Duration
    
    // Called when an item is evicted
    OnEvict func(key interface{}, value interface{}, reason EvictReason)
}

type EvictReason int

const (
    EvictReasonExpired EvictReason = iota
    EvictReasonCapacity
    EvictReasonDeleted
)

func DefaultConfig() Config {
    return Config{
        MaxSize:         1000,
        DefaultTTL:      5 * time.Minute,
        CleanupInterval: 1 * time.Minute,
    }
}
```

### Statistics

```go
type Stats struct {
    Hits       uint64
    Misses     uint64
    Sets       uint64
    Deletes    uint64
    Evictions  uint64
    Expired    uint64
    Size       int
    MaxSize    int
}

func (s Stats) HitRate() float64 {
    total := s.Hits + s.Misses
    if total == 0 {
        return 0
    }
    return float64(s.Hits) / float64(total)
}
```

### Core Implementation Hints

```go
package cache

import (
    "container/list"
    "sync"
    "sync/atomic"
    "time"
)

type item[V any] struct {
    value     V
    expiresAt time.Time
    element   *list.Element // For LRU tracking
}

func (i *item[V]) isExpired() bool {
    if i.expiresAt.IsZero() {
        return false
    }
    return time.Now().After(i.expiresAt)
}

type cache[K comparable, V any] struct {
    mu       sync.RWMutex
    items    map[K]*item[V]
    lru      *list.List // For LRU eviction
    config   Config
    stats    stats
    done     chan struct{}
    cleaning sync.Once
}

type stats struct {
    hits      uint64
    misses    uint64
    sets      uint64
    deletes   uint64
    evictions uint64
    expired   uint64
}

func New[K comparable, V any](config Config) *cache[K, V] {
    c := &cache[K, V]{
        items:  make(map[K]*item[V]),
        lru:    list.New(),
        config: config,
        done:   make(chan struct{}),
    }
    
    if config.CleanupInterval > 0 {
        go c.cleanupLoop()
    }
    
    return c
}

func (c *cache[K, V]) Get(key K) (V, bool) {
    c.mu.RLock()
    item, ok := c.items[key]
    c.mu.RUnlock()
    
    if !ok {
        atomic.AddUint64(&c.stats.misses, 1)
        var zero V
        return zero, false
    }
    
    if item.isExpired() {
        c.Delete(key)
        atomic.AddUint64(&c.stats.misses, 1)
        var zero V
        return zero, false
    }
    
    // Move to front of LRU
    c.mu.Lock()
    c.lru.MoveToFront(item.element)
    c.mu.Unlock()
    
    atomic.AddUint64(&c.stats.hits, 1)
    return item.value, true
}

func (c *cache[K, V]) Set(key K, value V) {
    c.SetWithTTL(key, value, c.config.DefaultTTL)
}

func (c *cache[K, V]) SetWithTTL(key K, value V, ttl time.Duration) {
    c.mu.Lock()
    defer c.mu.Unlock()
    
    // Check if we need to evict
    if c.config.MaxSize > 0 && len(c.items) >= c.config.MaxSize {
        c.evictOldest()
    }
    
    var expiresAt time.Time
    if ttl > 0 {
        expiresAt = time.Now().Add(ttl)
    }
    
    // Update existing or add new
    if existing, ok := c.items[key]; ok {
        existing.value = value
        existing.expiresAt = expiresAt
        c.lru.MoveToFront(existing.element)
    } else {
        elem := c.lru.PushFront(key)
        c.items[key] = &item[V]{
            value:     value,
            expiresAt: expiresAt,
            element:   elem,
        }
    }
    
    atomic.AddUint64(&c.stats.sets, 1)
}

func (c *cache[K, V]) evictOldest() {
    elem := c.lru.Back()
    if elem == nil {
        return
    }
    
    key := elem.Value.(K)
    item := c.items[key]
    
    c.lru.Remove(elem)
    delete(c.items, key)
    
    atomic.AddUint64(&c.stats.evictions, 1)
    
    if c.config.OnEvict != nil {
        c.config.OnEvict(key, item.value, EvictReasonCapacity)
    }
}

func (c *cache[K, V]) cleanupLoop() {
    ticker := time.NewTicker(c.config.CleanupInterval)
    defer ticker.Stop()
    
    for {
        select {
        case <-ticker.C:
            c.deleteExpired()
        case <-c.done:
            return
        }
    }
}

func (c *cache[K, V]) deleteExpired() {
    c.mu.Lock()
    defer c.mu.Unlock()
    
    for key, item := range c.items {
        if item.isExpired() {
            c.lru.Remove(item.element)
            delete(c.items, key)
            atomic.AddUint64(&c.stats.expired, 1)
            
            if c.config.OnEvict != nil {
                c.config.OnEvict(key, item.value, EvictReasonExpired)
            }
        }
    }
}

func (c *cache[K, V]) Close() {
    c.cleaning.Do(func() {
        close(c.done)
    })
}
```

## Example Usage

```go
package main

import (
    "fmt"
    "time"
    
    "generic-cache/cache"
)

func main() {
    // Create cache
    c := cache.New[string, int](cache.Config{
        MaxSize:         100,
        DefaultTTL:      5 * time.Minute,
        CleanupInterval: 1 * time.Minute,
        OnEvict: func(key, value interface{}, reason cache.EvictReason) {
            fmt.Printf("Evicted: %v -> %v (reason: %v)\n", key, value, reason)
        },
    })
    defer c.Close()
    
    // Basic operations
    c.Set("counter", 1)
    if val, ok := c.Get("counter"); ok {
        fmt.Println("Counter:", val)
    }
    
    // With custom TTL
    c.SetWithTTL("temporary", 42, 10*time.Second)
    
    // Get or compute
    val := c.GetOrSet("computed", func() int {
        fmt.Println("Computing value...")
        return expensiveComputation()
    })
    fmt.Println("Computed:", val)
    
    // Statistics
    stats := c.Stats()
    fmt.Printf("Hits: %d, Misses: %d, Hit Rate: %.2f%%\n",
        stats.Hits, stats.Misses, stats.HitRate()*100)
}

func expensiveComputation() int {
    time.Sleep(100 * time.Millisecond)
    return 123
}
```

## Testing

```bash
go test -v ./cache/...
go test -race ./cache/...
go test -bench=. ./cache/...
```

## Stretch Goals

1. **Sharded Cache**: Reduce lock contention with multiple shards
2. **Metrics Export**: Prometheus-compatible metrics
3. **Persistence**: Optional disk persistence
4. **Distributed**: Redis-backed implementation using same interface

## Submission Checklist

- [ ] All cache operations work correctly
- [ ] Thread-safe (passes -race tests)
- [ ] LRU eviction works
- [ ] TTL expiration works
- [ ] Cleanup goroutine doesn't leak
- [ ] Statistics are accurate
- [ ] Good test coverage (>80%)
- [ ] Benchmarks show reasonable performance

