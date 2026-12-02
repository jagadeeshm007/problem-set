package design

import (
	"testing"

	"sysdesign/internal/lint"
)

func TestDesignStructure(t *testing.T) {
	lint.Check(t, "DESIGN.md", []lint.Topic{
		{"double-entry", "double entry"},
		{"idempot"},
		{"paise", "integer", "decimal"},
		{"reconcil"},
		{"transaction", "acid"},
		{"outbox", "saga"},
		{"audit", "immutable", "append-only"},
		{"hot", "contention"},
	})
}
