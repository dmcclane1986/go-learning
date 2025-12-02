# Lesson 3: Composition Over Inheritance

## Learning Objectives
By the end of this lesson, you will:
- Understand why Go doesn't have inheritance
- Use struct embedding for code reuse
- Compose interfaces from smaller interfaces
- Apply composition patterns effectively

---

## 1. Why No Inheritance?

Go deliberately omits class inheritance. The designers believed it causes more problems than it solves:

### Problems with Inheritance

```python
# Python inheritance - tight coupling
class Animal:
    def speak(self):
        return "Some sound"

class Dog(Animal):
    def speak(self):
        return "Woof"

class RobotDog(Dog):  # Is this right? RobotDog IS-A Dog?
    pass

# What if we need:
# - SwimmingDog that's also a Fish?
# - FlyingDog that's also a Bird?
# Multiple inheritance? Mixins? It gets messy.
```

### Go's Philosophy

> "Prefer composition over inheritance"

Instead of saying "Dog IS-A Animal", say "Dog HAS-A ability to speak"

---

## 2. Struct Embedding

### Basic Embedding

```go
// Base functionality
type Engine struct {
    Horsepower int
    Fuel       string
}

func (e Engine) Start() string {
    return fmt.Sprintf("Starting %d HP %s engine", e.Horsepower, e.Fuel)
}

func (e Engine) Stop() string {
    return "Engine stopped"
}

// Car embeds Engine - gains all its fields and methods
type Car struct {
    Engine        // Embedded (no field name)
    Make   string
    Model  string
}

// Usage
car := Car{
    Engine: Engine{Horsepower: 200, Fuel: "gasoline"},
    Make:   "Toyota",
    Model:  "Camry",
}

// Promoted fields
fmt.Println(car.Horsepower)  // 200 (promoted from Engine)

// Promoted methods
fmt.Println(car.Start())     // "Starting 200 HP gasoline engine"

// Can still access via embed name
fmt.Println(car.Engine.Horsepower)  // Also works
```

### Not Inheritance - Composition!

```go
// This is NOT inheritance
// Car does not "extend" Engine
// Car HAS-A Engine

// The embedded type doesn't know about the outer type
func (e Engine) WhoAmI() string {
    return "I am an Engine"  // Can't say "I am a Car"
}

car := Car{Engine: Engine{}}
fmt.Println(car.WhoAmI())  // "I am an Engine" - not "I am a Car"
```

### Multiple Embedding

```go
type GPS struct {
    Location string
}

func (g GPS) Navigate(dest string) string {
    return fmt.Sprintf("Navigating from %s to %s", g.Location, dest)
}

type Radio struct {
    Station string
}

func (r Radio) Play() string {
    return fmt.Sprintf("Playing %s", r.Station)
}

// Car with multiple embedded types
type LuxuryCar struct {
    Engine
    GPS
    Radio
    Make  string
    Model string
}

car := LuxuryCar{
    Engine: Engine{Horsepower: 400},
    GPS:    GPS{Location: "NYC"},
    Radio:  Radio{Station: "FM 101.5"},
}

// All methods are promoted
car.Start()              // From Engine
car.Navigate("Boston")   // From GPS
car.Play()               // From Radio
```

### Method Overriding

```go
type Car struct {
    Engine
}

// Car can define its own Start() method
func (c Car) Start() string {
    // Can call embedded method
    engineStart := c.Engine.Start()
    return fmt.Sprintf("Car starting... %s", engineStart)
}

car := Car{Engine: Engine{Horsepower: 200}}
fmt.Println(car.Start())  // "Car starting... Starting 200 HP engine"
```

### Name Conflicts

```go
type A struct {
    Name string
}

type B struct {
    Name string
}

type C struct {
    A
    B
}

c := C{}
// fmt.Println(c.Name)  // Error: ambiguous selector

// Must be explicit
fmt.Println(c.A.Name)
fmt.Println(c.B.Name)
```

---

## 3. Interface Embedding

Interfaces can embed other interfaces too!

