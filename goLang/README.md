# Go Track: 26 problems, fundamentals → production systems

Each problem: `question.md` (spec, hints, interview drill, stretch goals), `README.md` (commands), `src/` (your code + tests).
Run from `goLang/`: `make test P=1` (or from the root: `make test T=go P=1`). Interview Q&A: [INTERVIEW.md](INTERVIEW.md).

| # | Problem | Level | Core concepts |
|---|---|---|---|
| 1 | [Text statistics engine](problem_1/question.md) | Medium | strings/unicode, maps, sorting, io.Reader, bufio, fuzzing, benchmarks |
| 2 | [Concurrent bank ledger](problem_2/question.md) | Medium | methods, iota, custom errors, errors.Is/As, Mutex |
| 3 | [Generic toolkit + LRU](problem_3/question.md) | Medium-Hard | generics, constraints, iter.Seq, container/list |
| 4 | [Worker pool & pipelines](problem_4/question.md) | Hard | goroutines, channels, select, context, leaks |
| 5 | [Rate limiter + middleware](problem_5/question.md) | Hard | DI via interfaces, time, middleware, httptest |
| 6 | [KV store with TTL + REST API](problem_6/question.md) | Hard | RWMutex, ServeMux, JSON, synctest, graceful shutdown |
| 7 | [Concurrent web crawler](problem_7/question.md) | Hard | BFS, semaphores, net/url, HTTP client |
| 8 | [Log analyzer CLI](problem_8/question.md) | Medium-Hard | parsing, flag, exit codes, testable main |
| 9 | [Generic pub/sub broker](problem_9/question.md) | Hard | channel ownership, non-blocking send, races |
| 10 | [Struct validator](problem_10/question.md) | Medium-Hard | reflect, struct tags, recursion |
| 11 | [Retry, circuit breaker, singleflight](problem_11/question.md) | Hard | backoff+jitter, state machines, generic coalescing |
| 12 | [Consistent hashing ring](problem_12/question.md) | Medium-Hard | virtual nodes, binary search, distribution |
| 13 | [Delayed job scheduler](problem_13/question.md) | Hard | container/heap, timers, wakeups, graceful shutdown, synctest |
| 14 | [Mini Redis: RESP + TCP server](problem_14/question.md) | Hard | net, bufio, protocol parsing, pipelining, fuzzing |
| 15 | [io composition & embedding](problem_15/question.md) | Medium | io contracts, io.Pipe, gzip, hashing, embedding |
| 16 | [Production HTTP service](problem_16/question.md) | Medium-Hard | slog, request IDs, recover, probes, go:embed |
| 17 | [Performance engineering](problem_17/question.md) | Medium-Hard | allocs, escape analysis, sync.Pool, struct layout, pprof |
| 18 | [Concurrency interview puzzles](problem_18/question.md) | Medium-Hard | odd/even, k-way merge, barrier, semaphore, hedging |
| 19 | [DSA classics in Go](problem_19/question.md) | Medium | heaps, graphs, sliding window, trie, two heaps |
| 20 | [URL shortener on database/sql](problem_20/question.md) | Hard | SQL, transactions, atomic updates, error mapping |
| 21 | [Kafka consumer semantics](problem_21/question.md) | Hard | at-least-once, commits, DLQ, idempotency |
| 22 | [Storage engine: WAL + LSM + Bloom](problem_22/question.md) | Hard | binary formats, CRC, fsync, crash recovery, compaction |
| 23 | [Raft: election + replication](problem_23/question.md) | Hard | terms, quorums, log matching, deterministic simulation |
| 24 | [Postgres lab](problem_24/question.md) | Medium-Hard | isolation levels, write skew, EXPLAIN, keyset pagination, ON CONFLICT (Docker) |
| 25 | [gRPC interceptors](problem_25/question.md) | Medium-Hard | W3C traceparent, retries + full jitter, recovery, status codes |
| 26 | [Auth from first principles](problem_26/question.md) | Medium-Hard | JWT verification, alg confusion, PKCE, Zanzibar ReBAC |

Problems 14, 17 and 21 mirror common production work (Redis, performance tuning, Kafka). 22–26 are the senior-level internals
(storage, consensus, databases, RPC, auth) that system-design rounds probe. Each question.md starts with "Why it matters".

```bash
make test P=4            # race detector on (problem 17 runs without -race because of its alloc budgets)
make bench P=17          # benchmarks + allocations
make profile P=17        # pprof web UI
make fuzz P=14           # fuzz the RESP parser
make run P=6             # problems 6 and 8 have runnable programs
make progress            # ✅/❌ table
```
