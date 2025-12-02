# Lesson 4: Unsafe Package and CGO

## Learning Objectives
- Understand when and why to use `unsafe`
- Learn basic CGO for C interoperability
- Know the risks and alternatives
- Make informed decisions about their use

---

## The unsafe Package

The `unsafe` package provides operations that step around Go's type safety. It's called "unsafe" for good reasons:

- Bypasses type system
- Can cause memory corruption
- Not guaranteed across Go versions
- Makes garbage collection harder

### When to Consider unsafe

1. Low-level system programming
2. Interfacing with C code
3. Performance-critical serialization
4. Memory-mapped file access

### When NOT to Use unsafe

1. Regular application code
2. When interfaces or generics work
3. Just for "performance" without benchmarks
4. When you don't fully understand memory layout

---

## unsafe.Pointer

The core type for unsafe operations:

```go
import "unsafe"

// Convert between pointer types
func intToFloat(i *int) *float64 {
    return (*float64)(unsafe.Pointer(i))
}

// This is undefined behavior! Just demonstrating syntax.
```

### Legal unsafe.Pointer Conversions

1. Any pointer → `unsafe.Pointer`
2. `unsafe.Pointer` → any pointer
3. `uintptr` → `unsafe.Pointer` (with restrictions)
4. `unsafe.Pointer` → `uintptr`

---

## Practical Use: Struct Field Access

Access struct fields by offset:

```go
type Data struct {
    A int32
    B int64
    C int32
}

func main() {
    d := Data{A: 1, B: 2, C: 3}
    
    // Get pointer to struct
    p := unsafe.Pointer(&d)
    
    // Access field B by offset
    bOffset := unsafe.Offsetof(d.B)
    bPtr := (*int64)(unsafe.Pointer(uintptr(p) + bOffset))
    
    fmt.Println(*bPtr) // 2
    
    // Modify through pointer
    *bPtr = 100
    fmt.Println(d.B) // 100
}
```

### unsafe.Sizeof and Alignof

```go
type Example struct {
    a bool    // 1 byte
    b int64   // 8 bytes
    c bool    // 1 byte
}

fmt.Println(unsafe.Sizeof(Example{}))  // 24 (with padding)
fmt.Println(unsafe.Alignof(Example{})) // 8

// Better layout (less padding)
type ExampleOptimized struct {
    b int64   // 8 bytes
    a bool    // 1 byte
    c bool    // 1 byte
    // 6 bytes padding
}

fmt.Println(unsafe.Sizeof(ExampleOptimized{})) // 16
```

---

## String/Byte Slice Conversion Without Copy

A common use case for zero-copy string operations:

```go
// WARNING: The resulting string MUST NOT be modified
// and the byte slice must not change while string is in use

func bytesToString(b []byte) string {
    return *(*string)(unsafe.Pointer(&b))
}

func stringToBytes(s string) []byte {
    return *(*[]byte)(unsafe.Pointer(&s))
}

// Go 1.20+ provides safe alternatives:
// unsafe.String(ptr *byte, len int) string
// unsafe.StringData(s string) *byte
// unsafe.Slice(ptr *T, len int) []T
// unsafe.SliceData(slice []T) *T
```

---

## CGO Basics

CGO allows Go programs to call C code:

```go
package main

/*
#include <stdio.h>
#include <stdlib.h>

void hello(const char* name) {
    printf("Hello, %s!\n", name);
}

int add(int a, int b) {
    return a + b;
}
*/
import "C"
import "unsafe"

func main() {
    // Call C function with string
    name := C.CString("World")
    defer C.free(unsafe.Pointer(name))
    C.hello(name)
    
    // Call C function with int
    result := C.add(5, 3)
    fmt.Println("5 + 3 =", result)
}
```

### Key CGO Concepts

1. **Import "C"**: Magic import that enables CGO
2. **Comment above import**: Contains C code or includes
3. **C.typename**: Access C types (C.int, C.char, etc.)
4. **C.functionname**: Call C functions
5. **C.CString**: Convert Go string to C string (must free!)
6. **C.GoString**: Convert C string to Go string

---

## CGO Type Mappings

| C Type | Go Type |
|--------|---------|
| char | C.char |
| signed char | C.schar |
| unsigned char | C.uchar |
| short | C.short |
| int | C.int |
| long | C.long |
| long long | C.longlong |
| float | C.float |
| double | C.double |
| void* | unsafe.Pointer |

---

## Calling External C Libraries

