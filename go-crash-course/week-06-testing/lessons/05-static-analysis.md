# Lesson 5: Static Analysis & Linting

## Learning Objectives
- Use `go vet` to catch common mistakes
- Configure and run `golangci-lint`
- Understand common linting rules
- Set up pre-commit hooks

---

## Static Analysis in Go

Go has excellent built-in and third-party tools for catching bugs before runtime:

| Tool | Purpose |
|------|---------|
| `go vet` | Built-in, catches common mistakes |
| `staticcheck` | Advanced static analysis |
| `golangci-lint` | Meta-linter running 50+ linters |
| `errcheck` | Finds unchecked errors |
| `gosec` | Security-focused analysis |

---

## go vet

Built into Go, catches suspicious constructs:

```bash
# Run on package
go vet ./...

# Run on specific files
go vet main.go
```

### What go vet Catches

```go
// Printf format mistakes
fmt.Printf("name: %d", name)  // %d with string

// Unreachable code
func example() int {
    return 1
    fmt.Println("never runs")  // unreachable
}

// Bad struct tags
type User struct {
    Name string `json:name`  // Missing quotes
}

// Copying locks
var mu sync.Mutex
mu2 := mu  // Copying a lock!

// Suspicious shifts
x := 1 << 64  // Shift too large
```

---

## staticcheck

More advanced analysis than `go vet`:

```bash
# Install
go install honnef.co/go/tools/cmd/staticcheck@latest

# Run
staticcheck ./...
```

### What staticcheck Catches

```go
// Inefficient string conversion
s := string(i)  // If i is int, this doesn't work as expected

// Redundant nil check
if err != nil {
    return err
}
return nil  // Could just: return err

// Deprecated functions
ioutil.ReadAll(r)  // Use io.ReadAll instead

// Empty branch
if condition {
    // Nothing here
}

// Inefficient regex compilation in loop
for _, s := range strings {
    re := regexp.MustCompile(pattern)  // Compile once outside loop!
    re.MatchString(s)
}
```

---

## golangci-lint

The meta-linter that runs many linters at once:

### Installation

```bash
# Binary install (recommended)
curl -sSfL https://raw.githubusercontent.com/golangci/golangci-lint/master/install.sh | sh -s -- -b $(go env GOPATH)/bin

# Or with go install
go install github.com/golangci/golangci-lint/cmd/golangci-lint@latest
```

### Running

```bash
# Run all enabled linters
golangci-lint run

# Run on specific directory
golangci-lint run ./internal/...

# Run specific linters
golangci-lint run --enable=gosec,errcheck

# Show all available linters
golangci-lint linters
```

---

## Configuration: .golangci.yml

```yaml
# .golangci.yml
run:
  timeout: 5m
  tests: true

linters:
  enable:
    - errcheck      # Check error handling
    - gosimple      # Simplification suggestions
    - govet         # Go vet checks
    - ineffassign   # Ineffective assignments
    - staticcheck   # Staticcheck rules
    - unused        # Unused code
    - gosec         # Security issues
    - gocyclo       # Cyclomatic complexity
    - gofmt         # Format checking
    - misspell      # Spelling mistakes
    - unconvert     # Unnecessary type conversions

linters-settings:
  gocyclo:
    min-complexity: 15
  
  errcheck:
    check-type-assertions: true
    check-blank: true

  govet:
    check-shadowing: true

issues:
  exclude-rules:
    # Exclude some linters from tests
    - path: _test\.go
      linters:
        - errcheck
        - gosec

  # Maximum issues count per linter
  max-issues-per-linter: 50
  max-same-issues: 10
```

---

## Common Linting Issues and Fixes

### 1. Unchecked Errors (errcheck)

```go
// Bad
file.Close()
json.Unmarshal(data, &obj)

// Good
if err := file.Close(); err != nil {
    log.Printf("failed to close file: %v", err)
}

if err := json.Unmarshal(data, &obj); err != nil {
    return fmt.Errorf("unmarshal: %w", err)
}
```

### 2. Shadow Variables (govet)

```go
// Bad: err is shadowed
func process() error {
    err := step1()
    if err != nil {
        return err
    }
    
    // This creates a NEW err variable!
    result, err := step2()
    if err != nil {
        return err
    }
    // Original err is lost
}

// Good: Explicit about reuse
func process() error {
    var err error
    
    err = step1()
    if err != nil {
        return err
    }
    
    var result string
    result, err = step2()  // Reuses err
    // ...
}
```

