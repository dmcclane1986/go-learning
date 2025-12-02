# Lesson 1: Production Error Handling Patterns

## Learning Objectives
- Master Go's error handling philosophy
- Implement error wrapping and context
- Create custom error types
- Build error handling patterns for production

---

## Go's Error Philosophy

Go treats errors as values, not exceptions. This leads to:

1. **Explicit error handling**: Every error must be handled
2. **Clear control flow**: No hidden exception paths
3. **Composable errors**: Errors can be wrapped with context

### Python vs Go Error Handling

```python
# Python - exceptions
try:
    result = risky_operation()
except SomeError as e:
    handle_error(e)
```

```go
// Go - explicit error returns
result, err := riskyOperation()
if err != nil {
    return fmt.Errorf("operation failed: %w", err)
}
```

---

## Error Wrapping (Go 1.13+)

### Adding Context

```go
// Bad: loses original error context
if err != nil {
    return errors.New("database error")
}

// Good: wraps with context
if err != nil {
    return fmt.Errorf("failed to get user %d: %w", userID, err)
}
```

### Error Chain

```go
// Original error
err := sql.ErrNoRows

// Wrapped once
err = fmt.Errorf("user not found: %w", err)

// Wrapped again
err = fmt.Errorf("GetUser failed: %w", err)

// Error message: "GetUser failed: user not found: sql: no rows in result set"
```

### Unwrapping Errors

```go
// Check if error is specific type
if errors.Is(err, sql.ErrNoRows) {
    return nil, ErrNotFound
}

// Get underlying error
var pathErr *os.PathError
if errors.As(err, &pathErr) {
    fmt.Println("Path:", pathErr.Path)
}
```

---

## Sentinel Errors

Predefined errors for known conditions:

```go
package domain

import "errors"

// Sentinel errors - use for expected conditions
var (
    ErrNotFound     = errors.New("not found")
    ErrUnauthorized = errors.New("unauthorized")
    ErrForbidden    = errors.New("forbidden")
    ErrConflict     = errors.New("conflict")
    ErrInvalidInput = errors.New("invalid input")
)

// Usage
func (s *UserService) GetUser(id int) (*User, error) {
    user, err := s.repo.FindByID(id)
    if errors.Is(err, sql.ErrNoRows) {
        return nil, ErrNotFound
    }
    if err != nil {
        return nil, fmt.Errorf("finding user: %w", err)
    }
    return user, nil
}

// Checking
user, err := svc.GetUser(123)
if errors.Is(err, domain.ErrNotFound) {
    // Handle not found specifically
}
```

---

## Custom Error Types

For errors that carry additional information:

```go
// ValidationError contains field-level validation errors
type ValidationError struct {
    Field   string
    Message string
}

func (e ValidationError) Error() string {
    return fmt.Sprintf("validation error on %s: %s", e.Field, e.Message)
}

// MultiError collects multiple errors
type MultiError struct {
    Errors []error
}

func (e MultiError) Error() string {
    if len(e.Errors) == 1 {
        return e.Errors[0].Error()
    }
    return fmt.Sprintf("%d errors occurred", len(e.Errors))
}

func (e MultiError) Unwrap() []error {
    return e.Errors
}

// APIError for HTTP responses
type APIError struct {
    Code       int    `json:"code"`
    Message    string `json:"message"`
    Details    string `json:"details,omitempty"`
    RequestID  string `json:"request_id,omitempty"`
    underlying error
}

func (e *APIError) Error() string {
    return fmt.Sprintf("[%d] %s", e.Code, e.Message)
}

func (e *APIError) Unwrap() error {
    return e.underlying
}

// Constructor with wrapping
func NewAPIError(code int, message string, err error) *APIError {
    return &APIError{
        Code:       code,
        Message:    message,
        underlying: err,
    }
}
```

---

## Error Handling in HTTP Handlers

```go
// errors.go
type httpError struct {
    code    int
    message string
    err     error
}

func (e *httpError) Error() string {
    if e.err != nil {
        return fmt.Sprintf("%s: %v", e.message, e.err)
    }
    return e.message
}

func BadRequest(message string, err error) error {
    return &httpError{code: 400, message: message, err: err}
}

func NotFound(message string) error {
    return &httpError{code: 404, message: message}
}

func InternalError(err error) error {
    return &httpError{code: 500, message: "internal server error", err: err}
}

// Handler wrapper
type HandlerFunc func(w http.ResponseWriter, r *http.Request) error

func (fn HandlerFunc) ServeHTTP(w http.ResponseWriter, r *http.Request) {
    err := fn(w, r)
    if err == nil {
        return
    }
    
    // Log the full error
    log.Printf("Error: %v", err)
    
    // Determine response
    var httpErr *httpError
    if errors.As(err, &httpErr) {
        respondError(w, httpErr.code, httpErr.message)
    } else {
        respondError(w, 500, "internal server error")
    }
}

// Clean handler code
func GetUser(w http.ResponseWriter, r *http.Request) error {
    id, err := parseID(r)
    if err != nil {
        return BadRequest("invalid user ID", err)
    }
    
    user, err := userService.GetByID(r.Context(), id)
    if errors.Is(err, domain.ErrNotFound) {
        return NotFound("user not found")
    }
    if err != nil {
        return InternalError(err)
    }
    
    return respondJSON(w, http.StatusOK, user)
}
```

