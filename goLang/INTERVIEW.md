# Go Interview Bank: most-asked questions

Answer out loud first, then open the answer. Concurrency questions dominate mid/senior Go loops; generics and performance
show up for senior roles. "→ Pn" points to the problem that drills it.

## Language & runtime
<details><summary>1. How does a slice work internally? What happens on append beyond capacity? → P3, P6</summary>

A slice header is (pointer, len, cap) over a backing array. Appending beyond cap allocates a new array (≈2× for small, ~1.25× for large),
copies, and returns a header pointing to it, so old slices still alias the old array. Gotchas: `s[:0]` filtering mutates the input;
returning sub-slices of big buffers keeps them alive; storing caller slices without copying (P6).
</details>

<details><summary>2. Maps: are they safe for concurrent use? Iteration order? What changed in Go 1.24?</summary>

Not safe for concurrent writes (the runtime may throw "concurrent map writes"); use a Mutex/RWMutex or sync.Map for specific patterns.
Iteration order is randomized. Go 1.24 switched to a Swiss-table implementation (faster, same semantics).
</details>

<details><summary>3. Interfaces: what is the nil-interface gotcha?</summary>

An interface holding a typed nil pointer (`var p *MyErr = nil; var err error = p`) is NOT nil, because the interface has a type.
Return a literal `nil` for "no error". Interfaces are satisfied implicitly; keep them small and define them where they're consumed.
</details>

<details><summary>4. Value vs pointer receivers: how do you choose? → P2</summary>

Pointer if the method mutates, the struct is large, or it contains a mutex (no copying!). Be consistent across a type's methods.
The method set of T excludes pointer-receiver methods, which matters for interface satisfaction.
</details>

<details><summary>5. Errors: sentinel vs typed vs wrapped; errors.Is vs errors.As → P2, P11</summary>

Sentinel (`var ErrX = errors.New`) is compared with `errors.Is`; typed errors carry fields and are extracted with `errors.As`; wrap with
`fmt.Errorf("ctx: %w", err)` so the chain stays inspectable. `errors.Join` aggregates. Don't wrap and also log at every layer.
</details>

<details><summary>6. defer: evaluation order and cost; panics and recover → P16</summary>

Deferred calls run LIFO; arguments are evaluated at defer time. recover only works inside a deferred function in the panicking goroutine.
A panic in a goroutine you didn't recover kills the process. HTTP servers recover per request, but your own goroutines don't.
</details>

<details><summary>7. Generics: constraints, ~T, when NOT to use generics → P3</summary>

Type params with constraints (`comparable`, unions like `~int | ~float64`). `~` includes defined types with that underlying type.
Use them for containers/algorithms over many types; don't use them where an interface method call expresses the behavior better.
</details>

<details><summary>8. Escape analysis, stack vs heap, GC tuning → P17</summary>

The compiler keeps values on the stack unless they escape (returned pointers, stored in heap objects, captured by escaping closures,
interface conversions of non-constant values, unknown sizes). `go build -gcflags=-m` shows it. GC is concurrent mark-sweep, tuned with
GOGC (heap growth target) and GOMEMLIMIT (soft memory cap, important in containers).
</details>

## Concurrency
<details><summary>9. Goroutines vs OS threads; what is the GMP scheduler?</summary>

Goroutines start with tiny growable stacks and are multiplexed by the runtime: G (goroutine) runs on M (OS thread) holding a P
(processor, count = GOMAXPROCS). Work stealing balances run queues, and syscalls hand off the P. Preemption has been asynchronous since Go 1.14.
</details>

<details><summary>10. Buffered vs unbuffered channels; who closes a channel? → P4, P9</summary>

Unbuffered = synchronous hand-off; buffered decouples up to cap. Only the sender closes, never the receiver. Sending on a closed channel
panics, and receiving gives the zero value with ok=false. With many senders, close after a WaitGroup (fan-in) or don't close at all.
</details>

<details><summary>11. How do goroutine leaks happen and how do you detect them? → P4, P18</summary>

A goroutine blocked forever on a send/receive nobody will complete (e.g. a result channel after the caller returned on timeout). Fix with
buffered result channels, `select` on `ctx.Done()`, and closing inputs. Detect with tests (goleak, `runtime.NumGoroutine`, synctest) and pprof goroutine profiles.
</details>

<details><summary>12. context: what goes in it; cancellation propagation → P4, P7, P11</summary>

Deadlines, cancellation, and request-scoped values (request ID, auth) with unexported key types. Pass it as the first arg, never store it in
structs. Cancelling a parent cancels its children. Check `ctx.Err()` / `select` on `Done()` in loops and blocking calls.
</details>

<details><summary>13. Mutex vs RWMutex vs atomic vs channels: when to use each? → P2, P6, P9</summary>

Mutex for shared state invariants; RWMutex when reads dominate and critical sections are non-trivial (it has its own overhead);
atomics for single counters/flags; channels for ownership transfer and pipelines ("share memory by communicating"). Measure before choosing.
</details>

<details><summary>14. Implement bounded parallelism with "first error cancels the rest" → P4 (errgroup)</summary>

