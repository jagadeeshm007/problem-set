package design

import (
	"testing"

	"sysdesign/internal/lint"
)

func TestDesignStructure(t *testing.T) {
	lint.Check(t, "DESIGN.md", []lint.Topic{
		{"token"},
		{"quota", "budget"},
		{"fallback", "circuit breaker"},
		{"cache", "caching"},
		{"stream", "sse"},
		{"pii", "redact"},
		{"eval"},
		{"cost"},
		{"rate limit"},
	})
}