### 3. Ineffective Assignments (ineffassign)

```go
// Bad
func example() int {
    x := 1
    x = 2  // First assignment is ineffective
    return x
}

// Good
func example() int {
    x := 2
    return x
}
```

### 4. Security Issues (gosec)

```go
// Bad: SQL injection
query := "SELECT * FROM users WHERE name = '" + name + "'"
db.Query(query)

// Good: Parameterized query
db.Query("SELECT * FROM users WHERE name = $1", name)

// Bad: Hardcoded credentials
password := "secret123"

// Good: Use environment variables
password := os.Getenv("DB_PASSWORD")
```

### 5. Cyclomatic Complexity (gocyclo)

```go
// Bad: Too complex (many branches)
func process(x int) string {
    if x < 0 {
        if x < -10 {
            return "very negative"
        }
        return "negative"
    } else if x == 0 {
        return "zero"
    } else if x < 10 {
        return "small"
    } else if x < 100 {
        return "medium"
    } else {
        return "large"
    }
}

// Good: Use switch or early returns
func process(x int) string {
    switch {
    case x < -10:
        return "very negative"
    case x < 0:
        return "negative"
    case x == 0:
        return "zero"
    case x < 10:
        return "small"
    case x < 100:
        return "medium"
    default:
        return "large"
    }
}
```

---

## Pre-commit Hooks

### Using pre-commit framework

```yaml
# .pre-commit-config.yaml
repos:
  - repo: https://github.com/golangci/golangci-lint
    rev: v1.55.2
    hooks:
      - id: golangci-lint

  - repo: local
    hooks:
      - id: go-test
        name: go test
        entry: go test ./...
        language: system
        pass_filenames: false
```

### Simple Git Hook

```bash
# .git/hooks/pre-commit
#!/bin/sh

echo "Running linters..."
golangci-lint run
if [ $? -ne 0 ]; then
    echo "Linting failed. Please fix issues before committing."
    exit 1
fi

echo "Running tests..."
go test ./...
if [ $? -ne 0 ]; then
    echo "Tests failed. Please fix before committing."
    exit 1
fi

echo "All checks passed!"
```

---

## CI Integration

### GitHub Actions

```yaml
# .github/workflows/lint.yml
name: Lint

on: [push, pull_request]

jobs:
  golangci:
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@v4
      
      - uses: actions/setup-go@v5
        with:
          go-version: '1.21'
      
      - name: golangci-lint
        uses: golangci/golangci-lint-action@v3
        with:
          version: latest
```

---

## VS Code Integration

```json
// settings.json
{
    "go.lintTool": "golangci-lint",
    "go.lintFlags": ["--fast"],
    "go.lintOnSave": "package",
    "[go]": {
        "editor.formatOnSave": true,
        "editor.codeActionsOnSave": {
            "source.organizeImports": true
        }
    }
}
```

---

## Exercises

### Exercise 5.1: Fix Linting Issues

Run `golangci-lint` on this code and fix all issues:

```go
package main

import (
    "fmt"
    "os"
)

func main() {
    f, _ := os.Open("file.txt")
    data := make([]byte, 100)
    f.Read(data)
    f.Close()
    fmt.Println(string(data))
}
```

### Exercise 5.2: Configure golangci-lint

Create a `.golangci.yml` that:
1. Enables `gosec`, `errcheck`, `gocyclo`
2. Sets max cyclomatic complexity to 10
3. Excludes test files from `errcheck`

### Exercise 5.3: Add Pre-commit Hook

Set up a pre-commit hook that:
1. Runs `go fmt`
2. Runs `golangci-lint`
3. Runs tests with race detector

---

## Key Takeaways

1. **Always use go vet**: It's built-in and fast
2. **golangci-lint is comprehensive**: One tool, many linters
3. **Configure for your project**: Not all rules apply everywhere
4. **Automate**: Pre-commit hooks and CI prevent regressions
5. **Fix issues early**: Static analysis catches bugs before tests do

---

## Week 6 Complete!

You now have a solid foundation in:
- Writing comprehensive tests
- Creating mocks and using dependency injection
- Benchmarking code changes
- Profiling CPU and memory usage
- Using static analysis tools

---

## Next Week
[Week 7: Data Persistence & Databases →](../week-07-databases/lessons/01-database-sql.md)