---

## Structured Error Context

```go
type ErrorContext struct {
    Operation string
    UserID    int
    RequestID string
    Err       error
}

func (e *ErrorContext) Error() string {
    return fmt.Sprintf("%s failed (user=%d, request=%s): %v",
        e.Operation, e.UserID, e.RequestID, e.Err)
}

func (e *ErrorContext) Unwrap() error {
    return e.Err
}

// Usage
func (s *Service) ProcessOrder(ctx context.Context, userID int, order Order) error {
    requestID := middleware.GetRequestID(ctx)
    
    err := s.validateOrder(order)
    if err != nil {
        return &ErrorContext{
            Operation: "validate_order",
            UserID:    userID,
            RequestID: requestID,
            Err:       err,
        }
    }
    
    // Continue processing...
}
```

---

## Don't Panic

Panic should be reserved for truly unrecoverable situations:

```go
// Acceptable panic - programmer error, impossible state
func MustCompile(pattern string) *regexp.Regexp {
    re, err := regexp.Compile(pattern)
    if err != nil {
        panic(fmt.Sprintf("invalid regex pattern: %s", pattern))
    }
    return re
}

// Don't panic for operational errors
// BAD:
func GetUser(id int) *User {
    user, err := db.FindUser(id)
    if err != nil {
        panic(err) // Don't do this!
    }
    return user
}

// GOOD:
func GetUser(id int) (*User, error) {
    user, err := db.FindUser(id)
    if err != nil {
        return nil, fmt.Errorf("getting user %d: %w", id, err)
    }
    return user, nil
}
```

### Recovery Middleware

```go
func RecoveryMiddleware(next http.Handler) http.Handler {
    return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
        defer func() {
            if err := recover(); err != nil {
                // Log stack trace
                log.Printf("PANIC: %v\n%s", err, debug.Stack())
                
                // Return 500
                http.Error(w, "Internal Server Error", http.StatusInternalServerError)
            }
        }()
        
        next.ServeHTTP(w, r)
    })
}
```

---

## Error Handling Patterns

### Fail Fast

```go
func ProcessFile(path string) error {
    file, err := os.Open(path)
    if err != nil {
        return fmt.Errorf("opening file: %w", err)
    }
    defer file.Close()
    
    data, err := io.ReadAll(file)
    if err != nil {
        return fmt.Errorf("reading file: %w", err)
    }
    
    result, err := process(data)
    if err != nil {
        return fmt.Errorf("processing: %w", err)
    }
    
    // Success
    return nil
}
```

### Collect All Errors

```go
func ValidateUser(u User) error {
    var errs []error
    
    if u.Name == "" {
        errs = append(errs, ValidationError{Field: "name", Message: "required"})
    }
    if !isValidEmail(u.Email) {
        errs = append(errs, ValidationError{Field: "email", Message: "invalid format"})
    }
    if u.Age < 0 {
        errs = append(errs, ValidationError{Field: "age", Message: "must be positive"})
    }
    
    if len(errs) > 0 {
        return errors.Join(errs...) // Go 1.20+
    }
    return nil
}
```

### Default Values on Error

```go
func GetConfigValue(key string) string {
    value, err := configStore.Get(key)
    if err != nil {
        log.Printf("Config key %s not found, using default", key)
        return defaultValues[key]
    }
    return value
}
```

---

## Exercises

### Exercise 1.1: Custom Error Type

Create an error type for database operations:

```go
type DBError struct {
    Op     string // Operation (select, insert, update, delete)
    Table  string
    Err    error
}

// Implement Error() and Unwrap()
// Add helper constructors
```

### Exercise 1.2: Error Handler Middleware

Create middleware that:
1. Catches panics and returns 500
2. Converts custom errors to appropriate HTTP status codes
3. Logs errors with request context

### Exercise 1.3: Validation Framework

Build a validation framework that:
1. Collects all validation errors
2. Returns structured error responses
3. Supports custom validators

---

## Key Takeaways

1. **Wrap errors**: Add context with `fmt.Errorf("...: %w", err)`
2. **Check with errors.Is/As**: Don't compare errors directly
3. **Define sentinel errors**: For expected error conditions
4. **Custom types for context**: When errors need extra data
5. **Don't panic**: Reserve for programmer errors only

---

## Next Lesson
[Structured Logging →](./02-logging.md)

