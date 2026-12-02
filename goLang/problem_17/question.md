# Problem 17 — Performance Engineering: Allocations, Layout, Pools, pprof

**Day 9 · Medium-Hard · ~1h30m**

## Why this one is for you
Your resume says you cut memory per pod by 84% and p99 latency by 32% with pprof. An interviewer **will**
push on that: "What did the profile show? What's escape analysis? Why does `fmt.Sprintf` allocate? How
does GOGC / GOMEMLIMIT interact with container limits?" This problem turns that experience into
precise, demonstrable knowledge.

## The task — `src/perf.go`
Every function is **already correct but slow**. The tests currently fail on **budgets**, not correctness.
Make them pass without changing output:

| Function | Budget | Smell |
|---|---|---|
| `JoinIDs` | ≤ 1 alloc | `+=` on strings, `fmt.Sprintf` |
| `Squares` | ≤ 1 alloc | append without capacity |
| `Event` | ≤ 24 bytes | field padding (currently 40) |
| `WriteRecord` | ≤ 1 alloc | `fmt.Fprintf` boxes every argument into `interface{}` |
| `CountByPrefix` | ≤ 2 allocs (the map itself) | `strings.ToLower` per comparison allocates |

## Workflow (practice the real loop)
```bash
make bench P=17                     # baseline: ns/op, B/op, allocs/op
make profile P=17 RUN=CountByPrefix # pprof web UI: look at the flame graph & alloc_space
go build -gcflags=-m ./problem_17/src 2>&1 | grep escapes   # escape analysis
# change ONE thing, re-run bench, compare. Use benchstat if you like:
#   go install golang.org/x/perf/cmd/benchstat@latest
```

## Go concepts you'll use
`testing.AllocsPerRun` · `-benchmem` · `pprof` (cpu/alloc profiles) · escape analysis (`-gcflags=-m`) ·
`strings.Builder` + `Grow` · `strconv.AppendInt` / `AppendQuote` · `sync.Pool` · `unsafe.Sizeof` & alignment ·
`strings.EqualFold` / case-insensitive prefix compare without allocating · pre-sized maps

<details><summary>Hint 1 — JoinIDs with exactly 1 allocation</summary>

`var b strings.Builder; b.Grow(len(ids)*8)`. For each id, `b.Write(strconv.AppendInt(scratch[:0], int64(id), 10))`
with `var scratch [20]byte` on the stack. `b.String()` doesn't copy.
</details>

<details><summary>Hint 2 — WriteRecord</summary>

```go
var bufPool = sync.Pool{New: func() any { b := make([]byte, 0, 256); return &b }}
bp := bufPool.Get().(*[]byte); buf := (*bp)[:0]
buf = append(buf, "level="...); buf = strconv.AppendInt(buf, int64(r.Code), 10); buf = strconv.AppendQuote(buf, r.Msg)
_, err := w.Write(buf); *bp = buf; bufPool.Put(bp)
```
Why a `*[]byte` and not a `[]byte`? (Putting a slice into `any` allocates. Staticcheck SA6002.)
</details>

<details><summary>Hint 3 — case-insensitive prefix without allocating</summary>

`len(k) >= len(p) && strings.EqualFold(k[:len(p)], p)`
</details>

## Interview drill (write the answers in your own words)
1. Stack vs heap: what makes a value escape? Give 3 examples.
2. What do `GOGC` and `GOMEMLIMIT` control? What did you set in Kubernetes, and why?
3. `sync.Pool`: when is it emptied? When does it *hurt*?
4. Why can a struct of the same fields be 40 or 24 bytes?

## Stretch goals
- `make profile P=17` → find the hottest function in the CPU profile for `BenchmarkCountByPrefix` after your fix.
- Write a benchmark that shows `sync.Pool` *losing* to plain allocation for small objects.
- Use `runtime/metrics` or `GODEBUG=gctrace=1` to watch GC cycles while running the benchmarks.
