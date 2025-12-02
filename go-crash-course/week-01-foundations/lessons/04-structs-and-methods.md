# Lesson 4: Structs & Methods

## Learning Objectives
By the end of this lesson, you will:
- Create and use structs effectively
- Define methods on types
- Understand the difference between value and pointer receivers
- Use struct embedding for composition
- Know when to use structs vs other approaches

---

## 1. Structs: Go's Building Blocks

### Python Comparison

```python
# Python class
class Person:
    def __init__(self, name, age):
        self.name = name
        self.age = age
```

```go
// Go struct
type Person struct {
    Name string
    Age  int
}
```

**Key insight**: Go structs are just data. Methods are attached separately. This is more flexible than classes.

### Creating Structs

```go
type Person struct {
    Name string
    Age  int
    City string
}

// Method 1: Field names (recommended for clarity)
p1 := Person{
    Name: "Alice",
    Age:  30,
    City: "NYC",
}

// Method 2: Positional (fragile - avoid if many fields)
p2 := Person{"Bob", 25, "LA"}

// Method 3: Zero value then assign
var p3 Person
p3.Name = "Charlie"
p3.Age = 35

// Method 4: Pointer to new struct
p4 := &Person{Name: "Diana", Age: 28}

// Accessing fields
fmt.Println(p1.Name)  // Alice
p1.Age = 31           // Modify field
```

### Zero Values

Uninitialized fields get zero values:

```go
type Config struct {
    Host    string  // ""
    Port    int     // 0
    Enabled bool    // false
    Timeout float64 // 0.0
}

cfg := Config{Host: "localhost"}
fmt.Println(cfg.Port)     // 0
fmt.Println(cfg.Enabled)  // false
```

---

## 2. Methods: Attaching Behavior

### Defining Methods

```go
type Rectangle struct {
    Width  float64
    Height float64
}

// Method with value receiver
func (r Rectangle) Area() float64 {
    return r.Width * r.Height
}

// Method with value receiver
func (r Rectangle) Perimeter() float64 {
    return 2 * (r.Width + r.Height)
}

// Usage
rect := Rectangle{Width: 10, Height: 5}
fmt.Println(rect.Area())      // 50
fmt.Println(rect.Perimeter()) // 30
```

### The Receiver

```go
func (r Rectangle) Area() float64
//    ^^^^^^^^^^^
//    This is the receiver - like 'self' in Python
//    'r' is the name, 'Rectangle' is the type
```

Think of it as:
```python
# Python equivalent
class Rectangle:
    def area(self):
        return self.width * self.height
```

But in Go, methods are defined OUTSIDE the struct definition.

---

## 3. Value vs Pointer Receivers

This is **critical** to understand:

### Value Receiver (Copy)

```go
func (r Rectangle) Scale(factor float64) {
    r.Width *= factor   // Modifies a COPY
    r.Height *= factor  // Original unchanged
}

rect := Rectangle{Width: 10, Height: 5}
rect.Scale(2)
fmt.Println(rect.Width)  // Still 10!
```

### Pointer Receiver (Reference)

```go
func (r *Rectangle) Scale(factor float64) {
    r.Width *= factor   // Modifies the original
    r.Height *= factor
}

rect := Rectangle{Width: 10, Height: 5}
rect.Scale(2)  // Go auto-converts to (&rect).Scale(2)
fmt.Println(rect.Width)  // 20!
```

### When to Use Which?

| Use Pointer Receiver (`*T`) When | Use Value Receiver (`T`) When |
|----------------------------------|-------------------------------|
| Method modifies the receiver | Method only reads data |
| Struct is large (avoid copy) | Struct is small (few fields) |
| Consistency (if other methods need `*T`) | Immutability is desired |
| Method must handle `nil` | - |

**Best Practice**: If ANY method needs a pointer receiver, make ALL methods use pointer receivers. This prevents confusion.

```go
type Account struct {
    Balance float64
}

// All methods use pointer receiver for consistency
func (a *Account) Deposit(amount float64) {
    a.Balance += amount
}

func (a *Account) Withdraw(amount float64) error {
    if amount > a.Balance {
        return errors.New("insufficient funds")
    }
    a.Balance -= amount
    return nil
}

// Even read-only methods use pointer for consistency
func (a *Account) GetBalance() float64 {
    return a.Balance
}
```

---

## 4. Struct Embedding (Composition)

Go doesn't have inheritance. Instead, it uses **composition** through embedding:

### Basic Embedding

```go
type Address struct {
    Street  string
    City    string
    Country string
}

type Person struct {
    Name    string
    Age     int
    Address // Embedded - no field name!
}

// Usage
p := Person{
    Name: "Alice",
    Age:  30,
    Address: Address{
        Street:  "123 Main St",
        City:    "NYC",
        Country: "USA",
    },
}

// Access embedded fields directly (promoted)
fmt.Println(p.City)          // NYC - promoted from Address
fmt.Println(p.Address.City)  // NYC - also works
```

### Method Promotion

Embedded struct methods are "promoted" to the outer struct:

```go
type Engine struct {
    Horsepower int
}

func (e Engine) Start() {
    fmt.Println("Engine starting...")
}

type Car struct {
    Model string
    Engine // Embedded
}

// Usage
car := Car{
    Model:  "Tesla",
    Engine: Engine{Horsepower: 500},
}

car.Start()  // Works! Promoted from Engine
```

### Multiple Embedding

```go
type Logger struct{}
func (l Logger) Log(msg string) { fmt.Println("[LOG]", msg) }

type Metrics struct{}
func (m Metrics) Record(name string, value float64) { ... }

type Server struct {
    Logger  // Embed logging capability
    Metrics // Embed metrics capability
    Port int
}

srv := Server{Port: 8080}
srv.Log("Server starting")      // Uses Logger.Log
srv.Record("startup_time", 1.5) // Uses Metrics.Record
```

