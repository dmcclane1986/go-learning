# Week 3 Project: Concurrent Link Checker

## Overview

Build a concurrent web crawler that checks for broken links. This project applies all concurrency concepts: goroutines, channels, select, and fan-out/fan-in patterns.

## Features

1. **Concurrent Fetching**: Check multiple links simultaneously
2. **Depth Control**: Limit crawling depth
3. **Timeout Handling**: Per-request and overall timeouts
4. **Duplicate Detection**: Don't check the same URL twice
5. **Rate Limiting**: Don't overwhelm servers
6. **Graceful Shutdown**: Clean cancellation

## Project Structure

```
project/
├── go.mod
├── main.go
├── checker/
│   ├── checker.go    # Main link checker logic
│   ├── fetcher.go    # HTTP fetching
│   └── parser.go     # HTML link parsing
├── result/
│   └── result.go     # Result types
└── README.md
```

## Core Types

```go
// checker/checker.go

// CheckRequest represents a URL to check
type CheckRequest struct {
    URL      string
    Depth    int
    ParentURL string
}

// checker/result.go

// CheckResult represents the result of checking a URL
type CheckResult struct {
    URL        string
    ParentURL  string
    StatusCode int
    Error      error
    Links      []string      // Links found on this page
    Duration   time.Duration
}

// Config holds checker configuration
type Config struct {
    Workers     int           // Number of concurrent workers
    MaxDepth    int           // Maximum crawl depth
    Timeout     time.Duration // Per-request timeout
    RateLimit   time.Duration // Minimum time between requests to same host
    UserAgent   string        // User agent for requests
}
```

## Implementation Requirements

### Link Checker

```go
// checker/checker.go

type LinkChecker struct {
    config  Config
    client  *http.Client
    seen    map[string]bool
    seenMu  sync.RWMutex
    results []CheckResult
    resMu   sync.Mutex
}

func New(config Config) *LinkChecker

// Check starts checking from the given URL
// Returns all results when complete or context is cancelled
func (lc *LinkChecker) Check(ctx context.Context, startURL string) []CheckResult
```

### Fetcher

```go
// checker/fetcher.go

type Fetcher struct {
    client    *http.Client
    userAgent string
}

func NewFetcher(timeout time.Duration, userAgent string) *Fetcher

// Fetch retrieves a URL and returns status, body, and any error
func (f *Fetcher) Fetch(ctx context.Context, url string) (int, []byte, error)
```

### Parser

```go
// checker/parser.go

// ParseLinks extracts all links from HTML content
// baseURL is used to resolve relative links
func ParseLinks(baseURL string, body []byte) ([]string, error)
```

## Algorithm

```
1. Initialize:
   - Create jobs channel for URLs to check
   - Create results channel for check results
   - Create seen map for deduplication
   - Send starting URL to jobs

2. Start worker pool (fan-out):
   - Each worker:
     a. Receive URL from jobs channel
     b. Check if already seen (skip if so)
     c. Fetch URL with timeout
     d. Parse links from response
     e. Send result to results channel
     f. For each found link (if depth < maxDepth):
        - Send new job if not seen

3. Result collector (fan-in):
   - Receive all results
   - Build final report

4. Shutdown:
   - Context cancellation stops all workers
   - Wait for workers to finish
   - Return collected results
```

## Concurrency Design

```
                                ┌─────────────┐
                            ┌──▶│  Worker 1   │──┐
                            │   └─────────────┘  │
   ┌─────────────┐          │   ┌─────────────┐  │   ┌─────────────┐
   │   Jobs      │──────────┼──▶│  Worker 2   │──┼──▶│  Results    │
   │  Channel    │          │   └─────────────┘  │   │  Channel    │
   └─────────────┘          │   ┌─────────────┐  │   └─────────────┘
         ▲                  └──▶│  Worker 3   │──┘         │
         │                      └─────────────┘            │
         │                                                 │
         └─────────────────────────────────────────────────┘
                     New links discovered
```

## CLI Interface

```bash
# Basic usage
linkcheck https://example.com

# With options
linkcheck -workers 10 -depth 3 -timeout 10s https://example.com

# With output file
linkcheck -output report.txt https://example.com

# Quiet mode (only errors)
linkcheck -quiet https://example.com
```

## Example main.go

