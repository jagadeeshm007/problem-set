// Package ingest: production code from the "log-indexer" service. It's slow and huge. See ../question.md.
package ingest

import (
	"slices"
	"strings"
)

// Store remembers the request IDs of failed (5xx) requests, unique, in first-seen order.
type Store struct {
	errIDs []string
}

// Ingest processes one chunk: a big block of lines "<request-id> <status> <path> <bytes>".
// Chunks are read straight from the network in 1 MiB blocks.
func (s *Store) Ingest(chunk string) {
	for _, line := range strings.Split(chunk, "\n") {
		f := strings.Fields(line)
		if len(f) < 4 || !strings.HasPrefix(f[1], "5") {
			continue
		}
		if !slices.Contains(s.errIDs, f[0]) {
			s.errIDs = append(s.errIDs, f[0])
		}
	}
}

// ErrorIDs returns the unique failed request IDs in first-seen order.
func (s *Store) ErrorIDs() []string {
	return s.errIDs
}
