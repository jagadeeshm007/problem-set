// Package logstat parses access logs and summarizes latency per path.
package logstat

import (
	"errors"
	"io"
	"time"
)

// ErrMalformed is wrapped by every ParseLine error.
var ErrMalformed = errors.New("malformed log line")

// Entry is one parsed log line.
type Entry struct {
	Time    time.Time
	Level   string
	Method  string // optional in the input
	Path    string
	Status  int
	Latency time.Duration
}

// ParseLine parses:
//
//	2026-03-01T10:00:00Z level=INFO method=GET path=/api/users status=200 latency=120ms
//
// The first field is an RFC 3339 timestamp; the rest are key=value pairs in any order.
// Required keys: level, path, status, latency (a Go duration). Unknown keys are ignored.
// Every error wraps ErrMalformed and says what was wrong.
func ParseLine(line string) (Entry, error) {
	// TODO: implement
	return Entry{}, nil
}

// Percentile returns the p-th percentile (0 < p <= 100) of sorted using the
// nearest-rank method: the value at index ceil(p/100 * n) - 1. Empty input returns 0.
func Percentile(sorted []time.Duration, p float64) time.Duration {
	// TODO: implement
	return 0
}

// PathStats summarizes the requests for one path.
type PathStats struct {
	Path   string
	Count  int
	Errors int // status >= 500
	P50    time.Duration
	P95    time.Duration
	Max    time.Duration
}

// Report summarizes a whole log.
type Report struct {
	Total     int // valid entries counted (after the since filter)
	Errors    int // entries with status >= 500
	Malformed int // lines that failed to parse (blank lines are skipped, not malformed)
	Paths     []PathStats
}

// Analyze reads a log. Entries with Time before since are skipped (zero since = keep all).
// Paths is sorted by Count (desc), then Path (asc). Only a read error from r is returned as an error.
func Analyze(r io.Reader, since time.Time) (Report, error) {
	// TODO: implement
	return Report{}, nil
}
