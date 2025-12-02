# Week 2 Exercises: Interfaces

Complete these exercises to solidify your understanding of Go interfaces.

---

## Exercise Set 1: Interface Fundamentals

### 1.1 Multiple Implementations

Create a `Speaker` interface and multiple implementations:

```go
type Speaker interface {
    Speak() string
}

// Implement for:
// - Dog (returns "Woof!")
// - Cat (returns "Meow!")
// - Robot (returns "BEEP BOOP")

// Write a function:
func MakeAllSpeak(speakers []Speaker) []string
```

### 1.2 Compile-Time Verification

Given this interface:
```go
type Formatter interface {
    Format() string
}
```

Add compile-time checks to ensure these types implement it:
- `HTMLFormatter`
- `JSONFormatter`
- `PlainFormatter`

### 1.3 Interface Satisfaction Analysis

Without running the code, determine which types satisfy `io.Writer`:

```go
type A struct{}
func (a A) Write(p []byte) (int, error) { return 0, nil }

type B struct{}
func (b *B) Write(p []byte) (int, error) { return 0, nil }

type C struct{}
func (c C) Write(p []byte) int { return 0 }

type D struct{}
func (d D) Write(data string) (int, error) { return 0, nil }
```

---

## Exercise Set 2: Standard Library Interfaces

### 2.1 Custom Reader

Implement a `PatternReader` that generates a repeating pattern:

```go
type PatternReader struct {
    Pattern []byte
    pos     int
}

// Read should fill p with the pattern, repeating as needed
// Should never return io.EOF (infinite reader)
func (r *PatternReader) Read(p []byte) (n int, err error) {
    // Your implementation
}

// Test:
pr := &PatternReader{Pattern: []byte("ABC")}
buf := make([]byte, 10)
pr.Read(buf)  // Should be "ABCABCABCA"
```

### 2.2 Stringer Implementation

Create a `Temperature` type with a nice string representation:

```go
type Temperature struct {
    Celsius float64
}

// String() should return:
// "25.0°C (77.0°F)" format

// Also implement:
func (t Temperature) Fahrenheit() float64
```

### 2.3 Custom Error

Create an `APIError` type for HTTP API responses:

```go
type APIError struct {
    StatusCode int
    Message    string
    Details    map[string]string
}

// Implement error interface
// Implement Stringer for pretty printing
// Add method: Is(target error) bool for errors.Is support
```

---

## Exercise Set 3: Composition

### 3.1 Struct Embedding

Create a notification system using embedding:

```go
type BaseNotification struct {
    Title     string
    Message   string
    Timestamp time.Time
}

func (b BaseNotification) GetSummary() string {
    // Return "Title: Message"
}

// Create EmailNotification embedding BaseNotification
// Add: To, From string fields
// Add: Send() error method

// Create SMSNotification embedding BaseNotification  
// Add: PhoneNumber string
// Add: Send() error method
```

### 3.2 Interface Embedding

Design a file system interface using composition:

```go
type Reader interface { /* ... */ }
type Writer interface { /* ... */ }
type Seeker interface { /* ... */ }
type Closer interface { /* ... */ }

// Compose:
type ReadSeeker interface { /* ... */ }
type WriteSeeker interface { /* ... */ }
type ReadWriteSeeker interface { /* ... */ }
type ReadWriteSeekCloser interface { /* ... */ }
```

### 3.3 Decorator Pattern

Implement a logging decorator for any `io.Reader`:

```go
type LoggingReader struct {
    // Your fields
}

func NewLoggingReader(r io.Reader, logger io.Writer) *LoggingReader {
    // Your implementation
}

// Read should:
// 1. Read from underlying reader
// 2. Log: "[READ] n bytes"
// 3. Return results
```

---

## Exercise Set 4: Type Assertions

### 4.1 Safe Extraction

Write functions to safely extract values from `interface{}`:

```go
func AsString(v interface{}) (string, bool) {
    // Handle: string, []byte, fmt.Stringer
}

func AsInt(v interface{}) (int, bool) {
    // Handle: int, int64, int32, float64 (truncate)
}

func AsFloat(v interface{}) (float64, bool) {
    // Handle: float64, float32, int, int64
}
```

### 4.2 Type Switch

Implement a function that describes any value:

```go
func Describe(v interface{}) string {
    // Return descriptions like:
    // "string of length 5"
    // "int with value 42"
    // "slice with 3 elements"
    // "map with 2 keys"
    // "struct with 4 fields" (use reflect)
    // "nil"
    // "unknown type: package.TypeName"
}
```

### 4.3 Interface Detection

Write a function that lists which standard interfaces a value implements:

```go
func Implements(v interface{}) []string {
    // Check for: 
    // - fmt.Stringer
    // - error
    // - io.Reader
    // - io.Writer
    // - io.Closer
    // - sort.Interface
    // Return slice of interface names
}
```

---

## Exercise Set 5: Interface Design

### 5.1 Testable Code

Refactor this untestable code:

```go
// BEFORE: Untestable - calls external API directly
func GetWeather(city string) (float64, error) {
    resp, err := http.Get("https://api.weather.com/v1/" + city)
    if err != nil {
        return 0, err
    }
    defer resp.Body.Close()
    
    var data struct {
        Temp float64 `json:"temperature"`
    }
    json.NewDecoder(resp.Body).Decode(&data)
    return data.Temp, nil
}

// AFTER: Create interfaces to make it testable
// Then write a test with a mock
```

### 5.2 Interface Segregation

Break this large interface into smaller, focused ones:

