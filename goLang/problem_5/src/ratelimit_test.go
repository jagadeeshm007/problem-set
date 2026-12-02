package ratelimit

import (
	"errors"
	"math"
	"net/http"
	"net/http/httptest"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

// fakeClock only moves when the test calls Advance. Safe for concurrent use.
type fakeClock struct {
	mu  sync.Mutex
	now time.Time
}

func newFakeClock() *fakeClock { return &fakeClock{now: time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)} }

func (c *fakeClock) Now() time.Time {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.now
}

func (c *fakeClock) Advance(d time.Duration) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.now = c.now.Add(d)
}

func mustBucket(t *testing.T, rate float64, burst int, c Clock) *TokenBucket {
	t.Helper()
	b, err := NewTokenBucket(rate, burst, c)
	if err != nil {
		t.Fatalf("NewTokenBucket(%v, %d): %v", rate, burst, err)
	}
	return b
}

func countAllowed(b *TokenBucket, attempts int) int {
	n := 0
	for range attempts {
		if b.Allow() {
			n++
		}
	}
	return n
}

func TestNewTokenBucket_Invalid(t *testing.T) {
	for _, tc := range []struct {
		rate  float64
		burst int
	}{{0, 1}, {-1, 1}, {1, 0}, {1, -5}} {
		if _, err := NewTokenBucket(tc.rate, tc.burst, nil); !errors.Is(err, ErrInvalidConfig) {
			t.Errorf("NewTokenBucket(%v, %d) err = %v, want ErrInvalidConfig", tc.rate, tc.burst, err)
		}
	}
}

func TestTokenBucket_StartsFullThenRefills(t *testing.T) {
	clk := newFakeClock()
	b := mustBucket(t, 2, 4, clk) // 2 tokens/s, burst 4

	if got := countAllowed(b, 10); got != 4 {
		t.Fatalf("initial burst allowed %d, want 4", got)
	}
	clk.Advance(500 * time.Millisecond) // +1 token
	if got := countAllowed(b, 10); got != 1 {
		t.Fatalf("after 500ms allowed %d, want 1", got)
	}
	clk.Advance(10 * time.Second) // refill caps at burst
	if got := countAllowed(b, 10); got != 4 {
		t.Fatalf("after 10s allowed %d, want 4 (capped at burst)", got)
	}
}

func TestTokenBucket_FractionalRate(t *testing.T) {
	clk := newFakeClock()
	b := mustBucket(t, 0.5, 1, clk) // one token every 2s
	if !b.Allow() {
		t.Fatal("first Allow should succeed")
	}
	clk.Advance(time.Second)
	if b.Allow() {
		t.Fatal("after 1s only half a token is available")
	}
	clk.Advance(time.Second)
	if !b.Allow() {
		t.Fatal("after 2s a full token should be available (did the failed Allow lose the half token?)")
	}
}

func TestTokenBucket_AllowN(t *testing.T) {
	clk := newFakeClock()
	b := mustBucket(t, 1, 5, clk)
	if b.AllowN(6) {
		t.Error("AllowN(n > burst) must be false")
	}
	if b.AllowN(0) || b.AllowN(-1) {
		t.Error("AllowN(n < 1) must be false")
	}
	if !b.AllowN(3) {
		t.Fatal("AllowN(3) with 5 tokens should succeed")
	}
	if b.AllowN(3) {
		t.Fatal("AllowN(3) with 2 tokens should fail")
	}
	if got := b.Tokens(); math.Abs(got-2) > 1e-9 {
		t.Errorf("Tokens() = %v, want 2 (a failed AllowN must not consume)", got)
	}
}

func TestTokenBucket_RetryAfter(t *testing.T) {
	clk := newFakeClock()
	b := mustBucket(t, 2, 1, clk)
	if d := b.RetryAfter(); d != 0 {
		t.Errorf("RetryAfter on full bucket = %v, want 0", d)
	}
	b.Allow()
	if d := b.RetryAfter(); absDur(d-500*time.Millisecond) > time.Millisecond {
		t.Errorf("RetryAfter = %v, want ~500ms", d)
	}
	clk.Advance(200 * time.Millisecond)
	if d := b.RetryAfter(); absDur(d-300*time.Millisecond) > time.Millisecond {
		t.Errorf("RetryAfter = %v, want ~300ms", d)
	}
}

