# Week 8 Exercises: Advanced Language Features

## Exercise 8.1: Generic Data Structures

Implement a generic doubly-linked list:

```go
type Node[T any] struct {
    Value T
    Prev  *Node[T]
    Next  *Node[T]
}

type DoublyLinkedList[T any] struct {
    head *Node[T]
    tail *Node[T]
    len  int
}

// Implement these methods:
func NewDoublyLinkedList[T any]() *DoublyLinkedList[T]
func (l *DoublyLinkedList[T]) PushFront(value T)
func (l *DoublyLinkedList[T]) PushBack(value T)
func (l *DoublyLinkedList[T]) PopFront() (T, bool)
func (l *DoublyLinkedList[T]) PopBack() (T, bool)
func (l *DoublyLinkedList[T]) Len() int
func (l *DoublyLinkedList[T]) ForEach(fn func(T))
func (l *DoublyLinkedList[T]) Find(predicate func(T) bool) (T, bool)
func (l *DoublyLinkedList[T]) Filter(predicate func(T) bool) *DoublyLinkedList[T]
func (l *DoublyLinkedList[T]) ToSlice() []T
```

---

## Exercise 8.2: Generic Priority Queue

Implement a priority queue using generics:

```go
type Ordered interface {
    ~int | ~int8 | ~int16 | ~int32 | ~int64 |
    ~uint | ~uint8 | ~uint16 | ~uint32 | ~uint64 |
    ~float32 | ~float64 | ~string
}

type PriorityQueue[T any, P Ordered] struct {
    // Use heap implementation
}

type Item[T any, P Ordered] struct {
    Value    T
    Priority P
}

// Implement:
func NewPriorityQueue[T any, P Ordered]() *PriorityQueue[T, P]
func (pq *PriorityQueue[T, P]) Push(value T, priority P)
func (pq *PriorityQueue[T, P]) Pop() (T, bool)
func (pq *PriorityQueue[T, P]) Peek() (T, bool)
func (pq *PriorityQueue[T, P]) Len() int
func (pq *PriorityQueue[T, P]) UpdatePriority(value T, newPriority P) bool
```

---

## Exercise 8.3: Reflection-Based Struct Differ

Create a utility that compares two structs and returns the differences:

```go
type Difference struct {
    FieldName string
    OldValue  interface{}
    NewValue  interface{}
}

func DiffStructs(old, new interface{}) ([]Difference, error)
```

Requirements:
- Handle nested structs recursively
- Skip unexported fields
- Handle pointer fields
- Handle slices and maps

Example:
```go
type User struct {
    ID      int
    Name    string
    Profile Profile
}

type Profile struct {
    Bio   string
    Links []string
}

old := User{ID: 1, Name: "Alice", Profile: Profile{Bio: "Hello"}}
new := User{ID: 1, Name: "Alicia", Profile: Profile{Bio: "Hi there"}}

diffs, _ := DiffStructs(old, new)
// [{FieldName: "Name", OldValue: "Alice", NewValue: "Alicia"},
//  {FieldName: "Profile.Bio", OldValue: "Hello", NewValue: "Hi there"}]
```

---

## Exercise 8.4: Reflection-Based Dependency Injection

Build a simple dependency injection container:

```go
type Container struct {
    // stores type -> constructor mapping
}

func NewContainer() *Container

// Register a constructor function
func (c *Container) Register(constructor interface{}) error

// Resolve a type by creating it with injected dependencies
func (c *Container) Resolve(target interface{}) error
```

Example usage:
```go
type Database struct {
    ConnectionString string
}

type UserRepository struct {
    DB *Database
}

type UserService struct {
    Repo *UserRepository
}

container := NewContainer()
container.Register(func() *Database {
    return &Database{ConnectionString: "postgres://..."}
})
container.Register(func(db *Database) *UserRepository {
    return &UserRepository{DB: db}
})
container.Register(func(repo *UserRepository) *UserService {
    return &UserService{Repo: repo}
})

var service *UserService
container.Resolve(&service)
// service is now fully constructed with all dependencies
```

---

## Exercise 8.5: Code Generator - Builder Pattern

Create a code generator that generates builder pattern code:

Input struct with directive:
```go
//go:generate buildergen -type=Config

type Config struct {
    Host     string `builder:"required"`
    Port     int    `builder:"default=8080"`
    Timeout  time.Duration
    MaxConns int    `builder:"default=100"`
    Debug    bool
}
```

Generated output:
```go
type ConfigBuilder struct {
    config Config
    errors []error
}

func NewConfigBuilder() *ConfigBuilder {
    return &ConfigBuilder{
        config: Config{
            Port:     8080,
            MaxConns: 100,
        },
    }
}

func (b *ConfigBuilder) Host(host string) *ConfigBuilder {
    b.config.Host = host
    return b
}

// ... other setters ...

func (b *ConfigBuilder) Build() (*Config, error) {
    // Validate required fields
    if b.config.Host == "" {
        b.errors = append(b.errors, errors.New("Host is required"))
    }
    
    if len(b.errors) > 0 {
        return nil, errors.Join(b.errors...)
    }
    
    return &b.config, nil
}
```

