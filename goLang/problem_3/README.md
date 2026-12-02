# Problem 3 — Generic Toolkit: Map/Filter, Set, LRU Cache

Read **[question.md](question.md)**, then edit `src/*.go` (not the `_test.go` files).
Don't edit the provided tests in `src/*_test.go`; add your own tests in new files.

Run from `goLang/` (or from the repo root with `T=go`, e.g. `make test T=go P=3`):

| What | Command |
|---|---|
| Run tests (race detector on) | `make test P=3` |
| Verbose / one test | `make test P=3 V=1 RUN=TestName` |
| Benchmarks + allocations | `make bench P=3` |
| CPU/memory profile (pprof UI) | `make profile P=3` |
| Coverage | `make cover P=3` |
| Format, vet, lint | `make lint P=3` |
| Start over (restore the starter files) | `make reset P=3` |
| Try another approach on a new branch | `make attempt P=3 NAME=v2` |
| Commit your progress | `make save P=3 MSG="..."` |

Stuck? Ask Claude **"hint for go problem 3"**. Done? Ask **"review go problem 3"**.
