package main

import (
	"context"
	"flag"
	"fmt"
	"os"
	"os/signal"
	"syscall"
	"time"

	"ratelimited-client/client"
)

func main() {
	// Parse command line flags
	baseURL := flag.String("url", "https://jsonplaceholder.typicode.com", "Base URL for API")
	rps := flag.Int("rps", 5, "Requests per second limit")
	workers := flag.Int("workers", 3, "Number of concurrent workers")
	timeout := flag.Duration("timeout", 30*time.Second, "Request timeout")
	flag.Parse()

	// Create context with cancellation for graceful shutdown
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	// Handle shutdown signals
	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, syscall.SIGINT, syscall.SIGTERM)

	go func() {
		sig := <-sigCh
		fmt.Printf("\n🛑 Received %v signal, initiating graceful shutdown...\n", sig)
		cancel()
	}()

	// Create rate-limited client
	cfg := client.Config{
		BaseURL:        *baseURL,
		RequestsPerSec: *rps,
		NumWorkers:     *workers,
		Timeout:        *timeout,
	}

	apiClient := client.New(cfg)
	defer apiClient.Close()

	fmt.Printf("🚀 Rate-Limited API Client\n")
	fmt.Printf("   Base URL: %s\n", cfg.BaseURL)
	fmt.Printf("   Rate Limit: %d req/sec\n", cfg.RequestsPerSec)
	fmt.Printf("   Workers: %d\n", cfg.NumWorkers)
	fmt.Printf("   Timeout: %v\n", cfg.Timeout)
	fmt.Println("   Press Ctrl+C for graceful shutdown")
	fmt.Println()

	// Create jobs - fetch multiple resources
	jobs := []client.Job{
		{ID: 1, Endpoint: "/posts/1", Method: "GET"},
		{ID: 2, Endpoint: "/posts/2", Method: "GET"},
		{ID: 3, Endpoint: "/posts/3", Method: "GET"},
		{ID: 4, Endpoint: "/users/1", Method: "GET"},
		{ID: 5, Endpoint: "/users/2", Method: "GET"},
		{ID: 6, Endpoint: "/comments/1", Method: "GET"},
		{ID: 7, Endpoint: "/comments/2", Method: "GET"},
		{ID: 8, Endpoint: "/todos/1", Method: "GET"},
		{ID: 9, Endpoint: "/todos/2", Method: "GET"},
		{ID: 10, Endpoint: "/albums/1", Method: "GET"},
		{ID: 11, Endpoint: "/posts/4", Method: "GET"},
		{ID: 12, Endpoint: "/posts/5", Method: "GET"},
		{ID: 13, Endpoint: "/users/3", Method: "GET"},
		{ID: 14, Endpoint: "/users/4", Method: "GET"},
		{ID: 15, Endpoint: "/photos/1", Method: "GET"},
	}

	// Execute jobs with rate limiting
	results := apiClient.Execute(ctx, jobs)

	// Process results
	var succeeded, failed, cancelled int
	for result := range results {
		if result.Error != nil {
			if ctx.Err() != nil {
				cancelled++
				fmt.Printf("⚪ Job %d cancelled: %s\n", result.JobID, result.Endpoint)
			} else {
				failed++
				fmt.Printf("❌ Job %d failed: %s - %v\n", result.JobID, result.Endpoint, result.Error)
			}
		} else {
			succeeded++
			fmt.Printf("✅ Job %d completed: %s [%d] in %v\n",
				result.JobID, result.Endpoint, result.StatusCode, result.Duration)
		}
	}

	// Print summary
	fmt.Println()
	fmt.Printf("📊 Summary: %d succeeded, %d failed, %d cancelled\n",
		succeeded, failed, cancelled)
}