### Composing Interfaces

```go
// Small, focused interfaces
type Reader interface {
    Read(p []byte) (n int, err error)
}

type Writer interface {
    Write(p []byte) (n int, err error)
}

type Closer interface {
    Close() error
}

// Composed interfaces (from io package)
type ReadWriter interface {
    Reader
    Writer
}

type ReadCloser interface {
    Reader
    Closer
}

type WriteCloser interface {
    Writer
    Closer
}

type ReadWriteCloser interface {
    Reader
    Writer
    Closer
}
```

### Any Type Implementing ReadWriteCloser

```go
// *os.File implements all three
var rwc io.ReadWriteCloser = os.Stdout

// Can be used anywhere smaller interfaces are needed
var r io.Reader = rwc  // OK
var w io.Writer = rwc  // OK
var c io.Closer = rwc  // OK
```

### Creating Your Own Composed Interface

```go
type Authenticator interface {
    Authenticate(token string) (User, error)
}

type Authorizer interface {
    Authorize(user User, resource string) bool
}

type Logger interface {
    Log(level string, message string)
}

// Composed interface for services
type SecureService interface {
    Authenticator
    Authorizer
    Logger
}
```

---

## 4. The Power of Small Interfaces

### io.Reader is King

```go
// Because io.Reader is ONE method, MANY types implement it:
// - Files
// - Network connections
// - HTTP request/response bodies
// - Compressed streams
// - Encrypted streams
// - Strings
// - Byte buffers
// - And countless more...

// Any function accepting io.Reader works with ALL of these!
func CountBytes(r io.Reader) (int64, error) {
    var count int64
    buf := make([]byte, 1024)
    for {
        n, err := r.Read(buf)
        count += int64(n)
        if err == io.EOF {
            return count, nil
        }
        if err != nil {
            return count, err
        }
    }
}

// Works with everything!
CountBytes(os.Stdin)
CountBytes(strings.NewReader("hello"))
CountBytes(bytes.NewBuffer(data))
```

### Design Principle

> Accept interfaces, return structs

```go
// GOOD: Function accepts interface
func ProcessData(r io.Reader) (*Result, error) {
    // Returns concrete type
    return &Result{...}, nil
}

// BAD: Function requires concrete type
func ProcessData(f *os.File) (*Result, error) {
    // Now can't use with strings, buffers, etc.
}
```

### Interface Segregation

```go
// BAD: Fat interface
type DataStore interface {
    Create(item Item) error
    Read(id string) (Item, error)
    Update(item Item) error
    Delete(id string) error
    List() ([]Item, error)
    Search(query string) ([]Item, error)
    Backup() error
    Restore() error
}

// GOOD: Segregated interfaces
type ItemCreator interface {
    Create(item Item) error
}

type ItemReader interface {
    Read(id string) (Item, error)
}

type ItemUpdater interface {
    Update(item Item) error
}

type ItemDeleter interface {
    Delete(id string) error
}

// Compose what you need
type ItemReadWriter interface {
    ItemReader
    ItemCreator
    ItemUpdater
}

// Functions accept only what they need
func ImportData(creator ItemCreator, items []Item) error {
    for _, item := range items {
        if err := creator.Create(item); err != nil {
            return err
        }
    }
    return nil
}
```

---

## 5. Embedding Interfaces in Structs

You can embed interfaces in structs for powerful patterns:

### Wrapper Pattern

```go
type LoggingReader struct {
    io.Reader  // Embedded interface
    Logger *log.Logger
}

func (r LoggingReader) Read(p []byte) (n int, err error) {
    n, err = r.Reader.Read(p)  // Delegate to embedded
    r.Logger.Printf("Read %d bytes, error: %v", n, err)
    return
}

// Usage
file, _ := os.Open("data.txt")
logged := LoggingReader{
    Reader: file,
    Logger: log.Default(),
}

io.Copy(os.Stdout, logged)  // Logs every read operation
```

### Partial Implementation (Stub)

