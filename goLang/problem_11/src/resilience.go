// Package resilience implements the three patterns every service calling another
// service needs: retry with backoff, circuit breaker, and request coalescing (singleflight).
package resilience

import (
	"context"
	"errors"
	"time"
)

// ---------- Retry ----------

// ErrInvalidPolicy is returned by Retry when MaxAttempts < 1 or BaseDelay <= 0.
var ErrInvalidPolicy = errors.New("resilience: invalid retry policy")

// RetryPolicy configures Retry. Zero-value func fields get sensible defaults.
type RetryPolicy struct {
	MaxAttempts int           // total attempts, including the first one
	BaseDelay   time.Duration // delay cap for attempt 0 (before jitter)
	MaxDelay    time.Duration // upper bound for any delay (0 = no bound)

	// Retryable decides whether an error is worth retrying. nil = every error is retryable
	// (except errors wrapped with Permanent, which are never retried).
	Retryable func(error) bool
	// Sleep waits for d or until ctx is done (returning ctx.Err()). nil = real timer.
	Sleep func(ctx context.Context, d time.Duration) error
	// Rand returns a float in [0,1) used for jitter. nil = math/rand/v2.
	Rand func() float64
}

// Backoff returns the "full jitter" delay for a retry attempt (0-based):
//
//	r * min(maxDelay, base * 2^attempt)
//
// It must not overflow for huge attempt numbers. maxDelay == 0 means no cap.
func Backoff(attempt int, base, maxDelay time.Duration, r float64) time.Duration {
	// TODO: implement
	return 0
}

// Permanent wraps err so that Retry stops immediately. errors.Is/As must still see err.
func Permanent(err error) error {
	// TODO: implement
	return err
}

// Retry calls op until it succeeds, the error is not retryable, attempts run out, or ctx is done.
//   - success → nil
//   - non-retryable or Permanent error → that error (unwrappable to the original)
//   - attempts exhausted → an error that wraps the LAST error and mentions the attempt count
//   - ctx done while waiting → ctx.Err()
func Retry(ctx context.Context, p RetryPolicy, op func(context.Context) error) error {
	// TODO: implement
	return nil
}

// ---------- Circuit breaker ----------

// ErrOpen is returned without calling op when the breaker is open.
var ErrOpen = errors.New("resilience: circuit open")

// State of a Breaker.
type State int

const (
	Closed State = iota
	Open
	HalfOpen
)

func (s State) String() string {
	switch s {
	case Closed:
		return "closed"
	case Open:
		return "open"
	case HalfOpen:
		return "half-open"
	}
	return "unknown"
}

// Breaker stops calling a failing dependency for a while.
//
//	Closed   --threshold consecutive failures--> Open
//	Open     --openTimeout elapsed-->            HalfOpen
//	HalfOpen --1 trial call succeeds-->          Closed
//	HalfOpen --trial call fails-->               Open (timer restarts)
//
// In HalfOpen only ONE trial call may run at a time; concurrent callers get ErrOpen.
// Safe for concurrent use.
type Breaker struct {
	// TODO: your fields
}

// NewBreaker creates a closed breaker. now nil = time.Now.
func NewBreaker(threshold int, openTimeout time.Duration, now func() time.Time) *Breaker {
	// TODO: implement
	return &Breaker{}
}

// Call runs op through the breaker. When open it returns ErrOpen without calling op.
// op's own error is returned unchanged.
func (b *Breaker) Call(op func() error) error {
	// TODO: implement
	return op()
}

// State reports the current state (Open becomes HalfOpen once the timeout has elapsed).
func (b *Breaker) State() State {
	// TODO: implement
	return Closed
}

// ---------- Singleflight ----------

// Group de-duplicates concurrent calls with the same key: while one call for a key
// is in flight, other callers wait for it and share its result.
// The zero value is ready to use.
type Group[K comparable, V any] struct {
	// TODO: your fields
}

// Do runs fn once per key at a time. shared is true for callers that received
// another caller's result. After the call finishes, the next Do runs fn again.
func (g *Group[K, V]) Do(key K, fn func() (V, error)) (v V, err error, shared bool) {
	// TODO: implement
	v, err = fn()
	return v, err, false
}
