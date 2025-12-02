# Lesson 3: Benchmarking in Go

## Learning Objectives
- Write benchmarks using `testing.B`
- Interpret benchmark results
- Avoid common benchmarking pitfalls
- Compare different implementations

---

## Why Benchmark?

Go makes it easy to measure performance with built-in benchmarking. This is crucial for:

- Comparing algorithm implementations
- Finding performance regressions
- Optimizing hot paths
- Making data-driven decisions

---

## Your First Benchmark

```go
// string_concat.go
package concat

import "strings"

func ConcatPlus(strs []string) string {
    result := ""
    for _, s := range strs {
        result += s
    }
    return result
}

func ConcatBuilder(strs []string) string {
    var builder strings.Builder
    for _, s := range strs {
        builder.WriteString(s)
    }
    return builder.String()
}
```

```go
// string_concat_test.go
package concat

import "testing"

func BenchmarkConcatPlus(b *testing.B) {
    strs := []string{"hello", " ", "world", "!", " ", "go", " ", "is", " ", "awesome"}
    
    for i := 0; i < b.N; i++ {
        ConcatPlus(strs)
    }
}

func BenchmarkConcatBuilder(b *testing.B) {
    strs := []string{"hello", " ", "world", "!", " ", "go", " ", "is", " ", "awesome"}
    
    for i := 0; i < b.N; i++ {
        ConcatBuilder(strs)
    }
}
```

---

## Running Benchmarks

```bash
# Run all benchmarks
go test -bench=.

# Run specific benchmark
go test -bench=BenchmarkConcatPlus

# Run with memory allocation stats
go test -bench=. -benchmem

# Run for longer (more accurate results)
go test -bench=. -benchtime=5s

# Run multiple times (for consistency check)
go test -bench=. -count=5
```

---

## Understanding Results

```
BenchmarkConcatPlus-8       1000000    1050 ns/op    530 B/op    9 allocs/op
BenchmarkConcatBuilder-8   10000000     105 ns/op     64 B/op    1 allocs/op
```

Breaking it down:
- `BenchmarkConcatPlus-8`: Benchmark name, `-8` means 8 CPU cores
- `1000000`: Number of iterations run
- `1050 ns/op`: Nanoseconds per operation
- `530 B/op`: Bytes allocated per operation
- `9 allocs/op`: Number of memory allocations per operation

**Analysis**: `strings.Builder` is ~10x faster and uses ~8x less memory!

---

## The b.N Loop

The `b.N` value is determined by the testing framework. It runs enough iterations to get stable measurements.

```go
func BenchmarkExample(b *testing.B) {
    // Setup code (not measured)
    data := prepareData()
    
    b.ResetTimer() // Reset timer after setup
    
    for i := 0; i < b.N; i++ {
        // Only this loop is measured
        processData(data)
    }
}
```

### Important: b.ResetTimer()

Use `b.ResetTimer()` after setup code:

```go
func BenchmarkWithSetup(b *testing.B) {
    // Expensive setup
    bigData := loadTestData() // Takes 2 seconds
    
    b.ResetTimer() // Don't count setup time
    
    for i := 0; i < b.N; i++ {
        process(bigData)
    }
}
```

---

## Benchmarking Memory Allocations

```go
func BenchmarkAllocations(b *testing.B) {
    b.ReportAllocs() // Enable allocation reporting
    
    for i := 0; i < b.N; i++ {
        // Your code here
    }
}
```

Or use the `-benchmem` flag when running tests.

---

## Sub-Benchmarks

Test multiple configurations:

```go
func BenchmarkSort(b *testing.B) {
    sizes := []int{100, 1000, 10000, 100000}
    
    for _, size := range sizes {
        b.Run(fmt.Sprintf("size=%d", size), func(b *testing.B) {
            data := generateRandomSlice(size)
            b.ResetTimer()
            
            for i := 0; i < b.N; i++ {
                // Make a copy to sort (don't sort already-sorted data)
                copied := make([]int, len(data))
                copy(copied, data)
                sort.Ints(copied)
            }
        })
    }
}
```

Output:
```
BenchmarkSort/size=100-8       500000     2500 ns/op
BenchmarkSort/size=1000-8       30000    45000 ns/op
BenchmarkSort/size=10000-8       2000   600000 ns/op
BenchmarkSort/size=100000-8       150  8000000 ns/op
```

---

## Common Pitfalls

### 1. Compiler Optimization

The compiler might optimize away your code if the result isn't used:

```go
// Bad: Result might be optimized away
func BenchmarkBad(b *testing.B) {
    for i := 0; i < b.N; i++ {
        Fibonacci(20) // Result discarded, might be optimized out
    }
}

// Good: Store result to prevent optimization
var result int

func BenchmarkGood(b *testing.B) {
    var r int
    for i := 0; i < b.N; i++ {
        r = Fibonacci(20)
    }
    result = r // Store to package-level variable
}
```

