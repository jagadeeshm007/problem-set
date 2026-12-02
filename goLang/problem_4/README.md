# Problem 4 — Worker Pool & Channel Pipelines

Read **[question.md](question.md)**, then edit `src/*.go` (not the `_test.go` files).
Don't edit the provided tests in `src/*_test.go`; add your own tests in new files.

Run from `goLang/` (or from the repo root with `T=go`, e.g. `make test T=go P=4`):

| What | Command |
|---|---|
| Run tests (race detector on) | `make test P=4` |
| Verbose / one test | `make test P=4 V=1 RUN=TestName` |
| Benchmarks + allocations | `make bench P=4` |
| CPU/memory profile (pprof UI) | `make profile P=4` |
| Coverage | `make cover P=4` |
| Format, vet, lint | `make lint P=4` |
| Start over (restore the starter files) | `make reset P=4` |
| Try another approach on a new branch | `make attempt P=4 NAME=v2` |
| Commit your progress | `make save P=4 MSG="..."` |

Stuck? Ask Claude **"hint for go problem 4"**. Done? Ask **"review go problem 4"**.
