package ingest

import (
	"fmt"
	"runtime"
	"slices"
	"strings"
	"testing"
	"time"
)

func TestCorrectness(t *testing.T) {
	var s Store
	s.Ingest("req-a 200 /ok 10\nreq-b 503 /pay 0\nbad line\nreq-c 500 /x 1\n\nreq-b 502 /pay 0")
	s.Ingest("req-d 404 /nope 0\nreq-a 500 /later 3\nreq-c 500 /x 1")
	if got := s.ErrorIDs(); !slices.Equal(got, []string{"req-b", "req-c", "req-a"}) {
		t.Fatalf("ErrorIDs = %v", got)
	}
	got := s.ErrorIDs()
	got[0] = "mutated"
	if s.ErrorIDs()[0] != "req-b" {
		t.Fatal("ErrorIDs exposes the internal slice: callers can corrupt the store")
	}
}

// One error line per 1 MiB chunk; the store should keep ~16 bytes per chunk, not the whole chunk.
func TestDoesNotRetainChunks(t *testing.T) {
	filler := strings.Repeat("req-ok-0000000000 200 /health 2\n", (1<<20)/32)
	var s Store
	runtime.GC()
	var before, after runtime.MemStats
	runtime.ReadMemStats(&before)
	for i := range 64 {
		chunk := filler + fmt.Sprintf("req-err-%08d 500 /pay 0\n", i)
		s.Ingest(chunk)
	}
	runtime.GC()
	runtime.ReadMemStats(&after)
	grown := int64(after.HeapAlloc) - int64(before.HeapAlloc)
	if len(s.ErrorIDs()) != 64 {
		t.Fatalf("got %d ids", len(s.ErrorIDs()))
	}
	if grown > 8<<20 {
		t.Fatalf("heap grew by %d MiB to remember 64 short IDs: something still points into the 1 MiB chunks", grown>>20)
	}
	runtime.KeepAlive(&s)
}

func TestScales(t *testing.T) {
	var b strings.Builder
	for i := range 150_000 {
		fmt.Fprintf(&b, "req-%09d 500 /pay 0\n", i)
	}
	chunk := b.String()
	done := make(chan []string, 1)
	go func() {
		var s Store
		s.Ingest(chunk)
		s.Ingest(chunk) // replayed chunk: all duplicates
		done <- s.ErrorIDs()
	}()
	select {
	case ids := <-done:
		if len(ids) != 150_000 || ids[0] != "req-000000000" || ids[149_999] != "req-000149999" {
			t.Fatalf("wrong result: %d ids", len(ids))
		}
	case <-time.After(5 * time.Second):
		t.Fatal("150k error lines took >5s: find the accidentally quadratic step")
	}
}

func BenchmarkIngest(b *testing.B) {
	var sb strings.Builder
	for i := range 20_000 {
		fmt.Fprintf(&sb, "req-%09d %d /p 0\n", i, 200+300*(i%10/9))
	}
	chunk := sb.String()
	for b.Loop() {
		var s Store
		s.Ingest(chunk)
	}
}
