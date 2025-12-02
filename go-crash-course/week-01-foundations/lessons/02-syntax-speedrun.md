# Lesson 2: Go Syntax Speedrun (Python → Go)

## Learning Objectives
By the end of this lesson, you will:
- Map Python concepts to Go equivalents
- Understand Go's type system basics
- Know the critical syntax differences that trip up Python developers
- Write idiomatic Go code from day one

---

## 1. Variable Declaration

### Python Way
```python
name = "Alice"
age = 30
is_active = True
```

### Go Ways

```go
// Long form (explicit type)
var name string = "Alice"
var age int = 30
var isActive bool = true

// Short form (type inference) - PREFERRED inside functions
name := "Alice"
age := 30
isActive := true

// Multiple declarations
var (
    x int = 1
    y int = 2
)

// Or with short form
x, y := 1, 2
```

### Key Differences

| Python | Go |
|--------|-----|
| Dynamic typing | Static typing |
| `snake_case` | `camelCase` |
| No declaration keyword | `var` or `:=` |
| Reassign with `=` | Reassign with `=`, declare with `:=` |

**Critical**: `:=` declares AND assigns. `=` only assigns. Using `:=` on an existing variable is an error (unless at least one variable on the left is new).

```go
x := 10      // Declare and assign
x = 20       // Reassign (OK)
x := 30      // ERROR: no new variables on left side

x, y := 1, 2 // OK: both new
x, z := 3, 4 // OK: z is new, x is reassigned
```

---

## 2. Basic Types

```go
// Numeric types (Go is explicit about sizes)
var i int       // Platform-dependent (32 or 64 bit)
var i8 int8     // -128 to 127
var i16 int16
var i32 int32
var i64 int64
var u uint      // Unsigned
var u8 uint8    // Same as byte
var f32 float32
var f64 float64 // Default for float literals

// String (immutable, UTF-8)
var s string = "hello"

// Boolean
var b bool = true

// Byte and Rune
var by byte = 'A'     // Alias for uint8
var r rune = '世'     // Alias for int32 (Unicode code point)
```

### Zero Values (No None!)

**Big difference from Python**: Go has no `None`. Uninitialized variables get "zero values":

```go
var i int      // 0
var f float64  // 0.0
var s string   // "" (empty string)
var b bool     // false
var p *int     // nil (only for pointers, slices, maps, channels, functions, interfaces)
```

```go
// This is valid Go - no initialization needed
var count int
count++  // count is now 1
```

---

## 3. Control Flow

### If Statements

```go
// Basic if (no parentheses needed!)
if x > 0 {
    fmt.Println("positive")
} else if x < 0 {
    fmt.Println("negative")
} else {
    fmt.Println("zero")
}

// If with initialization statement (VERY Go-idiomatic)
if err := doSomething(); err != nil {
    // err only exists in this scope
    fmt.Println("error:", err)
}
// err doesn't exist here
```

### For Loops (The Only Loop!)

Go has ONE loop construct: `for`. It does everything.

```go
// Classic for (like C)
for i := 0; i < 10; i++ {
    fmt.Println(i)
}

// While-style
for x < 100 {
    x *= 2
}

// Infinite loop
for {
    // break when done
}

// Range over slice (like Python's enumerate)
nums := []int{1, 2, 3}
for index, value := range nums {
    fmt.Printf("%d: %d\n", index, value)
}

// Range - ignore index
for _, value := range nums {
    fmt.Println(value)
}

// Range - only index
for index := range nums {
    fmt.Println(index)
}

// Range over map
m := map[string]int{"a": 1, "b": 2}
for key, value := range m {
    fmt.Printf("%s: %d\n", key, value)
}

// Range over string (yields runes, not bytes!)
for i, r := range "Hello, 世界" {
    fmt.Printf("%d: %c\n", i, r)
}
```

### Switch (Way Better Than Python's match)

```go
// Basic switch (no break needed - no fallthrough by default)
switch day {
case "Monday":
    fmt.Println("Start of week")
case "Friday":
    fmt.Println("Almost weekend")
case "Saturday", "Sunday":  // Multiple values
    fmt.Println("Weekend!")
default:
    fmt.Println("Midweek")
}

// Switch with no condition (cleaner than if-else chains)
switch {
case score >= 90:
    grade = "A"
case score >= 80:
    grade = "B"
default:
    grade = "C"
}

// Switch with initialization
switch os := runtime.GOOS; os {
case "darwin":
    fmt.Println("macOS")
case "linux":
    fmt.Println("Linux")
default:
    fmt.Println(os)
}
```

---

## 4. Functions

### Basic Functions

```go
// Python: def add(a, b):
// Go:
func add(a int, b int) int {
    return a + b
}

// Shorthand when types are same
func add(a, b int) int {
    return a + b
}

// Multiple return values (HUGE in Go)
func divide(a, b float64) (float64, error) {
    if b == 0 {
        return 0, errors.New("division by zero")
    }
    return a / b, nil
}

// Calling it
result, err := divide(10, 2)
if err != nil {
    log.Fatal(err)
}

// Named return values (use sparingly)
func split(sum int) (x, y int) {
    x = sum * 4 / 9
    y = sum - x
    return  // "naked return" - returns x and y
}
```

### Variadic Functions

