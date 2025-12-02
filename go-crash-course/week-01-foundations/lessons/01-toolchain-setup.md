# Lesson 1: Go Toolchain Setup

## Learning Objectives
- Install Go and verify the installation
- Understand the Go workspace and module system
- Master the essential Go commands
- Set up your development environment

## Prerequisites
- A terminal/command line
- A code editor (VS Code with Go extension recommended)

---

## Installing Go

### Windows
1. Download the MSI installer from [go.dev/dl](https://go.dev/dl/)
2. Run the installer
3. Verify: `go version`

### macOS
```bash
# Using Homebrew (recommended)
brew install go

# Verify installation
go version
```

### Linux
```bash
# Download and extract
wget https://go.dev/dl/go1.21.5.linux-amd64.tar.gz
sudo tar -C /usr/local -xzf go1.21.5.linux-amd64.tar.gz

# Add to PATH (add to ~/.bashrc or ~/.zshrc)
export PATH=$PATH:/usr/local/go/bin

# Verify
go version
```

---

## Understanding Go Modules

### Python vs Go: Dependency Management

| Python | Go |
|--------|-----|
| `requirements.txt` or `pyproject.toml` | `go.mod` |
| `pip install` | `go get` or automatic |
| Virtual environments | Built into module system |
| `import package` | `import "github.com/user/package"` |

### Creating Your First Module

```bash
# Create a project directory
mkdir hello-go
cd hello-go

# Initialize a Go module
go mod init hello-go
```

This creates a `go.mod` file:
```go
module hello-go

go 1.21
```

**Key insight**: Unlike Python where you might have a global `site-packages`, Go modules are self-contained. Dependencies are tracked in `go.mod` and locked in `go.sum`.

---

## Essential Go Commands

### The Big Five

```bash
# 1. go run - Compile and execute (like python script.py)
go run main.go
go run .                    # Run all files in current directory

# 2. go build - Compile to executable
go build                    # Creates executable named after module
go build -o myapp           # Custom output name

# 3. go mod - Module management
go mod init <module-name>   # Create new module
go mod tidy                 # Add missing, remove unused dependencies

# 4. go fmt - Format code (ALWAYS use this!)
go fmt ./...                # Format all files recursively
gofmt -w .                  # Alternative

# 5. go test - Run tests
go test ./...               # Run all tests
go test -v ./...            # Verbose output
```

### Other Useful Commands

```bash
# Get dependencies
go get github.com/some/package

# Show documentation
go doc fmt.Println

# Vet code for common mistakes
go vet ./...

# List dependencies
go list -m all
```

---

## Project Structure Conventions

### Simple Program
```
myproject/
├── go.mod
├── go.sum          # Auto-generated lock file
└── main.go
```

### Larger Project
```
myproject/
├── go.mod
├── go.sum
├── main.go         # Entry point
├── cmd/            # Command-line applications
│   └── myapp/
│       └── main.go
├── internal/       # Private packages (can't be imported externally)
│   └── config/
│       └── config.go
├── pkg/            # Public packages (can be imported)
│   └── utils/
│       └── helpers.go
└── README.md
```

**Python comparison**: Think of Go packages like Python modules, but with stricter visibility rules.

---

## Your First Go Program

Create `main.go`:

```go
package main

import "fmt"

func main() {
    fmt.Println("Hello, Go!")
}
```

### Line-by-Line Breakdown

```go
package main
```
- Every Go file belongs to a package
- `package main` is special: it defines an executable program
- **Python equivalent**: This is like `if __name__ == "__main__"` but at the package level

```go
import "fmt"
```
- Import the `fmt` (format) package for I/O
- Standard library packages use short names
- **Python equivalent**: `import` statement, but always with quotes

```go
func main() {
```
- `func` keyword declares a function
- `main()` is the entry point (like Python's `if __name__ == "__main__":`)
- Curly braces are REQUIRED (no colon like Python)
- Opening brace MUST be on the same line

```go
    fmt.Println("Hello, Go!")
```
- `fmt.Println` is like Python's `print()`
- Note the capital P - we'll learn why in Lesson 5

---

## VS Code Setup (Recommended)

1. Install the official Go extension by the Go team
2. When prompted, install the Go tools (gopls, dlv, etc.)
3. Enable format on save (usually automatic)

### Essential Settings
```json
{
    "go.formatTool": "gofmt",
    "editor.formatOnSave": true,
    "go.lintTool": "golangci-lint",
    "go.lintOnSave": "package"
}
```

---

## Exercises

### Exercise 1.1: Environment Verification
```bash
# Run these commands and verify output
go version
go env GOPATH
go env GOROOT
```

### Exercise 1.2: Create Your First Module
1. Create a new directory `exercises/ex1`
2. Initialize a module: `go mod init ex1`
3. Create `main.go` with a hello world program
4. Run it with `go run .`
5. Build it with `go build`
6. Run the executable directly

### Exercise 1.3: Explore the Toolchain
1. Create a file with poor formatting (wrong indentation, extra spaces)
2. Run `go fmt` on it
3. Observe how Go enforces style consistency

---

## Key Takeaways

1. **Go is opinionated**: One way to format, one way to structure
2. **Modules are self-contained**: No virtual environment needed
3. **Compilation is fast**: Go was designed for quick builds
4. **Tooling is built-in**: Formatting, testing, and vetting included

---

## Common Gotchas for Python Developers

1. **Unused imports are errors**: Go won't compile with unused imports
2. **Unused variables are errors**: Same for variables
3. **Formatting is mandatory**: `go fmt` isn't optional in real projects
4. **No REPL by default**: Go is compiled, not interpreted (try `gore` for a REPL)

---

## Next Lesson
[Syntax Speedrun →](./02-syntax-speedrun.md)
