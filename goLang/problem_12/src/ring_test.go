package hashring

import (
	"fmt"
	"math"
	"slices"
	"strconv"
	"strings"
	"sync"
	"testing"
)

// digitsHash makes positions predictable: "4#2" -> 42, "23" -> 23.
func digitsHash(b []byte) uint32 {
	n, err := strconv.Atoi(strings.ReplaceAll(string(b), "#", ""))
	if err != nil {
		panic(err)
	}
	return uint32(n)
}

func TestRing_PredictablePlacement(t *testing.T) {
	r := New(3, digitsHash)
	r.Add("6", "4", "2") // virtual nodes at 20,21,22 / 40,41,42 / 60,61,62

	cases := map[string]string{
		"2": "2", "11": "2", "21": "2", "23": "4", "27": "4", "42": "4", "43": "6", "61": "6",
		"63": "2", // wraps around past the largest position
	}
	for key, want := range cases {
		if got, ok := r.Get(key); !ok || got != want {
			t.Errorf("Get(%q) = %q,%v want %q", key, got, ok, want)
		}
	}

	r.Add("8") // 80,81,82
	if got, _ := r.Get("63"); got != "8" {
		t.Errorf("after adding 8, Get(63) = %q, want 8", got)
	}
	r.Remove("4")
	if got, _ := r.Get("27"); got != "6" {
		t.Errorf("after removing 4, Get(27) = %q, want 6", got)
	}
	if got := r.Nodes(); !slices.Equal(got, []string{"2", "6", "8"}) {
		t.Errorf("Nodes = %v", got)
	}
}

func TestRing_Empty(t *testing.T) {
	r := New(10, nil)
	if _, ok := r.Get("x"); ok {
		t.Error("empty ring must return false")
	}
	if got := r.GetN("x", 3); len(got) != 0 {
		t.Errorf("GetN on empty ring = %v", got)
	}
}

func TestRing_AddIsIdempotent(t *testing.T) {
	r := New(3, digitsHash)
	r.Add("2", "2")
	r.Add("2")
	r.Remove("2")
	if _, ok := r.Get("5"); ok {
		t.Error("adding a node twice must not leave stale virtual nodes after Remove")
	}
}

func keys(n int) []string {
	out := make([]string, n)
	for i := range out {
		out[i] = fmt.Sprintf("user:%d", i)
	}
	return out
}

func TestRing_Distribution(t *testing.T) {
	r := New(200, nil)
	r.Add("cache-a", "cache-b", "cache-c", "cache-d", "cache-e")
	counts := map[string]int{}
	ks := keys(50_000)
	for _, k := range ks {
		n, _ := r.Get(k)
		counts[n]++
	}
	mean := float64(len(ks)) / 5
	for node, c := range counts {
		if dev := math.Abs(float64(c)-mean) / mean; dev > 0.25 {
			t.Errorf("%s owns %d keys (%.0f%% off the mean): virtual nodes should balance load", node, c, dev*100)
		}
	}
}

func TestRing_MinimalMovement(t *testing.T) {
	r := New(200, nil)
	r.Add("n1", "n2", "n3", "n4", "n5")
	ks := keys(20_000)
	before := make(map[string]string, len(ks))
	for _, k := range ks {
		before[k], _ = r.Get(k)
	}
	r.Add("n6")
	moved := 0
	for _, k := range ks {
		now, _ := r.Get(k)
		if now != before[k] {
			moved++
			if now != "n6" {
				t.Fatalf("key %s moved %s -> %s; keys may only move to the NEW node", k, before[k], now)
			}
		}
	}
	if frac := float64(moved) / float64(len(ks)); frac > 0.25 || frac < 0.08 {
		t.Errorf("%.1f%% of keys moved; expected about 1/6 (~16.7%%)", frac*100)
	}
}

func TestRing_GetN(t *testing.T) {
	r := New(3, digitsHash)
	r.Add("2", "4", "6")
	if got := r.GetN("23", 2); !slices.Equal(got, []string{"4", "6"}) {
		t.Errorf("GetN(23,2) = %v, want [4 6]", got)
	}
	if got := r.GetN("63", 5); !slices.Equal(got, []string{"2", "4", "6"}) {
		t.Errorf("GetN(63,5) = %v, want all 3 distinct nodes starting at 2", got)
	}

	big := New(50, nil)
	big.Add("a", "b", "c", "d")
	for _, k := range keys(200) {
		got := big.GetN(k, 3)
		first, _ := big.Get(k)
		if len(got) != 3 || got[0] != first || got[0] == got[1] || got[1] == got[2] || got[0] == got[2] {
			t.Fatalf("GetN(%q,3) = %v (Get = %q); want 3 distinct nodes, primary first", k, got, first)
		}
	}
}

func TestRing_ConcurrentReadsAndWrites(t *testing.T) {
	r := New(50, nil)
	r.Add("a", "b")
	var wg sync.WaitGroup
	for i := range 8 {
		wg.Go(func() {
			for j := range 500 {
				r.Get(fmt.Sprint(i, j))
				r.GetN(fmt.Sprint(j), 2)
			}
		})
	}
	wg.Go(func() {
		for i := range 50 {
			r.Add(fmt.Sprint("node", i))
			r.Remove(fmt.Sprint("node", i-1))
		}
	})
	wg.Wait()
}

func BenchmarkGet(b *testing.B) {
	r := New(200, nil)
	for i := range 50 {
		r.Add(fmt.Sprint("node-", i))
	}
	i := 0
	for b.Loop() {
		r.Get(strconv.Itoa(i))
		i++
	}
}
