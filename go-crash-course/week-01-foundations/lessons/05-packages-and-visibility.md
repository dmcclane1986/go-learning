# Lesson 5: Packages & Visibility

## Learning Objectives
By the end of this lesson, you will:
- Organize code into packages effectively
- Understand Go's visibility rules (exported vs unexported)
- Create and use multi-package projects
- Work with the standard library
- Manage dependencies with Go modules

---

## 1. Package Basics

### Python Comparison

```python
# Python: __init__.py makes a directory a package
# Visibility: _ prefix convention (not enforced)
```

```go
// Go: Every file declares its package
// Visibility: Capitalization enforced by compiler
```

### Package Declaration

Every Go file starts with a package declaration:

```go
// In file: myproject/main.go
package main  // Special package - creates executable

// In file: myproject/utils/helpers.go
package utils  // Library package

// In file: myproject/utils/strings.go
package utils  // Same package - can be multiple files
```

### Rules

1. **One package per directory** (all `.go` files in a dir must have same package)
2. **Package name = directory name** (convention, not enforced)
3. **`package main`** creates an executable (must have `func main()`)

---

## 2. Visibility: The Capitalization Rule

This is Go's most distinctive feature for encapsulation:

### The Rule

| First Letter | Visibility | Python Equivalent |
|--------------|------------|-------------------|
| Uppercase | Exported (public) | Public |
| Lowercase | Unexported (private) | `_private` |

```go
package mypackage

// Exported - accessible from other packages
var PublicVar = "anyone can see me"
type PublicStruct struct { ... }
func PublicFunction() { ... }

// Unexported - only accessible within mypackage
var privateVar = "internal only"
type privateStruct struct { ... }
func privateFunction() { ... }
```

### It Applies to Everything

```go
type User struct {
    ID       int    // Exported field
    Name     string // Exported field
    password string // Unexported - not visible outside package!
}

// From another package:
u := mypackage.User{
    ID:   1,
    Name: "Alice",
    // password: "secret",  // ERROR: cannot refer to unexported field
}
```

### Why This Matters

```go
// package database

type DB struct {
    conn     *sql.DB  // unexported - users can't mess with connection
    maxConns int      // unexported - internal config
}

// Only these are accessible from outside:
func New(dsn string) (*DB, error) { ... }
func (db *DB) Query(q string) ([]Row, error) { ... }
func (db *DB) Close() error { ... }
```

---

## 3. Creating a Multi-Package Project

### Project Structure

```
myproject/
├── go.mod
├── main.go           # package main
├── internal/         # Private to this module
│   └── config/
│       └── config.go # package config
├── pkg/              # Public packages (optional convention)
│   └── utils/
│       └── utils.go  # package utils
└── models/
    └── user.go       # package models
```

### Example Implementation

**go.mod**:
```
module myproject

go 1.21
```

**models/user.go**:
```go
package models

import "time"

type User struct {
    ID        int
    Email     string
    CreatedAt time.Time
    password  string  // unexported
}

func NewUser(email, password string) *User {
    return &User{
        Email:     email,
        password:  hashPassword(password),
        CreatedAt: time.Now(),
    }
}

// unexported helper
func hashPassword(p string) string {
    // ... hashing logic
    return p
}

// Exported method
func (u *User) CheckPassword(password string) bool {
    return u.password == hashPassword(password)
}
```

**internal/config/config.go**:
```go
package config

type Config struct {
    DatabaseURL string
    Port        int
}

func Load() (*Config, error) {
    // Load from env, file, etc.
    return &Config{
        DatabaseURL: "postgres://...",
        Port:        8080,
    }, nil
}
```

**main.go**:
```go
package main

import (
    "fmt"
    
    "myproject/internal/config"
    "myproject/models"
)

func main() {
    cfg, _ := config.Load()
    fmt.Printf("Starting on port %d\n", cfg.Port)
    
    user := models.NewUser("alice@example.com", "secret123")
    fmt.Println(user.Email)
    // fmt.Println(user.password)  // ERROR: unexported
}
```

---

## 4. The `internal` Directory

The `internal` directory is **special** in Go:

```
myproject/
├── internal/
│   └── secret/
│       └── secret.go  # Can ONLY be imported by myproject
```

- Code in `internal/` can only be imported by code in the parent tree
- This is **enforced by the compiler**, not just convention
- Use it for implementation details you don't want to expose

```go
// From myproject/main.go
import "myproject/internal/secret"  // OK

// From another-project/main.go
import "myproject/internal/secret"  // ERROR: use of internal package
```

---

## 5. Import Paths and Aliases

### Import Syntax

```go
import (
    // Standard library
    "fmt"
    "net/http"
    
    // External packages (fetched via go get)
    "github.com/gin-gonic/gin"
    
    // Local packages (your module)
    "myproject/models"
    "myproject/internal/config"
)
```

### Import Aliases

```go
import (
    // Alias to avoid conflicts
    stdhttp "net/http"
    customhttp "myproject/http"
    
    // Blank import - run init() only
    _ "github.com/lib/pq"  // PostgreSQL driver
    
    // Dot import - import into current namespace (avoid!)
    . "fmt"  // Now can use Println instead of fmt.Println
)
```

