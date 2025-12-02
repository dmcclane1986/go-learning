# Lesson 5: The Empty Interface & Interface Design

## Learning Objectives
By the end of this lesson, you will:
- Know when `interface{}` is appropriate and when to avoid it
- Design clean interface APIs
- Apply Go proverbs to interface design
- Create testable code through interfaces

---

## 1. The Empty Interface: `interface{}` and `any`

### What It Is

```go
// The empty interface has no methods
type interface{} interface{}

// ANY type satisfies it (all types have "at least zero methods")
var x interface{}
x = 42
x = "hello"
x = struct{ Name string }{"Alice"}
x = func() { fmt.Println("hi") }
```

### Go 1.18+: `any` Alias

```go
// 'any' is just an alias for interface{}
type any = interface{}

// These are identical:
var x interface{}
var y any
```

### Legitimate Uses

#### 1. JSON and Dynamic Data

```go
// Unknown JSON structure
var data any
json.Unmarshal(jsonBytes, &data)

// Type assert to navigate
if obj, ok := data.(map[string]any); ok {
    if name, ok := obj["name"].(string); ok {
        fmt.Println("Name:", name)
    }
}
```

#### 2. Printf-style Functions

```go
func Printf(format string, args ...any) {
    // Must accept any type for formatting
}

fmt.Printf("Name: %s, Age: %d", name, age)
```

#### 3. Generic Containers (Pre-Generics)

```go
// Before Go 1.18, this was the only way
type Stack struct {
    items []any
}

func (s *Stack) Push(item any) {
    s.items = append(s.items, item)
}

func (s *Stack) Pop() any {
    // ...
}
```

#### 4. Plugin Systems / Extensibility

```go
// Registration systems often use any
var plugins = make(map[string]any)

func Register(name string, plugin any) {
    plugins[name] = plugin
}
```

---

## 2. When NOT to Use Empty Interface

### When You Know the Type

```go
// BAD: Unnecessary loss of type safety
func ProcessUser(u any) {
    user := u.(User)  // Why not just take User?
    // ...
}

// GOOD: Be specific
func ProcessUser(u User) {
    // ...
}
```

### When a Specific Interface Works

```go
// BAD: Too broad
func Save(data any) error {
    // Have to figure out how to serialize 'data'
}

// GOOD: Define what you need
type Serializable interface {
    Serialize() ([]byte, error)
}

func Save(data Serializable) error {
    bytes, err := data.Serialize()
    // ...
}
```

### In Public APIs

```go
// BAD: Confusing API
func NewClient(config any) *Client {
    // What should config be? No way to know without reading docs
}

// GOOD: Clear expectations
type ClientConfig struct {
    Timeout time.Duration
    Retries int
}

func NewClient(config ClientConfig) *Client {
    // Clear, type-safe, self-documenting
}
```

---

## 3. Interface Design Principles

### Principle 1: Accept Interfaces, Return Structs

```go
// GOOD: Function accepts interface, returns concrete type
func NewDecoder(r io.Reader) *Decoder {
    return &Decoder{reader: r}
}

// Usage is flexible
NewDecoder(os.Stdin)
NewDecoder(strings.NewReader("data"))
NewDecoder(bytes.NewBuffer(data))

// BAD: Function accepts concrete type
func NewDecoder(f *os.File) *Decoder {
    // Now can only use with files!
}
```

### Principle 2: Small Interfaces

```go
// GOOD: Single-method interfaces
type Reader interface {
    Read([]byte) (int, error)
}

type Closer interface {
    Close() error
}

// Compose when needed
type ReadCloser interface {
    Reader
    Closer
}

// BAD: Large "god" interface
type DataStore interface {
    Create(item Item) error
    Read(id string) (Item, error)
    Update(item Item) error
    Delete(id string) error
    List() ([]Item, error)
    Search(query Query) ([]Item, error)
    Count() (int, error)
    Backup() error
    Restore(backup Backup) error
    Validate(item Item) error
    // ... 20 more methods
}
```

### Principle 3: Define Interfaces Where They're Used

```go
// Package A defines a type
package database

type UserRepository struct { ... }

func (r *UserRepository) FindByID(id int) (*User, error) { ... }
func (r *UserRepository) Save(u *User) error { ... }

// Package B defines the interface IT needs
package service

// Only requires what this package uses
type UserFinder interface {
    FindByID(id int) (*User, error)
}

func NewUserService(finder UserFinder) *UserService {
    return &UserService{finder: finder}
}

// database.UserRepository automatically satisfies service.UserFinder!
```

### Principle 4: Don't Export Interfaces for Implementations

```go
// BAD: Package exports interface just because implementation exists
package storage

type Storage interface {  // Exported but no one asked for it
    Save(key string, data []byte) error
    Load(key string) ([]byte, error)
}

type FileStorage struct { ... }  // Implements Storage

// GOOD: Export the struct, let consumers define interfaces
package storage

type FileStorage struct { ... }

func (f *FileStorage) Save(key string, data []byte) error { ... }
func (f *FileStorage) Load(key string) ([]byte, error) { ... }

// Consumer package defines what it needs
package consumer

type Saver interface {
    Save(key string, data []byte) error
}
```

---

## 4. Interfaces for Testing

Interfaces make testing easy by allowing mock implementations.

### Without Interface (Hard to Test)

```go
package payment

type PaymentProcessor struct{}

func (p *PaymentProcessor) Charge(amount float64) error {
    // Calls real payment API
    return realPaymentAPI.Charge(amount)
}

func ProcessOrder(amount float64) error {
    processor := &PaymentProcessor{}
    return processor.Charge(amount)  // Can't test without real API!
}
```

