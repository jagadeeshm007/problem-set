package crawler

import (
	"context"
	"errors"
	"net/http"
)

// MaxPageBytes is the most of a page body the fetcher reads.
const MaxPageBytes = 1 << 20

// HTTPFetcher fetches pages over HTTP and extracts <a href="..."> links.
type HTTPFetcher struct {
	Client *http.Client // nil means http.DefaultClient
}

// Fetch GETs pageURL and returns its links:
//   - absolute URLs (relative links resolved against the page URL)
//   - #fragments removed
//   - only http and https schemes (skip mailto:, javascript:, ...)
//   - duplicates removed, in order of first appearance
//
// A non-2xx status is an error whose message contains the status code.
func (h *HTTPFetcher) Fetch(ctx context.Context, pageURL string) ([]string, error) {
	// TODO: implement
	return nil, errors.New("not implemented")
}
