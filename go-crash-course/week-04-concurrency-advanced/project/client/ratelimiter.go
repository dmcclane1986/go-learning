package client

import (
	"context"
	"sync"
	"time"
)

// RateLimiter implements a token bucket rate limiter
type RateLimiter struct {
	tokens     chan struct{}
	ticker     *time.Ticker
	stopCh     chan struct{}
	stopOnce   sync.Once
	refillRate int
}

// NewRateLimiter creates a rate limiter that allows n requests per second
func NewRateLimiter(requestsPerSec int) *RateLimiter {
	rl := &RateLimiter{
		tokens:     make(chan struct{}, requestsPerSec),
		ticker:     time.NewTicker(time.Second / time.Duration(requestsPerSec)),
		stopCh:     make(chan struct{}),
		refillRate: requestsPerSec,
	}

	// Fill initial tokens
	for i := 0; i < requestsPerSec; i++ {
		rl.tokens <- struct{}{}
	}

	// Start token refill goroutine
	go rl.refill()

	return rl
}

// refill adds tokens at the configured rate
func (rl *RateLimiter) refill() {
	for {
		select {
		case <-rl.stopCh:
			return
		case <-rl.ticker.C:
			select {
			case rl.tokens <- struct{}{}:
				// Token added successfully
			default:
				// Bucket is full, discard token
			}
		}
	}
}

// Wait blocks until a token is available or context is cancelled
func (rl *RateLimiter) Wait(ctx context.Context) error {
	select {
	case <-rl.tokens:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	case <-rl.stopCh:
		return context.Canceled
	}
}

// Stop shuts down the rate limiter
func (rl *RateLimiter) Stop() {
	rl.stopOnce.Do(func() {
		close(rl.stopCh)
		rl.ticker.Stop()
	})
}

// TryAcquire attempts to get a token without blocking
func (rl *RateLimiter) TryAcquire() bool {
	select {
	case <-rl.tokens:
		return true
	default:
		return false
	}
}

