# Problem 2 — Concurrent Bank Ledger

**Day 1 · Medium · ~1h45m**

## Story
A fintech startup needs an in-memory ledger for their prototype. Money must never be created
or destroyed, even when hundreds of goroutines move it around at once, and callers must be
able to tell *why* an operation failed so they can show the right message.

## What you implement — `src/ledger.go`
Every function with a `// TODO`. The doc comments are the spec. Key points:

1. **Money is `Cents` (int64).** `Cents.String()` renders `1234` → `$12.34`, `-5` → `-$0.05`.
2. **Errors are part of the API:**
   - Sentinel errors (`ErrAccountNotFound`, …) must be **wrapped with context**, so
     `errors.Is(err, ErrAccountNotFound)` is true **and** the message mentions the account id.
     e.g. `fmt.Errorf("withdraw from %q: %w", id, ErrAccountNotFound)`.
   - Insufficient funds returns `*InsufficientFundsError`, which callers inspect with `errors.As`.
3. **Atomic transfers**: if anything fails (unknown account, insufficient funds), *no* balance changes.
4. **History** records only successful operations, and `History()` returns a **copy**. The caller
   must not be able to modify the ledger through the returned slice.
5. **Concurrency-safe**: all methods may be called from many goroutines. `make test` runs `-race`.
6. `TxKind` is an `iota` enum with a `String()` method (the `fmt.Stringer` interface).

## Go concepts you'll use
Structs & methods · **pointer vs value receivers** · named types · `iota` enums · `fmt.Stringer` ·
sentinel errors · custom error types · `errors.Is` / `errors.As` / `%w` · maps · `sync.Mutex` + `defer` ·
slice copying (`slices.Clone`) · the race detector

<details><summary>Hint 1</summary>

Why is `Error()` defined on `*InsufficientFundsError` (pointer) instead of the value? What would
`errors.As(err, &ife)` need to look like if you returned a value instead?
</details>

<details><summary>Hint 2</summary>

The simplest correct design is one `sync.Mutex` on the Ledger, locked for each whole operation.
Do that first. Per-account locks are a stretch goal, and they bring the risk of **deadlock**
(Transfer a→b and b→a at the same time). How would you avoid that? (Lock ordering.)
</details>

<details><summary>Hint 3</summary>

Absolute value + padding: `fmt.Sprintf("%s$%d.%02d", sign, abs/100, abs%100)`.
</details>

## Stretch goals
- Use `sync.RWMutex` so `Balance`/`History` don't block each other. Benchmark before and after.
- Per-account locking with consistent lock ordering. Is it actually faster? Write a benchmark that proves it.
- What happens with `Cents(math.MinInt64).String()`?
