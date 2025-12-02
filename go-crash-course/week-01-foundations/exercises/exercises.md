# Week 1 Exercises

Complete these exercises to reinforce the concepts from each lesson. Solutions are provided at the end, but try to solve them yourself first!

---

## Exercise Set 1: Toolchain & Setup

### 1.1 Environment Check
Create a program that prints:
- Your Go version
- Your operating system and architecture
- Your GOPATH

### 1.2 Module Practice
1. Create a new directory called `hello-module`
2. Initialize it as a Go module
3. Create a `main.go` that prints "Hello from my module!"
4. Build it into an executable
5. Run the executable directly

---

## Exercise Set 2: Syntax Fundamentals

### 2.1 Variable Declaration Styles
Write a program that declares variables using ALL different methods:
- `var` with explicit type
- `var` with type inference
- Short declaration `:=`
- Multiple variable declaration block
- Multiple assignment on one line

Print all variables to verify they work.

### 2.2 Control Flow Practice
Write a program that:
1. Uses a `for` loop to print numbers 1-10
2. Uses a range loop to iterate over `[]string{"apple", "banana", "cherry"}`
3. Uses a switch to categorize a number as "negative", "zero", or "positive"
4. Uses an if-with-initialization to check if a map lookup succeeds

### 2.3 FizzBuzz Go Edition
Write FizzBuzz (1 to 100) that:
- Uses a switch statement (not if-else)
- Stores results in a slice
- Returns the slice from a function

---

## Exercise Set 3: Pointers

### 3.1 Pointer Basics
```go
// Fill in the blanks to make this work:
func main() {
    x := 10
    // Create a pointer to x
    p := ___
    
    // Double x through the pointer
    ___ = ___ * 2
    
    fmt.Println(x) // Should print 20
}
```

### 3.2 Swap Function
Write a `swap` function that swaps two integers using pointers:
```go
func swap(a, b *int) {
    // Your code here
}

// Usage:
x, y := 5, 10
swap(&x, &y)
// x should be 10, y should be 5
```

### 3.3 Safe Pointer Access
Write a function `safeString` that:
- Takes a `*string` parameter
- Returns the string value if not nil
- Returns `"<nil>"` if the pointer is nil

### 3.4 Pointer Puzzle
What will this print? Explain why.
```go
func main() {
    nums := []int{1, 2, 3}
    var pointers []*int
    
    for _, n := range nums {
        pointers = append(pointers, &n)
    }
    
    for _, p := range pointers {
        fmt.Print(*p, " ")
    }
}
```

---

## Exercise Set 4: Structs & Methods

### 4.1 Basic Struct
Create a `Book` struct with:
- Title (string)
- Author (string)
- Pages (int)
- ISBN (string)

Add methods:
- `Summary() string` - returns "Title by Author (X pages)"
- `IsLong() bool` - returns true if pages > 300

### 4.2 Counter with Methods
```go
type Counter struct {
    value int
}

// Implement these methods:
// - Increment() - adds 1
// - Decrement() - subtracts 1
// - Add(n int) - adds n
// - Reset() - sets to 0
// - Value() int - returns current value
```

Decide which need pointer receivers and which can use value receivers.

### 4.3 Struct Embedding
Create structs to model:
- `Animal` with Name and Age
- `Dog` that embeds Animal and adds Breed
- `Cat` that embeds Animal and adds Indoor (bool)

Add a `Speak() string` method to both Dog and Cat.

### 4.4 JSON Tags
Create a `APIResponse` struct that when marshaled to JSON produces:
```json
{
    "status_code": 200,
    "message": "Success",
    "data": {...}
}
```

Note: The field names should be Go-style (StatusCode, Message, Data) in the struct.

---

## Exercise Set 5: Packages

### 5.1 Visibility Quiz
Which of these can be accessed from another package?

```go
package mylib

var counter int
var MaxRetries int

type user struct {
    Name string
    age  int
}

type Server struct {
    host string
    Port int
}

func helper() {}
func Process() {}
```

### 5.2 Create a Package
Create a `mathutil` package with:
- `Max(a, b int) int`
- `Min(a, b int) int`
- `Abs(n int) int`
- `Clamp(n, min, max int) int` - clamps n between min and max

Use this package from a main program.

### 5.3 init() Function
Create a package with an `init()` function that:
- Loads configuration from an environment variable
- Prints "Package initialized" when imported

---

## Solutions

