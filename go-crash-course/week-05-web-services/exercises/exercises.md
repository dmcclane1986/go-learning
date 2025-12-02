# Week 5 Exercises: Building Web Services

## Exercise 5.1: Basic HTTP Server

Create a simple HTTP server that responds to different routes:

```go
package main

import (
    "fmt"
    "net/http"
)

func main() {
    // TODO: Implement handlers for:
    // GET /           -> "Welcome to Go Web Services!"
    // GET /hello      -> "Hello, World!"
    // GET /hello?name=X -> "Hello, X!"
    // GET /time       -> Current server time
    // Any other route -> 404 Not Found

    fmt.Println("Server starting on :8080...")
    // TODO: Start server
}
```

**Test with:**
```bash
curl http://localhost:8080/
curl http://localhost:8080/hello
curl http://localhost:8080/hello?name=David
curl http://localhost:8080/time
curl http://localhost:8080/unknown
```

---

## Exercise 5.2: JSON Request/Response

Build an endpoint that accepts and returns JSON:

```go
package main

import (
    "encoding/json"
    "net/http"
)

type CalculationRequest struct {
    A  float64 `json:"a"`
    B  float64 `json:"b"`
    Op string  `json:"op"` // "add", "sub", "mul", "div"
}

type CalculationResponse struct {
    Result float64 `json:"result"`
    Error  string  `json:"error,omitempty"`
}

func calculateHandler(w http.ResponseWriter, r *http.Request) {
    // TODO: 
    // 1. Only accept POST requests
    // 2. Decode JSON body into CalculationRequest
    // 3. Perform the calculation
    // 4. Return JSON response
    // 5. Handle errors (invalid JSON, division by zero, unknown op)
}

func main() {
    http.HandleFunc("/calculate", calculateHandler)
    http.ListenAndServe(":8080", nil)
}
```

**Test with:**
```bash
curl -X POST http://localhost:8080/calculate \
  -H "Content-Type: application/json" \
  -d '{"a": 10, "b": 5, "op": "add"}'

curl -X POST http://localhost:8080/calculate \
  -H "Content-Type: application/json" \
  -d '{"a": 10, "b": 0, "op": "div"}'
```

---

## Exercise 5.3: Middleware Chain

Implement a middleware chain with logging and timing:

```go
package main

import (
    "log"
    "net/http"
    "time"
)

// Middleware is a function that wraps an http.Handler
type Middleware func(http.Handler) http.Handler

// LoggingMiddleware logs each request
func LoggingMiddleware(next http.Handler) http.Handler {
    // TODO: Return handler that:
    // 1. Logs request method and path
    // 2. Calls next handler
    // 3. Logs response time
}

// RecoveryMiddleware catches panics
func RecoveryMiddleware(next http.Handler) http.Handler {
    // TODO: Return handler that:
    // 1. Uses defer/recover to catch panics
    // 2. Returns 500 Internal Server Error on panic
    // 3. Logs the panic
}

// Chain applies middlewares to a handler
func Chain(h http.Handler, middlewares ...Middleware) http.Handler {
    // TODO: Apply middlewares in order
}

func main() {
    // Handler that might panic
    riskyHandler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
        if r.URL.Query().Get("panic") == "true" {
            panic("intentional panic!")
        }
        w.Write([]byte("OK"))
    })

    // Apply middleware chain
    handler := Chain(riskyHandler, LoggingMiddleware, RecoveryMiddleware)

    http.Handle("/", handler)
    log.Println("Server starting on :8080")
    http.ListenAndServe(":8080", nil)
}
```

**Test with:**
```bash
curl http://localhost:8080/
curl http://localhost:8080/?panic=true
```

---

## Exercise 5.4: RESTful Resource

Create a complete REST API for a simple resource:

```go
package main

import (
    "encoding/json"
    "net/http"
    "sync"
)

type Book struct {
    ID     string `json:"id"`
    Title  string `json:"title"`
    Author string `json:"author"`
    Year   int    `json:"year"`
}

type BookStore struct {
    mu    sync.RWMutex
    books map[string]Book
}

func NewBookStore() *BookStore {
    return &BookStore{
        books: make(map[string]Book),
    }
}

// TODO: Implement these methods:
// GET    /books      -> List all books
// GET    /books/{id} -> Get one book
// POST   /books      -> Create book
// PUT    /books/{id} -> Update book
// DELETE /books/{id} -> Delete book

func main() {
    store := NewBookStore()
    
    // Seed some data
    store.books["1"] = Book{ID: "1", Title: "The Go Programming Language", Author: "Donovan & Kernighan", Year: 2015}
    store.books["2"] = Book{ID: "2", Title: "Concurrency in Go", Author: "Katherine Cox-Buday", Year: 2017}
    
    // TODO: Set up routes
    
    http.ListenAndServe(":8080", nil)
}
```

**Test with:**
```bash
# List all
curl http://localhost:8080/books

# Get one
curl http://localhost:8080/books/1

# Create
curl -X POST http://localhost:8080/books \
  -H "Content-Type: application/json" \
  -d '{"id":"3","title":"Learning Go","author":"Jon Bodner","year":2021}'

# Update
curl -X PUT http://localhost:8080/books/3 \
  -H "Content-Type: application/json" \
  -d '{"title":"Learning Go, 2nd Edition","year":2024}'

# Delete
curl -X DELETE http://localhost:8080/books/3
```

---

## Exercise 5.5: HTTP Client

Build a client that fetches data from an external API:

