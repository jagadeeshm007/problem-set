# Problem 2 — Concurrent Bank Ledger

Read **[question.md](question.md)**, then edit `src/*.go` (not the `_test.go` files).
Don't edit the provided tests in `src/*_test.go`; add your own tests in new files.

Run from `goLang/` (or from the repo root with `T=go`, e.g. `make test T=go P=2`):

| What | Command |
|---|---|
| Run tests (race detector on) | `make test P=2` |
| Verbose / one test | `make test P=2 V=1 RUN=TestName` |
| Benchmarks + allocations | `make bench P=2` |
| CPU/memory profile (pprof UI) | `make profile P=2` |
| Coverage | `make cover P=2` |
| Format, vet, lint | `make lint P=2` |
| Start over (restore the starter files) | `make reset P=2` |
| Try another approach on a new branch | `make attempt P=2 NAME=v2` |
| Commit your progress | `make save P=2 MSG="..."` |

Stuck? Ask Claude **"hint for go problem 2"**. Done? Ask **"review go problem 2"**.
