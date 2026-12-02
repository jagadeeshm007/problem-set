// Package crawler is a concurrent, depth-limited web crawler.
package crawler

import (
	"context"
	"errors"
)

// ErrInvalidOptions is returned when MaxDepth < 0 or Concurrency < 1.
var ErrInvalidOptions = errors.New("crawler: invalid options")

// Fetcher returns the links found on a page. Crawl depends on this interface,
// so tests can use a fake web and production can use HTTP.
type Fetcher interface {
	Fetch(ctx context.Context, url string) (links []string, err error)
}

// Options controls a crawl.
type Options struct {
	MaxDepth    int  // the start URL is depth 0; never fetch deeper than this
	Concurrency int  // max simultaneous Fetch calls
	SameHost    bool // if true, skip links whose host differs from the start URL's host
}

// Result is one fetched URL.
type Result struct {
	URL   string
	Depth int   // SHORTEST distance from the start URL
	Err   error // non-nil if Fetch failed (the crawl continues)
}

// Crawl fetches start and follows links breadth-first.
//
//   - Every URL is fetched at most once.
//   - Results contain every URL that was fetched, sorted by URL.
//   - A Fetch error is recorded in that Result and does not stop the crawl.
//   - If ctx is cancelled, Crawl returns promptly with the results so far and ctx.Err().
func Crawl(ctx context.Context, start string, f Fetcher, opts Options) ([]Result, error) {
	// TODO: implement
	return nil, nil
}
