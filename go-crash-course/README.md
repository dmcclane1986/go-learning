# 9-Week Go Mastery Crash Course

A comprehensive, hands-on Go programming course designed for experienced developers (especially those with Python background) who want to master Go quickly.

## Course Overview

- **Duration**: 9 weeks
- **Time Commitment**: 18-24 hours/week (3-4 hrs/day × 6 days)
- **Format**: Lessons + Exercises + Weekly Projects
- **Prerequisites**: Programming experience (Python or similar)

## Course Structure

### Week 1: Go Foundations & Mental Model Shift
**Goal**: Establish Go environment and understand key paradigm shifts from Python

- Toolchain setup (go mod, go build, go run, go fmt)
- Syntax speedrun with Python comparisons
- Pointers demystified
- Structs & methods
- Packages & visibility

**Project**: Multi-file CLI calculator with history

---

### Week 2: The Interface Philosophy
**Goal**: Master Go's most powerful abstraction

- Interface fundamentals (implicit satisfaction)
- Standard library interfaces (io.Reader, io.Writer, error)
- Composition over inheritance
- Type assertions & type switches
- The empty interface and when to avoid it

**Project**: Pluggable file processor (read from file/stdin/URL, output to file/stdout)

---

### Week 3: Concurrency Part 1 - Goroutines & Channels
**Goal**: Understand Go's killer feature

- Goroutines (the Go scheduler explained)
- Channels fundamentals
- Buffered vs unbuffered channels
- Channel patterns: fan-out, fan-in, pipelines
- Select statement for multiplexing

**Project**: Concurrent web link checker

---

### Week 4: Concurrency Part 2 - Synchronization
**Goal**: Handle shared state and complex coordination

- The sync package (Mutex, RWMutex, Once)
- WaitGroups for coordination
- Context for cancellation and timeouts
- Worker pool pattern
- Common pitfalls: race conditions, deadlocks

**Project**: Rate-limited parallel API client with graceful shutdown

---

### Week 5: Building Web Services
**Goal**: Build production-quality HTTP services

- net/http deep dive
- Request/Response lifecycle
- Middleware patterns
- JSON encoding/decoding
- HTTP client best practices

**Project**: REST API for task manager with middleware stack

---

### Week 6: Testing & Professional Tooling
**Goal**: Write testable code and use Go's tooling ecosystem

- Testing fundamentals (table-driven tests)
- Mocking strategies with interfaces
- Benchmarking with testing.B
- Profiling (pprof)
- Static analysis (go vet, golangci-lint)

**Project**: Add comprehensive tests to Week 5's API

---

### Week 7: Data Persistence & Databases
**Goal**: Work with databases the Go way

- database/sql fundamentals
- Transactions and error handling
- Query builders (sqlx, squirrel)
- ORMs (GORM)
- Repository pattern and migrations

**Project**: Extend task API with SQLite persistence

---

### Week 8: Advanced Language Features
**Goal**: Master Go 1.18+ generics and advanced patterns

- Generics fundamentals (type parameters, constraints)
- Building generic data structures
- Reflection basics
- Code generation with go generate
- Unsafe and CGO (when necessary)

**Project**: Generic concurrent cache with TTL

---

### Week 9: Production-Ready Go & Capstone
**Goal**: Deploy confident, production-quality applications

- Error handling patterns (wrapping, custom types)
- Structured logging (slog)
- Configuration management
- Docker containerization
- Graceful shutdown patterns

**Capstone Project**: Production-ready microservice combining all concepts

---

## Getting Started

1. **Install Go**: https://go.dev/dl/
2. **Set up your editor**: VS Code with Go extension recommended
3. **Clone this course**: Work through each week sequentially

```bash
# Navigate to a week
cd go-crash-course/week-01-foundations

# Read the lessons in order
# Complete the exercises
# Build the project
```

## Directory Structure

```
go-crash-course/
├── week-01-foundations/
│   ├── lessons/
│   │   ├── 01-toolchain-setup.md
│   │   ├── 02-syntax-speedrun.md
│   │   └── ...
│   ├── exercises/
│   │   └── exercises.md
│   └── project/
│       └── ... (calculator CLI)
├── week-02-interfaces/
├── week-03-concurrency-basics/
├── week-04-concurrency-advanced/
├── week-05-web-services/
├── week-06-testing/
├── week-07-databases/
├── week-08-advanced/
├── week-09-production/
└── README.md
```

## Learning Philosophy

1. **Python-to-Go bridges**: Each lesson highlights similarities and differences
2. **Teach-ready depth**: Understand "why", not just "how"
3. **Progressive projects**: Skills compound week over week
4. **Day-friendly chunks**: Lessons complete in 30-60 minute sessions
5. **No unfinished work**: Projects scoped to complete within the week

## Tips for Success

1. **Type everything**: Don't copy-paste code examples
2. **Break things**: Modify examples to see what happens
3. **Use the playground**: https://go.dev/play/ for quick experiments
4. **Read standard library**: Go's stdlib is excellent learning material
5. **Ask questions**: Don't move on with confusion

## Resources

- [Official Go Documentation](https://go.dev/doc/)
- [Go by Example](https://gobyexample.com/)
- [Effective Go](https://go.dev/doc/effective_go)
- [Go Proverbs](https://go-proverbs.github.io/)
- [The Go Blog](https://go.dev/blog/)

## After the Course

You'll be able to:
- Write idiomatic Go code confidently
- Build concurrent, scalable applications
- Create production-ready web services
- Test, benchmark, and profile Go programs
- Work with databases and external services
- Deploy Go applications in containers

**Welcome to Go!** 🎉

