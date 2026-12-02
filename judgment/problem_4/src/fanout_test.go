package fanout

import (
	"context"
	"errors"
	"fmt"
	"runtime"
	"sync/atomic"
	"testing"
	"time"
)

func waitGoroutines(t *testing.T, base int) {
	t.Helper()
	deadline := time.Now().Add(2 * time.Second)
	for runtime.NumGoroutine() > base {
		if time.Now().After(deadline) {
			buf := make([]byte, 1<<16)
			n := runtime.Stack(buf, true)
			t.Fatalf("goroutine leak: %d running, baseline %d\n%s", runtime.NumGoroutine(), base, buf[:n])
		}
		time.Sleep(10 * time.Millisecond)
	}
}

func urls(n int) []string {
	out := make([]string, n)
	for i := range out {
		out[i] = fmt.Sprintf("https://pricing.internal/sku/%d", i)
	}
	return out
}

func TestFetchAllOK(t *testing.T) {
	base := runtime.NumGoroutine()
	var inflight, peak atomic.Int32
	fetch := func(ctx context.Context, u string) (string, error) {
		n := inflight.Add(1)
		defer inflight.Add(-1)
		for p := peak.Load(); n > p && !peak.CompareAndSwap(p, n); p = peak.Load() {
		}
		time.Sleep(2 * time.Millisecond)
		return "body:" + u, nil
	}
	got, err := FetchAll(context.Background(), urls(100), 8, fetch)
	if err != nil {
		t.Fatal(err)
	}
	for i, b := range got {
		if b != "body:"+urls(100)[i] {
			t.Fatalf("result %d out of order: %q", i, b)
		}
	}
	if peak.Load() > 8 {
		t.Errorf("peak in-flight fetches = %d, limit 8 (1M SKUs = 1M goroutines in prod)", peak.Load())
	}
	waitGoroutines(t, base)
}

func TestFetchAllErrorStopsEverything(t *testing.T) {
	base := runtime.NumGoroutine()
	boom := errors.New("upstream 503")
	var started, cancelled atomic.Int32
	fetch := func(ctx context.Context, u string) (string, error) {
		started.Add(1)
		if u == urls(1)[0] {
			return "", boom
		}
		select {
		case <-time.After(5 * time.Second):
			return "late", nil
		case <-ctx.Done():
			cancelled.Add(1)
			return "", ctx.Err()
		}
	}
	start := time.Now()
	_, err := FetchAll(context.Background(), urls(50), 4, fetch)
	if !errors.Is(err, boom) {
		t.Fatalf("err = %v, want the first error", err)
	}
	if time.Since(start) > time.Second {
		t.Fatalf("FetchAll took %v after the first error: remaining fetches weren't cancelled", time.Since(start))
	}
	waitGoroutines(t, base)
	if started.Load() > 10 {
		t.Errorf("%d fetches started after the error; stop launching new work", started.Load())
	}
}

func TestFetchAllParentCancel(t *testing.T) {
	base := runtime.NumGoroutine()
	ctx, cancel := context.WithCancel(context.Background())
	go func() { time.Sleep(30 * time.Millisecond); cancel() }()
	_, err := FetchAll(ctx, urls(20), 5, func(ctx context.Context, u string) (string, error) {
		<-ctx.Done()
		return "", ctx.Err()
	})
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("err = %v", err)
	}
	waitGoroutines(t, base)
}

func TestRefresherStops(t *testing.T) {
	base := runtime.NumGoroutine()
	var calls atomic.Int32
	ctx, cancel := context.WithCancel(context.Background())
	StartRefresher(ctx, 5*time.Millisecond, func() { calls.Add(1) })
	time.Sleep(60 * time.Millisecond)
	cancel()
	waitGoroutines(t, base)
	n := calls.Load()
	if n < 3 {
		t.Fatalf("refresh called %d times in 60ms at a 5ms interval", n)
	}
	time.Sleep(30 * time.Millisecond)
	if calls.Load() != n {
		t.Fatal("refresh still called after cancel")
	}
}
