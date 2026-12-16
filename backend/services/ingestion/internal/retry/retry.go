// Package retry provides bounded exponential backoff with jitter for
// connector failures and provider rate limits (spec §10.4, §13).
package retry

import (
	"math/rand/v2"
	"time"
)

const (
	baseDelay = 500 * time.Millisecond
	maxDelay  = 2 * time.Minute
	// MaxAttempts caps a single job's retries before it's marked failed.
	MaxAttempts = 5
)

// Backoff returns the delay before retry attempt n (1-based).
// Exponential with ±25% jitter; respects ErrRateLimited.RetryAfter.
func Backoff(attempt int) time.Duration {
	if attempt < 1 {
		attempt = 1
	}
	d := baseDelay << (attempt - 1)
	if d > maxDelay {
		d = maxDelay
	}
	jitter := time.Duration(rand.Int64N(int64(d) / 2))
	return d/2 + jitter
}

// Delay picks the greater of the connector's hint and our backoff.
func Delay(attempt int, hint time.Duration) time.Duration {
	d := Backoff(attempt)
	if hint > d {
		return hint
	}
	return d
}

// Retryable reports whether a job may be attempted again.
func Retryable(attempt int) bool { return attempt < MaxAttempts }
