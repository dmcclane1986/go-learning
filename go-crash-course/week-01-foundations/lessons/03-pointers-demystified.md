# Lesson 3: Pointers Demystified

## Learning Objectives
By the end of this lesson, you will:
- Understand what pointers are and why Go uses them
- Know when to use pointers vs values
- Avoid common pointer mistakes
- Use pointers effectively in structs and functions

---

## 1. Why Pointers? (The Python Comparison)

In Python, you never think about pointers. Everything is a reference behind the scenes:

```python
# Python - list is passed by reference
def append_item(lst):
    lst.append(42)  # Modifies original

my_list = [1, 2, 3]
append_item(my_list)
print(my_list)  # [1, 2, 3, 42] - modified!
```

In Go, you have **explicit control** over whether you pass a copy or a reference:

```go
// Go - slice header is copied, but underlying array is shared
func appendItem(slice []int) {
    slice = append(slice, 42)  // Creates new slice!
}

mySlice := []int{1, 2, 3}
appendItem(mySlice)
fmt.Println(mySlice)  // [1, 2, 3] - NOT modified!
```

**The point**: Go gives you control. Sometimes you want copies (safety), sometimes references (efficiency). Pointers let you choose.

---

## 2. Pointer Basics

### What is a Pointer?

A pointer is a variable that stores the **memory address** of another variable.

```go
// Declare a regular variable
x := 42

// Create a pointer to x
p := &x    // & = "address of"

// Read the value through the pointer
fmt.Println(*p)   // 42  (* = "dereference")

// Modify the value through the pointer
*p = 100
fmt.Println(x)    // 100 - x changed!
```

### The Two Operators

| Operator | Name | Meaning |
|----------|------|---------|
| `&` | Address-of | Get the memory address of a variable |
| `*` | Dereference | Access the value at a memory address |

```go
x := 42
p := &x       // p is *int (pointer to int)
              // p contains an address like 0xc0000140a0

fmt.Println(p)   // 0xc0000140a0 (memory address)
fmt.Println(*p)  // 42 (value at that address)

*p = 100         // Change value at that address
fmt.Println(x)   // 100
```

### Pointer Types

```go
var p *int       // Pointer to int (zero value is nil)
var s *string    // Pointer to string
var b *bool      // Pointer to bool

// nil is the zero value for pointers
if p == nil {
    fmt.Println("p points to nothing")
}
```

---

## 3. Pointers in Functions

### Pass by Value (Copy)

```go
func double(x int) {
    x = x * 2  // Modifies local copy only
}

num := 10
double(num)
fmt.Println(num)  // Still 10!
```

### Pass by Pointer (Reference)

```go
func double(x *int) {
    *x = *x * 2  // Modifies original through pointer
}

num := 10
double(&num)     // Pass address of num
fmt.Println(num) // 20!
```

### Returning Pointers (Safely!)

Unlike C, Go makes this safe:

```go
// This is SAFE in Go (would be dangerous in C)
func newInt(x int) *int {
    v := x           // Local variable
    return &v        // Return pointer to it
}

p := newInt(42)
fmt.Println(*p)  // 42 - works fine!
```

**Why is this safe?** Go uses **escape analysis**. If the compiler sees a pointer might outlive the function, it allocates on the heap instead of the stack. You don't have to think about it.

---

## 4. Pointers and Structs

This is where pointers really shine in Go:

### Struct Basics (Preview of Lesson 4)

```go
type Person struct {
    Name string
    Age  int
}
```

### Copying vs Pointing

```go
// Without pointers - copies entire struct
func birthday(p Person) {
    p.Age++  // Modifies copy only
}

alice := Person{Name: "Alice", Age: 30}
birthday(alice)
fmt.Println(alice.Age)  // Still 30!

// With pointers - modifies original
func birthday(p *Person) {
    p.Age++  // Go automatically dereferences for struct fields!
}

alice := Person{Name: "Alice", Age: 30}
birthday(&alice)
fmt.Println(alice.Age)  // 31!
```

### Automatic Dereferencing (Syntactic Sugar)

Go is nice about struct pointers:

```go
p := &Person{Name: "Bob", Age: 25}

// These are equivalent:
(*p).Name = "Robert"  // Explicit dereference
p.Name = "Robert"     // Go does it for you

// Method calls work the same
p.SayHello()  // No need for (*p).SayHello()
```

### The `new()` Function

```go
// These are equivalent:
p1 := &Person{}        // Pointer to zero-value struct
p2 := new(Person)      // Same thing

// Both p1 and p2 are *Person pointing to {Name: "", Age: 0}
```

---

## 5. When to Use Pointers

### Use Pointers When:

**1. You need to modify the original**
```go
func reset(counter *int) {
    *counter = 0
}
```

**2. The data is large (avoid copying)**
```go
type BigData struct {
    Data [1000000]int  // 8MB struct!
}

// Bad - copies 8MB every call
func process(d BigData) { ... }

// Good - passes 8-byte pointer
func process(d *BigData) { ... }
```

