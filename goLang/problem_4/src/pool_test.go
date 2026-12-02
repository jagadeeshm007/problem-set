package pool

import (
	"context"
	"errors"
	"math/rand/v2"
	"runtime"
	"slices"
	"sync/atomic"
	"testing"
	"time"
)

// waitForGoroutines fails the test if goroutines are still running after Process returned.
func waitForGoroutines(t *testing.T, before int) {
	t.Helper()
	deadline := time.Now().Add(2 * time.Second)
	for runtime.NumGoroutine() > before {
		if time.Now().After(deadline) {
			t.Fatalf("goroutine leak: %d before, %d after", before, runtime.NumGoroutine())
		}
		time.Sleep(10 * time.Millisecond)
	}
}

func TestProcess_OrderPreserved(t *testing.T) {
	inputs := make([]int, 50)
	for i := range inputs {
		inputs[i] = i
	}
	got, err := Process(t.Context(), inputs, 5, func(_ context.Context, n int) (int, error) {
		time.Sleep(time.Duration(rand.IntN(3)) * time.Millisecond) // finish out of order
		return n * n, nil
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != len(inputs) {
		t.Fatalf("got %d results, want %d", len(got), len(inputs))
	}
	for i, v := range got {
		if v != i*i {
			t.Fatalf("result[%d] = %d, want %d", i, v, i*i)
		}
	}
}

func TestProcess_BoundedConcurrency(t *testing.T) {
	var inFlight, maxSeen atomic.Int32
	_, err := Process(t.Context(), make([]int, 12), 3, func(context.Context, int) (int, error) {
		n := inFlight.Add(1)
		for {
			m := maxSeen.Load()
			if n <= m || maxSeen.CompareAndSwap(m, n) {
				break
			}
		}
		time.Sleep(20 * time.Millisecond)
		inFlight.Add(-1)
		return 0, nil
	})
	if err != nil {
		t.Fatal(err)
	}
	if m := maxSeen.Load(); m != 3 {
		t.Errorf("max concurrent calls = %d, want exactly 3", m)
	}
}

func TestProcess_RunsInParallel(t *testing.T) {
	start := time.Now()
	_, err := Process(t.Context(), make([]int, 10), 10, func(context.Context, int) (int, error) {
		time.Sleep(100 * time.Millisecond)
		return 0, nil
	})
	if err != nil {
		t.Fatal(err)
	}
	if d := time.Since(start); d > 500*time.Millisecond {
		t.Errorf("took %v; 10 x 100ms with 10 workers should take ~100ms", d)
	}
}

func TestProcess_FirstErrorCancelsRest(t *testing.T) {
	before := runtime.NumGoroutine()
	boom := errors.New("boom")
	var started atomic.Int32
	inputs := make([]int, 100)
	for i := range inputs {
		inputs[i] = i
	}

	start := time.Now()
	_, err := Process(t.Context(), inputs, 4, func(ctx context.Context, n int) (int, error) {
		started.Add(1)
		if n == 2 { // fails while workers 0,1,3 are busy
			return 0, boom
		}
		select {
		case <-ctx.Done():
			return 0, ctx.Err()
		case <-time.After(2 * time.Second):
			return n, nil
		}
	})
	if !errors.Is(err, boom) {
		t.Fatalf("err = %v, want boom (the first real error, not context.Canceled)", err)
	}
	if d := time.Since(start); d > time.Second {
		t.Errorf("took %v: other workers were not cancelled", d)
	}
	if s := started.Load(); s > 20 {
		t.Errorf("%d tasks started; no new work should start after the first error", s)
	}
	waitForGoroutines(t, before)
}

func TestProcess_ParentCancel(t *testing.T) {
	ctx, cancel := context.WithTimeout(t.Context(), 50*time.Millisecond)
	defer cancel()
	_, err := Process(ctx, make([]int, 20), 2, func(ctx context.Context, _ int) (int, error) {
		<-ctx.Done()
		return 0, ctx.Err()
	})
	if !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("err = %v, want context.DeadlineExceeded", err)
	}
}

func TestProcess_EdgeCases(t *testing.T) {
	fn := func(_ context.Context, n int) (int, error) { return n, nil }
	if _, err := Process(t.Context(), []int{1}, 0, fn); !errors.Is(err, ErrInvalidWorkers) {
		t.Errorf("workers=0 err = %v, want ErrInvalidWorkers", err)
	}
	got, err := Process(t.Context(), nil, 3, fn)
	if err != nil || len(got) != 0 {
		t.Errorf("nil inputs = %v, %v; want empty, nil", got, err)
	}
	got, err = Process(t.Context(), []int{7, 8}, 100, fn) // more workers than inputs
	if err != nil || !slices.Equal(got, []int{7, 8}) {
		t.Errorf("got %v, %v", got, err)
	}
}

func BenchmarkProcess(b *testing.B) {
	inputs := make([]int, 1000)
	for b.Loop() {
		_, _ = Process(context.Background(), inputs, runtime.NumCPU(), func(_ context.Context, n int) (int, error) {
			return n * 2, nil
		})
	}
}
