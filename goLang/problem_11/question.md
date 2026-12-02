# Problem 11 — Resilience: Retry, Circuit Breaker, Singleflight

**Day 6 · Hard · ~2h**

## Story
Your payments service calls a flaky bank API. When the bank has a hiccup, you want to **retry**
(but not hammer it). When the bank is down hard, you want to **stop calling it** for a while
(circuit breaker), so your goroutines don't pile up waiting on timeouts. And when 500 requests ask
for the same exchange rate at the same moment, only **one** should go to the network (singleflight).
"How would you make this call resilient?" comes up in almost every backend interview.

## What you implement — `src/resilience.go`
1. **`Backoff`**: exponential backoff with *full jitter* (AWS Architecture Blog, "Exponential Backoff and Jitter").
   Watch out for overflow: `base << 200` is garbage.
2. **`Retry`** + **`Permanent`**: tests inject `Sleep` and `Rand`, so they are deterministic and instant.
   The default `Sleep` must use a timer + `select` on `ctx.Done()`, **not** `time.Sleep`.
3. **`Breaker`**: the state machine is documented in the code. The tricky part is "only one trial call in half-open".
4. **`Group[K,V]`**: a generic version of `golang.org/x/sync/singleflight`.

## Go concepts you'll use
Function-typed fields for dependency injection · error wrapping types with `Unwrap()` · `errors.Is/As` ·
`time.NewTimer` + `select` · bit shifts & overflow · state machines with `sync.Mutex` ·
`sync.WaitGroup` inside a map value · generics on structs · zero-value-usable types

<details><summary>Hint 1 — Permanent</summary>

`type permanentError struct{ err error }` with `Error()` and `Unwrap()`. In Retry: `var pe *permanentError; if errors.As(err, &pe) { return pe.err }`.
</details>

<details><summary>Hint 2 — overflow-safe backoff</summary>

Double in a loop and stop as soon as you pass the cap, or check `attempt >= 62` / `d > max/2` before shifting.
</details>

<details><summary>Hint 3 — singleflight shape</summary>

```go
type call[V any] struct { wg sync.WaitGroup; v V; err error }
// mu sync.Mutex; m map[K]*call[V]  (create the map lazily)
```
First caller: create the call, `wg.Add(1)`, unlock, run fn, `wg.Done()`, then delete the key.
Others: find the call, unlock, `wg.Wait()`, and return the shared result.
</details>

## Stretch goals
- Compose them: `breaker.Call(func() error { return Retry(...) })`. Which order is right, and why?
- Retry budgets: allow retries for at most 10% of requests to prevent retry storms.
- A sliding-window failure *rate* breaker (open at > 50% failures over the last 20 calls) instead of consecutive failures.
- What should singleflight do if `fn` panics? (`x/sync/singleflight` re-panics in every waiter.)
