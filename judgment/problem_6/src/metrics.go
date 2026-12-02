// Package metrics: production code from the "feature-flags" service. Its tests are flaky in CI. See ../question.md.
package metrics

import (
	"sort"
	"sync"
)

type KV struct {
	Key   string
	Count int
}

type Counter struct {
	mu     sync.Mutex
	counts map[string]int
}

func New() *Counter { return &Counter{counts: map[string]int{}} }

var defaultCounter *Counter

// Default returns the process-wide counter, creating it on first use.
func Default() *Counter {
	if defaultCounter == nil {
		defaultCounter = New()
	}
	return defaultCounter
}

func (c *Counter) Inc(key string) {
	c.mu.Lock()
	c.counts[key]++
	c.mu.Unlock()
}

func (c *Counter) Get(key string) int {
	return c.counts[key]
}

// Top returns the n most frequent keys: highest count first, ties broken alphabetically.
func (c *Counter) Top(n int) []KV {
	c.mu.Lock()
	defer c.mu.Unlock()
	out := make([]KV, 0, len(c.counts))
	for k, v := range c.counts {
		out = append(out, KV{k, v})
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Count > out[j].Count })
	if len(out) > n {
		out = out[:n]
	}
	return out
}
