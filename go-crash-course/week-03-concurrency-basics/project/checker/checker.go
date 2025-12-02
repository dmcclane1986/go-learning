// Package checker provides concurrent link checking functionality.
package checker

import (
	"context"
	"net/http"
	"sync"
	"time"
)

// Config holds checker configuration.
type Config struct {
	Workers   int           // Number of concurrent workers
	MaxDepth  int           // Maximum crawl depth
	Timeout   time.Duration // Per-request timeout
	RateLimit time.Duration // Minimum time between requests to same host
	UserAgent string        // User agent for requests
}

// DefaultConfig returns sensible defaults.
func DefaultConfig() Config {
	return Config{
		Workers:   5,
		MaxDepth:  2,
		Timeout:   10 * time.Second,
		RateLimit: 100 * time.Millisecond,
		UserAgent: "LinkChecker/1.0",
	}
}

// CheckRequest represents a URL to check.
type CheckRequest struct {
	URL       string
	Depth     int
	ParentURL string
}

// CheckResult represents the result of checking a URL.
type CheckResult struct {
	URL        string
	ParentURL  string
	StatusCode int
	Error      error
	Links      []string
	Duration   time.Duration
	Depth      int
}

// LinkChecker performs concurrent link checking.
type LinkChecker struct {
	config  Config
	fetcher *Fetcher
	seen    map[string]bool
	seenMu  sync.RWMutex
}

// New creates a new LinkChecker with the given configuration.
func New(config Config) *LinkChecker {
	client := &http.Client{
		Timeout: config.Timeout,
		CheckRedirect: func(req *http.Request, via []*http.Request) error {
			if len(via) >= 10 {
				return http.ErrUseLastResponse
			}
			return nil
		},
	}

	return &LinkChecker{
		config:  config,
		fetcher: NewFetcher(client, config.UserAgent),
		seen:    make(map[string]bool),
	}
}

// Check starts checking from the given URL and returns all results.
func (lc *LinkChecker) Check(ctx context.Context, startURL string) []CheckResult {
	jobs := make(chan CheckRequest, 1000)
	results := make(chan CheckResult, 1000)

	// Start workers
	var wg sync.WaitGroup
	for i := 0; i < lc.config.Workers; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			lc.worker(ctx, jobs, results)
		}()
	}

	// Track pending jobs
	var pending int32
	var pendingMu sync.Mutex

	addJob := func(job CheckRequest) {
		pendingMu.Lock()
		pending++
		pendingMu.Unlock()
		jobs <- job
	}

	completeJob := func() {
		pendingMu.Lock()
		pending--
		done := pending == 0
		pendingMu.Unlock()
		if done {
			close(jobs)
		}
	}

	// Start with the initial URL
	if lc.markSeen(startURL) {
		addJob(CheckRequest{URL: startURL, Depth: 0, ParentURL: ""})
	}

	// Collect results
	var allResults []CheckResult
	var resultsMu sync.Mutex

	// Result collector goroutine
	done := make(chan struct{})
	go func() {
		defer close(done)
		for result := range results {
			resultsMu.Lock()
			allResults = append(allResults, result)
			resultsMu.Unlock()

			// Queue discovered links
			if result.Depth < lc.config.MaxDepth && result.Error == nil {
				for _, link := range result.Links {
					if lc.markSeen(link) {
						addJob(CheckRequest{
							URL:       link,
							Depth:     result.Depth + 1,
							ParentURL: result.URL,
						})
					}
				}
			}

			completeJob()
		}
	}()

	// Wait for workers to finish
	wg.Wait()
	close(results)

	// Wait for result collection
	<-done

	return allResults
}

// worker processes URLs from the jobs channel.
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

// checkURL fetches and parses a single URL.
func (lc *LinkChecker) checkURL(ctx context.Context, job CheckRequest) CheckResult {
	start := time.Now()

	result := CheckResult{
		URL:       job.URL,
		ParentURL: job.ParentURL,
		Depth:     job.Depth,
	}

	// Fetch the URL
	statusCode, body, err := lc.fetcher.Fetch(ctx, job.URL)
	result.StatusCode = statusCode
	result.Error = err
	result.Duration = time.Since(start)

	// Parse links if successful and it's HTML
	if err == nil && statusCode == http.StatusOK && len(body) > 0 {
		links, _ := ParseLinks(job.URL, body)
		result.Links = links
	}

	return result
}

// markSeen marks a URL as seen and returns true if it's the first time.
func (lc *LinkChecker) markSeen(url string) bool {
	lc.seenMu.Lock()
	defer lc.seenMu.Unlock()

	if lc.seen[url] {
		return false
	}
	lc.seen[url] = true
	return true
}
