# Problem 24 — Postgres Lab: Isolation, Indexes, Keyset Pagination, Idempotency

Read **[question.md](question.md)**, then edit `src/*.go` (not the `_test.go` files).
Don't edit the provided tests in `src/*_test.go`; add your own tests in new files.

Run from `goLang/` (or from the repo root with `T=go`, e.g. `make test T=go P=24`):

| What | Command |
|---|---|
| Run tests (race detector on) | `make test P=24` |
| Verbose / one test | `make test P=24 V=1 RUN=TestName` |
| Benchmarks + allocations | `make bench P=24` |
| CPU/memory profile (pprof UI) | `make profile P=24` |
| Coverage | `make cover P=24` |
| Format, vet, lint | `make lint P=24` |
| Start over (restore the starter files) | `make reset P=24` |
| Try another approach on a new branch | `make attempt P=24 NAME=v2` |
| Commit your progress | `make save P=24 MSG="..."` |

Stuck? Ask Claude **"hint for go problem 24"**. Done? Ask **"review go problem 24"**.