---

## 5. Struct Tags

Struct tags provide metadata, commonly used for JSON, database mapping, validation:

```go
type User struct {
    ID        int    `json:"id" db:"user_id"`
    Username  string `json:"username" db:"username"`
    Email     string `json:"email,omitempty"`  // Omit if empty
    Password  string `json:"-"`                // Never include in JSON
    CreatedAt time.Time `json:"created_at"`
}

// JSON encoding respects tags
user := User{ID: 1, Username: "alice", Email: ""}
data, _ := json.Marshal(user)
// {"id":1,"username":"alice","created_at":"..."}
// Note: email omitted (empty), password excluded
```

### Common Tag Formats

```go
type Example struct {
    // JSON tags
    Field1 string `json:"field_name"`           // Rename
    Field2 string `json:"field_name,omitempty"` // Omit if empty
    Field3 string `json:"-"`                    // Exclude
    
    // Database tags
    Field4 int `db:"column_name"`
    
    // Validation tags (with validator library)
    Email string `validate:"required,email"`
    
    // Multiple tags
    Field5 string `json:"name" xml:"name" db:"name"`
}
```

---

## 6. Constructor Patterns

Go doesn't have constructors. Instead, use factory functions:

### Simple Constructor

```go
func NewPerson(name string, age int) Person {
    return Person{
        Name: name,
        Age:  age,
    }
}

// Return pointer for larger structs
func NewServer(port int) *Server {
    return &Server{
        Port:    port,
        running: false,
    }
}
```

### Constructor with Validation

```go
func NewEmail(address string) (*Email, error) {
    if !strings.Contains(address, "@") {
        return nil, errors.New("invalid email address")
    }
    return &Email{Address: address}, nil
}
```

### Functional Options Pattern (Advanced)

For structs with many optional parameters:

```go
type Server struct {
    host    string
    port    int
    timeout time.Duration
    maxConn int
}

type ServerOption func(*Server)

func WithPort(port int) ServerOption {
    return func(s *Server) {
        s.port = port
    }
}

func WithTimeout(d time.Duration) ServerOption {
    return func(s *Server) {
        s.timeout = d
    }
}

func NewServer(host string, opts ...ServerOption) *Server {
    s := &Server{
        host:    host,
        port:    8080,         // default
        timeout: time.Second,  // default
        maxConn: 100,          // default
    }
    
    for _, opt := range opts {
        opt(s)
    }
    
    return s
}

// Usage - very readable!
srv := NewServer("localhost",
    WithPort(9000),
    WithTimeout(5 * time.Second),
)
```

---

## 7. Methods on Any Type

You can define methods on ANY type you define, not just structs:

```go
// Method on a custom string type
type MyString string

func (s MyString) Shout() string {
    return strings.ToUpper(string(s)) + "!"
}

msg := MyString("hello")
fmt.Println(msg.Shout())  // HELLO!

// Method on a slice type
type IntSlice []int

func (s IntSlice) Sum() int {
    total := 0
    for _, v := range s {
        total += v
    }
    return total
}

nums := IntSlice{1, 2, 3, 4, 5}
fmt.Println(nums.Sum())  // 15
```

**Limitation**: You can only add methods to types defined in the same package. Can't add methods to `int` or `[]string` directly.

---

## 8. Comparing Structs

```go
type Point struct {
    X, Y int
}

p1 := Point{1, 2}
p2 := Point{1, 2}
p3 := Point{3, 4}

fmt.Println(p1 == p2)  // true - same values
fmt.Println(p1 == p3)  // false

// Structs with non-comparable fields (slices, maps, functions)
// cannot be compared with ==
type Data struct {
    Values []int  // Slice - not comparable!
}

// d1 == d2  // Compile error!

// Use reflect.DeepEqual for complex comparisons
import "reflect"
d1 := Data{Values: []int{1, 2, 3}}
d2 := Data{Values: []int{1, 2, 3}}
fmt.Println(reflect.DeepEqual(d1, d2))  // true
```

---

## 9. Hands-On Exercises

### Exercise 4.1: Bank Account

Create a `BankAccount` struct with methods:

```go
type BankAccount struct {
    // Your fields
}

// Implement these methods:
func NewBankAccount(owner string, initial float64) *BankAccount
func (a *BankAccount) Deposit(amount float64) error
func (a *BankAccount) Withdraw(amount float64) error
func (a *BankAccount) Balance() float64
func (a *BankAccount) String() string  // For fmt.Println
```

### Exercise 4.2: Geometry with Embedding

```go
type Shape interface {
    Area() float64
    Perimeter() float64
}

// Create Circle and Rectangle structs that satisfy Shape
// Create a ColoredShape that embeds a Shape and adds a Color field
```

### Exercise 4.3: Todo Item with Tags

Create a Todo struct that serializes to JSON properly:

```go
type Todo struct {
    // Fields with appropriate JSON tags
    // - ID should become "id"
    // - CreatedAt should be "created_at"
    // - InternalNotes should be excluded from JSON
}

// Test with json.Marshal and json.Unmarshal
```

---

## Key Takeaways

1. **Structs are just data** - methods are attached separately
2. **Pointer receivers** for modification, **value receivers** for reading
3. **Be consistent** - if one method needs `*T`, use it for all
4. **Embedding for composition** - not inheritance
5. **Struct tags** for JSON, database, validation metadata
6. **Factory functions** instead of constructors
7. **Methods work on any type** you define

---

## What's Next?

In Lesson 5, we'll cover packages and visibility - how Go organizes code across files and modules, and how the capitalization convention controls what's public vs private.

