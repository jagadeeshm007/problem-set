package dsa

import (
	"math/rand/v2"
	"slices"
	"sort"
	"testing"
)

func TestTwoSum(t *testing.T) {
	tests := []struct {
		nums   []int
		target int
		wi, wj int
		wok    bool
	}{
		{[]int{2, 7, 11, 15}, 9, 0, 1, true},
		{[]int{3, 2, 4}, 6, 1, 2, true},
		{[]int{3, 3}, 6, 0, 1, true},
		{[]int{1, 5, 1, 5}, 6, 0, 1, true},
		{[]int{1, 2}, 7, 0, 0, false},
		{nil, 0, 0, 0, false},
		{[]int{-3, 4, 3, 90}, 0, 0, 2, true},
	}
	for _, tc := range tests {
		i, j, ok := TwoSum(tc.nums, tc.target)
		if ok != tc.wok || (ok && (i != tc.wi || j != tc.wj)) {
			t.Errorf("TwoSum(%v,%d) = %d,%d,%v want %d,%d,%v", tc.nums, tc.target, i, j, ok, tc.wi, tc.wj, tc.wok)
		}
	}
}

func TestLongestUniqueSubstring(t *testing.T) {
	tests := map[string]int{"": 0, "abcabcbb": 3, "bbbbb": 1, "pwwkew": 3, "abba": 2, "日本日本語": 3, " ": 1, "dvdf": 3}
	for in, want := range tests {
		if got := LongestUniqueSubstring(in); got != want {
			t.Errorf("LongestUniqueSubstring(%q) = %d, want %d", in, got, want)
		}
	}
}

func TestMergeIntervals(t *testing.T) {
	in := [][2]int{{8, 10}, {1, 3}, {2, 6}, {15, 18}, {6, 7}, {18, 18}}
	orig := slices.Clone(in)
	got := MergeIntervals(in)
	if want := [][2]int{{1, 7}, {8, 10}, {15, 18}}; !slices.Equal(got, want) {
		t.Errorf("MergeIntervals = %v, want %v", got, want)
	}
	if !slices.Equal(in, orig) {
		t.Error("input was modified (did you sort it in place?)")
	}
	if got := MergeIntervals(nil); len(got) != 0 {
		t.Errorf("MergeIntervals(nil) = %v", got)
	}
}

func TestTopKFrequent(t *testing.T) {
	nums := []int{5, 1, 1, 1, 2, 2, 3, 4, 4, 5, 9}
	if got := TopKFrequent(nums, 3); !slices.Equal(got, []int{1, 2, 4}) {
		t.Errorf("TopKFrequent = %v, want [1 2 4] (ties by smaller value)", got)
	}
	if got := TopKFrequent(nums, 100); len(got) != 6 {
		t.Errorf("k > distinct: got %v", got)
	}
}

func TestNumIslands(t *testing.T) {
	grid := [][]byte{
		[]byte("11000"),
		[]byte("11010"),
		[]byte("00100"),
		[]byte("00011"),
	}
	orig := make([][]byte, len(grid))
	for i := range grid {
		orig[i] = slices.Clone(grid[i])
	}
	if got := NumIslands(grid); got != 4 {
		t.Errorf("NumIslands = %d, want 4", got)
	}
	for i := range grid {
		if !slices.Equal(grid[i], orig[i]) {
			t.Fatal("grid was modified")
		}
	}
	if NumIslands(nil) != 0 {
		t.Error("empty grid")
	}
}

func TestCourseOrder(t *testing.T) {
	got := CourseOrder(6, [][2]int{{1, 0}, {2, 0}, {3, 1}, {3, 2}, {5, 4}})
	if want := []int{0, 1, 2, 3, 4, 5}; !slices.Equal(got, want) {
		t.Errorf("CourseOrder = %v, want %v", got, want)
	}
	got = CourseOrder(4, [][2]int{{0, 3}, {1, 3}, {2, 0}})
	if want := []int{3, 0, 1, 2}; !slices.Equal(got, want) {
		t.Errorf("CourseOrder = %v, want %v", got, want)
	}
	if got := CourseOrder(3, [][2]int{{0, 1}, {1, 2}, {2, 0}}); got != nil {
		t.Errorf("cycle should return nil, got %v", got)
	}
}