```go
package main

/*
#cgo LDFLAGS: -lm
#include <math.h>
*/
import "C"
import "fmt"

func main() {
    x := C.double(2.0)
    result := C.sqrt(x)
    fmt.Printf("sqrt(2) = %f\n", float64(result))
}
```

### CGO Directives

```go
/*
#cgo CFLAGS: -I/path/to/headers
#cgo LDFLAGS: -L/path/to/libs -lmylib
#cgo pkg-config: libpng
#cgo CFLAGS: -DDEBUG
#cgo windows LDFLAGS: -lws2_32
#cgo linux LDFLAGS: -lpthread
*/
import "C"
```

---

## Passing Data Between Go and C

### Arrays and Slices

```go
/*
#include <stdlib.h>

void process_array(int* arr, int len) {
    for (int i = 0; i < len; i++) {
        arr[i] *= 2;
    }
}
*/
import "C"
import "unsafe"

func main() {
    // Go slice
    nums := []int32{1, 2, 3, 4, 5}
    
    // Get pointer to first element
    ptr := (*C.int)(unsafe.Pointer(&nums[0]))
    
    // Call C function
    C.process_array(ptr, C.int(len(nums)))
    
    fmt.Println(nums) // [2 4 6 8 10]
}
```

### Structs

```go
/*
typedef struct {
    int x;
    int y;
} Point;

Point create_point(int x, int y) {
    Point p = {x, y};
    return p;
}
*/
import "C"

func main() {
    p := C.create_point(10, 20)
    fmt.Printf("Point: (%d, %d)\n", p.x, p.y)
}
```

---

## CGO Costs and Alternatives

### CGO Overhead

```
CGO call overhead: ~100-200ns per call
Pure Go call: ~1-2ns

CGO also:
- Disables some optimizations
- Complicates cross-compilation
- Adds build complexity
```

### Alternatives to CGO

1. **Pure Go libraries**: Many C libraries have Go ports
2. **FFI packages**: github.com/AlanYqy/ffi
3. **WebAssembly**: For sandboxed code execution
4. **gRPC/IPC**: Call C code as separate process

---

## Safety Guidelines

### unsafe Package

```go
// Rule 1: Never store uintptr in a variable
bad := uintptr(unsafe.Pointer(&x)) // GC might move x
good := unsafe.Pointer(&x)          // GC tracks this

// Rule 2: Complete pointer arithmetic in one expression
bad := unsafe.Pointer(uintptr(p) + offset)  // May be OK
worse := uintptr(p) + offset                 // NOT safe to use later
(*T)(unsafe.Pointer(uintptr(p) + offset))   // OK in single expression

// Rule 3: Use reflect.SliceHeader/StringHeader carefully
// Go 1.20+: Prefer unsafe.String, unsafe.StringData, etc.
```

### CGO

```go
// Rule 1: Always free CStrings
cs := C.CString("hello")
defer C.free(unsafe.Pointer(cs))

// Rule 2: Don't pass Go pointers to C that persist
// C code must not keep Go pointers after call returns

// Rule 3: Use -race flag during development
go run -race main.go
```

---

## Exercises

### Exercise 4.1: Struct Layout Optimization

Given this struct, optimize its memory layout:

```go
type Record struct {
    Active   bool
    ID       int64
    Count    int32
    Flag     bool
    Value    float64
    Category byte
}
```

Use `unsafe.Sizeof` to verify your optimization.

### Exercise 4.2: C Library Wrapper

Create a Go wrapper for a simple C library:

```c
// mylib.h
typedef struct {
    char name[50];
    int age;
} Person;

Person* create_person(const char* name, int age);
void free_person(Person* p);
const char* get_name(Person* p);
int get_age(Person* p);
```

### Exercise 4.3: Zero-Copy Buffer Pool

Implement a buffer pool that reuses allocations:

```go
type BufferPool struct {
    // ...
}

func (p *BufferPool) Get(size int) []byte
func (p *BufferPool) Put(buf []byte)
```

Consider using `unsafe` for performance optimization.

---

## Key Takeaways

1. **unsafe is powerful but dangerous**: Only use when necessary
2. **CGO has overhead**: Consider pure Go alternatives
3. **Memory management**: Manual in C, automatic in Go
4. **Cross-compilation**: CGO complicates this significantly
5. **Benchmarks first**: Don't optimize without measuring

---

## Week 8 Complete!

You now understand:
- Generics for type-safe generic programming
- Reflection for runtime type manipulation
- Code generation for compile-time safety
- unsafe and CGO for low-level operations

---

## Next Week
[Week 9: Production-Ready Go →](../week-09-production/lessons/01-error-handling.md)

