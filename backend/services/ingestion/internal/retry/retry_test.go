package retry

import (
	"testing"
	"time"
)

func TestBackoffGrowsAndCaps(t *testing.T) {
	prev := time.Duration(0)
	for attempt := 1; attempt <= 10; attempt++ {
		d := Backoff(attempt)
		if d <= 0 {
			t.Fatalf("attempt %d: non-positive delay", attempt)
		}
		if d > maxDelay {
			t.Fatalf("attempt %d: delay %s exceeds cap", attempt, d)
		}
		// Monotonic while uncapped; once the cap kicks in, jitter randomises
		// within [maxDelay/2, maxDelay) — still bounded, no regression guard.
		uncapped := baseDelay << (attempt - 1)
		if uncapped <= maxDelay && d < prev {
			t.Fatalf("attempt %d: delay regressed (%s < %s)", attempt, d, prev)
		}
		prev = d
	}
	for i := 0; i < 50; i++ {
		if got := Backoff(20); got < maxDelay/2 || got > maxDelay {
			t.Fatalf("capped delay out of band: %s", got)
		}
	}
}

func TestDelayPrefersProviderHint(t *testing.T) {
	if got := Delay(1, 30*time.Second); got != 30*time.Second {
		t.Fatalf("expected provider hint to win, got %s", got)
	}
	if got := Delay(1, 0); got <= 0 {
		t.Fatal("expected positive backoff when no hint")
	}
}

func TestRetryable(t *testing.T) {
	if !Retryable(1) || !Retryable(MaxAttempts-1) {
		t.Fatal("early attempts should be retryable")
	}
	if Retryable(MaxAttempts) || Retryable(MaxAttempts+1) {
		t.Fatal("attempts beyond cap must not retry")
	}
}
