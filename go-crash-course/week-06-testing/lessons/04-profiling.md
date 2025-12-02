# Lesson 4: Profiling Go Applications

## Learning Objectives
- Use pprof for CPU and memory profiling
- Identify performance bottlenecks
- Read and interpret flame graphs
- Profile production applications safely

---

## What is Profiling?

Profiling helps you understand:
- **Where** your program spends its time
- **What** causes memory allocations
- **Why** goroutines might be blocked

Go includes built-in profiling tools via the `runtime/pprof` and `net/http/pprof` packages.

---

## CPU Profiling

### From Tests

```bash
# Generate CPU profile from benchmarks
go test -bench=. -cpuprofile=cpu.prof

# Analyze with pprof
go tool pprof cpu.prof
```

### From Code

```go
package main

import (
    "os"
    "runtime/pprof"
)

func main() {
    // Create CPU profile
    f, _ := os.Create("cpu.prof")
    pprof.StartCPUProfile(f)
    defer pprof.StopCPUProfile()
    
    // Your program here
    doWork()
}
```

---

## Memory Profiling

### From Tests

```bash
# Generate memory profile
go test -bench=. -memprofile=mem.prof

# Analyze
go tool pprof mem.prof
```

### From Code

```go
package main

import (
    "os"
    "runtime/pprof"
)

func main() {
    doWork()
    
    // Write memory profile
    f, _ := os.Create("mem.prof")
    defer f.Close()
    pprof.WriteHeapProfile(f)
}
```

---

## Using pprof Interactive Mode

```bash
go tool pprof cpu.prof
```

Common commands:

```
(pprof) top           # Show top functions by CPU time
(pprof) top10         # Show top 10
(pprof) top -cum      # Sort by cumulative time
(pprof) list funcName # Show source code for function
(pprof) web           # Open flame graph in browser
(pprof) pdf           # Generate PDF report
```

### Example Output

```
(pprof) top
Showing nodes accounting for 4.5s, 90% of 5s total
      flat  flat%   sum%        cum   cum%
     2.5s    50%    50%       2.5s    50%  main.processData
     1.0s    20%    70%       3.5s    70%  main.handleRequest
     0.5s    10%    80%       0.5s    10%  runtime.mallocgc
     0.5s    10%    90%       4.0s    80%  main.main
```

- **flat**: Time spent in the function itself
- **cum**: Time spent in function + everything it calls

---

## HTTP Profiling Endpoint

For long-running services, add pprof HTTP endpoints:

```go
package main

import (
    "net/http"
    _ "net/http/pprof" // Side-effect import
)

func main() {
    // Your application routes
    http.HandleFunc("/", homeHandler)
    
    // pprof endpoints automatically available at /debug/pprof/
    http.ListenAndServe(":8080", nil)
}
```

Access profiles at:
- `http://localhost:8080/debug/pprof/` - Index page
- `http://localhost:8080/debug/pprof/profile` - CPU profile (30s by default)
- `http://localhost:8080/debug/pprof/heap` - Heap profile
- `http://localhost:8080/debug/pprof/goroutine` - Goroutine profile
- `http://localhost:8080/debug/pprof/block` - Block profile

### Fetching Profiles

```bash
# CPU profile for 30 seconds
go tool pprof http://localhost:8080/debug/pprof/profile

# Memory profile
go tool pprof http://localhost:8080/debug/pprof/heap

# Goroutine profile
go tool pprof http://localhost:8080/debug/pprof/goroutine
```

---

## Flame Graphs

Flame graphs visualize where time is spent:

```bash
# Generate flame graph (requires graphviz)
go tool pprof -http=:8081 cpu.prof
```

This opens a web UI with:
- **Flame Graph**: Visual representation of call stacks
- **Graph**: Call graph view
- **Top**: Table of functions
- **Source**: Annotated source code

### Reading Flame Graphs

```
Width = time spent in function
Height = call stack depth
Colors = random (no meaning)

Wide bars at bottom = hot paths
Narrow spikes = rarely called code
```

---

## Memory Profiling Types

### Heap Profile (Current Memory)

```bash
go tool pprof -alloc_space mem.prof  # Total allocations
go tool pprof -inuse_space mem.prof  # Currently in use (default)
go tool pprof -alloc_objects mem.prof # Allocation count
go tool pprof -inuse_objects mem.prof # Object count in use
```

### Finding Memory Leaks

