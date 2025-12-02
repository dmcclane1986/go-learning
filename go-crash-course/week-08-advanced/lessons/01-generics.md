# Lesson 1: Generics in Go

## Learning Objectives
- Understand why generics were added to Go
- Write generic functions and types
- Use type constraints effectively
- Know when (and when not) to use generics

---

## Why Generics?

Before Go 1.18, you had limited options for type-agnostic code:

```go
// Option 1: interface{} - loses type safety
func Contains(slice []interface{}, elem interface{}) bool {
    for _, v := range slice {
        if v == elem {
            return true
        }
    }
    return false
}

// Option 2: Code generation - complex
//go:generate gen_contains int string float64

// Option 3: Write it multiple times
func ContainsInt(slice []int, elem int) bool { ... }
func ContainsString(slice []string, elem string) bool { ... }
```

Generics solve this:

```go
func Contains[T comparable](slice []T, elem T) bool {
    for _, v := range slice {
        if v == elem {
            return true
        }
    }
    return false
}

// Use with any comparable type
Contains([]int{1, 2, 3}, 2)           // true
Contains([]string{"a", "b"}, "c")      // false
```

---

## Generic Function Syntax

```go
func FunctionName[T TypeConstraint](params) ReturnType {
    // body
}
```

### Example: Map Function

```go
func Map[T, U any](slice []T, fn func(T) U) []U {
    result := make([]U, len(slice))
    for i, v := range slice {
        result[i] = fn(v)
    }
    return result
}

// Usage
numbers := []int{1, 2, 3, 4, 5}
doubled := Map(numbers, func(n int) int { return n * 2 })
strings := Map(numbers, func(n int) string { return fmt.Sprint(n) })
```

### Example: Filter Function

```go
func Filter[T any](slice []T, predicate func(T) bool) []T {
    var result []T
    for _, v := range slice {
        if predicate(v) {
            result = append(result, v)
        }
    }
    return result
}

// Usage
evens := Filter(numbers, func(n int) bool { return n%2 == 0 })
```

---

## Type Constraints

Type constraints limit what types can be used:

### Built-in Constraints

```go
import "golang.org/x/exp/constraints"

// any - any type (same as interface{})
func Print[T any](v T) { fmt.Println(v) }

// comparable - supports == and !=
func Contains[T comparable](slice []T, elem T) bool { ... }

// constraints.Ordered - supports < > <= >=
func Min[T constraints.Ordered](a, b T) T {
    if a < b {
        return a
    }
    return b
}

// constraints.Integer - all integer types
// constraints.Float - all float types
// constraints.Complex - all complex types
// constraints.Signed - signed integers
// constraints.Unsigned - unsigned integers
```

### Custom Constraints

```go
// Interface constraint
type Stringer interface {
    String() string
}

func PrintAll[T Stringer](items []T) {
    for _, item := range items {
        fmt.Println(item.String())
    }
}

// Union constraint (type set)
type Number interface {
    int | int32 | int64 | float32 | float64
}

func Sum[T Number](numbers []T) T {
    var sum T
    for _, n := range numbers {
        sum += n
    }
    return sum
}

// Approximate constraint (includes derived types)
type Integer interface {
    ~int | ~int8 | ~int16 | ~int32 | ~int64
}

// This works with:
// - int, int8, etc.
// - type MyInt int (derived types)
```

### Combining Constraints

```go
// Must satisfy both: be ordered AND have String() method
type OrderedStringer interface {
    constraints.Ordered
    String() string
}
```

---

## Generic Types

### Generic Structs

```go
type Stack[T any] struct {
    items []T
}

func (s *Stack[T]) Push(item T) {
    s.items = append(s.items, item)
}

func (s *Stack[T]) Pop() (T, bool) {
    if len(s.items) == 0 {
        var zero T
        return zero, false
    }
    item := s.items[len(s.items)-1]
    s.items = s.items[:len(s.items)-1]
    return item, true
}

func (s *Stack[T]) Peek() (T, bool) {
    if len(s.items) == 0 {
        var zero T
        return zero, false
    }
    return s.items[len(s.items)-1], true
}

// Usage
intStack := &Stack[int]{}
intStack.Push(1)
intStack.Push(2)
val, _ := intStack.Pop() // 2
```

### Generic Map Types

```go
type Set[T comparable] struct {
    items map[T]struct{}
}

func NewSet[T comparable]() *Set[T] {
    return &Set[T]{items: make(map[T]struct{})}
}

func (s *Set[T]) Add(item T) {
    s.items[item] = struct{}{}
}

func (s *Set[T]) Remove(item T) {
    delete(s.items, item)
}

func (s *Set[T]) Contains(item T) bool {
    _, ok := s.items[item]
    return ok
}

func (s *Set[T]) Values() []T {
    values := make([]T, 0, len(s.items))
    for item := range s.items {
        values = append(values, item)
    }
    return values
}
```

---

## Type Inference

