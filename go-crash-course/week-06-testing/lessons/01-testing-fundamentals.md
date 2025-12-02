# Lesson 1: Testing Fundamentals in Go

## Learning Objectives
- Write unit tests using the `testing` package
- Use table-driven tests for comprehensive coverage
- Understand test file conventions and organization
- Run tests with various options

## Prerequisites
- Completed Weeks 1-5
- Understanding of functions and packages

---

## Why Go Testing is Different (And Better)

Coming from Python, you might be used to pytest or unittest. Go's testing approach is:

| Python | Go |
|--------|-----|
| Multiple frameworks (pytest, unittest, nose) | Single built-in `testing` package |
| Test discovery by naming | Test discovery by naming (`_test.go`) |
| `assert` statements | Explicit `t.Error()` or `t.Fatal()` |
| Fixtures and mocks via libraries | Interfaces make mocking trivial |

**Key Philosophy**: Go's testing is intentionally simple. No magic, no complex assertions library by default.

---

## Your First Test

### The Code to Test

```go
// math.go
package math

func Add(a, b int) int {
    return a + b
}

func Divide(a, b int) (int, error) {
    if b == 0 {
        return 0, errors.New("division by zero")
    }
    return a / b, nil
}
```

### The Test File

```go
// math_test.go
package math

import "testing"

func TestAdd(t *testing.T) {
    result := Add(2, 3)
    expected := 5
    
    if result != expected {
        t.Errorf("Add(2, 3) = %d; want %d", result, expected)
    }
}
```

### Key Conventions

1. **Test files**: End with `_test.go`
2. **Test functions**: Start with `Test` and take `*testing.T`
3. **Same package**: Tests can access unexported functions
4. **Location**: Tests live next to the code they test

---

## Running Tests

```bash
# Run all tests in current directory
go test

# Run with verbose output
go test -v

# Run all tests in module
go test ./...

# Run specific test
go test -run TestAdd

# Run tests matching pattern
go test -run "TestAdd|TestDivide"

# Show coverage
go test -cover

# Generate coverage report
go test -coverprofile=coverage.out
go tool cover -html=coverage.out
```

---

## Table-Driven Tests

The idiomatic Go way to test multiple cases:

```go
func TestAdd(t *testing.T) {
    tests := []struct {
        name     string
        a, b     int
        expected int
    }{
        {"positive numbers", 2, 3, 5},
        {"negative numbers", -2, -3, -5},
        {"mixed signs", -2, 3, 1},
        {"zeros", 0, 0, 0},
        {"large numbers", 1000000, 2000000, 3000000},
    }

    for _, tt := range tests {
        t.Run(tt.name, func(t *testing.T) {
            result := Add(tt.a, tt.b)
            if result != tt.expected {
                t.Errorf("Add(%d, %d) = %d; want %d", 
                    tt.a, tt.b, result, tt.expected)
            }
        })
    }
}
```

### Why Table-Driven?

1. **Easy to add cases**: Just add a row to the slice
2. **Clear structure**: Each case is self-documenting
3. **Subtests**: `t.Run()` creates named subtests
4. **Parallel-ready**: Each subtest can run in parallel

---

## Testing Errors

```go
func TestDivide(t *testing.T) {
    tests := []struct {
        name      string
        a, b      int
        expected  int
        expectErr bool
    }{
        {"normal division", 10, 2, 5, false},
        {"division by zero", 10, 0, 0, true},
        {"negative result", -10, 2, -5, false},
    }

    for _, tt := range tests {
        t.Run(tt.name, func(t *testing.T) {
            result, err := Divide(tt.a, tt.b)
            
            // Check error expectation
            if tt.expectErr {
                if err == nil {
                    t.Error("expected error, got nil")
                }
                return
            }
            
            if err != nil {
                t.Errorf("unexpected error: %v", err)
                return
            }
            
            if result != tt.expected {
                t.Errorf("Divide(%d, %d) = %d; want %d",
                    tt.a, tt.b, result, tt.expected)
            }
        })
    }
}
```

---

## t.Error vs t.Fatal