func absDur(d time.Duration) time.Duration {
	if d < 0 {
		return -d
	}
	return d
}

func TestTokenBucket_ConcurrentExactlyBurst(t *testing.T) {
	b := mustBucket(t, 1, 50, newFakeClock()) // clock frozen: no refill
	var allowed atomic.Int32
	var wg sync.WaitGroup
	for range 200 {
		wg.Go(func() {
			if b.Allow() {
				allowed.Add(1)
			}
		})
	}
	wg.Wait()
	if got := allowed.Load(); got != 50 {
		t.Errorf("allowed %d of 200 concurrent requests, want exactly 50", got)
	}
}

func TestTokenBucket_RealClock(t *testing.T) {
	b := mustBucket(t, 1000, 1, nil)
	if !b.Allow() {
		t.Fatal("first Allow should succeed")
	}
	time.Sleep(20 * time.Millisecond)
	if !b.Allow() {
		t.Error("after 20ms at 1000/s a token should be back (is nil clock handled?)")
	}
}

func TestKeyed_IndependentKeys(t *testing.T) {
	clk := newFakeClock()
	k, err := NewKeyed(1, 2, clk)
	if err != nil {
		t.Fatal(err)
	}
	for i := range 2 {
		if ok, _ := k.Allow("alice"); !ok {
			t.Fatalf("alice request %d denied", i)
		}
	}
	ok, retry := k.Allow("alice")
	if ok {
		t.Fatal("alice's third request should be denied")
	}
	if absDur(retry-time.Second) > time.Millisecond {
		t.Errorf("retryAfter = %v, want ~1s", retry)
	}
	if ok, _ := k.Allow("bob"); !ok {
		t.Error("bob must not be affected by alice")
	}
	if k.Len() != 2 {
		t.Errorf("Len = %d, want 2", k.Len())
	}
	if _, err := NewKeyed(0, 1, clk); !errors.Is(err, ErrInvalidConfig) {
		t.Errorf("NewKeyed(0,1) err = %v, want ErrInvalidConfig", err)
	}
}

func TestKeyed_Cleanup(t *testing.T) {
	clk := newFakeClock()
	k, _ := NewKeyed(1, 1, clk)
	k.Allow("old1")
	k.Allow("old2")
	clk.Advance(time.Minute)
	k.Allow("fresh")

	if removed := k.Cleanup(30 * time.Second); removed != 2 {
		t.Errorf("Cleanup removed %d, want 2", removed)
	}
	if k.Len() != 1 {
		t.Errorf("Len after cleanup = %d, want 1", k.Len())
	}
}

func TestMiddleware(t *testing.T) {
	clk := newFakeClock()
	k, _ := NewKeyed(0.25, 1, clk) // 1 token per 4s
	var calls atomic.Int32
	h := Middleware(k, func(r *http.Request) string { return r.Header.Get("X-User") })(
		http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			calls.Add(1)
			w.WriteHeader(http.StatusOK)
		}))

	do := func(user string) *httptest.ResponseRecorder {
		req := httptest.NewRequest(http.MethodGet, "/", nil)
		req.Header.Set("X-User", user)
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		return rec
	}

	if rec := do("a"); rec.Code != http.StatusOK {
		t.Fatalf("first request: status %d, want 200", rec.Code)
	}
	rec := do("a")
	if rec.Code != http.StatusTooManyRequests {
		t.Fatalf("second request: status %d, want 429", rec.Code)
	}
	if got := rec.Header().Get("Retry-After"); got != "4" {
		t.Errorf("Retry-After = %q, want \"4\"", got)
	}
	if got := rec.Body.String(); got != "rate limit exceeded\n" {
		t.Errorf("body = %q", got)
	}
	if rec := do("b"); rec.Code != http.StatusOK {
		t.Errorf("other user: status %d, want 200", rec.Code)
	}
	if calls.Load() != 2 {
		t.Errorf("handler called %d times, want 2 (rejected requests must not reach it)", calls.Load())
	}
}

func BenchmarkTokenBucketParallel(b *testing.B) {
	tb, _ := NewTokenBucket(1e9, 1_000_000, nil)
	b.RunParallel(func(pb *testing.PB) {
		for pb.Next() {
			tb.Allow()
		}
	})
}
