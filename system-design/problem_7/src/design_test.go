package design

import (
	"testing"

	"sysdesign/internal/lint"
)

func TestDesignStructure(t *testing.T) {
	lint.Check(t, "DESIGN.md", []lint.Topic{
		{"chunk"},
		{"embedding"},
		{"vector", "hnsw", "ann"},
		{"hybrid", "bm25"},
		{"permission", "acl"},
		{"tenant"},
		{"rerank", "re-rank"},
		{"eval"},
		{"prompt injection", "injection"},
		{"freshness", "incremental", "sync"},
	})
}
