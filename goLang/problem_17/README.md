# Problem 17 — Performance Engineering: Allocations, Layout, Pools, pprof

Read **[question.md](question.md)**, then edit `src/*.go` (not the `_test.go` files).
Don't edit the provided tests in `src/*_test.go`; add your own tests in new files.

Run from `goLang/` (or from the repo root with `T=go`, e.g. `make test T=go P=17`):

| What | Command |
|---|---|
| Run tests (race detector on) | `make test P=17` |
| Verbose / one test | `make test P=17 V=1 RUN=TestName` |
| Benchmarks + allocations | `make bench P=17` |
| CPU/memory profile (pprof UI) | `make profile P=17` |
| Coverage | `make cover P=17` |
| Format, vet, lint | `make lint P=17` |
| Start over (restore the starter files) | `make reset P=17` |
| Try another approach on a new branch | `make attempt P=17 NAME=v2` |
| Commit your progress | `make save P=17 MSG="..."` |

Stuck? Ask Claude **"hint for go problem 17"**. Done? Ask **"review go problem 17"**.
