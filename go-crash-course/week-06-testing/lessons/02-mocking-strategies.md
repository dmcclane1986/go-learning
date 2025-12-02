# Lesson 2: Mocking Strategies in Go

## Learning Objectives
- Understand why Go's interfaces make mocking easy
- Create mock implementations for testing
- Use dependency injection effectively
- Know when to use real vs mock dependencies

---

## The Go Approach to Mocking

In Python, you might use `unittest.mock` or `pytest-mock` to patch functions. Go takes a different approach:

**Python Way**:
```python
from unittest.mock import patch

@patch('mymodule.external_api')
def test_something(mock_api):
    mock_api.return_value = {"data": "test"}
    # ...
```

**Go Way**: Design for testability using interfaces

```go
// Define what you need as an interface
type DataFetcher interface {
    Fetch(url string) ([]byte, error)
}

// Production implementation
type HTTPFetcher struct{}
func (h *HTTPFetcher) Fetch(url string) ([]byte, error) {
    // Real HTTP call
}

// Test implementation
type MockFetcher struct {
    Data []byte
    Err  error
}
func (m *MockFetcher) Fetch(url string) ([]byte, error) {
    return m.Data, m.Err
}
```

---

## Interface-Based Design

### Before: Hard to Test

```go
type UserService struct{}

func (s *UserService) GetUser(id string) (*User, error) {
    // Directly calls database
    db := sql.Open("postgres", connectionString)
    row := db.QueryRow("SELECT * FROM users WHERE id = $1", id)
    // ...
}
```

### After: Easy to Test

```go
// Define the interface
type UserRepository interface {
    FindByID(id string) (*User, error)
}

// Service depends on interface, not implementation
type UserService struct {
    repo UserRepository
}

func NewUserService(repo UserRepository) *UserService {
    return &UserService{repo: repo}
}

func (s *UserService) GetUser(id string) (*User, error) {
    return s.repo.FindByID(id)
}
```

---

## Creating Mock Implementations

### Simple Manual Mock

```go
type MockUserRepository struct {
    users map[string]*User
    err   error
}

func (m *MockUserRepository) FindByID(id string) (*User, error) {
    if m.err != nil {
        return nil, m.err
    }
    user, ok := m.users[id]
    if !ok {
        return nil, ErrNotFound
    }
    return user, nil
}
```

### Using the Mock in Tests

```go
func TestUserService_GetUser(t *testing.T) {
    // Setup mock
    mockRepo := &MockUserRepository{
        users: map[string]*User{
            "123": {ID: "123", Name: "Alice"},
        },
    }
    
    service := NewUserService(mockRepo)
    
    t.Run("existing user", func(t *testing.T) {
        user, err := service.GetUser("123")
        if err != nil {
            t.Fatalf("unexpected error: %v", err)
        }
        if user.Name != "Alice" {
            t.Errorf("name = %s; want Alice", user.Name)
        }
    })
    
    t.Run("non-existent user", func(t *testing.T) {
        _, err := service.GetUser("999")
        if err != ErrNotFound {
            t.Errorf("error = %v; want ErrNotFound", err)
        }
    })
}
```

---

## Recording Mock (Spy Pattern)

Sometimes you need to verify that methods were called correctly:

```go
type SpyEmailSender struct {
    SentEmails []Email
}

type Email struct {
    To      string
    Subject string
    Body    string
}

func (s *SpyEmailSender) Send(to, subject, body string) error {
    s.SentEmails = append(s.SentEmails, Email{
        To:      to,
        Subject: subject,
        Body:    body,
    })
    return nil
}

// In tests
func TestNotificationService(t *testing.T) {
    spy := &SpyEmailSender{}
    service := NewNotificationService(spy)
    
    service.NotifyUser("user@example.com", "Welcome!")
    
    // Verify the email was sent
    if len(spy.SentEmails) != 1 {
        t.Fatalf("expected 1 email, got %d", len(spy.SentEmails))
    }
    
    email := spy.SentEmails[0]
    if email.To != "user@example.com" {
        t.Errorf("to = %s; want user@example.com", email.To)
    }
}
```

---

## Configurable Mock Behavior

