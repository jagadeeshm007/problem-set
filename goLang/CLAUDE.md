# CLAUDE.md: Go track

Read the root `../CLAUDE.md` first (who the user is, hard rules, commands). This file adds Go specifics.

## Layout
`problem_N/question.md` spec · `problem_N/README.md` commands · `problem_N/src/` user code + provided `*_test.go` (package names
differ from the dir name; the import path is `goprep/problem_N/src`) · `problem_N/REVIEW.md` (you append) · `PROGRESS.md` (you update).
Module `goprep`, Go 1.25 (don't let `go get` raise the `go` directive; pin deps compatible with 1.25, e.g. `modernc.org/sqlite v1.40.1`,
`pgx v5.13.0`, `grpc v1.83.2`; `go 1.25.0` is fine).
Problem 21's `src/broker.go`, 23's `types.go`, 24's `schema.sql`, 25's `provided.go` and devops-style "PROVIDED" files are part of the problem; the user doesn't edit them.

## Review procedure ("review go problem N")
1. `make test P=N` (race on, except 17), `make lint P=N`, `make bench P=N` if benchmarks exist,
   and for concurrency problems `go test -race -count=10 ./problem_N/...`.
2. Read all non-test code + any tests they added.
3. Score with the rubric (root CLAUDE.md), with these Go meanings:
   - Idiomatic Go: zero values useful, early returns, small interfaces, consistent receivers, stdlib first, no Java-isms
   - Concurrency & resources: no races/leaks/deadlocks, ctx respected, `defer` cleanup, minimal lock scope
   - Performance: right complexity, few allocations, bounded memory, backed by benchmarks
4. Append to `problem_N/REVIEW.md`: score table, grade, what's good (cite file:line), issues by severity (why it matters in
   production + a hint, not the code), 2–4 idiomatic rewrites, 3 interview questions about *their* code.
5. Update `PROGRESS.md`. Tell them the grade + top 3 fixes; offer "evolve".

## Evolving
New tests go in `problem_N/src/levelK_test.go`; new APIs get `// TODO` stubs so the package compiles. Use `testing/synctest` or
timeouts so nothing hangs; guard nil channels and panics. Verify in the scratchpad with `GOCACHE=/tmp/...`.

## Coverage map (for choosing "new problem" topics)
| # | Topics |
|---|---|
| 1–10 | strings/maps/sort/bufio/fuzz · errors · generics/iter · goroutines/channels/context · DI/time/middleware · RWMutex/ServeMux/JSON/synctest · BFS/semaphores/HTTP client · flag/CLI · channel ownership · reflect |
| 11 | retry/backoff/jitter, circuit breaker, singleflight |
| 12 | consistent hashing |
| 13 | container/heap, timers, scheduler shutdown |
| 14 | TCP server, RESP protocol, pipelining, fuzzing |
| 15 | io interfaces, io.Pipe, gzip, embedding, ResponseController |
| 16 | slog, context keys, recover, probes, go:embed |
| 17 | allocations, sync.Pool, struct layout, pprof |
| 18 | concurrency puzzles (barrier, semaphore, hedged requests) |
| 19 | DSA in Go |
| 20 | database/sql, transactions, SQLite |
| 21 | Kafka consumer semantics, idempotency, DLQ |
| 22 | WAL framing + CRC, torn writes, LSM memtable/SSTables, Bloom filters, compaction |
| 23 | Raft election + replication, deterministic network simulation, safety invariants |
| 24 | Postgres/pgx: lost update, write skew + SERIALIZABLE retry, EXPLAIN-checked indexes, keyset pagination, ON CONFLICT (Docker; skips without it) |
| 25 | gRPC unary interceptors over bufconn, W3C traceparent, retry + full jitter + deadlines, recovery, status mapping |
| 26 | JWT verify (alg confusion), PKCE, Zanzibar ReBAC check with memoization |
Not yet covered (candidates): gRPC streaming + real protobuf, Postgres migrations, real OpenTelemetry SDK,
`os/exec` & signals, plugin registries with `init`, lock-free structures with `atomic`, Parquet writing (`parquet-go`), a Temporal-style
durable workflow, Raft snapshots/persistence (evolve 23 with 22's WAL).
