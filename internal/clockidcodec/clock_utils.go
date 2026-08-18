package clockidcodec

import "time"

// RetryClock wraps a clock with retry logic for transient time-dependent operations.
type RetryClock struct {
	inner Clock
}

// NewRetryClock creates a retry clock.
func NewRetryClock(inner Clock) *RetryClock {
	return &RetryClock{inner: inner}
}

// Now returns the current time from the underlying clock.
func (r *RetryClock) Now() time.Time {
	return r.inner.Now()
}

// WaitUntil retries until the given time or returns an error.
func (r *RetryClock) WaitUntil(t time.Time, maxWait time.Duration) error {
	deadline := time.Now().Add(maxWait)
	for time.Now().Before(deadline) {
		if r.Now().After(t) || r.Now().Equal(t) {
			return nil
		}
		time.Sleep(time.Millisecond * 10)
	}
	return ErrTimeout
}

// ErrTimeout indicates timeout.
var ErrTimeout = &timeoutError{}

type timeoutError struct{}

func (e *timeoutError) Error() string { return "timeout waiting for clock" }
