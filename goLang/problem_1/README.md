# Problem 1 — Text Statistics Engine

Read **[question.md](question.md)**, then edit `src/*.go` (not the `_test.go` files).
Don't edit the provided tests in `src/*_test.go`; add your own tests in new files.

Run from `goLang/` (or from the repo root with `T=go`, e.g. `make test T=go P=1`):

| What | Command |
|---|---|
| Run tests (race detector on) | `make test P=1` |
| Verbose / one test | `make test P=1 V=1 RUN=TestName` |
| Benchmarks + allocations | `make bench P=1` |
| Fuzz for 30s | `make fuzz P=1` |
| CPU/memory profile (pprof UI) | `make profile P=1` |
| Coverage | `make cover P=1` |
| Format, vet, lint | `make lint P=1` |
| Start over (restore the starter files) | `make reset P=1` |
| Try another approach on a new branch | `make attempt P=1 NAME=v2` |
| Commit your progress | `make save P=1 MSG="..."` |

Stuck? Ask Claude **"hint for go problem 1"**. Done? Ask **"review go problem 1"**.
