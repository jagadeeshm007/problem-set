package design

import (
	"testing"

	"sysdesign/internal/lint"
)

func TestDesignStructure(t *testing.T) {
	lint.Check(t, "DESIGN.md", []lint.Topic{
		{"lease", "lock"},
		{"heartbeat"},
		{"at-least-once", "at least once"},
		{"idempot"},
		{"timer", "delay"},
		{"shard", "partition"},
		{"retry", "backoff"},
		{"event sourc", "history", "replay"},
		{"thundering herd", "jitter", "top of the hour"},
	})
}
