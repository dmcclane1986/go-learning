# Lesson 1: HTTP Server Fundamentals

## Learning Objectives
- Build HTTP servers with net/http
- Understand handlers and ServeMux
- Configure server timeouts
- Handle requests and responses

---

## 1. Basic Server

```go
package main

import (
    "fmt"
    "net/http"
)

func main() {
    http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
        fmt.Fprintf(w, "Hello, World!")
    })
    
    http.ListenAndServe(":8080", nil)
}
```

## 2. Handler Interface

```go
type Handler interface {
    ServeHTTP(ResponseWriter, *Request)
}

// Any type can be a handler
type MyHandler struct{}

func (h MyHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
    w.Write([]byte("Hello from MyHandler"))
}

// HandlerFunc adapter
type HandlerFunc func(ResponseWriter, *Request)

func (f HandlerFunc) ServeHTTP(w http.ResponseWriter, r *http.Request) {
    f(w, r)
}
```

## 3. ServeMux - Routing

```go
mux := http.NewServeMux()

mux.HandleFunc("/", homeHandler)
mux.HandleFunc("/api/users", usersHandler)
mux.HandleFunc("/api/users/", userHandler)  // Trailing slash catches /api/users/*

http.ListenAndServe(":8080", mux)
```

### Go 1.22+ Patterns

```go
mux := http.NewServeMux()

// Method patterns
mux.HandleFunc("GET /users", listUsers)
mux.HandleFunc("POST /users", createUser)
mux.HandleFunc("GET /users/{id}", getUser)
mux.HandleFunc("DELETE /users/{id}", deleteUser)

// Access path parameters
func getUser(w http.ResponseWriter, r *http.Request) {
    id := r.PathValue("id")
    // ...
}
```

## 4. Request Object

```go
func handler(w http.ResponseWriter, r *http.Request) {
    // Method
    r.Method  // GET, POST, etc.
    
    // URL parts
    r.URL.Path      // /api/users
    r.URL.Query()   // Query parameters
    
    // Headers
    r.Header.Get("Content-Type")
    
    // Body
    body, _ := io.ReadAll(r.Body)
    defer r.Body.Close()
    
    // Context
    ctx := r.Context()
    
    // Form data
    r.ParseForm()
    r.FormValue("name")
}
```

## 5. Response Writer

```go
func handler(w http.ResponseWriter, r *http.Request) {
    // Set headers (before WriteHeader!)
    w.Header().Set("Content-Type", "application/json")
    w.Header().Set("X-Custom", "value")
    
    // Set status code
    w.WriteHeader(http.StatusCreated)  // 201
    
    // Write body
    w.Write([]byte(`{"status":"ok"}`))
}
```

## 6. Server Configuration

```go
server := &http.Server{
    Addr:         ":8080",
    Handler:      mux,
    ReadTimeout:  15 * time.Second,
    WriteTimeout: 15 * time.Second,
    IdleTimeout:  60 * time.Second,
}

// Graceful shutdown
go func() {
    if err := server.ListenAndServe(); err != http.ErrServerClosed {
        log.Fatal(err)
    }
}()

// Wait for interrupt
<-sigCh
ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
defer cancel()
server.Shutdown(ctx)
```

## Key Takeaways

1. **Handler interface** is simple - ServeHTTP method
2. **ServeMux** routes requests to handlers
3. **Go 1.22+** adds method and path patterns
4. **Always set timeouts** on production servers
5. **Use context** for cancellation

