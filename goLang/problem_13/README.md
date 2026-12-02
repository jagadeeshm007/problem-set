# Problem 13 — Delayed Job Scheduler (heap + timers + graceful shutdown)

Read **[question.md](question.md)**, then edit `src/*.go` (not the `_test.go` files).
Don't edit the provided tests in `src/*_test.go`; add your own tests in new files.

Run from `goLang/` (or from the repo root with `T=go`, e.g. `make test T=go P=13`):

| What | Command |
|---|---|
| Run tests (race detector on) | `make test P=13` |
| Verbose / one test | `make test P=13 V=1 RUN=TestName` |
| Benchmarks + allocations | `make bench P=13` |
| CPU/memory profile (pprof UI) | `make profile P=13` |
| Coverage | `make cover P=13` |
| Format, vet, lint | `make lint P=13` |
| Start over (restore the starter files) | `make reset P=13` |
| Try another approach on a new branch | `make attempt P=13 NAME=v2` |
| Commit your progress | `make save P=13 MSG="..."` |

Stuck? Ask Claude **"hint for go problem 13"**. Done? Ask **"review go problem 13"**.