---

## Exercise 8.6: Generic TTL Cache with Generics

Implement a thread-safe, generic cache with TTL (Time To Live):

```go
type Cache[K comparable, V any] struct {
    // ...
}

type CacheItem[V any] struct {
    Value     V
    ExpiresAt time.Time
}

type CacheConfig struct {
    DefaultTTL    time.Duration
    CleanupPeriod time.Duration
    MaxSize       int
    OnEvict       func(key interface{}, value interface{})
}

// Implement:
func NewCache[K comparable, V any](config CacheConfig) *Cache[K, V]
func (c *Cache[K, V]) Set(key K, value V) 
func (c *Cache[K, V]) SetWithTTL(key K, value V, ttl time.Duration)
func (c *Cache[K, V]) Get(key K) (V, bool)
func (c *Cache[K, V]) GetOrSet(key K, fn func() V) V
func (c *Cache[K, V]) Delete(key K)
func (c *Cache[K, V]) Clear()
func (c *Cache[K, V]) Len() int
func (c *Cache[K, V]) Keys() []K
func (c *Cache[K, V]) Close() // Stop cleanup goroutine
```

Requirements:
- Thread-safe (use sync.RWMutex)
- Background cleanup goroutine
- Maximum size with LRU eviction
- Eviction callback

---

## Solutions

<details>
<summary>Click to reveal Exercise 8.1 Solution (partial)</summary>

```go
type Node[T any] struct {
    Value T
    Prev  *Node[T]
    Next  *Node[T]
}

type DoublyLinkedList[T any] struct {
    head *Node[T]
    tail *Node[T]
    len  int
}

func NewDoublyLinkedList[T any]() *DoublyLinkedList[T] {
    return &DoublyLinkedList[T]{}
}

func (l *DoublyLinkedList[T]) PushFront(value T) {
    node := &Node[T]{Value: value}
    
    if l.head == nil {
        l.head = node
        l.tail = node
    } else {
        node.Next = l.head
        l.head.Prev = node
        l.head = node
    }
    l.len++
}

func (l *DoublyLinkedList[T]) PushBack(value T) {
    node := &Node[T]{Value: value}
    
    if l.tail == nil {
        l.head = node
        l.tail = node
    } else {
        node.Prev = l.tail
        l.tail.Next = node
        l.tail = node
    }
    l.len++
}

func (l *DoublyLinkedList[T]) PopFront() (T, bool) {
    var zero T
    if l.head == nil {
        return zero, false
    }
    
    value := l.head.Value
    l.head = l.head.Next
    if l.head != nil {
        l.head.Prev = nil
    } else {
        l.tail = nil
    }
    l.len--
    return value, true
}

func (l *DoublyLinkedList[T]) ForEach(fn func(T)) {
    for node := l.head; node != nil; node = node.Next {
        fn(node.Value)
    }
}

func (l *DoublyLinkedList[T]) Filter(predicate func(T) bool) *DoublyLinkedList[T] {
    result := NewDoublyLinkedList[T]()
    for node := l.head; node != nil; node = node.Next {
        if predicate(node.Value) {
            result.PushBack(node.Value)
        }
    }
    return result
}
```
</details>

<details>
<summary>Click to reveal Exercise 8.3 Solution (partial)</summary>

```go
func DiffStructs(old, new interface{}) ([]Difference, error) {
    oldVal := reflect.ValueOf(old)
    newVal := reflect.ValueOf(new)
    
    if oldVal.Type() != newVal.Type() {
        return nil, errors.New("types must match")
    }
    
    return diffValues("", oldVal, newVal)
}

func diffValues(prefix string, old, new reflect.Value) []Difference {
    var diffs []Difference
    
    switch old.Kind() {
    case reflect.Struct:
        for i := 0; i < old.NumField(); i++ {
            field := old.Type().Field(i)
            if !field.IsExported() {
                continue
            }
            
            fieldName := field.Name
            if prefix != "" {
                fieldName = prefix + "." + fieldName
            }
            
            diffs = append(diffs, diffValues(fieldName, old.Field(i), new.Field(i))...)
        }
        
    case reflect.Slice, reflect.Map:
        if !reflect.DeepEqual(old.Interface(), new.Interface()) {
            diffs = append(diffs, Difference{
                FieldName: prefix,
                OldValue:  old.Interface(),
                NewValue:  new.Interface(),
            })
        }
        
    default:
        if old.Interface() != new.Interface() {
            diffs = append(diffs, Difference{
                FieldName: prefix,
                OldValue:  old.Interface(),
                NewValue:  new.Interface(),
            })
        }
    }
    
    return diffs
}
```
</details>