### With Interface (Easy to Test)

```go
package payment

type Charger interface {
    Charge(amount float64) error
}

type PaymentProcessor struct{}

func (p *PaymentProcessor) Charge(amount float64) error {
    return realPaymentAPI.Charge(amount)
}

func ProcessOrder(charger Charger, amount float64) error {
    return charger.Charge(amount)  // Can inject mock!
}

// In test file:
type MockCharger struct {
    ChargeFunc func(float64) error
}

func (m *MockCharger) Charge(amount float64) error {
    return m.ChargeFunc(amount)
}

func TestProcessOrder(t *testing.T) {
    mock := &MockCharger{
        ChargeFunc: func(amount float64) error {
            if amount != 100.0 {
                t.Errorf("expected 100.0, got %f", amount)
            }
            return nil
        },
    }
    
    err := ProcessOrder(mock, 100.0)
    if err != nil {
        t.Error(err)
    }
}
```

### Dependency Injection Pattern

```go
type Service struct {
    db     Database
    cache  Cache
    logger Logger
}

// Accept interfaces in constructor
func NewService(db Database, cache Cache, logger Logger) *Service {
    return &Service{
        db:     db,
        cache:  cache,
        logger: logger,
    }
}

// Production
svc := NewService(
    postgres.New(),
    redis.New(),
    zap.NewLogger(),
)

// Testing
svc := NewService(
    &MockDB{},
    &MockCache{},
    &MockLogger{},
)
```

---

## 5. Go Proverbs for Interfaces

### "The bigger the interface, the weaker the abstraction"

```go
// Weak abstraction - hard for types to satisfy
type Everything interface {
    Method1()
    Method2()
    Method3()
    // ...
    Method20()
}

// Strong abstraction - many types can satisfy
type Doer interface {
    Do() error
}
```

### "Make the zero value useful"

```go
// Interface types have nil as zero value
// Design implementations to handle this gracefully

type Logger interface {
    Log(message string)
}

type Service struct {
    logger Logger  // Might be nil
}

func (s *Service) DoWork() {
    // Check before using
    if s.logger != nil {
        s.logger.Log("Starting work")
    }
    // Or use a no-op default
}

// Better: Default to no-op logger
func NewService() *Service {
    return &Service{
        logger: NopLogger{},  // Safe default
    }
}
```

### "Don't just check errors, handle them gracefully"

```go
type ErrorHandler interface {
    Handle(err error) error
}

// Chain error handlers
type RetryHandler struct {
    Next     ErrorHandler
    Attempts int
}

func (h *RetryHandler) Handle(err error) error {
    // Try to recover, or pass to next handler
}
```

---

## 6. Interface Gotchas

### Nil Interface vs Nil Concrete Value

```go
type Validator interface {
    Validate() error
}

type EmailValidator struct{}
func (e *EmailValidator) Validate() error { return nil }

func GetValidator() Validator {
    var v *EmailValidator = nil
    return v  // Returns non-nil interface with nil value!
}

func main() {
    v := GetValidator()
    if v != nil {  // TRUE! Interface is not nil
        // But calling v.Validate() is fine (nil receiver)
    }
}
```

### Methods Must Match Exactly

```go
type Writer interface {
    Write([]byte) (int, error)
}

type MyWriter struct{}

// Wrong! Returns only error
func (w MyWriter) Write(data []byte) error {
    return nil
}

// var w Writer = MyWriter{}  // Error: missing method
```

### Pointer vs Value Receiver Impact

```go
type Counter interface {
    Inc()
}

type MyCounter struct{ n int }
func (c *MyCounter) Inc() { c.n++ }

var c Counter
c = &MyCounter{}  // OK
c = MyCounter{}   // Error! MyCounter doesn't satisfy (only *MyCounter does)
```

---

## 7. Hands-On Exercises

### Exercise 5.1: Interface Refactoring

Refactor this code to use interfaces properly:

```go
// Before: Tightly coupled
func SendNotification(user User, msg string) error {
    emailer := NewEmailClient()
    return emailer.SendEmail(user.Email, msg)
}

// After: Create appropriate interface(s)
// Make it testable
// Make it extensible (could send SMS, push, etc.)
```

### Exercise 5.2: Design a Plugin System

Design interfaces for a text processing plugin system:

```go
// Requirements:
// - Plugins can transform text
// - Plugins can optionally validate text first
// - Plugins can be chained
// - System should work with plugins it doesn't know about yet
```

### Exercise 5.3: Interface Segregation

This interface is too large. Break it into smaller, focused interfaces:

```go
type UserManager interface {
    CreateUser(u User) error
    GetUser(id string) (User, error)
    UpdateUser(u User) error
    DeleteUser(id string) error
    ListUsers() ([]User, error)
    SearchUsers(query string) ([]User, error)
    ValidateUser(u User) error
    SendWelcomeEmail(u User) error
    ResetPassword(id string) error
    VerifyEmail(token string) error
}

// Break into: UserReader, UserWriter, UserValidator, UserNotifier, etc.
```

---

## Key Takeaways

1. **`any`/`interface{}` loses type safety** - use only when necessary
2. **Accept interfaces, return structs** - flexible inputs, concrete outputs
3. **Define interfaces at point of use** - consumers define what they need
4. **Small interfaces are powerful** - easier to implement and compose
5. **Interfaces enable testing** - inject mocks through interfaces
6. **Nil interfaces are tricky** - interface with nil value ≠ nil interface

---

## What's Next?

You're now ready for the Week 2 Project: building a pluggable file processor that reads from various sources and outputs to various destinations, all using the interface patterns you've learned!