**3. You need to express "no value" (nil)**
```go
func findUser(id int) *User {
    // Return nil if not found
    if id < 0 {
        return nil
    }
    return &User{ID: id}
}
```

**4. Methods that modify the receiver**
```go
func (p *Person) SetName(name string) {
    p.Name = name  // Modifies the actual Person
}
```

### Don't Use Pointers When:

**1. The type is small (int, bool, small structs)**
```go
// Unnecessary - int is small
func double(x *int) { ... }

// Better - just return the new value
func double(x int) int { return x * 2 }
```

**2. You want immutability**
```go
// Passing by value guarantees the original won't change
func process(config Config) Result {
    // Can freely modify config - it's a copy
    config.Timeout = 30
    ...
}
```

**3. Maps, slices, and channels**
These already contain pointers internally:
```go
// Don't do this - slice already has internal pointer
func process(data *[]int) { ... }

// Do this instead
func process(data []int) { ... }
```

---

## 6. Common Mistakes and How to Avoid Them

### Mistake 1: Nil Pointer Dereference

```go
var p *int      // nil
fmt.Println(*p) // PANIC: nil pointer dereference

// Always check for nil
if p != nil {
    fmt.Println(*p)
}
```

### Mistake 2: Returning Pointer to Loop Variable

```go
// WRONG - all pointers point to same address!
func getPointers() []*int {
    var result []*int
    for i := 0; i < 3; i++ {
        result = append(result, &i)  // Same i each iteration!
    }
    return result  // All pointers point to final value of i
}

// CORRECT - capture value in each iteration
func getPointers() []*int {
    var result []*int
    for i := 0; i < 3; i++ {
        v := i  // Create new variable each iteration
        result = append(result, &v)
    }
    return result
}

// Or in Go 1.22+, loop variables are per-iteration by default
```

### Mistake 3: Unnecessary Pointer Indirection

```go
// Unnecessarily complex
type Node struct {
    Value **int  // Pointer to pointer? Usually wrong
}

// Keep it simple
type Node struct {
    Value *int   // One level is almost always enough
}
```

---

## 7. Pointer Receivers vs Value Receivers (Preview)

When you define methods on types, you choose the receiver type:

```go
type Counter struct {
    count int
}

// Value receiver - gets a copy
func (c Counter) Value() int {
    return c.count
}

// Pointer receiver - can modify original
func (c *Counter) Increment() {
    c.count++
}

// Usage
counter := Counter{}
counter.Increment()  // Go auto-converts to (&counter).Increment()
fmt.Println(counter.Value())  // 1
```

**Rule of thumb**: If ANY method needs a pointer receiver, make ALL methods use pointer receivers for consistency.

---

## 8. Hands-On Exercises

### Exercise 3.1: Swap Function

Write a function that swaps two integers using pointers:

```go
func swap(a, b *int) {
    // Your code here
}

// Usage:
x, y := 1, 2
swap(&x, &y)
// Now x=2, y=1
```

### Exercise 3.2: Safe Dereference

Write a function that safely gets the value of an int pointer:

```go
func safeDeref(p *int, defaultValue int) int {
    // Return *p if p is not nil, otherwise return defaultValue
}
```

### Exercise 3.3: Linked List Node

Create a simple linked list node structure with pointers:

```go
type Node struct {
    Value int
    Next  *Node  // Pointer to next node
}

// Write a function to append a value to the end of the list
func (n *Node) Append(value int) {
    // Your code here
}

// Write a function to print all values
func (n *Node) PrintAll() {
    // Your code here
}
```

---

## Memory Model Visualization

```
Stack Memory                 Heap Memory
┌─────────────┐             ┌─────────────┐
│ x := 42     │             │             │
│ ┌─────────┐ │             │             │
│ │   42    │ │             │             │
│ └─────────┘ │             │             │
│             │             │             │
│ p := &x     │             │             │
│ ┌─────────┐ │             │             │
│ │  0x...  │─┼─────────────┘             │
│ └─────────┘ │                           │
└─────────────┘                           │
                                          │
When escape analysis detects pointer      │
escapes function:                         │
                                          │
Stack Memory                 Heap Memory  │
┌─────────────┐             ┌─────────────┐
│ p := &x     │             │ x := 42     │
│ ┌─────────┐ │             │ ┌─────────┐ │
│ │  0x...  │─┼─────────────▶│   42    │ │
│ └─────────┘ │             │ └─────────┘ │
└─────────────┘             └─────────────┘
```

---

## Key Takeaways

1. **`&` gets address**, `*` dereferences (accesses value)
2. **Pointers enable modification** of data in functions
3. **Go is memory-safe** - returning local pointers is fine
4. **Struct fields auto-dereference** - `p.Name` works on `*Person`
5. **Use pointers for large data** to avoid expensive copies
6. **Don't pointer-ify maps/slices** - they already have internal pointers
7. **Always check for nil** before dereferencing

---

## What's Next?

In Lesson 4, we'll dive deep into structs and methods - Go's approach to organizing data and behavior without classes. You'll see how Go achieves object-oriented patterns without traditional OOP.

