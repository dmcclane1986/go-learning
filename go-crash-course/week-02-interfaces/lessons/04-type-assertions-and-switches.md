# Lesson 4: Type Assertions & Type Switches

## Learning Objectives
By the end of this lesson, you will:
- Extract concrete types from interface values safely
- Use type switches for polymorphic behavior
- Know when and when not to use type assertions
- Handle mixed-type collections idiomatically

---

## 1. The Problem: Interface Abstraction

When you have an interface value, you lose access to the concrete type's specific features:

```go
type Shape interface {
    Area() float64
}

type Rectangle struct {
    Width, Height float64
}

func (r Rectangle) Area() float64 { return r.Width * r.Height }
func (r Rectangle) Diagonal() float64 {
    return math.Sqrt(r.Width*r.Width + r.Height*r.Height)
}

// Function receives interface
func ProcessShape(s Shape) {
    fmt.Println("Area:", s.Area())
    // fmt.Println("Diagonal:", s.Diagonal())  // Error! Shape doesn't have Diagonal
}
```

**Type assertions** let you reach through the interface to the concrete type.

---

## 2. Type Assertion Syntax

### Basic Form (Panics on Failure)

```go
var s Shape = Rectangle{Width: 10, Height: 5}

// Assert that s is a Rectangle
rect := s.(Rectangle)
fmt.Println(rect.Diagonal())  // Works! rect is now Rectangle type

// But if wrong type...
circle := s.(Circle)  // PANIC! interface conversion: Shape is Rectangle, not Circle
```

### Safe Form (Returns ok bool)

```go
var s Shape = Rectangle{Width: 10, Height: 5}

// Safe assertion with comma-ok idiom
rect, ok := s.(Rectangle)
if ok {
    fmt.Println("It's a rectangle with diagonal:", rect.Diagonal())
} else {
    fmt.Println("Not a rectangle")
}

// Idiomatic pattern
if rect, ok := s.(Rectangle); ok {
    fmt.Println("Diagonal:", rect.Diagonal())
}
```

### When Safe vs Unsafe

```go
// Use unsafe (panic) when:
// - You're absolutely certain of the type
// - Program should crash if assumption is wrong

// Use safe when:
// - Type might vary at runtime
// - You want to handle different types differently
// - Input comes from external source
```

---

## 3. Type Switches

When you need to handle multiple types, use a type switch:

### Basic Type Switch

```go
func Describe(i interface{}) string {
    switch v := i.(type) {
    case int:
        return fmt.Sprintf("Integer: %d", v)
    case string:
        return fmt.Sprintf("String: %q", v)
    case bool:
        return fmt.Sprintf("Boolean: %t", v)
    case []int:
        return fmt.Sprintf("Int slice with %d elements", len(v))
    default:
        return fmt.Sprintf("Unknown type: %T", v)
    }
}

Describe(42)           // "Integer: 42"
Describe("hello")      // "String: \"hello\""
Describe(true)         // "Boolean: true"
Describe([]int{1,2})   // "Int slice with 2 elements"
Describe(3.14)         // "Unknown type: float64"
```

### Type Switch with Interfaces

```go
func ProcessShape(s Shape) {
    switch shape := s.(type) {
    case Rectangle:
        fmt.Printf("Rectangle: %v, Diagonal: %.2f\n", shape, shape.Diagonal())
    case Circle:
        fmt.Printf("Circle: %v, Diameter: %.2f\n", shape, shape.Radius*2)
    case Triangle:
        fmt.Printf("Triangle: %v\n", shape)
    default:
        fmt.Printf("Unknown shape: %T\n", shape)
    }
}
```

### Multiple Types in One Case

```go
func Stringify(i interface{}) string {
    switch v := i.(type) {
    case int, int8, int16, int32, int64:
        // v is interface{} here, not the specific int type!
        return fmt.Sprintf("Integer: %v", v)
    case uint, uint8, uint16, uint32, uint64:
        return fmt.Sprintf("Unsigned: %v", v)
    case float32, float64:
        return fmt.Sprintf("Float: %v", v)
    case string:
        return v  // v is string here
    case bool:
        if v {
            return "yes"
        }
        return "no"
    default:
        return fmt.Sprintf("%v", v)
    }
}
```

**Note**: In multi-type cases, `v` is the interface type, not a specific type!

---

## 4. Type Assertions on Interfaces

You can assert that an interface value implements another interface:

```go
type Writer interface {
    Write([]byte) (int, error)
}

type Closer interface {
    Close() error
}

func MaybeClose(w Writer) {
    // Check if w also implements Closer
    if closer, ok := w.(Closer); ok {
        closer.Close()
    }
}

// Works with *os.File (implements both)
file, _ := os.Create("test.txt")
MaybeClose(file)  // Closes the file

// Also works with bytes.Buffer (doesn't implement Closer)
buf := &bytes.Buffer{}
MaybeClose(buf)  // Does nothing (no Close method)
```

### Checking Interface Satisfaction at Runtime

```go
type Stringer interface {
    String() string
}

func ToString(v interface{}) string {
    // Check if v implements Stringer
    if s, ok := v.(Stringer); ok {
        return s.String()
    }
    // Fall back to %v formatting
    return fmt.Sprintf("%v", v)
}
```

---

## 5. The Empty Interface

`interface{}` (or `any` in Go 1.18+) can hold ANY value:

```go
var x interface{}

x = 42
x = "hello"
x = []int{1, 2, 3}
x = struct{ Name string }{"Alice"}

// All valid!
```

### When to Use Empty Interface

