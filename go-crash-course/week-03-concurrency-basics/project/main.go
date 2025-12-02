package main

import (
	"context"
	"flag"
	"fmt"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"linkchecker/checker"
)

func main() {
	workers := flag.Int("workers", 5, "Number of concurrent workers")
	depth := flag.Int("depth", 2, "Maximum crawl depth")
	timeout := flag.Duration("timeout", 10*time.Second, "Per-request timeout")
	overall := flag.Duration("overall", 5*time.Minute, "Overall timeout")
	quiet := flag.Bool("quiet", false, "Only show errors and broken links")
	flag.Parse()

	if flag.NArg() < 1 {
		fmt.Println("Usage: linkcheck [options] <url>")
		fmt.Println("\nOptions:")
		flag.PrintDefaults()
		fmt.Println("\nExamples:")
		fmt.Println("  linkcheck https://example.com")
		fmt.Println("  linkcheck -workers 10 -depth 3 https://golang.org")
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
		fmt.Println("\n\nShutting down gracefully...")
		cancel()
	}()

	// Create checker
	config := checker.Config{
		Workers:   *workers,
		MaxDepth:  *depth,
		Timeout:   *timeout,
		UserAgent: "LinkChecker/1.0 (Go)",
	}

	lc := checker.New(config)

	// Run check
	fmt.Printf("🔍 Checking %s\n", startURL)
	fmt.Printf("   Workers: %d, Max Depth: %d, Timeout: %s\n\n", *workers, *depth, *timeout)

	start := time.Now()
	results := lc.Check(ctx, startURL)
	elapsed := time.Since(start)

	// Print results
	printResults(results, *quiet)

	// Print timing
	fmt.Printf("\nCompleted in %s\n", elapsed.Round(time.Millisecond))
}

func printResults(results []checker.CheckResult, quiet bool) {
	var ok, broken, errors int

	for _, r := range results {
		if r.Error != nil {
			errors++
			fmt.Printf("❌ ERROR: %s\n", r.URL)
			fmt.Printf("   Error: %v\n", r.Error)
			if r.ParentURL != "" {
				fmt.Printf("   Found on: %s\n", r.ParentURL)
			}
		} else if r.StatusCode >= 400 {
			broken++
			fmt.Printf("⚠️  BROKEN [%d]: %s\n", r.StatusCode, r.URL)
			if r.ParentURL != "" {
				fmt.Printf("   Found on: %s\n", r.ParentURL)
			}
		} else if !quiet {
			ok++
			fmt.Printf("✓ [%d] %s (%s)\n", r.StatusCode, r.URL, r.Duration.Round(time.Millisecond))
		} else {
			ok++
		}
	}

	fmt.Println("\n" + strings.Repeat("─", 50))
	fmt.Println("Summary")
	fmt.Println(strings.Repeat("─", 50))
	fmt.Printf("Total URLs checked: %d\n", len(results))
	fmt.Printf("  ✓ OK:     %d\n", ok)
	fmt.Printf("  ⚠️ Broken: %d\n", broken)
	fmt.Printf("  ❌ Errors: %d\n", errors)
}