Go can often infer type parameters:

```go
// Explicit type parameter
result := Map[int, string](numbers, func(n int) string { return fmt.Sprint(n) })

// Inferred (usually preferred)
result := Map(numbers, func(n int) string { return fmt.Sprint(n) })
```

---

## Practical Examples

### Result Type (Error Handling)

```go
type Result[T any] struct {
    value T
    err   error
}

func Ok[T any](value T) Result[T] {
    return Result[T]{value: value}
}

func Err[T any](err error) Result[T] {
    return Result[T]{err: err}
}

func (r Result[T]) IsOk() bool {
    return r.err == nil
}

func (r Result[T]) Unwrap() (T, error) {
    return r.value, r.err
}

func (r Result[T]) UnwrapOr(defaultValue T) T {
    if r.err != nil {
        return defaultValue
    }
    return r.value
}

// Usage
func divide(a, b float64) Result[float64] {
    if b == 0 {
        return Err[float64](errors.New("division by zero"))
    }
    return Ok(a / b)
}

result := divide(10, 2)
if result.IsOk() {
    val, _ := result.Unwrap()
    fmt.Println(val)
}
```

### Optional Type

```go
type Optional[T any] struct {
    value   T
    present bool
}

func Some[T any](value T) Optional[T] {
    return Optional[T]{value: value, present: true}
}

func None[T any]() Optional[T] {
    return Optional[T]{}
}

func (o Optional[T]) IsPresent() bool {
    return o.present
}

func (o Optional[T]) Get() (T, bool) {
    return o.value, o.present
}

func (o Optional[T]) OrElse(defaultValue T) T {
    if o.present {
        return o.value
    }
    return defaultValue
}

func (o Optional[T]) Map(fn func(T) T) Optional[T] {
    if !o.present {
        return None[T]()
    }
    return Some(fn(o.value))
}
```

### Concurrent-Safe Map

```go
type SyncMap[K comparable, V any] struct {
    mu    sync.RWMutex
    items map[K]V
}

func NewSyncMap[K comparable, V any]() *SyncMap[K, V] {
    return &SyncMap[K, V]{
        items: make(map[K]V),
    }
}

func (m *SyncMap[K, V]) Get(key K) (V, bool) {
    m.mu.RLock()
    defer m.mu.RUnlock()
    val, ok := m.items[key]
    return val, ok
}

func (m *SyncMap[K, V]) Set(key K, value V) {
    m.mu.Lock()
    defer m.mu.Unlock()
    m.items[key] = value
}

func (m *SyncMap[K, V]) Delete(key K) {
    m.mu.Lock()
    defer m.mu.Unlock()
    delete(m.items, key)
}
```

---

## When NOT to Use Generics

### Don't Use Generics When:

1. **Simple operations on interface{}**
```go
// Bad: Over-engineered
func PrintJSON[T any](v T) error {
    return json.NewEncoder(os.Stdout).Encode(v)
}

// Good: interface{} is fine here
func PrintJSON(v interface{}) error {
    return json.NewEncoder(os.Stdout).Encode(v)
}
```

2. **When method behavior differs by type**
```go
// Bad: Generics can't capture type-specific behavior
func Process[T any](v T) {
    // Can't call type-specific methods
}

// Good: Use interfaces
type Processor interface {
    Process()
}
```

3. **Just because you can**
```go
// Bad: Unnecessary complexity
func Add[T constraints.Integer](a, b T) T {
    return a + b
}

// Good: Simple function
func Add(a, b int) int {
    return a + b
}
```

### Do Use Generics When:

1. Container types (Stack, Queue, Set)
2. Utility functions (Map, Filter, Reduce)
3. Type-safe APIs where multiple types are valid
4. Avoiding code duplication with identical logic

---

## Exercises

### Exercise 1.1: Reduce Function

Implement a generic Reduce function:

```go
func Reduce[T, U any](slice []T, initial U, fn func(U, T) U) U
```

### Exercise 1.2: Pair Type

Create a generic Pair type with methods:

```go
type Pair[T, U any] struct { ... }

func (p Pair[T, U]) First() T
func (p Pair[T, U]) Second() U
func (p Pair[T, U]) Swap() Pair[U, T]
```

### Exercise 1.3: LRU Cache

Implement a generic LRU (Least Recently Used) cache:

```go
type LRUCache[K comparable, V any] struct { ... }

func NewLRUCache[K comparable, V any](capacity int) *LRUCache[K, V]
func (c *LRUCache[K, V]) Get(key K) (V, bool)
func (c *LRUCache[K, V]) Put(key K, value V)
```

---

## Key Takeaways

1. **Type parameters**: `[T constraint]` for generic types
2. **Constraints**: `any`, `comparable`, custom interfaces
3. **Union types**: `int | float64` for specific types
4. **Approximate types**: `~int` includes derived types
5. **Don't overuse**: Generics add complexity

---

## Next Lesson
[Reflection →](./02-reflection.md)

