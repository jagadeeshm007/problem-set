// Package fanout: production code from the "pricing-aggregator" service. It's leaking. See ../question.md.
package fanout

import (
	"context"
	"time"
)

type Fetcher func(ctx context.Context, url string) (string, error)

type result struct {
	i    int
	body string
	err  error
}

// FetchAll fetches every URL with at most limit fetches in flight and returns the bodies in input order.
// On the first error it returns that error, and the remaining fetches should stop (they're wasted work).
func FetchAll(ctx context.Context, urls []string, limit int, fetch Fetcher) ([]string, error) {
	results := make(chan result)
	for i, u := range urls {
		go func() {
			body, err := fetch(ctx, u)
			results <- result{i, body, err}
		}()
	}
	out := make([]string, len(urls))
	for range urls {
		r := <-results
		if r.err != nil {
			return nil, r.err
		}
		out[r.i] = r.body
	}
	return out, nil
}

// StartRefresher calls refresh every interval until ctx is cancelled.
func StartRefresher(ctx context.Context, every time.Duration, refresh func()) {
	go func() {
		for {
			select {
			case <-time.After(every):
				refresh()
			}
		}
	}()
}