```go
type MockHTTPClient struct {
    DoFunc func(req *http.Request) (*http.Response, error)
}

func (m *MockHTTPClient) Do(req *http.Request) (*http.Response, error) {
    return m.DoFunc(req)
}

// In tests
func TestAPIClient(t *testing.T) {
    t.Run("successful response", func(t *testing.T) {
        mock := &MockHTTPClient{
            DoFunc: func(req *http.Request) (*http.Response, error) {
                return &http.Response{
                    StatusCode: 200,
                    Body:       io.NopCloser(strings.NewReader(`{"status":"ok"}`)),
                }, nil
            },
        }
        
        client := NewAPIClient(mock)
        // Test with success response...
    })
    
    t.Run("server error", func(t *testing.T) {
        mock := &MockHTTPClient{
            DoFunc: func(req *http.Request) (*http.Response, error) {
                return &http.Response{
                    StatusCode: 500,
                    Body:       io.NopCloser(strings.NewReader(`{"error":"internal"}`)),
                }, nil
            },
        }
        
        client := NewAPIClient(mock)
        // Test error handling...
    })
    
    t.Run("network error", func(t *testing.T) {
        mock := &MockHTTPClient{
            DoFunc: func(req *http.Request) (*http.Response, error) {
                return nil, errors.New("connection refused")
            },
        }
        
        client := NewAPIClient(mock)
        // Test network error handling...
    })
}
```

---

## Interface Segregation for Testing

Keep interfaces small and focused:

```go
// Bad: Large interface
type DataStore interface {
    Get(key string) ([]byte, error)
    Set(key string, value []byte) error
    Delete(key string) error
    List(prefix string) ([]string, error)
    Watch(key string) (<-chan Event, error)
    Transaction(func(Tx) error) error
}

// Good: Small, focused interfaces
type Reader interface {
    Get(key string) ([]byte, error)
}

type Writer interface {
    Set(key string, value []byte) error
}

type Deleter interface {
    Delete(key string) error
}

// Combine as needed
type ReadWriter interface {
    Reader
    Writer
}
```

Now you can mock only what each test needs:

```go
// Function only needs to read
func ProcessData(r Reader) error {
    data, err := r.Get("config")
    // ...
}

// Simple mock for Reader
type MockReader struct {
    data map[string][]byte
}

func (m *MockReader) Get(key string) ([]byte, error) {
    return m.data[key], nil
}
```

---

## When NOT to Mock

### 1. Pure Functions
No need to mock:
```go
func Add(a, b int) int {
    return a + b
}
```

### 2. Value Objects
```go
type Money struct {
    Amount   int64
    Currency string
}

func (m Money) Add(other Money) (Money, error) {
    if m.Currency != other.Currency {
        return Money{}, ErrCurrencyMismatch
    }
    return Money{Amount: m.Amount + other.Amount, Currency: m.Currency}, nil
}
```

### 3. In-Memory Data Structures
Use real implementations when they're fast and deterministic:
```go
func TestCache(t *testing.T) {
    cache := NewInMemoryCache() // Real implementation, not mock
    cache.Set("key", "value")
    // ...
}
```

---

## Integration Tests vs Unit Tests

```
Unit Tests (with mocks):
├── Fast
├── Isolated
├── Test one unit at a time
└── Mock external dependencies

Integration Tests (without mocks):
├── Slower
├── Test real interactions
├── Catch integration bugs
└── Use real databases (in containers)
```

### Example: Both Approaches

```go
// Unit test with mock
func TestUserService_CreateUser(t *testing.T) {
    mockRepo := &MockUserRepository{}
    service := NewUserService(mockRepo)
    
    user, err := service.Create("alice@example.com")
    // ...
}

// Integration test with real database
func TestUserService_Integration(t *testing.T) {
    if testing.Short() {
        t.Skip("skipping integration test")
    }
    
    db := setupTestDatabase(t)
    repo := NewPostgresUserRepository(db)
    service := NewUserService(repo)
    
    user, err := service.Create("alice@example.com")
    // ...
}
```

Run unit tests quickly:
```bash
go test -short ./...
```

Run all tests including integration:
```bash
go test ./...
```

---

## Exercises

### Exercise 2.1: Create a Mock

Given this interface:
```go
type WeatherService interface {
    GetTemperature(city string) (float64, error)
    GetForecast(city string, days int) ([]Forecast, error)
}
```

Create a mock implementation that:
1. Returns configurable temperatures
2. Can simulate errors
3. Records which cities were queried

### Exercise 2.2: Refactor for Testability

This code is hard to test:
```go
func SendReport() error {
    data := fetchDataFromAPI()
    report := generateReport(data)
    return sendEmail("admin@example.com", report)
}
```

Refactor it to use interfaces and dependency injection.

### Exercise 2.3: Spy Mock

Create a spy mock for:
```go
type Logger interface {
    Info(msg string)
    Error(msg string, err error)
}
```

Test that a service logs correctly on success and failure.

---

## Key Takeaways

1. **Design with interfaces**: Accept interfaces, return structs
2. **Keep interfaces small**: Easier to mock and understand
3. **Manual mocks are fine**: You don't always need a mocking library
4. **Use spies for verification**: When you need to check call details
5. **Know when to skip mocking**: Pure functions, value objects, fast in-memory operations

---

## Next Lesson
[Benchmarking →](./03-benchmarking.md)

