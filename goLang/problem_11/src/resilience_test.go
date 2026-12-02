package resilience

import (
	"context"
	"errors"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

func TestBackoff(t *testing.T) {
	base, maxD := 100*time.Millisecond, 2*time.Second
	tests := []struct {
		attempt int
		r       float64
		want    time.Duration
	}{
		{0, 1, 100 * time.Millisecond},
		{1, 1, 200 * time.Millisecond},
		{3, 1, 800 * time.Millisecond},
		{3, 0.5, 400 * time.Millisecond},
		{5, 1, 2 * time.Second},   // capped
		{200, 1, 2 * time.Second}, // must not overflow to a negative/garbage value
		{2, 0, 0},
	}
	for _, tc := range tests {
		if got := Backoff(tc.attempt, base, maxD, tc.r); got != tc.want {
			t.Errorf("Backoff(%d, r=%v) = %v, want %v", tc.attempt, tc.r, got, tc.want)
		}
	}
	if got := Backoff(70, time.Second, 0, 1); got <= 0 {
		t.Errorf("Backoff without cap overflowed: %v", got)
	}
}

// recorder is a fake Sleep that records requested delays without waiting.
type recorder struct {
	mu     sync.Mutex
	delays []time.Duration
}

func (r *recorder) sleep(ctx context.Context, d time.Duration) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.delays = append(r.delays, d)
	return ctx.Err()
}

func policy(rec *recorder) RetryPolicy {
	return RetryPolicy{
		MaxAttempts: 4, BaseDelay: 10 * time.Millisecond, MaxDelay: time.Second,
		Sleep: rec.sleep, Rand: func() float64 { return 1 },
	}
}

func TestRetry_EventualSuccess(t *testing.T) {
	rec := &recorder{}
	calls := 0
	err := Retry(t.Context(), policy(rec), func(context.Context) error {
		calls++
		if calls < 3 {
			return errors.New("flaky")
		}
		return nil
	})
	if err != nil || calls != 3 {
		t.Fatalf("err=%v calls=%d, want nil and 3", err, calls)
	}
	if want := []time.Duration{10 * time.Millisecond, 20 * time.Millisecond}; !slices.Equal(rec.delays, want) {
		t.Errorf("delays = %v, want %v", rec.delays, want)
	}
}

func TestRetry_Exhausted(t *testing.T) {
	rec := &recorder{}
	last := errors.New("still down")
	calls := 0
	err := Retry(t.Context(), policy(rec), func(context.Context) error { calls++; return last })
	if calls != 4 {
		t.Errorf("calls = %d, want 4", calls)
	}
	if len(rec.delays) != 3 {
		t.Errorf("slept %d times, want 3 (no sleep after the final attempt)", len(rec.delays))
	}
	if !errors.Is(err, last) || !strings.Contains(err.Error(), "4") {
		t.Errorf("err = %v; want it to wrap the last error and mention 4 attempts", err)
	}
}

func TestRetry_NotRetryable(t *testing.T) {
	rec := &recorder{}
	errAuth := errors.New("401 unauthorized")
	p := policy(rec)
	p.Retryable = func(err error) bool { return !errors.Is(err, errAuth) }
	calls := 0
	err := Retry(t.Context(), p, func(context.Context) error { calls++; return errAuth })
	if calls != 1 || !errors.Is(err, errAuth) {
		t.Errorf("calls=%d err=%v; want 1 call and the auth error", calls, err)
	}
}

func TestRetry_Permanent(t *testing.T) {
	rec := &recorder{}
	inner := errors.New("bad request")
	calls := 0
	err := Retry(t.Context(), policy(rec), func(context.Context) error { calls++; return Permanent(inner) })
	if calls != 1 || !errors.Is(err, inner) {
		t.Errorf("calls=%d err=%v; Permanent must stop retries and stay unwrappable", calls, err)
	}
}

func TestRetry_RespectsContextWithRealSleep(t *testing.T) {
	ctx, cancel := context.WithTimeout(t.Context(), 50*time.Millisecond)
	defer cancel()
	start := time.Now()
	err := Retry(ctx, RetryPolicy{MaxAttempts: 10, BaseDelay: time.Second, Rand: func() float64 { return 1 }},
		func(context.Context) error { return errors.New("down") })
	if !errors.Is(err, context.DeadlineExceeded) {
		t.Errorf("err = %v, want DeadlineExceeded", err)
	}
	if d := time.Since(start); d > 500*time.Millisecond {
		t.Errorf("Retry ignored ctx while sleeping (took %v)", d)
	}
}

func TestRetry_InvalidPolicy(t *testing.T) {
	op := func(context.Context) error { return nil }
	for _, p := range []RetryPolicy{{MaxAttempts: 0, BaseDelay: 1}, {MaxAttempts: 1, BaseDelay: 0}} {
		if err := Retry(t.Context(), p, op); !errors.Is(err, ErrInvalidPolicy) {
			t.Errorf("Retry(%+v) = %v, want ErrInvalidPolicy", p, err)
		}
	}
}

