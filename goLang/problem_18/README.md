# Problem 18 — Concurrency Interview Puzzles

Read **[question.md](question.md)**, then edit `src/*.go` (not the `_test.go` files).
Don't edit the provided tests in `src/*_test.go`; add your own tests in new files.

Run from `goLang/` (or from the repo root with `T=go`, e.g. `make test T=go P=18`):

| What | Command |
|---|---|
| Run tests (race detector on) | `make test P=18` |
| Verbose / one test | `make test P=18 V=1 RUN=TestName` |
| Benchmarks + allocations | `make bench P=18` |
| CPU/memory profile (pprof UI) | `make profile P=18` |
| Coverage | `make cover P=18` |
| Format, vet, lint | `make lint P=18` |
| Start over (restore the starter files) | `make reset P=18` |
| Try another approach on a new branch | `make attempt P=18 NAME=v2` |
| Commit your progress | `make save P=18 MSG="..."` |

Stuck? Ask Claude **"hint for go problem 18"**. Done? Ask **"review go problem 18"**.
