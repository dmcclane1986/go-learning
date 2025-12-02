# Lesson 2: Standard Library Interfaces

## Learning Objectives
By the end of this lesson, you will:
- Master the core `io.Reader` and `io.Writer` interfaces
- Implement `fmt.Stringer` for custom string representation
- Understand and implement the `error` interface
- Chain readers and writers for powerful I/O pipelines

---

## 1. The io.Reader Interface

This is the most important interface in Go. Everything that can be read implements it.

### Definition

```go
type Reader interface {
    Read(p []byte) (n int, err error)
}
```

- `p`: Buffer to read INTO (caller provides)
- `n`: Number of bytes actually read
- `err`: `nil` on success, `io.EOF` at end, or another error

### Types That Implement Reader

```go
*os.File          // Files
*bytes.Buffer     // In-memory buffer
*bytes.Reader     // Read-only byte slice
*strings.Reader   // Read-only string
http.Response.Body // HTTP response bodies
net.Conn          // Network connections
*gzip.Reader      // Compressed data
*bufio.Reader     // Buffered reading
```

### Using Readers

```go
// Reading from a file
file, err := os.Open("data.txt")
if err != nil {
    log.Fatal(err)
}
defer file.Close()

buf := make([]byte, 1024)
for {
    n, err := file.Read(buf)
    if err == io.EOF {
        break  // End of file
    }
    if err != nil {
        log.Fatal(err)
    }
    fmt.Printf("Read %d bytes: %s\n", n, buf[:n])
}
```

### Helper Functions

```go
// Read all at once
data, err := io.ReadAll(reader)

// Read into existing slice (may not fill it)
n, err := io.ReadFull(reader, buf)

// Copy from reader to writer
n, err := io.Copy(writer, reader)
```

### Implementing Reader

```go
// Custom reader that generates infinite zeros
type ZeroReader struct{}

func (z ZeroReader) Read(p []byte) (n int, err error) {
    for i := range p {
        p[i] = 0
    }
    return len(p), nil  // Never returns EOF
}

// Usage
zr := ZeroReader{}
buf := make([]byte, 10)
zr.Read(buf)  // buf is now [0 0 0 0 0 0 0 0 0 0]
```

---

## 2. The io.Writer Interface

The counterpart to Reader - everything writable implements it.

### Definition

```go
type Writer interface {
    Write(p []byte) (n int, err error)
}
```

- `p`: Data to write
- `n`: Number of bytes written
- `err`: `nil` on success, error otherwise

### Types That Implement Writer

```go
*os.File           // Files
*bytes.Buffer      // In-memory buffer
os.Stdout          // Standard output
os.Stderr          // Standard error
http.ResponseWriter // HTTP responses
net.Conn           // Network connections
*gzip.Writer       // Compressed output
*bufio.Writer      // Buffered writing
```

### Using Writers

```go
// Write to a file
file, err := os.Create("output.txt")
if err != nil {
    log.Fatal(err)
}
defer file.Close()

message := []byte("Hello, World!\n")
n, err := file.Write(message)
if err != nil {
    log.Fatal(err)
}
fmt.Printf("Wrote %d bytes\n", n)

// Using fmt with writers
fmt.Fprintf(file, "Number: %d\n", 42)
fmt.Fprintln(file, "Another line")
```

### Implementing Writer

```go
// Writer that counts bytes written
type CountingWriter struct {
    Writer io.Writer
    Count  int64
}

func (cw *CountingWriter) Write(p []byte) (n int, err error) {
    n, err = cw.Writer.Write(p)
    cw.Count += int64(n)
    return
}

// Usage
cw := &CountingWriter{Writer: os.Stdout}
fmt.Fprintln(cw, "Hello!")
fmt.Fprintln(cw, "World!")
fmt.Printf("Total bytes written: %d\n", cw.Count)
```

---

## 3. Composing Readers and Writers

One of Go's most powerful patterns: chaining I/O.

### io.Copy

```go
// Copy from any Reader to any Writer
func Copy(dst Writer, src Reader) (written int64, err error)

// Example: Copy file
src, _ := os.Open("source.txt")
dst, _ := os.Create("dest.txt")
defer src.Close()
defer dst.Close()

io.Copy(dst, src)  // That's it!
```

