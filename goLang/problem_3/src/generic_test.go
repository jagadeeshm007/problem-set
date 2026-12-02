package generic

import (
	"errors"
	"fmt"
	"reflect"
	"slices"
	"strconv"
	"strings"
	"testing"
)

func TestMap(t *testing.T) {
	got := Map([]int{1, 2, 3}, strconv.Itoa)
	if !slices.Equal(got, []string{"1", "2", "3"}) {
		t.Errorf("Map = %q", got)
	}
	if got := Map([]int(nil), strconv.Itoa); len(got) != 0 {
		t.Errorf("Map(nil) = %v, want empty", got)
	}
}

func TestFilter(t *testing.T) {
	in := []int{1, 2, 3, 4, 5, 6}
	orig := slices.Clone(in)
	got := Filter(in, func(n int) bool { return n%2 == 0 })
	if !slices.Equal(got, []int{2, 4, 6}) {
		t.Errorf("Filter = %v, want [2 4 6]", got)
	}
	if !slices.Equal(in, orig) {
		t.Errorf("Filter modified its input: %v (was %v). Did you reuse s[:0]?", in, orig)
	}
}

func TestReduce(t *testing.T) {
	sum := Reduce([]int{1, 2, 3, 4}, 0, func(acc, v int) int { return acc + v })
	if sum != 10 {
		t.Errorf("sum = %d", sum)
	}
	joined := Reduce([]int{1, 2, 3}, "", func(acc string, v int) string { return acc + strconv.Itoa(v) })
	if joined != "123" {
		t.Errorf("joined = %q", joined)
	}
}

func TestGroupBy(t *testing.T) {
	words := []string{"go", "rust", "c", "java", "zig", "d"}
	got := GroupBy(words, func(s string) int { return len(s) })
	want := map[int][]string{1: {"c", "d"}, 2: {"go"}, 3: {"zig"}, 4: {"rust", "java"}}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("GroupBy = %v, want %v", got, want)
	}
}

type Celsius float64

func TestSum(t *testing.T) {
	if got := Sum([]int{1, 2, 3}); got != 6 {
		t.Errorf("Sum ints = %d", got)
	}
	if got := Sum([]float64{0.5, 0.25}); got != 0.75 {
		t.Errorf("Sum floats = %v", got)
	}
	if got := Sum([]Celsius{10, 20.5}); got != 30.5 {
		t.Errorf("Sum Celsius = %v", got)
	}
	if got := Sum[uint8](nil); got != 0 {
		t.Errorf("Sum(nil) = %v", got)
	}
}

func sortedItems[T interface{ ~int | ~string }](s *Set[T]) []T {
	out := slices.Collect(s.All())
	slices.Sort(out)
	return out
}

func TestSet(t *testing.T) {
	s := NewSet(3, 1, 2, 3, 1)
	if s.Len() != 3 {
		t.Fatalf("Len = %d, want 3", s.Len())
	}
	if !s.Has(2) || s.Has(9) {
		t.Error("Has is wrong")
	}
	if s.Add(2) {
		t.Error("Add(existing) should return false")
	}
	if !s.Add(9) {
		t.Error("Add(new) should return true")
	}
	if !s.Remove(9) || s.Remove(9) {
		t.Error("Remove should return true once, then false")
	}
	if got := sortedItems(s); !slices.Equal(got, []int{1, 2, 3}) {
		t.Errorf("All() = %v", got)
	}
}

func TestSet_ZeroValueUsable(t *testing.T) {
	var s Set[string]
	if s.Has("x") || s.Len() != 0 {
		t.Fatal("zero Set should be empty")
	}
	s.Add("x")
	if !s.Has("x") {
		t.Error("zero-value Set should accept Add")
	}
}

func TestSet_UnionIntersectDoNotMutate(t *testing.T) {
	a, b := NewSet(1, 2, 3), NewSet(2, 3, 4)
	if got := sortedItems(a.Union(b)); !slices.Equal(got, []int{1, 2, 3, 4}) {
		t.Errorf("Union = %v", got)
	}
	if got := sortedItems(a.Intersect(b)); !slices.Equal(got, []int{2, 3}) {
		t.Errorf("Intersect = %v", got)
	}
	if a.Len() != 3 || b.Len() != 3 {
		t.Error("Union/Intersect must not modify their operands")
	}
}

func TestSet_AllStopsOnBreak(t *testing.T) {
	s := NewSet("a", "b", "c", "d")
	n := 0
	for range s.All() { // panics at runtime if All ignores yield's return value
		n++
		break
	}
	if n != 1 {
		t.Errorf("loop ran %d times", n)
	}
}

func TestNewLRU_InvalidCapacity(t *testing.T) {
	for _, c := range []int{0, -1} {
		if _, err := NewLRU[string, int](c); !errors.Is(err, ErrInvalidCapacity) {
			t.Errorf("NewLRU(%d) err = %v, want ErrInvalidCapacity", c, err)
		}
	}
}

func TestLRU(t *testing.T) {
	c, err := NewLRU[string, int](2)
	if err != nil {
		t.Fatal(err)
	}
	c.Put("a", 1)
	c.Put("b", 2)
	if v, ok := c.Get("a"); !ok || v != 1 { // a is now most recent
		t.Fatalf("Get(a) = %v, %v", v, ok)
	}
	c.Put("c", 3) // evicts b
	if _, ok := c.Get("b"); ok {
		t.Error("b should have been evicted")
	}
	if got := c.Keys(); !slices.Equal(got, []string{"c", "a"}) {
		t.Errorf("Keys = %v, want [c a]", got)
	}

	c.Put("a", 10) // update refreshes recency, no eviction
	if c.Len() != 2 {
		t.Errorf("Len = %d, want 2", c.Len())
	}
	if v, _ := c.Get("a"); v != 10 {
		t.Errorf("updated a = %d, want 10", v)
	}
	c.Put("d", 4) // evicts c
	if got := c.Keys(); !slices.Equal(got, []string{"d", "a"}) {
		t.Errorf("Keys = %v, want [d a]", got)
	}
}

func TestLRU_CapacityOne(t *testing.T) {
	c, _ := NewLRU[int, string](1)
	for i := range 5 {
		c.Put(i, fmt.Sprint(i))
	}
	if c.Len() != 1 || !slices.Equal(c.Keys(), []int{4}) {
		t.Errorf("Len=%d Keys=%v, want 1 [4]", c.Len(), c.Keys())
	}
}

func BenchmarkLRU(b *testing.B) {
	c, _ := NewLRU[int, int](1024)
	i := 0
	for b.Loop() {
		c.Put(i%2048, i)
		c.Get((i * 7) % 2048)
		i++
	}
}

func ExampleMap() {
	shout := Map([]string{"go", "is", "fun"}, strings.ToUpper)
	fmt.Println(shout)
	// Output: [GO IS FUN]
}
