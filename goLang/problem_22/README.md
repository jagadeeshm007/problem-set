# Problem 22 — Storage Engine: Write-Ahead Log + LSM Tree + Bloom Filters

Read **[question.md](question.md)**, then edit `src/*.go` (not the `_test.go` files).
Don't edit the provided tests in `src/*_test.go`; add your own tests in new files.

Run from `goLang/` (or from the repo root with `T=go`, e.g. `make test T=go P=22`):

| What | Command |
|---|---|
| Run tests (race detector on) | `make test P=22` |
| Verbose / one test | `make test P=22 V=1 RUN=TestName` |
| Benchmarks + allocations | `make bench P=22` |
| CPU/memory profile (pprof UI) | `make profile P=22` |
| Coverage | `make cover P=22` |
| Format, vet, lint | `make lint P=22` |
| Start over (restore the starter files) | `make reset P=22` |
| Try another approach on a new branch | `make attempt P=22 NAME=v2` |
| Commit your progress | `make save P=22 MSG="..."` |

Stuck? Ask Claude **"hint for go problem 22"**. Done? Ask **"review go problem 22"**.
