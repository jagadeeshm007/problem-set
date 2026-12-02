# Problem 15 — io Composition & Embedding

Read **[question.md](question.md)**, then edit `src/*.go` (not the `_test.go` files).
Don't edit the provided tests in `src/*_test.go`; add your own tests in new files.

Run from `goLang/` (or from the repo root with `T=go`, e.g. `make test T=go P=15`):

| What | Command |
|---|---|
| Run tests (race detector on) | `make test P=15` |
| Verbose / one test | `make test P=15 V=1 RUN=TestName` |
| Benchmarks + allocations | `make bench P=15` |
| CPU/memory profile (pprof UI) | `make profile P=15` |
| Coverage | `make cover P=15` |
| Format, vet, lint | `make lint P=15` |
| Start over (restore the starter files) | `make reset P=15` |
| Try another approach on a new branch | `make attempt P=15 NAME=v2` |
| Commit your progress | `make save P=15 MSG="..."` |

Stuck? Ask Claude **"hint for go problem 15"**. Done? Ask **"review go problem 15"**.
