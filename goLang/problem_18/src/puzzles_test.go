package puzzles

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"runtime"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

func within(t *testing.T, d time.Duration, f func()) {
	t.Helper()
	done := make(chan struct{})
	go func() { defer close(done); f() }()
	select {
	case <-done:
	case <-time.After(d):
		t.Fatalf("did not finish within %v (deadlock?)", d)
	}
}

func noLeak(t *testing.T, before int) {
	t.Helper()
	deadline := time.Now().Add(2 * time.Second)
	for runtime.NumGoroutine() > before {
		if time.Now().After(deadline) {
			t.Fatalf("goroutine leak: %d before, %d after", before, runtime.NumGoroutine())
		}
		time.Sleep(10 * time.Millisecond)
	}
}

func TestAlternate(t *testing.T) {
	for _, n := range []int{0, 1, 2, 7, 1000} {
		var buf bytes.Buffer
		within(t, 2*time.Second, func() { Alternate(n, &buf) })
		var want strings.Builder
		for i := 1; i <= n; i++ {
			fmt.Fprintln(&want, i)
		}
		if buf.String() != want.String() {
			t.Errorf("Alternate(%d) wrong output (first 40 bytes): %q", n, firstN(buf.String(), 40))
		}
	}
}

func firstN(s string, n int) string { return s[:min(n, len(s))] }

func feed(vals ...int) <-chan int {
	ch := make(chan int)
	go func() {
		defer close(ch)
		for _, v := range vals {
			ch <- v
		}
	}()
	return ch
}

func TestMergeSorted(t *testing.T) {
	var got []int
	within(t, 2*time.Second, func() {
		out := MergeSorted(t.Context(), feed(1, 4, 9), feed(2, 3, 10, 11), feed(), feed(0, 5))
		if out == nil {
			return
		}
		for v := range out {
			got = append(got, v)
		}
	})
	if want := []int{0, 1, 2, 3, 4, 5, 9, 10, 11}; !slices.Equal(got, want) {
		t.Errorf("MergeSorted = %v, want %v", got, want)
	}
}

func TestMergeSorted_Cancel(t *testing.T) {
	before := runtime.NumGoroutine()
	ctx, cancel := context.WithCancel(t.Context())
	infinite := func(start int) <-chan int {
		ch := make(chan int)
		go func() {
			defer close(ch)
			for i := start; ; i += 2 {
				select {
				case ch <- i:
				case <-ctx.Done():
					return
				}
			}
		}()
		return ch
	}
	out := MergeSorted(ctx, infinite(0), infinite(1))
	if out == nil {
		t.Fatal("nil channel")
	}
	for i := range 10 {
		if v := <-out; v != i {
			t.Fatalf("got %d, want %d", v, i)
		}
	}
	cancel()
	within(t, 2*time.Second, func() {
		for range out {
		}
	})
	noLeak(t, before)
}

func TestBarrier(t *testing.T) {
	const parties, rounds = 5, 4
	b := NewBarrier(parties)
	var arrived [rounds]atomic.Int32
	var violations atomic.Int32
	var wg sync.WaitGroup
	within(t, 3*time.Second, func() {
		for range parties {
			wg.Go(func() {
				for r := range rounds {
					arrived[r].Add(1)
					b.Wait()
					if arrived[r].Load() != parties {
						violations.Add(1) // someone passed before everyone arrived
					}
				}
			})
		}
		wg.Wait()
	})
	if v := violations.Load(); v > 0 {
		t.Errorf("%d goroutines passed the barrier early", v)
	}
}

func TestSemaphore(t *testing.T) {
	s := NewSemaphore(3)
	var inside, maxInside atomic.Int32
	var wg sync.WaitGroup
	for range 20 {
		wg.Go(func() {
			if err := s.Acquire(context.Background()); err != nil {
				t.Error(err)
				return
			}
			n := inside.Add(1)
			for {
				m := maxInside.Load()
				if n <= m || maxInside.CompareAndSwap(m, n) {
					break
				}
			}
			time.Sleep(5 * time.Millisecond)
			inside.Add(-1)
			s.Release()
		})
	}
	within(t, 3*time.Second, wg.Wait)
	if m := maxInside.Load(); m != 3 {
		t.Errorf("max holders = %d, want 3", m)
	}
}

func TestSemaphore_TryAndContext(t *testing.T) {
	s := NewSemaphore(1)
	if !s.TryAcquire() {
		t.Fatal("first TryAcquire should succeed")
	}
	if s.TryAcquire() {
		t.Fatal("second TryAcquire should fail")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Millisecond)
	defer cancel()
	if err := s.Acquire(ctx); !errors.Is(err, context.DeadlineExceeded) {
		t.Errorf("Acquire on a full semaphore = %v, want DeadlineExceeded", err)
	}
	s.Release()
	if !s.TryAcquire() {
		t.Error("after Release a permit should be available (a timed-out Acquire must not keep one)")
	}
	s.Release()
	defer func() {
		if recover() == nil {
			t.Error("Release without Acquire should panic")
		}
	}()
	s.Release()
}

func TestFirstSuccess(t *testing.T) {
	before := runtime.NumGoroutine()
	var cancelled atomic.Int32
	slow := func(d time.Duration, v string) func(context.Context) (string, error) {
		return func(ctx context.Context) (string, error) {
			select {
			case <-time.After(d):
				return v, nil
			case <-ctx.Done():
				cancelled.Add(1)
				return "", ctx.Err()
			}
		}
	}
	fail := func(context.Context) (string, error) { return "", errors.New("replica down") }

	start := time.Now()
	got, err := FirstSuccess(t.Context(), slow(time.Second, "slow"), fail, slow(20*time.Millisecond, "fast"), slow(2*time.Second, "slower"))
	if err != nil || got != "fast" {
		t.Fatalf("FirstSuccess = %q, %v; want fast", got, err)
	}
	if time.Since(start) > 500*time.Millisecond {
		t.Error("FirstSuccess waited for the slow ones")
	}
	noLeak(t, before)
	if cancelled.Load() != 2 {
		t.Errorf("%d losers saw cancellation, want 2", cancelled.Load())
	}

	e1, e2 := errors.New("a failed"), errors.New("b failed")
	_, err = FirstSuccess(t.Context(),
		func(context.Context) (string, error) { return "", e1 },
		func(context.Context) (string, error) { return "", e2 })
	if !errors.Is(err, e1) || !errors.Is(err, e2) {
		t.Errorf("all failed: err = %v, want both errors joined", err)
	}
}

func TestParallelSum(t *testing.T) {
	nums := make([]int64, 1_000_003)
	var want int64
	for i := range nums {
		nums[i] = int64(i % 1000)
		want += nums[i]
	}
	for _, parts := range []int{1, 2, 7, 64, 2_000_000} {
		if got := ParallelSum(nums, parts); got != want {
			t.Errorf("ParallelSum(parts=%d) = %d, want %d", parts, got, want)
		}
	}
	if ParallelSum(nil, 4) != 0 {
		t.Error("empty input should sum to 0")
	}
}