type clock struct {
	mu sync.Mutex
	t  time.Time
}

func (c *clock) now() time.Time { c.mu.Lock(); defer c.mu.Unlock(); return c.t }
func (c *clock) advance(d time.Duration) {
	c.mu.Lock()
	c.t = c.t.Add(d)
	c.mu.Unlock()
}

var errDown = errors.New("down")

func TestBreaker_Lifecycle(t *testing.T) {
	clk := &clock{t: time.Unix(0, 0)}
	b := NewBreaker(3, 10*time.Second, clk.now)
	fail := func() error { return errDown }
	ok := func() error { return nil }

	_ = b.Call(fail)
	_ = b.Call(fail)
	_ = b.Call(ok) // success resets the consecutive-failure count
	_ = b.Call(fail)
	_ = b.Call(fail)
	if b.State() != Closed {
		t.Fatalf("state = %v, want closed (success should reset the count)", b.State())
	}
	if err := b.Call(fail); !errors.Is(err, errDown) {
		t.Fatalf("op error must be returned unchanged, got %v", err)
	}
	if b.State() != Open {
		t.Fatalf("state = %v, want open after 3 consecutive failures", b.State())
	}

	called := false
	if err := b.Call(func() error { called = true; return nil }); !errors.Is(err, ErrOpen) || called {
		t.Fatalf("open breaker: err=%v called=%v, want ErrOpen without calling op", err, called)
	}

	clk.advance(10 * time.Second)
	if b.State() != HalfOpen {
		t.Fatalf("state = %v, want half-open after the timeout", b.State())
	}
	_ = b.Call(fail) // trial fails -> open again, timer restarts
	if b.State() != Open {
		t.Fatalf("state = %v, want open after failed trial", b.State())
	}
	clk.advance(9 * time.Second)
	if b.State() != Open {
		t.Fatal("timer should restart after a failed trial")
	}
	clk.advance(time.Second)
	if err := b.Call(ok); err != nil || b.State() != Closed {
		t.Fatalf("successful trial: err=%v state=%v, want nil and closed", err, b.State())
	}
}

func TestBreaker_HalfOpenAllowsOneTrial(t *testing.T) {
	clk := &clock{t: time.Unix(0, 0)}
	b := NewBreaker(1, time.Second, clk.now)
	_ = b.Call(func() error { return errDown })
	clk.advance(time.Second)

	release := make(chan struct{})
	var trials, rejected atomic.Int32
	var wg sync.WaitGroup
	for range 10 {
		wg.Go(func() {
			err := b.Call(func() error { trials.Add(1); <-release; return nil })
			if errors.Is(err, ErrOpen) {
				rejected.Add(1)
			}
		})
	}
	time.Sleep(50 * time.Millisecond)
	close(release)
	wg.Wait()
	if trials.Load() != 1 || rejected.Load() != 9 {
		t.Errorf("trials=%d rejected=%d, want 1 and 9", trials.Load(), rejected.Load())
	}
}

func TestSingleflight_Coalesces(t *testing.T) {
	var g Group[string, int]
	var calls atomic.Int32
	release := make(chan struct{})
	started := make(chan struct{})
	var once sync.Once

	var wg sync.WaitGroup
	var sharedCount atomic.Int32
	for range 10 {
		wg.Go(func() {
			v, err, shared := g.Do("user:42", func() (int, error) {
				calls.Add(1)
				once.Do(func() { close(started) })
				<-release
				return 42, nil
			})
			if v != 42 || err != nil {
				t.Errorf("Do = %v, %v", v, err)
			}
			if shared {
				sharedCount.Add(1)
			}
		})
	}
	select {
	case <-started:
	case <-time.After(time.Second):
		t.Fatal("fn never started")
	}
	time.Sleep(50 * time.Millisecond) // let the others pile up
	close(release)
	wg.Wait()
	if calls.Load() != 1 {
		t.Errorf("fn called %d times, want 1", calls.Load())
	}
	if sharedCount.Load() != 9 {
		t.Errorf("shared=true for %d callers, want 9", sharedCount.Load())
	}

	// Finished calls are forgotten: the next Do runs fn again.
	_, _, shared := g.Do("user:42", func() (int, error) { calls.Add(1); return 1, nil })
	if calls.Load() != 2 || shared {
		t.Errorf("after completion, Do must call fn again (calls=%d shared=%v)", calls.Load(), shared)
	}
}

func TestSingleflight_ErrorsAreShared(t *testing.T) {
	var g Group[int, string]
	boom := errors.New("boom")
	_, err, _ := g.Do(1, func() (string, error) { return "", boom })
	if !errors.Is(err, boom) {
		t.Errorf("err = %v", err)
	}
}
