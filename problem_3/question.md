# Problem 3 — Generic Toolkit: Map/Filter, Set, LRU Cache

**Day 2 · Medium → Hard · ~1h30m**

## Story
Your team copy-pastes `filterUsers`, `filterOrders`, `filterInts`… everywhere. Replace them
with one type-safe generic toolkit, plus two containers the services keep needing:
a `Set` and an O(1) `LRU` cache.

## What you implement
| File | What |
|---|---|
| `src/funcs.go` | `Map`, `Filter`, `Reduce`, `GroupBy`, `Sum` |
| `src/set.go` | `Set[T comparable]` with a **usable zero value** and an `iter.Seq` iterator |
| `src/lru.go` | `LRU[K, V]` with O(1) `Get`/`Put` |

### Rules
1. `Filter` must not modify its input. (The common `s[:0]` trick does modify it. Why?)
2. `Sum` works on any `Number`, including user types like `type Celsius float64`.
3. `var s Set[int]; s.Add(1)` must work, with no constructor needed. "Make the zero value useful" is a Go proverb.
4. `Set.All()` returns `iter.Seq[T]` so callers write `for v := range s.All()`.
   It **must stop when `yield` returns false** (the caller did `break`). Otherwise Go panics at runtime.
5. `LRU.Get` and `LRU.Put` are O(1). `Keys()` lists keys most-recent first.
6. Union/Intersect return **new** sets.

## Go concepts you'll use
Type parameters · constraints (`any`, `comparable`, custom unions with `~`) · generic structs & methods ·
`iter.Seq` and range-over-func (Go 1.23+) · `map[T]struct{}` · `container/list` (or your own linked list) ·
nil-map pitfalls · slice aliasing

<details><summary>Hint 1 — Set zero value</summary>

A nil map can be *read* (it returns zero values) but writing to it panics. Initialize the map lazily inside `Add`.
</details>

<details><summary>Hint 2 — LRU</summary>

A map from key to `*list.Element`, plus a `container/list` ordered by recency. `MoveToFront` on access,
`Remove(list.Back())` on eviction. Store the key inside the element's value so you can delete it from the map.
</details>

<details><summary>Hint 3 — iterator</summary>

```go
return func(yield func(T) bool) {
    for v := range s.m {
        if !yield(v) { return }
    }
}
```
</details>

## Stretch goals
- Make `LRU` safe for concurrent use. Why does `Get` still need a full `Mutex` and not just `RLock`?
- Add `Map`/`Filter` versions that take and return `iter.Seq` (lazy, no intermediate slices).
- Write `BenchmarkFilter` comparing a pre-sized result (`make([]T, 0, len(s))`) with appending to nil.
