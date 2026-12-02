package design

import (
	"testing"

	"sysdesign/internal/lint"
)

func TestDesignStructure(t *testing.T) {
	lint.Check(t, "DESIGN.md", []lint.Topic{
		{"token bucket", "sliding window", "leaky bucket", "gcra"},
		{"redis"},
		{"lua", "atomic", "incr"},
		{"429", "retry-after"},
		{"fail open", "fail-open", "fail closed", "fail-closed"},
		{"region"},
		{"hot key", "hotkey", "local cache", "local bucket"},
	})
}