A semaphore channel or N workers reading a jobs channel; `sync.Once` to record the first error and cancel a derived context; the feeder
selects on ctx.Done(); `wg.Wait()` then return the first real error. This is `errgroup.WithContext` + `SetLimit`.
</details>

<details><summary>15. What does the race detector catch, and what doesn't it?</summary>

Data races that actually happen during the run (happens-before violations). It misses races on paths not executed and logic races
(check-then-act on a sync.Map). It costs ~2–10× CPU and memory, so run it in CI tests, not in production.
</details>

## Production & systems
<details><summary>16. Graceful shutdown of an HTTP server in Kubernetes → P6, P16, devops P4</summary>

Handle SIGTERM (`signal.NotifyContext`), fail readiness, wait for endpoint removal (preStop sleep), call `srv.Shutdown(ctx)` with a timeout
to drain in-flight requests, then stop background workers and flush telemetry. Exit before terminationGracePeriodSeconds.
</details>

<details><summary>17. How do you profile a slow Go service in production? → P17</summary>

`net/http/pprof` behind auth: CPU profile (30s), heap (inuse vs alloc), goroutine, block/mutex profiles; `go tool pprof -http`. Compare
before/after with benchstat. Add continuous profiling (Pyroscope/Parca) for long-term regressions.
</details>

<details><summary>18. Retries: what makes them safe? → P11, P21</summary>

Idempotency (keys or natural idempotency), exponential backoff with jitter, retry budgets, only retrying retryable errors (5xx/timeouts,
not 4xx), circuit breakers to stop hammering, and deadlines so retries don't exceed the caller's budget.
</details>

<details><summary>19. database/sql: connection pooling, transactions, common bugs → P20</summary>

`*sql.DB` is a pool (SetMaxOpenConns/Idle/ConnMaxLifetime). Always `rows.Close()` and check `rows.Err()`; map `sql.ErrNoRows`; use
`*Context` methods; `defer tx.Rollback()` after BeginTx. Avoid read-modify-write races (atomic UPDATE, SELECT FOR UPDATE).
</details>

<details><summary>20. Explain at-least-once vs exactly-once in a Kafka consumer → P21</summary>

Commit after processing = at-least-once (duplicates possible after a crash/rebalance). Commit before = at-most-once (loss possible).
"Exactly-once" end-to-end needs idempotent sinks (dedupe by event ID, upserts, deterministic object names) or transactional
read-process-write within Kafka.
</details>

## Internals (problems 22–26)
<details><summary>21. What is a write-ahead log and how do you recover from a torn write? → P22</summary>

Append each change (length + checksum + payload) and fsync before acknowledging; on startup replay records until the
first incomplete/bad-checksum record at the tail, truncate there, and treat corruption in the middle as fatal.
</details>

<details><summary>22. Walk through an LSM tree read and write. Why Bloom filters? → P22</summary>

Write: WAL, then memtable; flush to immutable sorted SSTables; compaction merges them and drops tombstones/overwrites.
Read: memtable, then SSTables newest-first; each table's Bloom filter skips files that can't contain the key. The
trade-offs are write amplification vs read amplification vs space amplification.
</details>

<details><summary>23. Raft: why can't a leader commit an entry from a previous term by counting replicas? → P23</summary>

A newer leader without that entry could still win an election and overwrite it (Figure 8). A leader only commits entries
from its own term by majority; earlier entries are committed indirectly. Votes require the candidate's log to be at
least as up to date (last term, then last index).
</details>

<details><summary>24. Lost update vs write skew; which isolation level prevents which? → P24</summary>

A lost update (two read-modify-writes on one row) is prevented by an atomic conditional UPDATE, `SELECT … FOR UPDATE`,
or REPEATABLE READ in Postgres. Write skew (two transactions read the same set, each updates a different row, which
breaks an invariant) needs SERIALIZABLE (SSI, retry on 40001) or explicit locks on what you read.
</details>

<details><summary>25. How does a trace id propagate, and why full jitter? → P25</summary>

The W3C `traceparent` header (version-trace-parent-flags) is injected by the client interceptor and extracted by the server,
which starts a child span and puts it in ctx for the next hop. Full jitter (`rand(0, min(cap, base·2^n))`) spreads retries
from many clients so a recovering service isn't hit by synchronized waves.
</details>

<details><summary>26. How do you validate a JWT at a resource server? The alg-confusion attack? → P26</summary>

Look up the key by kid, require the header alg to equal the key's algorithm (never let the token choose), verify the
signature over the original base64 header.payload, then check exp/nbf with skew, iss, and aud. Confusion attack: with an
RS256 public key used as an HS256 secret, a lenient library accepts forged HMAC tokens.
</details>

## Coding prompts to practice (timebox 25 min each)
LRU cache (P3) · rate limiter (P5) · worker pool with ordered results (P4) · pub/sub (P9) · in-memory KV with TTL (P6) ·
web crawler (P7) · print odd/even with 2 goroutines (P18) · merge k sorted channels (P18) · circuit breaker (P11) ·
consistent hashing (P12) · RESP parser (P14) · scheduler with heap (P13).
