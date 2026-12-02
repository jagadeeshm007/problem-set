# Problem 19 — DSA Classics in Idiomatic Go

**Day 10 · Medium · ~1h30m (timebox 10–15 min per function)**

## Why this one is for you
You already have 500+ LeetCode problems and a CodeChef 3★ rating, so the algorithms aren't new. What
interviewers at Go shops notice is whether your **Go** is clean under time pressure: `container/heap`
without fumbling the interface, maps of structs, no accidental input mutation, rune-correct strings,
and naming that reads well.

| Function | Pattern |
|---|---|
| `TwoSum` | hash map |
| `LongestUniqueSubstring` | sliding window (runes!) |
| `MergeIntervals` | sort + sweep (copy first) |
| `TopKFrequent` | heap of size k |
| `NumIslands` | BFS/DFS on grid (copy or visited set) |
| `CourseOrder` | topological sort (Kahn + min-heap) |
| `ShortestPaths` | Dijkstra with `container/heap` |
| `ValidBrackets` | stack |
| `SearchRotated` | modified binary search |
| `KthLargest` | quickselect (average O(n)) |
| `Trie` | prefix tree + DFS in sorted order |
| `MedianStream` | two heaps |

## Go concepts you'll use
`container/heap` (write a reusable generic heap once and reuse it!) · `slices.SortFunc` · `slices.Clone` ·
rune iteration · `[][2]int` value arrays · zero-value-usable structs (`var m MedianStream`)

<details><summary>Hint — one generic heap for everything</summary>

```go
type Heap[T any] struct{ data []T; less func(a, b T) bool }
func (h *Heap[T]) Push(v T) { h.data = append(h.data, v); heap.Push(...) } // or implement up/down yourself
```
Implementing `heap.Interface` on a generic type takes 5 methods. Writing sift-up and sift-down yourself is a classic interview ask too.
</details>

## Stretch goals
- Write `BenchmarkKthLargest` comparing sort, heap, and quickselect on 1M elements.
- Add `LRU` (you did it in problem 3) and `LFU` cache (O(1)), a common follow-up question.
- Union-Find with path compression + union by rank → solve NumIslands a third way.