func TestShortestPaths(t *testing.T) {
	edges := [][3]int{{0, 1, 4}, {0, 2, 1}, {2, 1, 2}, {1, 3, 1}, {2, 3, 5}, {4, 0, 1}}
	if got := ShortestPaths(5, edges, 0); !slices.Equal(got, []int{0, 3, 1, 4, -1}) {
		t.Errorf("ShortestPaths = %v, want [0 3 1 4 -1]", got)
	}
}

func TestValidBrackets(t *testing.T) {
	tests := map[string]bool{"": true, "()[]{}": true, "{[()]}": true, "(]": false, "([)]": false,
		"((": false, "))": false, "fn(a[1], {b: c})": true, "}{": false}
	for in, want := range tests {
		if got := ValidBrackets(in); got != want {
			t.Errorf("ValidBrackets(%q) = %v", in, got)
		}
	}
}

func TestSearchRotated(t *testing.T) {
	rng := rand.New(rand.NewPCG(1, 2))
	for trial := range 300 {
		n := rng.IntN(20)
		sorted := make([]int, n)
		for i := range sorted {
			sorted[i] = i*3 + 1
		}
		pivot := 0
		if n > 0 {
			pivot = rng.IntN(n)
		}
		nums := append(slices.Clone(sorted[pivot:]), sorted[:pivot]...)
		for target := -1; target <= 3*n+2; target++ {
			want := slices.Index(nums, target)
			if got := SearchRotated(nums, target); got != want {
				t.Fatalf("trial %d: SearchRotated(%v, %d) = %d, want %d", trial, nums, target, got, want)
			}
		}
	}
}

func TestKthLargest(t *testing.T) {
	rng := rand.New(rand.NewPCG(3, 4))
	for range 200 {
		nums := make([]int, 1+rng.IntN(50))
		for i := range nums {
			nums[i] = rng.IntN(20) - 10
		}
		orig := slices.Clone(nums)
		sorted := slices.Clone(nums)
		sort.Sort(sort.Reverse(sort.IntSlice(sorted)))
		k := 1 + rng.IntN(len(nums))
		if got := KthLargest(nums, k); got != sorted[k-1] {
			t.Fatalf("KthLargest(%v, %d) = %d, want %d", orig, k, got, sorted[k-1])
		}
		if !slices.Equal(nums, orig) {
			t.Fatal("input was modified")
		}
	}
}

func TestTrie(t *testing.T) {
	tr := NewTrie()
	for _, w := range []string{"go", "gopher", "golang", "goroutine", "google", "gc", "grpc", "go"} {
		tr.Insert(w)
	}
	if !tr.Contains("go") || tr.Contains("gop") || tr.Contains("") {
		t.Error("Contains wrong")
	}
	if got := tr.Complete("go", 3); !slices.Equal(got, []string{"go", "golang", "google"}) {
		t.Errorf("Complete(go,3) = %v", got)
	}
	if got := tr.Complete("gr", 10); !slices.Equal(got, []string{"grpc"}) {
		t.Errorf("Complete(gr) = %v", got)
	}
	if got := tr.Complete("x", 10); len(got) != 0 {
		t.Errorf("Complete(x) = %v", got)
	}
}

func TestMedianStream(t *testing.T) {
	var m MedianStream
	if m.Median() != 0 {
		t.Error("empty median should be 0")
	}
	steps := []struct {
		add  int
		want float64
	}{{5, 5}, {15, 10}, {1, 5}, {3, 4}, {8, 5}, {7, 6}, {-2, 5}}
	for _, s := range steps {
		m.Add(s.add)
		if got := m.Median(); got != s.want {
			t.Errorf("after Add(%d): Median = %v, want %v", s.add, got, s.want)
		}
	}
}
