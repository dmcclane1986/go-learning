package client

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"sync"
	"time"
)

// Config holds the client configuration
type Config struct {
	BaseURL        string
	RequestsPerSec int
	NumWorkers     int
	Timeout        time.Duration
}

// Job represents a single API request to be made
type Job struct {
	ID       int
	Endpoint string
	Method   string
	Body     io.Reader
}

// Result represents the outcome of a job
type Result struct {
	JobID      int
	Endpoint   string
	StatusCode int
	Body       []byte
	Duration   time.Duration
	Error      error
}

// Client is a rate-limited HTTP client with worker pool
type Client struct {
	config     Config
	httpClient *http.Client
	limiter    *RateLimiter
	wg         sync.WaitGroup
}

// New creates a new rate-limited client
func New(cfg Config) *Client {
	return &Client{
		config: cfg,
		httpClient: &http.Client{
			Timeout: cfg.Timeout,
		},
		limiter: NewRateLimiter(cfg.RequestsPerSec),
	}
}

// Execute runs all jobs through the worker pool with rate limiting
func (c *Client) Execute(ctx context.Context, jobs []Job) <-chan Result {
	jobsCh := make(chan Job, len(jobs))
	resultsCh := make(chan Result, len(jobs))

	// Start workers
	for i := 0; i < c.config.NumWorkers; i++ {
		c.wg.Add(1)
		go c.worker(ctx, i+1, jobsCh, resultsCh)
	}

	// Send jobs to workers
	go func() {
		for _, job := range jobs {
			select {
			case jobsCh <- job:
			case <-ctx.Done():
				break
			}
		}
		close(jobsCh)
	}()

	// Close results channel when all workers are done
	go func() {
		c.wg.Wait()
		close(resultsCh)
	}()

	return resultsCh
}

// worker processes jobs from the jobs channel
func (c *Client) worker(ctx context.Context, id int, jobs <-chan Job, results chan<- Result) {
	defer c.wg.Done()

	for job := range jobs {
		// Check for cancellation before processing
		select {
		case <-ctx.Done():
			results <- Result{
				JobID:    job.ID,
				Endpoint: job.Endpoint,
				Error:    ctx.Err(),
			}
			continue
		default:
		}

		// Wait for rate limiter
		if err := c.limiter.Wait(ctx); err != nil {
			results <- Result{
				JobID:    job.ID,
				Endpoint: job.Endpoint,
				Error:    err,
			}
			continue
		}

		// Execute the request
		result := c.doRequest(ctx, job)
		results <- result
	}
}

// doRequest executes a single HTTP request
func (c *Client) doRequest(ctx context.Context, job Job) Result {
	start := time.Now()

	url := c.config.BaseURL + job.Endpoint
	req, err := http.NewRequestWithContext(ctx, job.Method, url, job.Body)
	if err != nil {
		return Result{
			JobID:    job.ID,
			Endpoint: job.Endpoint,
			Error:    fmt.Errorf("creating request: %w", err),
			Duration: time.Since(start),
		}
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return Result{
			JobID:    job.ID,
			Endpoint: job.Endpoint,
			Error:    fmt.Errorf("executing request: %w", err),
			Duration: time.Since(start),
		}
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return Result{
			JobID:      job.ID,
			Endpoint:   job.Endpoint,
			StatusCode: resp.StatusCode,
			Error:      fmt.Errorf("reading response: %w", err),
			Duration:   time.Since(start),
		}
	}

	return Result{
		JobID:      job.ID,
		Endpoint:   job.Endpoint,
		StatusCode: resp.StatusCode,
		Body:       body,
		Duration:   time.Since(start),
	}
}

// Close shuts down the client
func (c *Client) Close() {
	c.limiter.Stop()
}

