# Problem 8 — Log Analyzer CLI

Read **[question.md](question.md)**, then edit `src/*.go` (not the `_test.go` files).
Don't edit the provided tests in `src/*_test.go`; add your own tests in new files.

Run from `goLang/` (or from the repo root with `T=go`, e.g. `make test T=go P=8`):

| What | Command |
|---|---|
| Run tests (race detector on) | `make test P=8` |
| Run the program | `make run P=8` |
| Verbose / one test | `make test P=8 V=1 RUN=TestName` |
| Benchmarks + allocations | `make bench P=8` |
| CPU/memory profile (pprof UI) | `make profile P=8` |
| Coverage | `make cover P=8` |
| Format, vet, lint | `make lint P=8` |
| Start over (restore the starter files) | `make reset P=8` |
| Try another approach on a new branch | `make attempt P=8 NAME=v2` |
| Commit your progress | `make save P=8 MSG="..."` |

Stuck? Ask Claude **"hint for go problem 8"**. Done? Ask **"review go problem 8"**.
