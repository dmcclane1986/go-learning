# Lesson 1: Interface Fundamentals

## Learning Objectives
By the end of this lesson, you will:
- Understand what interfaces are and why Go uses them
- Know how implicit interface satisfaction works
- Create and implement your own interfaces
- Recognize the power of Go's interface design

---

## 1. What is an Interface?

An interface defines a **contract** - a set of methods that a type must have. Unlike Python's duck typing (runtime) or Java's explicit `implements` (compile-time declaration), Go uses **implicit satisfaction**.

### Python Comparison

```python
# Python - duck typing at runtime
class Duck:
    def quack(self):
        return "Quack!"

class Dog:
    def bark(self):
        return "Woof!"

def make_sound(animal):
    # Fails at runtime if method doesn't exist
    return animal.quack()  

make_sound(Duck())  # Works
make_sound(Dog())   # Runtime error!
```

### Go's Approach

```go
// Go - structural typing at compile time
type Quacker interface {
    Quack() string
}

type Duck struct{}
func (d Duck) Quack() string { return "Quack!" }

type Dog struct{}
func (d Dog) Bark() string { return "Woof!" }

func makeSound(q Quacker) string {
    return q.Quack()
}

makeSound(Duck{})  // Works - Duck has Quack()
makeSound(Dog{})   // Compile error! Dog doesn't have Quack()
```

### The Magic: Implicit Satisfaction

```go
// Define an interface
type Speaker interface {
    Speak() string
}

// This type satisfies Speaker WITHOUT declaring it
type Person struct {
    Name string
}

func (p Person) Speak() string {
    return "Hi, I'm " + p.Name
}

// Person automatically satisfies Speaker
// No "implements" keyword needed!
var s Speaker = Person{Name: "Alice"}
fmt.Println(s.Speak())  // "Hi, I'm Alice"
```

**Key insight**: If a type has all the methods an interface requires, it automatically satisfies that interface. The type doesn't even need to know the interface exists!

---

## 2. Defining Interfaces

### Basic Syntax

```go
// Single method interface
type Stringer interface {
    String() string
}

// Multiple method interface
type ReadWriter interface {
    Read(p []byte) (n int, err error)
    Write(p []byte) (n int, err error)
}

// Interface with no methods (empty interface)
type Any interface{}  // Satisfied by ALL types
// In Go 1.18+, use 'any' instead: var x any = "hello"
```

### Naming Conventions

```go
// Single-method interfaces: verb + "er"
type Reader interface { Read(p []byte) (n int, err error) }
type Writer interface { Write(p []byte) (n int, err error) }
type Closer interface { Close() error }
type Stringer interface { String() string }
type Formatter interface { Format(f State, verb rune) }

// Multi-method interfaces: descriptive noun
type File interface {
    Read([]byte) (int, error)
    Write([]byte) (int, error)
    Close() error
}
```

---

## 3. Implementing Interfaces

### A Complete Example

```go
// Define the interface
type Shape interface {
    Area() float64
    Perimeter() float64
}

// Rectangle implements Shape (implicitly)
type Rectangle struct {
    Width, Height float64
}

func (r Rectangle) Area() float64 {
    return r.Width * r.Height
}

func (r Rectangle) Perimeter() float64 {
    return 2 * (r.Width + r.Height)
}

// Circle implements Shape (implicitly)
type Circle struct {
    Radius float64
}

func (c Circle) Area() float64 {
    return math.Pi * c.Radius * c.Radius
}

func (c Circle) Perimeter() float64 {
    return 2 * math.Pi * c.Radius
}

// Function that works with ANY Shape
func PrintShapeInfo(s Shape) {
    fmt.Printf("Area: %.2f, Perimeter: %.2f\n", s.Area(), s.Perimeter())
}

// Usage
rect := Rectangle{Width: 10, Height: 5}
circle := Circle{Radius: 7}

PrintShapeInfo(rect)   // Works!
PrintShapeInfo(circle) // Works!

// Store different shapes in same slice
shapes := []Shape{rect, circle}
for _, s := range shapes {
    PrintShapeInfo(s)
}
```

### Partial Implementation (Compile Error)

```go
type Triangle struct {
    A, B, C float64
}

func (t Triangle) Area() float64 {
    // Heron's formula
    s := (t.A + t.B + t.C) / 2
    return math.Sqrt(s * (s-t.A) * (s-t.B) * (s-t.C))
}

// Missing Perimeter method!

var s Shape = Triangle{3, 4, 5}  // Compile error!
// Triangle does not implement Shape (missing method Perimeter)
```

---

## 4. Interface Values

An interface value has two components:
1. **Type**: The concrete type stored
2. **Value**: The actual value of that type

```go
var s Shape

s = Rectangle{Width: 10, Height: 5}
// s now holds: (type: Rectangle, value: {10, 5})

s = Circle{Radius: 7}
// s now holds: (type: Circle, value: {7})

fmt.Printf("Type: %T, Value: %v\n", s, s)
// Type: main.Circle, Value: {7}
```

### Nil Interface vs Nil Concrete Value

This is tricky but important:

