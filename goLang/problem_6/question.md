# Problem 6 — Key-Value Store with TTL + REST API

**Day 3 · Hard · ~2h**

## Story
Build a tiny Redis-like cache service: a thread-safe in-memory store with per-key expiry,
a background janitor that frees memory, a JSON REST API, and a server that shuts down
gracefully on Ctrl-C without dropping in-flight requests.

## Part A — `src/store.go`
Follow the doc comments. Key points:
- **Copy `[]byte` in and out.** A slice is a pointer to a shared array. If you store the caller's
  slice, the caller can change your data later. The tests check this.
- Expired keys are invisible to `Get`/`Keys`/`Delete` immediately (*lazy expiry*), but they still
  take up memory until `Purge` runs. `Len` counts everything stored.
- `StartJanitor(ctx, interval)` runs `Purge` on a `time.Ticker` and **stops when ctx is done**.

## Part B — `src/handler.go`: the API
Use Go 1.22+ `http.ServeMux` patterns (`"GET /kv/{key}"`, `r.PathValue("key")`).

| Request | Success | Errors |
|---|---|---|
| `PUT /kv/{key}` body `{"value":"...","ttl_seconds":30}` (ttl optional) | `204` | `400` bad JSON / unknown field / wrong type / negative ttl · `413` body > 1 MiB |
| `GET /kv/{key}` | `200` `{"key":"k","value":"v"}` | `404` |
| `DELETE /kv/{key}` | `204` | `404` |
| `GET /kv` | `200` `{"keys":["a","b"]}` sorted, **`[]` not `null` when empty** | |
| other methods | `405` (the mux does this for you) | |

All JSON responses have `Content-Type: application/json`. All errors are JSON: `{"error":"message"}`.

## Part C — `src/cmd/kvserver/main.go`
Wire it up with graceful shutdown (see the TODOs there). Test it by hand with `make run P=6` and curl.

## Go concepts you'll use
`sync.RWMutex` · slice aliasing & copying · `time.Ticker` · `context` cancellation ·
**`testing/synctest`** (Go 1.25, a fake clock for concurrent code) · `net/http` ServeMux routing ·
`encoding/json` (struct tags, `Decoder.DisallowUnknownFields`) · `http.MaxBytesReader` +
`*http.MaxBytesError` · `httptest` · `flag` · `os/signal` · `http.Server.Shutdown`

<details><summary>Hint 1 — entry type</summary>

`type entry struct { value []byte; expiresAt time.Time }` where the zero `expiresAt` means "never".
`func (e entry) expired(now time.Time) bool { return !e.expiresAt.IsZero() && !now.Before(e.expiresAt) }`
</details>

<details><summary>Hint 2 — telling 413 apart from 400</summary>

```go
r.Body = http.MaxBytesReader(w, r.Body, MaxBodyBytes)
if err := dec.Decode(&req); err != nil {
    var mbe *http.MaxBytesError
    if errors.As(err, &mbe) { /* 413 */ }
}
```
</details>

<details><summary>Hint 3 — one JSON helper</summary>

`func writeJSON(w http.ResponseWriter, status int, v any)`. Set the header **before** `WriteHeader`.
</details>

<details><summary>Hint 4 — janitor</summary>

```go
go func() {
    t := time.NewTicker(interval)
    defer t.Stop()
    for { select { case <-ctx.Done(): return; case <-t.C: s.Purge() } }
}()
```
</details>

## Stretch goals
- Purge scans every key: O(n) while holding the lock. With 10M keys that's a latency spike.
  Research a **min-heap ordered by expiry** (`container/heap`) or Redis's sampling approach.
- Add a max-entries limit with LRU eviction (reuse your problem 3 LRU!).
- Add request logging middleware with `log/slog`.
