// Package ratelimit implements a token-bucket rate limiter, a per-key limiter,
// and HTTP middleware built on them.
package ratelimit

import (
	"errors"
	"net/http"
	"time"
)

// ErrInvalidConfig is returned when rate <= 0 or burst < 1.
var ErrInvalidConfig = errors.New("ratelimit: rate must be > 0 and burst >= 1")

// Clock lets tests control time. Production code passes nil to use the real clock.
type Clock interface {
	Now() time.Time
}

// TokenBucket allows `rate` events per second on average, with bursts of up to `burst`.
// It starts full. It is safe for concurrent use.
type TokenBucket struct {
	// TODO: your fields
}

// NewTokenBucket validates the config. A nil clock means the real time.
func NewTokenBucket(rate float64, burst int, clock Clock) (*TokenBucket, error) {
	// TODO: implement
	return &TokenBucket{}, nil
}

// Allow reports whether one event may happen now, consuming a token if so.
func (b *TokenBucket) Allow() bool {
	// TODO: implement
	return false
}

// AllowN reports whether n events may happen now. It consumes tokens only on success.
// n < 1 or n > burst always returns false.
func (b *TokenBucket) AllowN(n int) bool {
	// TODO: implement
	return false
}

// Tokens returns the number of tokens available now (after refilling).
func (b *TokenBucket) Tokens() float64 {
	// TODO: implement
	return 0
}

// RetryAfter returns how long until one token is available (0 if one is available now).
func (b *TokenBucket) RetryAfter() time.Duration {
	// TODO: implement
	return 0
}

// KeyedLimiter keeps one TokenBucket per key (e.g. per user or IP). Safe for concurrent use.
type KeyedLimiter struct {
	// TODO: your fields
}

// NewKeyed validates the config like NewTokenBucket.
func NewKeyed(rate float64, burst int, clock Clock) (*KeyedLimiter, error) {
	// TODO: implement
	return &KeyedLimiter{}, nil
}

// Allow consumes a token from key's bucket. If denied, retryAfter says when to try again.
func (k *KeyedLimiter) Allow(key string) (ok bool, retryAfter time.Duration) {
	// TODO: implement
	return false, 0
}

// Len returns the number of keys being tracked.
func (k *KeyedLimiter) Len() int {
	// TODO: implement
	return 0
}

// Cleanup forgets keys not used for at least idle, returning how many were removed.
// Without it, a server seeing millions of distinct IPs leaks memory.
func (k *KeyedLimiter) Cleanup(idle time.Duration) int {
	// TODO: implement
	return 0
}

// Middleware rate-limits requests by key(r). Rejected requests get
// 429 Too Many Requests, a "Retry-After" header in whole seconds (rounded up, min 1),
// and the body "rate limit exceeded\n".
func Middleware(l *KeyedLimiter, key func(*http.Request) string) func(http.Handler) http.Handler {
	// TODO: implement
	return func(next http.Handler) http.Handler { return next }
}