### io.TeeReader

Read from one source, write to another simultaneously:

```go
// Read from file, also write to stdout
file, _ := os.Open("data.txt")
tee := io.TeeReader(file, os.Stdout)

// Reading from tee reads from file AND writes to stdout
data, _ := io.ReadAll(tee)  // File contents printed to screen
```

### io.Pipe

Connect readers and writers:

```go
pr, pw := io.Pipe()

// Write in one goroutine
go func() {
    defer pw.Close()
    fmt.Fprintln(pw, "Hello through pipe!")
}()

// Read in another
data, _ := io.ReadAll(pr)
fmt.Println(string(data))  // "Hello through pipe!"
```

### io.MultiReader / io.MultiWriter

```go
// Combine multiple readers into one
r1 := strings.NewReader("Hello ")
r2 := strings.NewReader("World!")
combined := io.MultiReader(r1, r2)
data, _ := io.ReadAll(combined)  // "Hello World!"

// Write to multiple destinations at once
file, _ := os.Create("log.txt")
multi := io.MultiWriter(os.Stdout, file)
fmt.Fprintln(multi, "This goes to screen AND file")
```

---

## 4. The fmt.Stringer Interface

Controls how your types appear when printed.

### Definition

```go
type Stringer interface {
    String() string
}
```

### Without Stringer

```go
type Person struct {
    Name string
    Age  int
}

p := Person{"Alice", 30}
fmt.Println(p)  // {Alice 30} - not very pretty
```

### With Stringer

```go
func (p Person) String() string {
    return fmt.Sprintf("%s (age %d)", p.Name, p.Age)
}

p := Person{"Alice", 30}
fmt.Println(p)  // Alice (age 30) - much better!
```

### Common Patterns

```go
// Enum-like types
type Status int

const (
    Pending Status = iota
    Active
    Completed
)

func (s Status) String() string {
    switch s {
    case Pending:
        return "Pending"
    case Active:
        return "Active"
    case Completed:
        return "Completed"
    default:
        return fmt.Sprintf("Unknown(%d)", s)
    }
}

fmt.Println(Active)  // "Active" instead of "1"
```

### GoStringer for Debug Output

```go
type GoStringer interface {
    GoString() string
}

func (p Person) GoString() string {
    return fmt.Sprintf("Person{Name: %q, Age: %d}", p.Name, p.Age)
}

fmt.Printf("%#v\n", p)  // Person{Name: "Alice", Age: 30}
```

---

## 5. The error Interface

The most frequently used interface in Go.

### Definition

```go
type error interface {
    Error() string
}
```

That's it! Any type with an `Error() string` method is an error.

### Creating Errors

```go
// Simple string error
err := errors.New("something went wrong")

// Formatted error
err := fmt.Errorf("failed to process item %d: %v", id, underlying)

// Custom error type
type ValidationError struct {
    Field   string
    Message string
}

func (e ValidationError) Error() string {
    return fmt.Sprintf("validation failed on %s: %s", e.Field, e.Message)
}
```

### Checking Errors

```go
// Basic check
if err != nil {
    return err
}

// Type assertion for custom errors
if ve, ok := err.(ValidationError); ok {
    fmt.Printf("Invalid field: %s\n", ve.Field)
}

// errors.Is - check error identity (Go 1.13+)
if errors.Is(err, os.ErrNotExist) {
    fmt.Println("File not found")
}

// errors.As - extract specific error type (Go 1.13+)
var pathErr *os.PathError
if errors.As(err, &pathErr) {
    fmt.Printf("Path error on: %s\n", pathErr.Path)
}
```

### Error Wrapping (Go 1.13+)

```go
// Wrap an error with context
original := errors.New("database connection failed")
wrapped := fmt.Errorf("user lookup failed: %w", original)

// Unwrap to get original
errors.Is(wrapped, original)  // true
errors.Unwrap(wrapped)        // returns original
```

### Sentinel Errors

```go
// Package-level errors for comparison
var (
    ErrNotFound     = errors.New("not found")
    ErrUnauthorized = errors.New("unauthorized")
    ErrTimeout      = errors.New("operation timed out")
)

func GetUser(id int) (*User, error) {
    // ...
    return nil, ErrNotFound
}

// Caller can check specific errors
user, err := GetUser(123)
if errors.Is(err, ErrNotFound) {
    // Handle not found case
}
```

