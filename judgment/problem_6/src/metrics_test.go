package metrics

import (
	"fmt"
	"slices"
	"sync"
	"testing"
)

// Run with -race (make test does). A data race is a test failure even when the numbers look right.

func TestConcurrentIncAndGet(t *testing.T) {
	c := New()
	var wg sync.WaitGroup
	for range 8 {
		wg.Go(func() {
			for range 1000 {
				c.Inc("flag:new-checkout")
				_ = c.Get("flag:new-checkout")
			}
		})
	}
	wg.Wait()
	if got := c.Get("flag:new-checkout"); got != 8000 {
		t.Fatalf("count = %d, want 8000", got)
	}
}

func TestDefaultIsASingleton(t *testing.T) {
	var wg sync.WaitGroup
	got := make([]*Counter, 32)
	for i := range got {
		wg.Go(func() { got[i] = Default() })
	}
	wg.Wait()
	for _, c := range got {
		if c != got[0] || c == nil {
			t.Fatal("Default() returned different counters: increments get lost")
		}
	}
}

func TestTopIsDeterministic(t *testing.T) {
	want := []KV{{"a", 5}, {"b", 3}, {"c", 3}, {"d", 3}, {"e", 3}}
	for run := range 200 {
		c := New()
		for k, n := range map[string]int{"e": 3, "a": 5, "d": 3, "c": 3, "b": 3, "f": 3, "g": 1} {
			for range n {
				c.Inc(k)
			}
		}
		if got := c.Top(5); !slices.Equal(got, want) {
			t.Fatalf("run %d: Top(5) = %v, want %v (ties must break alphabetically)", run, got, want)
		}
	}
	if got := New().Top(3); len(got) != 0 {
		t.Fatal(fmt.Sprint("empty counter: ", got))
	}
}
