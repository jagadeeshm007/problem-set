package perf

import (
	"bytes"
	"fmt"
	"io"
	"maps"
	"math/rand/v2"
	"strconv"
	"strings"
	"testing"
	"unsafe"
)

// Reference implementations: the behavior you must preserve.
func refJoin(ids []int) string {
	parts := make([]string, len(ids))
	for i, id := range ids {
		parts[i] = strconv.Itoa(id)
	}
	return strings.Join(parts, ",")
}

func refCount(keys, prefixes []string) map[string]int {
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

func budget(t *testing.T, name string, max float64, f func()) {
	t.Helper()
	if raceEnabled {
		t.Logf("%s: allocation budget skipped under -race (run: make test P=17)", name)
		return
	}
	if got := testing.AllocsPerRun(200, f); got > max {
		t.Errorf("%s: %.1f allocs/op, budget %.0f", name, got, max)
	}
}

func TestJoinIDs(t *testing.T) {
	for _, ids := range [][]int{nil, {7}, {1, 2, 3}, {-5, 0, 1234567890}} {
		if got, want := JoinIDs(ids), refJoin(ids); got != want {
			t.Errorf("JoinIDs(%v) = %q, want %q", ids, got, want)
		}
	}
	ids := make([]int, 500)
	for i := range ids {
		ids[i] = rand.IntN(1_000_000) - 500_000
	}
	if JoinIDs(ids) != refJoin(ids) {
		t.Fatal("JoinIDs mismatch on random input")
	}
	budget(t, "JoinIDs", 1, func() { JoinIDs(ids) })
}

func TestSquares(t *testing.T) {
	got := Squares(1000)
	if len(got) != 1000 || got[0] != 0 || got[999] != 998001 {
		t.Fatalf("Squares wrong: len=%d", len(got))
	}
	if len(Squares(0)) != 0 {
		t.Error("Squares(0) should be empty")
	}
	budget(t, "Squares", 1, func() { Squares(1000) })
}

func TestEventLayout(t *testing.T) {
	e := Event{Active: true, ID: 1, Seen: true, Score: 2.5, Kind: 3, Count: 4} // all fields must still exist
	_ = e
	if s := unsafe.Sizeof(Event{}); s > 24 {
		t.Errorf("sizeof(Event) = %d bytes, budget 24. Reorder fields: largest alignment first", s)
	}
}

func TestWriteRecord(t *testing.T) {
	recs := []Record{
		{"info", "user logged in", 200, 1532},
		{"error", `quote " and \ and newline` + "\n" + "tab\t", 500, 0},
		{"warn", "ünïcode", -1, -42},
	}
	for _, r := range recs {
		var got, want bytes.Buffer
		if err := WriteRecord(&got, r); err != nil {
			t.Fatal(err)
		}
		fmt.Fprintf(&want, "level=%s code=%d dur_us=%d msg=%q\n", r.Level, r.Code, r.Dur, r.Msg)
		if got.String() != want.String() {
			t.Errorf("WriteRecord =\n %q\nwant\n %q", got.String(), want.String())
		}
	}
	r := recs[0]
	budget(t, "WriteRecord", 1, func() { WriteRecord(io.Discard, r) })
}

func TestCountByPrefix(t *testing.T) {
	keys := []string{"user:1", "USER:2", "order:9", "Order:10", "session:x", "u", "userx"}
	prefixes := []string{"user:", "order:", "Session", "zzz"}
	got, want := CountByPrefix(keys, prefixes), refCount(keys, prefixes)
	if !maps.Equal(got, want) {
		t.Errorf("CountByPrefix = %v, want %v", got, want)
	}
	big := make([]string, 2000)
	for i := range big {
		big[i] = []string{"User:", "ORDER:", "cart:"}[i%3] + strconv.Itoa(i)
	}
	budget(t, "CountByPrefix", 2, func() { CountByPrefix(big, prefixes) })
	if !maps.Equal(CountByPrefix(big, prefixes), refCount(big, prefixes)) {
		t.Error("mismatch on big input")
	}
}

func BenchmarkJoinIDs(b *testing.B) {
	ids := make([]int, 1000)
	for i := range ids {
		ids[i] = i * 7919
	}
	for b.Loop() {
		JoinIDs(ids)
	}
}

func BenchmarkWriteRecord(b *testing.B) {
	r := Record{"info", "user logged in", 200, 1532}
	for b.Loop() {
		WriteRecord(io.Discard, r)
	}
}

func BenchmarkCountByPrefix(b *testing.B) {
	keys := make([]string, 10_000)
	for i := range keys {
		keys[i] = []string{"User:", "ORDER:", "cart:"}[i%3] + strconv.Itoa(i)
	}
	prefixes := []string{"user:", "order:", "session:"}
	for b.Loop() {
		CountByPrefix(keys, prefixes)
	}
}
