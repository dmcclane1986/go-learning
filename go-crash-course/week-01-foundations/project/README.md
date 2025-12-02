# Week 1 Project: CLI Calculator with History

## Overview

Build a command-line calculator that supports basic arithmetic operations and maintains a history of calculations. This project brings together all Week 1 concepts:

- **Structs & Methods**: Calculator state and operations
- **Pointers**: Modifying calculator state
- **Packages**: Organized code structure
- **Visibility**: Public API vs internal implementation

## Features

1. **Basic Operations**: Add, subtract, multiply, divide
2. **History**: Track all calculations
3. **Memory Functions**: Store and recall values
4. **Command Interface**: Interactive CLI

## Project Structure

```
project/
├── go.mod
├── main.go              # Entry point & CLI loop
├── calc/
│   ├── calculator.go    # Calculator struct and methods
│   └── operations.go    # Math operations
├── history/
│   └── history.go       # Calculation history tracking
└── README.md
```

## Requirements

### Core Calculator

```go
// calc/calculator.go
type Calculator struct {
    // Your fields here
    // Consider: memory storage, last result, history reference
}

// Required methods:
func New() *Calculator
func (c *Calculator) Add(a, b float64) float64
func (c *Calculator) Subtract(a, b float64) float64
func (c *Calculator) Multiply(a, b float64) float64
func (c *Calculator) Divide(a, b float64) (float64, error)
func (c *Calculator) LastResult() float64
func (c *Calculator) StoreMemory(value float64)
func (c *Calculator) RecallMemory() float64
func (c *Calculator) ClearMemory()
```

### History Tracking

```go
// history/history.go
type Entry struct {
    Expression string    // e.g., "5 + 3"
    Result     float64   // e.g., 8
    Timestamp  time.Time
}

type History struct {
    entries []Entry
}

// Required methods:
func New() *History
func (h *History) Add(expression string, result float64)
func (h *History) GetAll() []Entry
func (h *History) GetLast(n int) []Entry
func (h *History) Clear()
func (h *History) Count() int
```

### CLI Interface

The main program should support these commands:

```
> 5 + 3
= 8

> 10 / 2
= 5

> 10 / 0
Error: division by zero

> history
1. 5 + 3 = 8 (2 mins ago)
2. 10 / 2 = 5 (1 min ago)

> store 42
Stored: 42

> recall
Memory: 42

> clear
History cleared.

> help
Available commands:
  <num> <op> <num>  - Calculate (ops: + - * /)
  history           - Show calculation history
  store <num>       - Store number in memory
  recall            - Recall number from memory
  clear             - Clear history
  quit              - Exit calculator

> quit
Goodbye!
```

## Implementation Guide

### Step 1: Set Up Project Structure

```bash
mkdir calculator && cd calculator
go mod init calculator
mkdir calc history
touch main.go calc/calculator.go calc/operations.go history/history.go
```

### Step 2: Implement Operations (calc/operations.go)

Start simple - just the math functions:

```go
package calc

import "errors"

var ErrDivisionByZero = errors.New("division by zero")

func add(a, b float64) float64 {
    return a + b
}

// Implement subtract, multiply, divide...
// Note: these are unexported (lowercase) - internal to calc package
```

### Step 3: Implement History (history/history.go)

```go
package history

import "time"

type Entry struct {
    Expression string
    Result     float64
    Timestamp  time.Time
}

type History struct {
    entries []Entry
}

func New() *History {
    return &History{
        entries: make([]Entry, 0),
    }
}

// Implement Add, GetAll, GetLast, Clear, Count...
```

### Step 4: Implement Calculator (calc/calculator.go)

```go
package calc

import "calculator/history"

type Calculator struct {
    history    *history.History
    lastResult float64
    memory     float64
}

func New() *Calculator {
    return &Calculator{
        history: history.New(),
    }
}

func (c *Calculator) Add(a, b float64) float64 {
    result := add(a, b)  // Uses unexported function
    c.lastResult = result
    c.history.Add(formatExpression(a, "+", b), result)
    return result
}

// Implement remaining methods...
```

### Step 5: Implement CLI (main.go)

```go
package main

import (
    "bufio"
    "fmt"
    "os"
    "strconv"
    "strings"
    
    "calculator/calc"
)

func main() {
    calculator := calc.New()
    scanner := bufio.NewScanner(os.Stdin)
    
    fmt.Println("Go Calculator - Type 'help' for commands")
    
    for {
        fmt.Print("> ")
        if !scanner.Scan() {
            break
        }
        
        input := strings.TrimSpace(scanner.Text())
        if input == "" {
            continue
        }
        
        // Parse and handle commands...
        // Hint: use strings.Fields() to split input
    }
}
```

## Stretch Goals

If you finish early, try adding:

1. **Chained Operations**: Support `5 + 3 * 2` (consider precedence!)
2. **Percentage**: `100 * 15%` → 15
3. **Square Root**: `sqrt 16` → 4
4. **Export History**: Save to file, load from file
5. **Variables**: `x = 5`, then `x + 3`

## Testing Your Work

### Manual Testing

```bash
go run .
```

Try these scenarios:
- Basic arithmetic with all operators
- Division by zero handling
- History shows correct entries
- Memory store/recall works
- Clear actually clears

### Code Quality

```bash
# Format your code
go fmt ./...

# Check for issues
go vet ./...
```

## Hints

### Parsing Input

```go
parts := strings.Fields("5 + 3")  // ["5", "+", "3"]
a, _ := strconv.ParseFloat(parts[0], 64)
op := parts[1]
b, _ := strconv.ParseFloat(parts[2], 64)
```

### Time Formatting

```go
import "time"

entry.Timestamp.Format("15:04:05")  // "14:30:45"
time.Since(entry.Timestamp)          // "2m30s"
```

### Error Handling

```go
result, err := calculator.Divide(a, b)
if err != nil {
    fmt.Println("Error:", err)
    continue
}
```

## Submission Checklist

- [ ] Project compiles with `go build`
- [ ] All basic operations work correctly
- [ ] Division by zero is handled gracefully
- [ ] History tracks all calculations
- [ ] Memory functions work
- [ ] Code is organized into packages
- [ ] Unexported functions/fields are used appropriately
- [ ] Code is formatted with `go fmt`
- [ ] No warnings from `go vet`

## Learning Outcomes

By completing this project, you've demonstrated:

1. **Project Structure**: Organizing Go code into packages
2. **Encapsulation**: Using visibility to create clean APIs
3. **Structs & Methods**: Modeling state and behavior
4. **Pointers**: When and why to use pointer receivers
5. **Error Handling**: Returning and handling errors
6. **Standard Library**: Using `bufio`, `strconv`, `time`, `strings`

You're ready for Week 2: Interfaces!

