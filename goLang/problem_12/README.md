# Problem 12 — Consistent Hashing Ring

Read **[question.md](question.md)**, then edit `src/*.go` (not the `_test.go` files).
Don't edit the provided tests in `src/*_test.go`; add your own tests in new files.

Run from `goLang/` (or from the repo root with `T=go`, e.g. `make test T=go P=12`):

| What | Command |
|---|---|
| Run tests (race detector on) | `make test P=12` |
| Verbose / one test | `make test P=12 V=1 RUN=TestName` |
| Benchmarks + allocations | `make bench P=12` |
| CPU/memory profile (pprof UI) | `make profile P=12` |
| Coverage | `make cover P=12` |
| Format, vet, lint | `make lint P=12` |
| Start over (restore the starter files) | `make reset P=12` |
| Try another approach on a new branch | `make attempt P=12 NAME=v2` |
| Commit your progress | `make save P=12 MSG="..."` |

Stuck? Ask Claude **"hint for go problem 12"**. Done? Ask **"review go problem 12"**.