### 2. Not Resetting Timer

```go
// Bad: Setup time included in benchmark
func BenchmarkBad(b *testing.B) {
    data := expensiveSetup() // Takes 5 seconds
    
    for i := 0; i < b.N; i++ {
        process(data) // Actually fast
    }
}

// Good: Reset timer after setup
func BenchmarkGood(b *testing.B) {
    data := expensiveSetup()
    b.ResetTimer()
    
    for i := 0; i < b.N; i++ {
        process(data)
    }
}
```

### 3. Benchmarking Already-Processed Data

```go
// Bad: After first iteration, data is already sorted
func BenchmarkSortBad(b *testing.B) {
    data := []int{5, 2, 8, 1, 9}
    
    for i := 0; i < b.N; i++ {
        sort.Ints(data) // Fast after first run!
    }
}

// Good: Fresh data each iteration
func BenchmarkSortGood(b *testing.B) {
    original := []int{5, 2, 8, 1, 9}
    
    for i := 0; i < b.N; i++ {
        b.StopTimer()
        data := make([]int, len(original))
        copy(data, original)
        b.StartTimer()
        
        sort.Ints(data)
    }
}
```

### 4. External Factors

```bash
# Run on quiet machine, disable turbo boost for consistency
# Close other applications
# Run multiple times to verify stability
go test -bench=. -count=10
```

---

## Comparing Implementations

Use `benchstat` for statistical comparison:

```bash
# Install benchstat
go install golang.org/x/perf/cmd/benchstat@latest

# Run benchmarks, save results
go test -bench=. -count=10 > old.txt

# Make changes, run again
go test -bench=. -count=10 > new.txt

# Compare
benchstat old.txt new.txt
```

Output:
```
name          old time/op    new time/op    delta
ConcatPlus-8   1.05µs ± 2%    0.95µs ± 1%   -9.52%  (p=0.000 n=10+10)
```

---

## Practical Example: JSON vs GOB

```go
package encoding

import (
    "bytes"
    "encoding/gob"
    "encoding/json"
    "testing"
)

type Person struct {
    Name    string
    Age     int
    Email   string
    Address string
    Phone   string
}

var testPerson = Person{
    Name:    "Alice Smith",
    Age:     30,
    Email:   "alice@example.com",
    Address: "123 Main St, City, Country",
    Phone:   "+1-555-123-4567",
}

func BenchmarkJSONMarshal(b *testing.B) {
    for i := 0; i < b.N; i++ {
        json.Marshal(testPerson)
    }
}

func BenchmarkGOBMarshal(b *testing.B) {
    for i := 0; i < b.N; i++ {
        var buf bytes.Buffer
        enc := gob.NewEncoder(&buf)
        enc.Encode(testPerson)
    }
}

func BenchmarkJSONUnmarshal(b *testing.B) {
    data, _ := json.Marshal(testPerson)
    b.ResetTimer()
    
    for i := 0; i < b.N; i++ {
        var p Person
        json.Unmarshal(data, &p)
    }
}

func BenchmarkGOBUnmarshal(b *testing.B) {
    var buf bytes.Buffer
    gob.NewEncoder(&buf).Encode(testPerson)
    data := buf.Bytes()
    b.ResetTimer()
    
    for i := 0; i < b.N; i++ {
        var p Person
        dec := gob.NewDecoder(bytes.NewReader(data))
        dec.Decode(&p)
    }
}
```

---

## Exercises

### Exercise 3.1: Benchmark Map vs Slice Lookup

Benchmark looking up an item in:
1. A map (`map[string]int`)
2. A sorted slice (with binary search)
3. An unsorted slice (linear search)

Test with 100, 1000, and 10000 elements.

### Exercise 3.2: Benchmark String Building

Compare three approaches to building a string from 1000 words:
1. `+=` concatenation
2. `strings.Builder`
3. `bytes.Buffer`
4. `strings.Join()`

### Exercise 3.3: Find the Memory Hog

Create a benchmark for this function and identify why it allocates so much:

```go
func ProcessItems(items []string) []string {
    var results []string
    for _, item := range items {
        results = append(results, strings.ToUpper(item))
    }
    return results
}
```

Optimize it and benchmark the improvement.

---

## Key Takeaways

1. **Use b.N loop**: Framework determines iteration count
2. **Reset timer**: After setup code with `b.ResetTimer()`
3. **Measure allocations**: Use `-benchmem` flag
4. **Avoid optimization**: Store results to prevent compiler optimization
5. **Run multiple times**: Use `-count` for stability
6. **Compare statistically**: Use `benchstat` for real comparisons

---

## Next Lesson
[Profiling →](./04-profiling.md)