```go
func TestExample(t *testing.T) {
    // t.Error - continues test execution
    if condition1 {
        t.Error("condition1 failed")
    }
    
    // This still runs even if condition1 failed
    if condition2 {
        t.Error("condition2 failed")
    }
    
    // t.Fatal - stops test immediately
    if criticalCondition {
        t.Fatal("critical failure, cannot continue")
    }
    
    // This never runs if criticalCondition is true
    doMoreChecks(t)
}
```

**Rule of thumb**:
- Use `t.Error` when you can continue testing
- Use `t.Fatal` when further tests are meaningless

---

## Test Helpers

```go
// Helper function for common assertions
func assertEqual(t *testing.T, got, want int) {
    t.Helper() // Marks this as a helper - errors show caller's line
    if got != want {
        t.Errorf("got %d; want %d", got, want)
    }
}

func TestWithHelper(t *testing.T) {
    assertEqual(t, Add(2, 3), 5)  // Error points here, not inside helper
    assertEqual(t, Add(0, 0), 0)
}
```

---

## Setup and Teardown

### Per-Test Setup

```go
func TestDatabase(t *testing.T) {
    // Setup
    db := setupTestDB(t)
    defer db.Close() // Teardown
    
    // Test code...
}
```

### Package-Level Setup

```go
func TestMain(m *testing.M) {
    // Setup before all tests
    setup()
    
    // Run tests
    code := m.Run()
    
    // Teardown after all tests
    teardown()
    
    os.Exit(code)
}
```

---

## Parallel Tests

```go
func TestParallel(t *testing.T) {
    tests := []struct {
        name string
        // ...
    }{
        {"test1", /* ... */},
        {"test2", /* ... */},
    }

    for _, tt := range tests {
        tt := tt // Capture range variable!
        t.Run(tt.name, func(t *testing.T) {
            t.Parallel() // Mark as parallel
            // Test code...
        })
    }
}
```

**Important**: The `tt := tt` line is crucial! Without it, all goroutines reference the same variable.

---

## Testing HTTP Handlers

```go
import (
    "net/http"
    "net/http/httptest"
    "testing"
)

func TestHealthHandler(t *testing.T) {
    // Create request
    req := httptest.NewRequest("GET", "/health", nil)
    
    // Create response recorder
    rr := httptest.NewRecorder()
    
    // Call handler
    HealthHandler(rr, req)
    
    // Check status code
    if rr.Code != http.StatusOK {
        t.Errorf("status = %d; want %d", rr.Code, http.StatusOK)
    }
    
    // Check body
    expected := `{"status": "ok"}`
    if rr.Body.String() != expected {
        t.Errorf("body = %s; want %s", rr.Body.String(), expected)
    }
}
```

---

## Testing with httptest.Server

```go
func TestAPIClient(t *testing.T) {
    // Create test server
    server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
        w.Header().Set("Content-Type", "application/json")
        w.Write([]byte(`{"id": 1, "name": "test"}`))
    }))
    defer server.Close()
    
    // Use server.URL in your client
    client := NewAPIClient(server.URL)
    result, err := client.GetUser(1)
    
    if err != nil {
        t.Fatalf("unexpected error: %v", err)
    }
    if result.Name != "test" {
        t.Errorf("name = %s; want test", result.Name)
    }
}
```

---

## Exercises

### Exercise 1.1: Basic Tests
Write tests for these functions:

```go
func Abs(n int) int {
    if n < 0 {
        return -n
    }
    return n
}

func Max(a, b int) int {
    if a > b {
        return a
    }
    return b
}
```

### Exercise 1.2: Table-Driven Tests
Convert Exercise 1.1 to table-driven tests with at least 5 cases each.

### Exercise 1.3: Error Testing
Write tests for a function that returns an error:

```go
func ParsePositive(s string) (int, error)
```

Test both success and error cases.

---

## Key Takeaways

1. **Naming**: `_test.go` files, `TestXxx` functions
2. **Table-driven**: Idiomatic and easy to extend
3. **t.Run()**: Creates subtests for better organization
4. **t.Helper()**: Improves error messages
5. **httptest**: Built-in HTTP testing support

---

## Next Lesson
[Mocking Strategies →](./02-mocking-strategies.md)

