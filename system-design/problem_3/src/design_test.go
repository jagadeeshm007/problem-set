package design

import (
	"testing"

	"sysdesign/internal/lint"
)

func TestDesignStructure(t *testing.T) {
	lint.Check(t, "DESIGN.md", []lint.Topic{
		{"fan-out on write", "fanout on write", "push model"},
		{"fan-out on read", "fanout on read", "pull model"},
		{"celebrit", "hybrid"},
		{"cache", "redis"},
		{"ranking", "rank"},
		{"cursor", "pagination", "keyset"},
		{"timeline"},
	})
}