```go
// In your test
func TestMemoryLeak(t *testing.T) {
    var m runtime.MemStats
    
    // Force GC and get baseline
    runtime.GC()
    runtime.ReadMemStats(&m)
    baseline := m.HeapAlloc
    
    // Run your code
    for i := 0; i < 1000; i++ {
        doSomething()
    }
    
    // Force GC and check
    runtime.GC()
    runtime.ReadMemStats(&m)
    after := m.HeapAlloc
    
    if after > baseline*2 {
        t.Errorf("possible memory leak: before=%d, after=%d", baseline, after)
    }
}
```

---

## Goroutine Profiling

Find goroutine leaks:

```bash
# Get goroutine profile
curl http://localhost:8080/debug/pprof/goroutine?debug=1

# Or use pprof
go tool pprof http://localhost:8080/debug/pprof/goroutine
```

### Blocking Profile

Enable and analyze blocking:

```go
import "runtime"

func init() {
    runtime.SetBlockProfileRate(1) // Enable block profiling
}
```

```bash
go tool pprof http://localhost:8080/debug/pprof/block
```

---

## Practical Profiling Workflow

### 1. Identify the Problem

```bash
# Is it CPU-bound?
go tool pprof -http=:8081 cpu.prof

# Is it memory-bound?
go tool pprof -http=:8081 mem.prof

# Are goroutines blocked?
go tool pprof -http=:8081 http://localhost:8080/debug/pprof/goroutine
```

### 2. Find the Hot Spot

```
(pprof) top10
(pprof) list suspiciousFunction
```

### 3. Analyze Call Graph

```
(pprof) web
```

### 4. Make Changes and Compare

```bash
# Before
go test -bench=BenchmarkHot -cpuprofile=before.prof

# After changes
go test -bench=BenchmarkHot -cpuprofile=after.prof

# Compare
go tool pprof -base=before.prof after.prof
```

---

## Example: Finding a Performance Bug

```go
// Slow code
func ProcessStrings(strs []string) []string {
    var result []string
    for _, s := range strs {
        result = append(result, strings.ToUpper(s))
    }
    return result
}
```

Profile shows `runtime.growslice` is hot. Fix:

```go
// Optimized: Pre-allocate slice
func ProcessStrings(strs []string) []string {
    result := make([]string, 0, len(strs)) // Pre-allocate!
    for _, s := range strs {
        result = append(result, strings.ToUpper(s))
    }
    return result
}
```

---

## Security Considerations

**Never expose pprof in production without protection!**

```go
// Protected pprof endpoint
func main() {
    // Main application on public port
    go http.ListenAndServe(":8080", publicRouter())
    
    // pprof on internal port only
    pprofMux := http.NewServeMux()
    pprofMux.HandleFunc("/debug/pprof/", pprof.Index)
    pprofMux.HandleFunc("/debug/pprof/profile", pprof.Profile)
    pprofMux.HandleFunc("/debug/pprof/heap", pprof.Handler("heap").ServeHTTP)
    
    // Only accessible from localhost or internal network
    http.ListenAndServe("127.0.0.1:6060", pprofMux)
}
```

---

## Exercises

### Exercise 4.1: CPU Profile Analysis

Profile this code and find the bottleneck:

```go
func ProcessLog(lines []string) map[string]int {
    counts := make(map[string]int)
    for _, line := range lines {
        for _, word := range strings.Split(line, " ") {
            word = strings.ToLower(strings.Trim(word, ".,!?"))
            counts[word]++
        }
    }
    return counts
}
```

### Exercise 4.2: Memory Profile

Profile and optimize:

```go
func GenerateReport(users []User) string {
    report := ""
    for _, u := range users {
        report += fmt.Sprintf("Name: %s, Email: %s\n", u.Name, u.Email)
    }
    return report
}
```

### Exercise 4.3: HTTP Profiling

1. Add pprof endpoints to your Week 5 Task API
2. Load test with `hey` or `wrk`
3. Analyze the profile and find any bottlenecks

---

## Key Takeaways

1. **Start with benchmarks**: Profile what you can measure
2. **CPU vs Memory**: Different profiles for different problems
3. **Use flame graphs**: Visual identification of hot paths
4. **Compare before/after**: Use `-base` flag for diff
5. **Secure pprof**: Never expose in production publicly

---

## Next Lesson
[Static Analysis & Linting →](./05-static-analysis.md)