```go
package main

import (
    "context"
    "encoding/json"
    "fmt"
    "net/http"
    "time"
)

type GitHubUser struct {
    Login     string `json:"login"`
    Name      string `json:"name"`
    Company   string `json:"company"`
    Followers int    `json:"followers"`
    Following int    `json:"following"`
    PublicRepos int  `json:"public_repos"`
}

func FetchGitHubUser(ctx context.Context, username string) (*GitHubUser, error) {
    // TODO:
    // 1. Create request with context
    // 2. Set User-Agent header (required by GitHub)
    // 3. Make request with http.Client (with timeout)
    // 4. Check status code
    // 5. Decode JSON response
}

func main() {
    ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
    defer cancel()
    
    users := []string{"torvalds", "golang", "robpike"}
    
    for _, username := range users {
        user, err := FetchGitHubUser(ctx, username)
        if err != nil {
            fmt.Printf("Error fetching %s: %v\n", username, err)
            continue
        }
        
        fmt.Printf("%s (%s)\n", user.Login, user.Name)
        fmt.Printf("  Followers: %d, Following: %d\n", user.Followers, user.Following)
        fmt.Printf("  Public Repos: %d\n\n", user.PublicRepos)
    }
}
```

---

## Exercise 5.6: Request Validation

Implement input validation for API requests:

```go
package main

import (
    "encoding/json"
    "net/http"
    "regexp"
    "strings"
)

type UserRegistration struct {
    Username string `json:"username"`
    Email    string `json:"email"`
    Password string `json:"password"`
    Age      int    `json:"age"`
}

type ValidationError struct {
    Field   string `json:"field"`
    Message string `json:"message"`
}

func (u *UserRegistration) Validate() []ValidationError {
    var errors []ValidationError
    
    // TODO: Implement validation rules:
    // - username: required, 3-20 chars, alphanumeric only
    // - email: required, valid email format
    // - password: required, min 8 chars, at least one digit
    // - age: required, 13-120
    
    return errors
}

func registerHandler(w http.ResponseWriter, r *http.Request) {
    var reg UserRegistration
    
    if err := json.NewDecoder(r.Body).Decode(&reg); err != nil {
        http.Error(w, "Invalid JSON", http.StatusBadRequest)
        return
    }
    
    if errors := reg.Validate(); len(errors) > 0 {
        w.Header().Set("Content-Type", "application/json")
        w.WriteHeader(http.StatusBadRequest)
        json.NewEncoder(w).Encode(map[string]interface{}{
            "errors": errors,
        })
        return
    }
    
    // Success
    w.WriteHeader(http.StatusCreated)
    json.NewEncoder(w).Encode(map[string]string{
        "message": "User registered successfully",
    })
}

func main() {
    http.HandleFunc("/register", registerHandler)
    http.ListenAndServe(":8080", nil)
}
```

---

## Solutions

<details>
<summary>Click to reveal Exercise 5.1 Solution</summary>

```go
func main() {
    http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
        if r.URL.Path != "/" {
            http.NotFound(w, r)
            return
        }
        fmt.Fprint(w, "Welcome to Go Web Services!")
    })

    http.HandleFunc("/hello", func(w http.ResponseWriter, r *http.Request) {
        name := r.URL.Query().Get("name")
        if name == "" {
            name = "World"
        }
        fmt.Fprintf(w, "Hello, %s!", name)
    })

    http.HandleFunc("/time", func(w http.ResponseWriter, r *http.Request) {
        fmt.Fprint(w, time.Now().Format(time.RFC3339))
    })

    log.Fatal(http.ListenAndServe(":8080", nil))
}
```
</details>

<details>
<summary>Click to reveal Exercise 5.3 Solution</summary>

```go
func LoggingMiddleware(next http.Handler) http.Handler {
    return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
        start := time.Now()
        log.Printf("Started %s %s", r.Method, r.URL.Path)
        next.ServeHTTP(w, r)
        log.Printf("Completed in %v", time.Since(start))
    })
}

func RecoveryMiddleware(next http.Handler) http.Handler {
    return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
        defer func() {
            if err := recover(); err != nil {
                log.Printf("Panic recovered: %v", err)
                http.Error(w, "Internal Server Error", http.StatusInternalServerError)
            }
        }()
        next.ServeHTTP(w, r)
    })
}

func Chain(h http.Handler, middlewares ...Middleware) http.Handler {
    for i := len(middlewares) - 1; i >= 0; i-- {
        h = middlewares[i](h)
    }
    return h
}
```
</details>

<details>
<summary>Click to reveal Exercise 5.5 Solution</summary>

```go
func FetchGitHubUser(ctx context.Context, username string) (*GitHubUser, error) {
    url := fmt.Sprintf("https://api.github.com/users/%s", username)
    
    req, err := http.NewRequestWithContext(ctx, "GET", url, nil)
    if err != nil {
        return nil, fmt.Errorf("creating request: %w", err)
    }
    req.Header.Set("User-Agent", "Go-HTTP-Client")
    
    client := &http.Client{Timeout: 10 * time.Second}
    resp, err := client.Do(req)
    if err != nil {
        return nil, fmt.Errorf("making request: %w", err)
    }
    defer resp.Body.Close()
    
    if resp.StatusCode != http.StatusOK {
        return nil, fmt.Errorf("unexpected status: %d", resp.StatusCode)
    }
    
    var user GitHubUser
    if err := json.NewDecoder(resp.Body).Decode(&user); err != nil {
        return nil, fmt.Errorf("decoding response: %w", err)
    }
    
    return &user, nil
}
```
</details>

