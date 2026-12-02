# Problem 11 — Resilience: Retry, Circuit Breaker, Singleflight

Read **[question.md](question.md)**, then edit `src/*.go` (not the `_test.go` files).
Don't edit the provided tests in `src/*_test.go`; add your own tests in new files.

Run from `goLang/` (or from the repo root with `T=go`, e.g. `make test T=go P=11`):

| What | Command |
|---|---|
| Run tests (race detector on) | `make test P=11` |
| Verbose / one test | `make test P=11 V=1 RUN=TestName` |
| Benchmarks + allocations | `make bench P=11` |
| CPU/memory profile (pprof UI) | `make profile P=11` |
| Coverage | `make cover P=11` |
| Format, vet, lint | `make lint P=11` |
| Start over (restore the starter files) | `make reset P=11` |
| Try another approach on a new branch | `make attempt P=11 NAME=v2` |
| Commit your progress | `make save P=11 MSG="..."` |

Stuck? Ask Claude **"hint for go problem 11"**. Done? Ask **"review go problem 11"**.