```go
var s Shape        // nil interface (no type, no value)
fmt.Println(s == nil)  // true

var r *Rectangle   // nil pointer
s = r              // Interface now has type, but nil value
fmt.Println(s == nil)  // false! Interface is not nil

// This causes a panic if you try to call methods
// that dereference the nil pointer
```

**Rule**: An interface is nil only if BOTH the type and value are nil.

---

## 5. Pointer vs Value Receivers with Interfaces

This is a common source of confusion:

```go
type Counter interface {
    Increment()
    Value() int
}

type MyCounter struct {
    count int
}

// Pointer receiver - modifies the actual struct
func (c *MyCounter) Increment() {
    c.count++
}

// Value receiver - just reads
func (c MyCounter) Value() int {
    return c.count
}

// What satisfies Counter?
var c Counter

c = &MyCounter{}     // OK! *MyCounter has all methods
c.Increment()
fmt.Println(c.Value())  // 1

c = MyCounter{}      // ERROR! MyCounter doesn't have Increment()
```

### The Rule

| Method Receiver | Value (`T`) Satisfies? | Pointer (`*T`) Satisfies? |
|----------------|------------------------|---------------------------|
| Value (`T`) | Yes | Yes |
| Pointer (`*T`) | **No** | Yes |

Why? Because:
- A pointer can always get the value (dereference)
- A value can't always get a valid pointer (what if it's in a map?)

```go
// If methods use pointer receivers
type Writer interface {
    Write([]byte) error  // implemented with *File receiver
}

// Only pointers satisfy:
var w Writer
w = &File{}  // OK
w = File{}   // Error
```

---

## 6. Small Interfaces are Powerful

Go's philosophy: **prefer small, focused interfaces**.

```go
// Go standard library examples:
type Reader interface {
    Read(p []byte) (n int, err error)
}

type Writer interface {
    Write(p []byte) (n int, err error)
}

type Closer interface {
    Close() error
}

// Composed from smaller interfaces
type ReadWriter interface {
    Reader
    Writer
}

type ReadWriteCloser interface {
    Reader
    Writer
    Closer
}
```

### Why Small Interfaces?

1. **Easier to implement**: Any type with `Read()` is a Reader
2. **More types satisfy them**: Files, network connections, buffers, etc.
3. **More flexible code**: Accept the smallest interface you need

```go
// Bad: requires too much
func ProcessData(f *os.File) error { ... }

// Good: accepts anything readable
func ProcessData(r io.Reader) error { ... }

// Now works with:
// - os.File
// - bytes.Buffer
// - strings.Reader
// - http.Response.Body
// - gzip.Reader
// - And anything else with Read()!
```

---

## 7. Checking Interface Satisfaction

### Compile-Time Check

```go
// Ensure Rectangle implements Shape at compile time
var _ Shape = Rectangle{}        // value
var _ Shape = (*Rectangle)(nil)  // pointer (if using pointer receivers)

// If Rectangle doesn't implement Shape, this won't compile
```

This is useful in your code to catch missing method implementations early.

### Runtime Check (Type Assertion)

```go
var s Shape = Rectangle{10, 5}

// Type assertion
rect, ok := s.(Rectangle)
if ok {
    fmt.Printf("It's a rectangle: %+v\n", rect)
}

// Without ok - panics if wrong type!
rect := s.(Rectangle)  // Panics if s isn't Rectangle
```

---

## 8. Hands-On Exercises

### Exercise 1.1: Basic Interface

Create a `Greeter` interface and implement it for different types:

```go
type Greeter interface {
    Greet() string
}

// Implement for:
// - FormalGreeter (returns "Good day, sir/madam")
// - CasualGreeter (returns "Hey!")
// - NamedGreeter (has Name field, returns "Hi, I'm <name>")

// Write a function that accepts any Greeter
func SayHello(g Greeter) {
    fmt.Println(g.Greet())
}
```

### Exercise 1.2: Multiple Implementations

Create a `Storage` interface:

```go
type Storage interface {
    Save(key string, value []byte) error
    Load(key string) ([]byte, error)
    Delete(key string) error
}

// Implement two versions:
// - MemoryStorage (uses a map)
// - FileStorage (uses the filesystem)
```

### Exercise 1.3: Interface Satisfaction Check

Given this interface:
```go
type Notifier interface {
    Notify(message string) error
}
```

Which of these types satisfy it? (Think before checking)

```go
type EmailNotifier struct{}
func (e EmailNotifier) Notify(msg string) error { return nil }

type SMSNotifier struct{}
func (s *SMSNotifier) Notify(msg string) error { return nil }

type SlackNotifier struct{}
func (s SlackNotifier) Notify(msg string) {}

type PushNotifier struct{}
func (p *PushNotifier) notify(msg string) error { return nil }
```

---

## Key Takeaways

1. **Interfaces are implicit** - no `implements` keyword
2. **Structural typing** - if methods match, it satisfies
3. **Small interfaces are better** - easier to implement and use
4. **Accept interfaces, return structs** - makes code flexible
5. **Pointer receivers limit satisfaction** - only `*T` satisfies if methods need `*T`
6. **Interface nil is special** - nil type AND nil value required

---

## What's Next?

In Lesson 2, we'll explore the standard library interfaces that every Go developer should know: `io.Reader`, `io.Writer`, `fmt.Stringer`, and the `error` interface.

