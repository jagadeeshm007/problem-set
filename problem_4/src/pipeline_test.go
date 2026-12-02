package pool

import (
	"context"
	"runtime"
	"slices"
	"testing"
	"time"
)

// collect reads ch until it closes. Fails (instead of hanging) if it doesn't close in time.
func collect[T any](t *testing.T, ch <-chan T) []T {
	t.Helper()
	if ch == nil {
		t.Fatal("got a nil channel")
	}
	var out []T
	timeout := time.After(2 * time.Second)
	for {
		select {
		case v, ok := <-ch:
			if !ok {
				return out
			}
			out = append(out, v)
		case <-timeout:
			t.Fatalf("channel not closed after 2s (got %d values). Did you forget close()?", len(out))
		}
	}
}

func TestGenerate(t *testing.T) {
	got := collect(t, Generate(t.Context(), 1, 2, 3, 4, 5))
	if !slices.Equal(got, []int{1, 2, 3, 4, 5}) {
		t.Errorf("Generate = %v", got)
	}
	if got := collect(t, Generate[string](t.Context())); len(got) != 0 {
		t.Errorf("Generate() = %v, want empty", got)
	}
}

func TestStage(t *testing.T) {
	ctx := t.Context()
	squares := Stage(ctx, Generate(ctx, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10), 4, func(n int) int { return n * n })
	got := collect(t, squares)
	slices.Sort(got)
	if !slices.Equal(got, []int{1, 4, 9, 16, 25, 36, 49, 64, 81, 100}) {
		t.Errorf("Stage = %v", got)
	}
}

func TestStage_Chained(t *testing.T) {
	ctx := t.Context()
	doubled := Stage(ctx, Generate(ctx, 1, 2, 3), 2, func(n int) int { return n * 2 })
	strs := Stage(ctx, doubled, 2, func(n int) string { return string(rune('a' + n)) })
	got := collect(t, strs)
	slices.Sort(got)
	if !slices.Equal(got, []string{"c", "e", "g"}) {
		t.Errorf("chained = %v", got)
	}
}

func TestFanIn(t *testing.T) {
	ctx := t.Context()
	merged := FanIn(ctx, Generate(ctx, 1, 2), Generate(ctx, 3), Generate[int](ctx), Generate(ctx, 4, 5, 6))
	got := collect(t, merged)
	slices.Sort(got)
	if !slices.Equal(got, []int{1, 2, 3, 4, 5, 6}) {
		t.Errorf("FanIn = %v", got)
	}
}

// The consumer walks away after 10 items. Cancelling must shut the whole pipeline down.
func TestPipeline_CancelStopsEverything(t *testing.T) {
	before := runtime.NumGoroutine()
	ctx, cancel := context.WithCancel(t.Context())

	items := make([]int, 100_000)
	src := Generate(ctx, items...)
	out := FanIn(ctx,
		Stage(ctx, src, 3, func(n int) int { return n }),
		Generate(ctx, items...),
	)
	if out == nil {
		t.Fatal("got a nil channel")
	}
	for range 10 {
		<-out
	}
	cancel()
	collect(t, out) // drain: must close soon after cancel

	deadline := time.Now().Add(2 * time.Second)
	for runtime.NumGoroutine() > before {
		if time.Now().After(deadline) {
			t.Fatalf("goroutine leak after cancel: %d before, %d now", before, runtime.NumGoroutine())
		}
		time.Sleep(10 * time.Millisecond)
	}
}