---

## 6. Other Important Interfaces

### io.Closer

```go
type Closer interface {
    Close() error
}

// Always close resources!
file, err := os.Open("data.txt")
if err != nil {
    return err
}
defer file.Close()  // Ensures Close is called
```

### io.Seeker

```go
type Seeker interface {
    Seek(offset int64, whence int) (int64, error)
}

// Seek constants
io.SeekStart   // Relative to start
io.SeekCurrent // Relative to current position
io.SeekEnd     // Relative to end

file.Seek(0, io.SeekStart)  // Go to beginning
file.Seek(-10, io.SeekEnd)  // Go to 10 bytes before end
```

### sort.Interface

```go
type Interface interface {
    Len() int
    Less(i, j int) bool
    Swap(i, j int)
}

// Example: Sort people by age
type ByAge []Person

func (a ByAge) Len() int           { return len(a) }
func (a ByAge) Less(i, j int) bool { return a[i].Age < a[j].Age }
func (a ByAge) Swap(i, j int)      { a[i], a[j] = a[j], a[i] }

people := []Person{{"Bob", 30}, {"Alice", 25}, {"Charlie", 35}}
sort.Sort(ByAge(people))
// [{Alice 25} {Bob 30} {Charlie 35}]
```

---

## 7. Real-World Pattern: Flexible Functions

```go
// BAD: Only works with files
func ProcessFile(filename string) error {
    file, err := os.Open(filename)
    if err != nil {
        return err
    }
    defer file.Close()
    // process...
}

// GOOD: Works with anything readable
func Process(r io.Reader) error {
    data, err := io.ReadAll(r)
    if err != nil {
        return err
    }
    // process...
}

// Now can be used with:
Process(os.Stdin)                           // Standard input
Process(strings.NewReader("test data"))    // String
Process(bytes.NewBuffer(data))             // Byte buffer

file, _ := os.Open("data.txt")
Process(file)                               // File

resp, _ := http.Get("https://example.com")
Process(resp.Body)                          // HTTP response
```

---

## 8. Hands-On Exercises

### Exercise 2.1: Custom Reader

Create a `RepeatReader` that returns the same byte repeatedly:

```go
type RepeatReader struct {
    Byte  byte
    Count int  // How many times to repeat (0 = infinite)
    read  int  // Internal counter
}

func (r *RepeatReader) Read(p []byte) (n int, err error) {
    // Fill p with r.Byte
    // Return io.EOF when Count is reached (if Count > 0)
}
```

### Exercise 2.2: Logging Writer

Create a writer that prefixes each line with a timestamp:

```go
type LogWriter struct {
    Writer io.Writer
}

func (lw *LogWriter) Write(p []byte) (n int, err error) {
    // Prefix each line with timestamp
    // Example: "2024-01-15 10:30:45 | Original message"
}
```

### Exercise 2.3: Custom Error

Create a `HTTPError` type that includes status code and body:

```go
type HTTPError struct {
    StatusCode int
    Status     string
    Body       string
}

func (e HTTPError) Error() string {
    // Return formatted error message
}

// Make it work with errors.Is for common status codes
var ErrNotFound = HTTPError{StatusCode: 404}
var ErrServerError = HTTPError{StatusCode: 500}
```

### Exercise 2.4: Stringer for Complex Type

```go
type Duration struct {
    Hours   int
    Minutes int
    Seconds int
}

// Implement String() to return:
// "2h 30m 45s" or "45s" (omit zero values)
```

---

## Key Takeaways

1. **io.Reader and io.Writer are foundational** - most I/O uses them
2. **Small interfaces compose** - `ReadWriteCloser` combines three
3. **fmt.Stringer controls printing** - implement `String()` for pretty output
4. **error is just an interface** - create custom errors easily
5. **Accept interfaces for flexibility** - `io.Reader` over `*os.File`
6. **Composition over inheritance** - chain readers/writers for pipelines

---

## What's Next?

In Lesson 3, we'll explore composition over inheritance - how Go achieves code reuse through embedding instead of class hierarchies.

