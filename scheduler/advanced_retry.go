package scheduler

import (
	"context"
	"errors"
	"math"
	"math/rand"
	"sync"
	"time"
)

// RetryPolicy defines parameters for retry with backoff and jitter.
type RetryPolicy struct {
	MaxAttempts    int
	InitialDelay   time.Duration
	MaxDelay       time.Duration
	BackoffFactor  float64
	Jitter         float64
	ResetOnSuccess bool
}

// DefaultRetryPolicy returns a conservative retry policy.
func DefaultRetryPolicy() RetryPolicy {
	return RetryPolicy{
		MaxAttempts:    5,
		InitialDelay:   100 * time.Millisecond,
		MaxDelay:       30 * time.Second,
		BackoffFactor:  2.0,
		Jitter:         0.1,
		ResetOnSuccess: true,
	}
}

// Validate ensures retry policy parameters are sane.
func (p RetryPolicy) Validate() error {
	if p.MaxAttempts <= 0 {
		return errors.New("max attempts must be positive")
	}
	if p.InitialDelay <= 0 {
		return errors.New("initial delay must be positive")
	}
	if p.MaxDelay < p.InitialDelay {
		return errors.New("max delay less than initial delay")
	}
	if p.BackoffFactor < 1.0 {
		return errors.New("backoff factor must be >= 1")
	}
	if p.Jitter < 0 || p.Jitter > 1 {
		return errors.New("jitter must be between 0 and 1")
	}
	return nil
}

// RetryWithPolicy runs fn with advanced retry policy, returning last error after attempts.
func RetryWithPolicy(ctx context.Context, policy RetryPolicy, fn func(ctx context.Context) error) error {
	if err := policy.Validate(); err != nil {
		return err
	}
	var lastErr error
	attempt := 0
	delay := policy.InitialDelay
	for attempt < policy.MaxAttempts {
		if err := ctx.Err(); err != nil {
			return err
		}
		err := fn(ctx)
		if err == nil {
			if policy.ResetOnSuccess {
				attempt = 0
				delay = policy.InitialDelay
			}
			return nil
		}
		lastErr = err
		attempt++
		if attempt >= policy.MaxAttempts {
			break
		}
		jitterRange := float64(delay) * policy.Jitter
		jitter := time.Duration(rand.Float64() * jitterRange)
		sleep := delay + jitter
		if sleep > policy.MaxDelay {
			sleep = policy.MaxDelay
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(sleep):
		}
		delay = time.Duration(float64(delay) * policy.BackoffFactor)
		if delay > policy.MaxDelay {
			delay = policy.MaxDelay
		}
	}
	return lastErr
}

// CircuitBreaker is a simple circuit breaker for operations.
type CircuitBreaker struct {
	mu          sync.Mutex
	failures    int
	threshold   int
	open        bool
	lastFailure time.Time
	cooldown    time.Duration
}

// NewCircuitBreaker creates a circuit breaker.
func NewCircuitBreaker(threshold int, cooldown time.Duration) *CircuitBreaker {
	return &CircuitBreaker{threshold: threshold, cooldown: cooldown}
}

// Allow returns error if circuit is open.
func (cb *CircuitBreaker) Allow() error {
	cb.mu.Lock()
	defer cb.mu.Unlock()
	if cb.open {
		if time.Since(cb.lastFailure) > cb.cooldown {
			cb.open = false
			cb.failures = 0
			return nil
		}
		return ErrCircuitOpen
	}
	return nil
}

// RecordFailure records a failure and opens circuit if threshold reached.
func (cb *CircuitBreaker) RecordFailure() {
	cb.mu.Lock()
	defer cb.mu.Unlock()
	cb.failures++
	cb.lastFailure = time.Now()
	if cb.failures >= cb.threshold {
		cb.open = true
	}
}

// RecordSuccess resets failures.
func (cb *CircuitBreaker) RecordSuccess() {
	cb.mu.Lock()
	defer cb.mu.Unlock()
	cb.failures = 0
	cb.open = false
}

var ErrCircuitOpen = errors.New("circuit breaker open")

// ConcurrencyLimiter limits concurrent execution.
type ConcurrencyLimiter struct {
	sem chan struct{}
}

// NewConcurrencyLimiter creates limiter with max concurrency.
func NewConcurrencyLimiter(max int) *ConcurrencyLimiter {
	if max < 1 {
		max = 1
	}
	return &ConcurrencyLimiter{sem: make(chan struct{}, max)}
}

// Acquire blocks until a slot is available or context canceled.
func (l *ConcurrencyLimiter) Acquire(ctx context.Context) error {
	select {
	case l.sem <- struct{}{}:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

// Release frees a slot.
func (l *ConcurrencyLimiter) Release() {
	<-l.sem
}

// RunWithLimit runs fn with concurrency limit.
func (l *ConcurrencyLimiter) RunWithLimit(ctx context.Context, fn func() error) error {
	if err := l.Acquire(ctx); err != nil {
		return err
	}
	defer l.Release()
	return fn()
}

// ExponentialBackoff calculates delay for attempt.
func ExponentialBackoff(initial time.Duration, factor float64, attempt int, max time.Duration) time.Duration {
	if attempt < 0 {
		attempt = 0
	}
	delay := initial
	for i := 0; i < attempt; i++ {
		delay = time.Duration(float64(delay) * factor)
		if delay >= max {
			return max
		}
	}
	if delay > max {
		return max
	}
	return delay
}

// MinDuration returns the smaller of two durations.
func MinDuration(a, b time.Duration) time.Duration {
	if a < b {
		return a
	}
	return b
}

// MaxDuration returns the larger of two durations.
func MaxDuration(a, b time.Duration) time.Duration {
	if a > b {
		return a
	}
	return b
}

var _ = math.MaxInt64 // keep import math used
