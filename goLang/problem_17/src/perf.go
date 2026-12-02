// Package perf contains CORRECT but SLOW code. Your job: make it fast without changing behavior.
// The tests compare against reference implementations and enforce allocation/size budgets.
//
// Workflow:  make bench P=17   →   make profile P=17   →   change one thing   →   make test P=17
package perf

import (
	"fmt"
	"io"
	"strings"
)

// JoinIDs renders ids as "1,2,3". Budget: ≤ 1 allocation per call.
func JoinIDs(ids []int) string {
	s := ""
	for i, id := range ids {
		if i > 0 {
			s += ","
		}
		s += fmt.Sprintf("%d", id)
	}
	return s
}

// Squares returns [0, 1, 4, ..., (n-1)²]. Budget: ≤ 1 allocation per call.
func Squares(n int) []int {
	var out []int
	for i := 0; i < n; i++ {
		out = append(out, i*i)
	}
	return out
}

// Event is stored by the million in memory. Budget: unsafe.Sizeof(Event{}) ≤ 24 bytes
// (currently 40). Keep every field with the same name and type; only the ORDER may change.
type Event struct {
	Active bool
	ID     int64
	Seen   bool
	Score  float64
	Kind   uint8
	Count  int32
}

// Record is one structured log line.
type Record struct {
	Level string
	Msg   string
	Code  int
	Dur   int64 // microseconds
}

// WriteRecord writes `level=<Level> code=<Code> dur_us=<Dur> msg="<Msg>"` plus "\n" to w.
// Msg is quoted like strconv.Quote. Budget: ≤ 1 allocation per call on average
// (hint: a sync.Pool of byte buffers plus strconv.Append*).
func WriteRecord(w io.Writer, r Record) error {
	_, err := fmt.Fprintf(w, "level=%s code=%d dur_us=%d msg=%q\n", r.Level, r.Code, r.Dur, r.Msg)
	return err
}

// CountByPrefix counts how many keys start with each prefix, case-insensitively.
// Budget: ≤ 2 allocations per call (the pre-sized result map), and no per-key string allocations.
func CountByPrefix(keys []string, prefixes []string) map[string]int {
	out := map[string]int{}
	for _, k := range keys {
		for _, p := range prefixes {
			if strings.HasPrefix(strings.ToLower(k), strings.ToLower(p)) {
				out[p]++
			}
		}
	}
	return out
}