### Import Side Effects

Some packages need to be imported just for their `init()` function:

```go
import (
    "database/sql"
    _ "github.com/lib/pq"  // Registers PostgreSQL driver
)

// Now sql.Open("postgres", ...) works
```

---

## 6. The `init()` Function

Special function that runs automatically when package is imported:

```go
package config

var settings map[string]string

func init() {
    // Runs once when package is first imported
    settings = make(map[string]string)
    loadFromEnvironment()
}

func init() {
    // You can have multiple init() functions!
    // They run in order of declaration
    validateSettings()
}
```

### Execution Order

1. Imported packages' `init()` functions (recursively)
2. Package-level variable declarations
3. `init()` functions in the current package
4. `main()` (for main package)

```
main imports A, B
A imports C
B imports C

Execution order:
1. C.init()
2. A.init()
3. B.init()
4. main.init()
5. main.main()
```

---

## 7. Working with the Standard Library

Go's standard library is **excellent**. Learn it well.

### Essential Packages

```go
import (
    "fmt"      // Formatted I/O (Printf, Sprintf, etc.)
    "strings"  // String manipulation
    "strconv"  // String conversions (Atoi, Itoa, etc.)
    "os"       // Operating system functions
    "io"       // I/O primitives
    "bufio"    // Buffered I/O
    "time"     // Time and duration
    "errors"   // Error handling
    "log"      // Logging
    "encoding/json"  // JSON encoding/decoding
    "net/http" // HTTP client and server
    "path/filepath"  // File path manipulation
    "sync"     // Synchronization primitives
    "context"  // Cancellation and deadlines
)
```

### Exploring Documentation

```bash
# Terminal
go doc fmt
go doc fmt.Printf
go doc -all strings

# Or visit pkg.go.dev
```

---

## 8. Dependency Management

### Adding Dependencies

```bash
# Add a dependency
go get github.com/gin-gonic/gin

# Add a specific version
go get github.com/gin-gonic/gin@v1.9.1

# Update dependencies
go get -u ./...

# Clean up go.mod
go mod tidy
```

### go.mod File

```
module myproject

go 1.21

require (
    github.com/gin-gonic/gin v1.9.1
    github.com/lib/pq v1.10.9
)

require (
    // indirect dependencies (automatically managed)
    github.com/bytedance/sonic v1.9.1 // indirect
    ...
)
```

### go.sum File

- Contains cryptographic hashes of dependencies
- Ensures reproducible builds
- **Commit this file** to version control

### Vendor Directory (Optional)

```bash
# Copy all dependencies into vendor/
go mod vendor

# Now builds use vendor/ instead of module cache
go build -mod=vendor
```

---

## 9. Package Design Best Practices

### 1. Name Packages for What They Provide

```go
// Good
package user      // Provides user functionality
package http      // Provides HTTP functionality
package json      // Provides JSON functionality

// Bad
package utils     // Too vague
package helpers   // What does it help with?
package common    // Common to what?
```

### 2. Avoid Package Name Stutter

```go
// Bad - stutters when used
package http
type HTTPClient struct{}  // http.HTTPClient

// Good
package http
type Client struct{}      // http.Client
```

### 3. Keep Package APIs Small

```go
// Unexport implementation details
type server struct { ... }  // unexported

// Export only what users need
func NewServer(addr string) *Server { ... }  // exported
```

### 4. Document Exported Identifiers

```go
// Package user provides user management functionality.
package user

// User represents a registered user in the system.
type User struct {
    // ID is the unique identifier for the user.
    ID int
    // Email is the user's email address.
    Email string
}

// New creates a new User with the given email.
// It returns an error if the email is invalid.
func New(email string) (*User, error) {
    ...
}
```

---

## 10. Hands-On Exercises

### Exercise 5.1: Multi-Package Calculator

Create a project structure:
```
calculator/
├── go.mod
├── main.go
├── calc/
│   └── operations.go    # Add, Subtract, Multiply, Divide
└── internal/
    └── validate/
        └── validate.go  # Input validation
```

Requirements:
- `calc` package exports functions for math operations
- `internal/validate` checks for invalid inputs (division by zero, etc.)
- `main.go` uses both packages

### Exercise 5.2: Package Documentation

1. Add proper doc comments to all exported types and functions in Exercise 5.1
2. Generate docs with `go doc -all ./calc`
3. View in browser with `godoc -http=:6060` (install with `go install golang.org/x/tools/cmd/godoc@latest`)

### Exercise 5.3: Using External Packages

1. Create a new project
2. Add the `github.com/fatih/color` package
3. Write a program that prints colored output
4. Examine go.mod and go.sum

---

## Key Takeaways

1. **Capitalization = visibility** - enforced by compiler
2. **One package per directory** - all files share the namespace
3. **`internal/` is truly private** - compiler enforces it
4. **Standard library is comprehensive** - learn it before reaching for external packages
5. **`go mod tidy`** keeps dependencies clean
6. **Package names should be clear** - avoid util/common/misc
7. **Document exported identifiers** - it's the Go way

---

## What's Next?

You now have all the foundations! In the Week 1 Project, you'll build a multi-file CLI calculator that puts all these concepts together: structs, methods, packages, and proper Go project structure.

