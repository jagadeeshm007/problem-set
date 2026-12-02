package design

import (
	"testing"

	"sysdesign/internal/lint"
)

func TestDesignStructure(t *testing.T) {
	lint.Check(t, "DESIGN.md", []lint.Topic{
		{"kafka"},
		{"partition"},
		{"columnar", "clickhouse", "parquet"},
		{"idempot", "exactly-once", "exactly once", "dedup"},
		{"late", "watermark"},
		{"tenant"},
		{"rollup", "materialized view", "pre-aggregat"},
		{"retention", "ttl", "tiered"},
		{"backpressure", "consumer lag", "lag"},
	})
}