<details>
<summary>Click to reveal solutions</summary>

### Solution 1.1
```go
package main

import (
    "fmt"
    "os"
    "runtime"
)

func main() {
    fmt.Printf("Go version: %s\n", runtime.Version())
    fmt.Printf("OS/Arch: %s/%s\n", runtime.GOOS, runtime.GOARCH)
    fmt.Printf("GOPATH: %s\n", os.Getenv("GOPATH"))
}
```

### Solution 2.2
```go
package main

import "fmt"

func main() {
    // 1. For loop 1-10
    for i := 1; i <= 10; i++ {
        fmt.Print(i, " ")
    }
    fmt.Println()
    
    // 2. Range over slice
    fruits := []string{"apple", "banana", "cherry"}
    for i, fruit := range fruits {
        fmt.Printf("%d: %s\n", i, fruit)
    }
    
    // 3. Switch for categorization
    num := -5
    switch {
    case num < 0:
        fmt.Println("negative")
    case num == 0:
        fmt.Println("zero")
    default:
        fmt.Println("positive")
    }
    
    // 4. If with initialization
    m := map[string]int{"a": 1}
    if val, ok := m["a"]; ok {
        fmt.Println("Found:", val)
    }
}
```

### Solution 2.3
```go
func fizzbuzz() []string {
    result := make([]string, 0, 100)
    for i := 1; i <= 100; i++ {
        switch {
        case i%15 == 0:
            result = append(result, "FizzBuzz")
        case i%3 == 0:
            result = append(result, "Fizz")
        case i%5 == 0:
            result = append(result, "Buzz")
        default:
            result = append(result, fmt.Sprint(i))
        }
    }
    return result
}
```

### Solution 3.1
```go
p := &x
*p = *p * 2
```

### Solution 3.2
```go
func swap(a, b *int) {
    *a, *b = *b, *a
}
```

### Solution 3.3
```go
func safeString(s *string) string {
    if s == nil {
        return "<nil>"
    }
    return *s
}
```

### Solution 3.4
It prints `3 3 3` because all pointers point to the same loop variable `n`, which has value 3 after the loop completes. Fix:
```go
for _, n := range nums {
    n := n  // Create new variable in each iteration
    pointers = append(pointers, &n)
}
```

### Solution 4.1
```go
type Book struct {
    Title  string
    Author string
    Pages  int
    ISBN   string
}

func (b Book) Summary() string {
    return fmt.Sprintf("%s by %s (%d pages)", b.Title, b.Author, b.Pages)
}

func (b Book) IsLong() bool {
    return b.Pages > 300
}
```

### Solution 4.2
```go
type Counter struct {
    value int
}

func (c *Counter) Increment() { c.value++ }
func (c *Counter) Decrement() { c.value-- }
func (c *Counter) Add(n int)  { c.value += n }
func (c *Counter) Reset()     { c.value = 0 }
func (c *Counter) Value() int { return c.value }  // Could be value receiver
```

### Solution 4.3
```go
type Animal struct {
    Name string
    Age  int
}

type Dog struct {
    Animal
    Breed string
}

func (d Dog) Speak() string {
    return "Woof!"
}

type Cat struct {
    Animal
    Indoor bool
}

func (c Cat) Speak() string {
    return "Meow!"
}
```

### Solution 4.4
```go
type APIResponse struct {
    StatusCode int         `json:"status_code"`
    Message    string      `json:"message"`
    Data       interface{} `json:"data"`
}
```

### Solution 5.1
Accessible from other packages:
- `MaxRetries` (var, exported)
- `Server` (type, exported)
- `Server.Port` (field, exported)
- `Process` (function, exported)

NOT accessible:
- `counter` (var, unexported)
- `user` (type, unexported)
- `Server.host` (field, unexported)
- `helper` (function, unexported)

</details>

---

## Self-Assessment

After completing these exercises, you should be able to:

- [ ] Set up a Go project with modules
- [ ] Declare variables using all Go syntax forms
- [ ] Use all forms of the `for` loop
- [ ] Write effective switch statements
- [ ] Create and dereference pointers
- [ ] Know when functions need pointer parameters
- [ ] Create structs with methods
- [ ] Choose between value and pointer receivers
- [ ] Use struct embedding for composition
- [ ] Apply JSON tags to structs
- [ ] Organize code into packages
- [ ] Apply visibility rules correctly

If you're struggling with any area, revisit that lesson before moving to the project!