```go
package main

import (
    "context"
    "flag"
    "fmt"
    "os"
    "os/signal"
    "syscall"
    "time"

    "linkchecker/checker"
)

func main() {
    workers := flag.Int("workers", 5, "Number of concurrent workers")
    depth := flag.Int("depth", 2, "Maximum crawl depth")
    timeout := flag.Duration("timeout", 10*time.Second, "Per-request timeout")
    overall := flag.Duration("overall", 5*time.Minute, "Overall timeout")
    quiet := flag.Bool("quiet", false, "Only show errors")
    flag.Parse()

    if flag.NArg() < 1 {
        fmt.Println("Usage: linkcheck [options] <url>")
        flag.PrintDefaults()
        os.Exit(1)
    }

    startURL := flag.Arg(0)

    // Context with timeout and signal handling
    ctx, cancel := context.WithTimeout(context.Background(), *overall)
    defer cancel()

    // Handle Ctrl+C
    sigCh := make(chan os.Signal, 1)
    signal.Notify(sigCh, syscall.SIGINT, syscall.SIGTERM)
    go func() {
        <-sigCh
        fmt.Println("\nShutting down...")
        cancel()
    }()

    // Create checker
    config := checker.Config{
        Workers:   *workers,
        MaxDepth:  *depth,
        Timeout:   *timeout,
        UserAgent: "LinkChecker/1.0",
    }

    lc := checker.New(config)

    // Run check
    fmt.Printf("Checking %s (depth=%d, workers=%d)\n\n", startURL, *depth, *workers)
    results := lc.Check(ctx, startURL)

    // Print results
    printResults(results, *quiet)
}

func printResults(results []checker.CheckResult, quiet bool) {
    var ok, broken, errors int

    for _, r := range results {
        if r.Error != nil {
            errors++
            fmt.Printf("❌ ERROR: %s\n   %v\n", r.URL, r.Error)
        } else if r.StatusCode >= 400 {
            broken++
            fmt.Printf("⚠️  BROKEN [%d]: %s\n", r.StatusCode, r.URL)
            if r.ParentURL != "" {
                fmt.Printf("   Found on: %s\n", r.ParentURL)
            }
        } else if !quiet {
            ok++
            fmt.Printf("✓ OK [%d]: %s\n", r.StatusCode, r.URL)
        } else {
            ok++
        }
    }

    fmt.Printf("\n=== Summary ===\n")
    fmt.Printf("Total URLs checked: %d\n", len(results))
    fmt.Printf("OK: %d\n", ok)
    fmt.Printf("Broken: %d\n", broken)
    fmt.Printf("Errors: %d\n", errors)
}
```

## Hints

### Parsing Links

```go
import "golang.org/x/net/html"

func ParseLinks(baseURL string, body []byte) ([]string, error) {
    base, err := url.Parse(baseURL)
    if err != nil {
        return nil, err
    }

    doc, err := html.Parse(bytes.NewReader(body))
    if err != nil {
        return nil, err
    }

    var links []string
    var extract func(*html.Node)
    extract = func(n *html.Node) {
        if n.Type == html.ElementNode && n.Data == "a" {
            for _, attr := range n.Attr {
                if attr.Key == "href" {
                    link, err := url.Parse(attr.Val)
                    if err != nil {
                        continue
                    }
                    resolved := base.ResolveReference(link)
                    links = append(links, resolved.String())
                }
            }
        }
        for c := n.FirstChild; c != nil; c = c.NextSibling {
            extract(c)
        }
    }
    extract(doc)

    return links, nil
}
```

### Deduplication

```go
func (lc *LinkChecker) markSeen(url string) bool {
    lc.seenMu.Lock()
    defer lc.seenMu.Unlock()
    
    if lc.seen[url] {
        return false  // Already seen
    }
    lc.seen[url] = true
    return true  // First time seeing this URL
}
```

### Worker Implementation

```go
func (lc *LinkChecker) worker(ctx context.Context, jobs <-chan CheckRequest, results chan<- CheckResult) {
    for {
        select {
        case <-ctx.Done():
            return
        case job, ok := <-jobs:
            if !ok {
                return
            }
            
            result := lc.checkURL(ctx, job)
            
            select {
            case results <- result:
            case <-ctx.Done():
                return
            }
        }
    }
}
```

## Stretch Goals

1. **Robots.txt**: Respect robots.txt files
2. **Sitemap**: Parse and check sitemap.xml
3. **HTML Report**: Generate HTML report with charts
4. **Progress Bar**: Show real-time progress
5. **External Link Handling**: Different handling for external links
6. **Redirect Following**: Track redirect chains
7. **Performance Metrics**: Response time statistics

## Testing

Create test cases:

```go
func TestLinkChecker(t *testing.T) {
    // Create test server
    ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
        switch r.URL.Path {
        case "/":
            w.Write([]byte(`<a href="/page1">Page 1</a><a href="/page2">Page 2</a>`))
        case "/page1":
            w.Write([]byte(`<a href="/">Home</a>`))
        case "/page2":
            w.WriteHeader(404)
        }
    }))
    defer ts.Close()

    // Test
    lc := checker.New(checker.Config{Workers: 2, MaxDepth: 1})
    results := lc.Check(context.Background(), ts.URL)

    // Verify results
    // ...
}
```

## Submission Checklist

- [ ] Concurrent URL checking with configurable workers
- [ ] Depth limiting works correctly
- [ ] Duplicate URLs are not checked twice
- [ ] Timeouts work (per-request and overall)
- [ ] Graceful shutdown on Ctrl+C
- [ ] Broken links are detected and reported
- [ ] Results include parent URL for broken links
- [ ] Code is race-free (passes `go test -race`)
- [ ] Clean shutdown (no goroutine leaks)

## Learning Outcomes

By completing this project, you've demonstrated:

1. **Goroutines**: Managing multiple concurrent workers
2. **Channels**: Communication between producers and consumers
3. **Select**: Handling timeouts and cancellation
4. **Fan-out/Fan-in**: Distributing and collecting work
5. **Context**: Propagating cancellation
6. **Synchronization**: Safe access to shared state
7. **Real-world Go**: Building a practical tool

You're ready for Week 4: Advanced Concurrency Patterns!