```go
type ReadWriter interface {
    Read(p []byte) (n int, err error)
    Write(p []byte) (n int, err error)
}

// Only implement Read, stub Write
type ReadOnly struct {
    io.Reader  // Provides Read
}

func (r ReadOnly) Write(p []byte) (n int, err error) {
    return 0, errors.New("write not supported")
}

// ReadOnly satisfies ReadWriter but Write always fails
var rw ReadWriter = ReadOnly{Reader: strings.NewReader("hello")}
```

---

## 6. Real-World Patterns

### Decorator Pattern

```go
// Base interface
type Notifier interface {
    Notify(message string) error
}

// Concrete implementation
type EmailNotifier struct {
    Email string
}

func (n EmailNotifier) Notify(msg string) error {
    fmt.Printf("Sending email to %s: %s\n", n.Email, msg)
    return nil
}

// Decorator: adds logging
type LoggingNotifier struct {
    Notifier  // Embedded
}

func (n LoggingNotifier) Notify(msg string) error {
    log.Printf("Notification: %s", msg)
    return n.Notifier.Notify(msg)  // Delegate
}

// Decorator: adds retry
type RetryNotifier struct {
    Notifier
    MaxRetries int
}

func (n RetryNotifier) Notify(msg string) error {
    var err error
    for i := 0; i < n.MaxRetries; i++ {
        err = n.Notifier.Notify(msg)
        if err == nil {
            return nil
        }
        time.Sleep(time.Second)
    }
    return err
}

// Chain decorators
notifier := RetryNotifier{
    Notifier: LoggingNotifier{
        Notifier: EmailNotifier{Email: "user@example.com"},
    },
    MaxRetries: 3,
}

notifier.Notify("Hello!")  // Retries + Logging + Email
```

### Middleware Pattern

```go
type Handler interface {
    Handle(request Request) Response
}

type HandlerFunc func(Request) Response

func (f HandlerFunc) Handle(r Request) Response {
    return f(r)
}

// Middleware wraps handlers
func WithLogging(h Handler) Handler {
    return HandlerFunc(func(r Request) Response {
        log.Printf("Request: %+v", r)
        resp := h.Handle(r)
        log.Printf("Response: %+v", resp)
        return resp
    })
}

func WithAuth(h Handler) Handler {
    return HandlerFunc(func(r Request) Response {
        if !r.Authenticated {
            return Response{Status: 401}
        }
        return h.Handle(r)
    })
}

// Compose middleware
handler := WithLogging(WithAuth(myHandler))
```

---

## 7. Hands-On Exercises

### Exercise 3.1: Struct Embedding

Create a `SmartPhone` type that embeds:
- `Phone` (with `Call(number string) string`)
- `Camera` (with `TakePhoto() string`)
- `GPS` (with `GetLocation() string`)

Test that all methods are accessible from SmartPhone.

### Exercise 3.2: Interface Composition

Create a data access layer with segregated interfaces:

```go
type Readable interface {
    Get(id string) (interface{}, error)
    List() ([]interface{}, error)
}

type Writable interface {
    Put(id string, item interface{}) error
    Delete(id string) error
}

// Create a ReadWritable composed interface
// Implement MemoryStore that satisfies it
```

### Exercise 3.3: Decorator

Create a caching decorator for any `Fetcher`:

```go
type Fetcher interface {
    Fetch(url string) ([]byte, error)
}

type CachingFetcher struct {
    Fetcher  // Embedded
    cache    map[string][]byte
}

// Implement Fetch that checks cache first
```

---

## Key Takeaways

1. **Go uses composition, not inheritance** - embed types to reuse code
2. **Embedded fields and methods are promoted** - accessible directly
3. **Method "overriding" is shadowing** - outer type can define same method
4. **Interfaces compose too** - combine small interfaces into larger ones
5. **Embedded interfaces in structs enable decorators** - powerful pattern
6. **Small interfaces = maximum reuse** - more types can satisfy them

---

## What's Next?

In Lesson 4, we'll explore type assertions and type switches - how to work with interface values when you need to know the concrete type.