```go
// Like Python's *args
func sum(nums ...int) int {
    total := 0
    for _, n := range nums {
        total += n
    }
    return total
}

sum(1, 2, 3)           // 6
sum(1, 2, 3, 4, 5)     // 15

// Expand a slice
numbers := []int{1, 2, 3}
sum(numbers...)  // Note the ... (like Python's *numbers)
```

### Functions as Values

```go
// Functions are first-class citizens
func apply(nums []int, fn func(int) int) []int {
    result := make([]int, len(nums))
    for i, n := range nums {
        result[i] = fn(n)
    }
    return result
}

doubled := apply([]int{1, 2, 3}, func(x int) int {
    return x * 2
})
// [2, 4, 6]
```

### Defer (Python's Context Manager Alternative)

```go
// defer runs when function returns (LIFO order)
func readFile(path string) error {
    f, err := os.Open(path)
    if err != nil {
        return err
    }
    defer f.Close()  // Will run when function returns
    
    // ... work with file
    return nil
}

// Multiple defers run in reverse order
func example() {
    defer fmt.Println("3")
    defer fmt.Println("2")
    defer fmt.Println("1")
    fmt.Println("Go!")
}
// Output: Go! 1 2 3
```

---

## 5. Slices and Maps (Your New Best Friends)

### Slices (Dynamic Arrays)

```go
// Create a slice
nums := []int{1, 2, 3, 4, 5}

// Make an empty slice with capacity
data := make([]int, 0, 100)  // length 0, capacity 100

// Append (like Python's list.append)
nums = append(nums, 6)
nums = append(nums, 7, 8, 9)  // Multiple values

// Slicing (same as Python!)
first3 := nums[:3]
last3 := nums[len(nums)-3:]
middle := nums[1:4]

// Length and capacity
len(nums)  // Number of elements
cap(nums)  // Underlying array capacity
```

**Critical difference from Python**: Slices are references to underlying arrays. Modifying a slice CAN modify the original!

```go
original := []int{1, 2, 3, 4, 5}
slice := original[1:4]  // [2, 3, 4]
slice[0] = 999          // Modifies original!
// original is now [1, 999, 3, 4, 5]
```

### Maps (Dictionaries)

```go
// Create a map
ages := map[string]int{
    "Alice": 30,
    "Bob":   25,
}

// Or with make
ages := make(map[string]int)
ages["Alice"] = 30

// Access
age := ages["Alice"]  // 30

// Check if key exists (important!)
age, exists := ages["Charlie"]
if !exists {
    fmt.Println("Charlie not found")
}

// Delete
delete(ages, "Bob")

// Iterate (order is random!)
for name, age := range ages {
    fmt.Printf("%s is %d\n", name, age)
}
```

---

## 6. Common Gotchas for Python Developers

### 1. Unused Variables are Errors

```go
x := 10  // ERROR if x is never used
```

Use `_` to explicitly ignore:
```go
result, _ := someFunction()  // Ignore second return value
```

### 2. No Implicit Type Conversion

```go
var i int = 10
var f float64 = i    // ERROR
var f float64 = float64(i)  // OK - explicit conversion
```

### 3. Strings are Immutable and UTF-8

```go
s := "hello"
// s[0] = 'H'  // ERROR - can't modify

// To modify, convert to slice
bytes := []byte(s)
bytes[0] = 'H'
s = string(bytes)

// String length vs rune count
s := "Hello, 世界"
len(s)                    // 13 (bytes)
len([]rune(s))           // 9 (characters)
utf8.RuneCountInString(s) // 9 (preferred)
```

### 4. No Default Function Parameters

```go
// Python: def greet(name, greeting="Hello"):
// Go: No equivalent - use variadic or separate functions

// Option 1: Variadic with empty interface (avoid if possible)
// Option 2: Config struct pattern
type GreetOptions struct {
    Greeting string
}

func greet(name string, opts *GreetOptions) string {
    greeting := "Hello"
    if opts != nil && opts.Greeting != "" {
        greeting = opts.Greeting
    }
    return greeting + ", " + name
}
```

---

## 7. Hands-On Exercises

### Exercise 2.1: Type Conversion Calculator

Write a program that:
1. Takes two float64 numbers
2. Returns their sum, difference, product as float64
3. Returns their integer division result as int

```go
// Your solution should have this signature
func calculate(a, b float64) (sum, diff, product float64, intDiv int)
```

### Exercise 2.2: Word Counter

Write a function that counts word frequencies in a string:

```go
func wordCount(s string) map[string]int {
    // Your code here
}

// wordCount("hello world hello") should return
// map[string]int{"hello": 2, "world": 1}
```

### Exercise 2.3: FizzBuzz (Go Style)

Write FizzBuzz from 1 to 100, but:
- Use a switch statement
- Store results in a slice
- Return the slice

---

## Key Takeaways

1. **`:=` for declaration**, `=` for assignment
2. **Zero values** instead of None
3. **`for` is the only loop** - it does everything
4. **Multiple return values** are idiomatic - use them
5. **`defer`** replaces context managers
6. **Unused variables are errors** - this catches bugs early
7. **Explicit type conversion** required - no surprises

---

## What's Next?

In Lesson 3, we'll dive deep into pointers - something Python hides from you. Understanding pointers is crucial for writing efficient Go code and understanding how data flows through your programs.