```go
// Necessary for generic containers (before Go 1.18)
type Stack struct {
    items []interface{}
}

// JSON unmarshaling
var data interface{}
json.Unmarshal(jsonBytes, &data)

// Printf-style variadic functions
func Printf(format string, args ...interface{})
```

### When NOT to Use Empty Interface

```go
// BAD: Losing type safety
func Add(a, b interface{}) interface{} {
    // Have to type assert and handle all cases
}

// GOOD: Use generics (Go 1.18+)
func Add[T Number](a, b T) T {
    return a + b
}

// Or specific types
func AddInts(a, b int) int { return a + b }
```

---

## 6. Common Patterns

### Pattern 1: Optional Interface Methods

```go
type Processor interface {
    Process(data []byte) error
}

type Validator interface {
    Validate(data []byte) error
}

func ProcessData(p Processor, data []byte) error {
    // Check if processor also validates
    if v, ok := p.(Validator); ok {
        if err := v.Validate(data); err != nil {
            return fmt.Errorf("validation failed: %w", err)
        }
    }
    return p.Process(data)
}
```

### Pattern 2: Unwrap Errors

```go
type Wrapper interface {
    Unwrap() error
}

func RootCause(err error) error {
    for err != nil {
        if wrapper, ok := err.(Wrapper); ok {
            err = wrapper.Unwrap()
        } else {
            return err
        }
    }
    return nil
}

// Standard library provides errors.Unwrap for this
```

### Pattern 3: Type-Specific Optimization

```go
func WriteString(w io.Writer, s string) (int, error) {
    // Check if writer has optimized string writing
    if sw, ok := w.(io.StringWriter); ok {
        return sw.WriteString(s)
    }
    // Fall back to byte conversion
    return w.Write([]byte(s))
}
```

### Pattern 4: Handling JSON Data

```go
func ParseJSON(data []byte) {
    var result interface{}
    json.Unmarshal(data, &result)
    
    switch v := result.(type) {
    case map[string]interface{}:
        fmt.Println("JSON object with keys:", len(v))
        for key, val := range v {
            fmt.Printf("  %s: %T\n", key, val)
        }
    case []interface{}:
        fmt.Println("JSON array with", len(v), "elements")
    case string:
        fmt.Println("JSON string:", v)
    case float64:  // JSON numbers are always float64
        fmt.Println("JSON number:", v)
    case bool:
        fmt.Println("JSON boolean:", v)
    case nil:
        fmt.Println("JSON null")
    }
}
```

---

## 7. Anti-Patterns to Avoid

### Don't Overuse Type Assertions

```go
// BAD: Defeating the purpose of interfaces
func ProcessShape(s Shape) float64 {
    switch s.(type) {
    case Rectangle:
        return s.(Rectangle).Width * s.(Rectangle).Height
    case Circle:
        return 3.14 * s.(Circle).Radius * s.(Circle).Radius
    }
    return 0
}

// GOOD: Use the interface properly
func ProcessShape(s Shape) float64 {
    return s.Area()  // Let polymorphism work!
}
```

### Don't Use Empty Interface When Specific Type Works

```go
// BAD
func PrintName(person interface{}) {
    p := person.(Person)  // Why not just take Person?
    fmt.Println(p.Name)
}

// GOOD
func PrintName(person Person) {
    fmt.Println(person.Name)
}
```

### Avoid Type Assertions in Hot Paths

```go
// Type assertions have a small runtime cost
// Avoid in tight loops if possible

// Instead of checking every iteration
for _, item := range items {
    if stringer, ok := item.(fmt.Stringer); ok {
        // ...
    }
}

// Consider restructuring to avoid the check
```

---

## 8. Hands-On Exercises

### Exercise 4.1: Safe Type Assertion

Write a function that extracts an int from an `interface{}` safely:

```go
func ToInt(v interface{}) (int, bool) {
    // Handle: int, int64, float64 (truncate), string (parse)
    // Return the int value and true if successful
    // Return 0 and false if conversion not possible
}
```

### Exercise 4.2: Type Switch Calculator

Implement a calculator that accepts `interface{}` operands:

```go
func Calculate(a, b interface{}, op string) (float64, error) {
    // Handle numeric types: int, int64, float64
    // Operations: "+", "-", "*", "/"
    // Return error for invalid types or operations
}

Calculate(10, 5, "+")      // 15.0
Calculate(3.14, 2, "*")    // 6.28
Calculate("a", 1, "+")     // error
```

### Exercise 4.3: Interface Detection

Write a function that returns all interfaces a value implements:

```go
func DescribeInterfaces(v interface{}) []string {
    // Check for: fmt.Stringer, error, io.Reader, io.Writer, io.Closer
    // Return names of interfaces the value implements
}
```

### Exercise 4.4: JSON Walker

Write a function that walks a decoded JSON structure:

```go
func WalkJSON(v interface{}, path string, visit func(path string, v interface{})) {
    // Recursively walk JSON structure
    // Call visit for each leaf value with its path
    // Path format: "root.key.subkey" or "root[0].key"
}
```

---

## Key Takeaways

1. **Use comma-ok for safe assertions** - `v, ok := i.(Type)`
2. **Type switches are cleaner** than multiple if-else assertions
3. **Assert to interfaces** to check for optional behavior
4. **Empty interface loses type safety** - use sparingly
5. **Prefer polymorphism over type switches** when possible
6. **Type assertions have runtime cost** - avoid in hot paths

---

## What's Next?

In Lesson 5, we'll explore when to avoid the empty interface, and how to design APIs that maintain type safety while remaining flexible.