```go
type Database interface {
    // Connection
    Connect(dsn string) error
    Disconnect() error
    Ping() error
    
    // CRUD
    Create(table string, data map[string]interface{}) error
    Read(table string, id int) (map[string]interface{}, error)
    Update(table string, id int, data map[string]interface{}) error
    Delete(table string, id int) error
    
    // Query
    Query(sql string, args ...interface{}) ([]map[string]interface{}, error)
    
    // Transaction
    Begin() error
    Commit() error
    Rollback() error
}
```

### 5.3 Plugin System

Design interfaces for an image processing plugin system:

```go
// Requirements:
// - Plugins can transform images (resize, rotate, filter)
// - Some plugins need initialization (with config)
// - Some plugins can report their capabilities
// - Plugins should be chainable

// Design the interfaces
// Implement at least 2 sample plugins
```

---

## Solutions

<details>
<summary>Click to reveal solutions</summary>

### Solution 1.1

```go
type Speaker interface {
    Speak() string
}

type Dog struct{}
func (d Dog) Speak() string { return "Woof!" }

type Cat struct{}
func (c Cat) Speak() string { return "Meow!" }

type Robot struct{}
func (r Robot) Speak() string { return "BEEP BOOP" }

func MakeAllSpeak(speakers []Speaker) []string {
    result := make([]string, len(speakers))
    for i, s := range speakers {
        result[i] = s.Speak()
    }
    return result
}
```

### Solution 1.2

```go
// Compile-time interface satisfaction checks
var _ Formatter = HTMLFormatter{}
var _ Formatter = (*JSONFormatter)(nil)
var _ Formatter = PlainFormatter{}
```

### Solution 1.3

- A: YES (value receiver, both A and *A satisfy)
- *B: YES (pointer receiver, only *B satisfies, not B)
- B: NO (pointer receiver required)
- C: NO (wrong return type - missing error)
- D: NO (wrong parameter type - string instead of []byte)

### Solution 2.1

```go
func (r *PatternReader) Read(p []byte) (n int, err error) {
    if len(r.Pattern) == 0 {
        return 0, io.EOF
    }
    for n < len(p) {
        p[n] = r.Pattern[r.pos]
        r.pos = (r.pos + 1) % len(r.Pattern)
        n++
    }
    return n, nil
}
```

### Solution 2.2

```go
type Temperature struct {
    Celsius float64
}

func (t Temperature) Fahrenheit() float64 {
    return t.Celsius*9/5 + 32
}

func (t Temperature) String() string {
    return fmt.Sprintf("%.1f°C (%.1f°F)", t.Celsius, t.Fahrenheit())
}
```

### Solution 2.3

```go
type APIError struct {
    StatusCode int
    Message    string
    Details    map[string]string
}

func (e APIError) Error() string {
    return fmt.Sprintf("API error %d: %s", e.StatusCode, e.Message)
}

func (e APIError) String() string {
    s := e.Error()
    if len(e.Details) > 0 {
        s += "\nDetails:"
        for k, v := range e.Details {
            s += fmt.Sprintf("\n  %s: %s", k, v)
        }
    }
    return s
}

func (e APIError) Is(target error) bool {
    if t, ok := target.(APIError); ok {
        return t.StatusCode == e.StatusCode
    }
    return false
}
```

### Solution 4.1

```go
func AsString(v interface{}) (string, bool) {
    switch x := v.(type) {
    case string:
        return x, true
    case []byte:
        return string(x), true
    case fmt.Stringer:
        return x.String(), true
    default:
        return "", false
    }
}

func AsInt(v interface{}) (int, bool) {
    switch x := v.(type) {
    case int:
        return x, true
    case int64:
        return int(x), true
    case int32:
        return int(x), true
    case float64:
        return int(x), true
    default:
        return 0, false
    }
}
```

### Solution 5.1

```go
// Define interface for HTTP client
type HTTPGetter interface {
    Get(url string) (*http.Response, error)
}

// Wrapper for real http.Client
type RealHTTPClient struct{}

func (c RealHTTPClient) Get(url string) (*http.Response, error) {
    return http.Get(url)
}

// Refactored function accepts interface
func GetWeather(client HTTPGetter, city string) (float64, error) {
    resp, err := client.Get("https://api.weather.com/v1/" + city)
    if err != nil {
        return 0, err
    }
    defer resp.Body.Close()
    
    var data struct {
        Temp float64 `json:"temperature"`
    }
    json.NewDecoder(resp.Body).Decode(&data)
    return data.Temp, nil
}

// Mock for testing
type MockHTTPClient struct {
    Response *http.Response
    Err      error
}

func (m MockHTTPClient) Get(url string) (*http.Response, error) {
    return m.Response, m.Err
}

// Test
func TestGetWeather(t *testing.T) {
    body := io.NopCloser(strings.NewReader(`{"temperature": 25.5}`))
    mock := MockHTTPClient{
        Response: &http.Response{Body: body},
    }
    
    temp, err := GetWeather(mock, "London")
    if err != nil || temp != 25.5 {
        t.Errorf("Expected 25.5, got %f", temp)
    }
}
```

</details>

---

## Self-Assessment

After completing these exercises, you should be able to:

- [ ] Define and implement interfaces
- [ ] Use standard library interfaces (Reader, Writer, Stringer, error)
- [ ] Apply struct embedding for code reuse
- [ ] Compose interfaces from smaller interfaces
- [ ] Use type assertions safely
- [ ] Write type switches for polymorphic behavior
- [ ] Design testable code using interfaces
- [ ] Apply interface segregation principle

Ready for the Week 2 project? Let's build a pluggable file processor!

