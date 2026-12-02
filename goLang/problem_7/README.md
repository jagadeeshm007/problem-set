# Problem 7 — Concurrent Web Crawler

Read **[question.md](question.md)**, then edit `src/*.go` (not the `_test.go` files).
Don't edit the provided tests in `src/*_test.go`; add your own tests in new files.

Run from `goLang/` (or from the repo root with `T=go`, e.g. `make test T=go P=7`):

| What | Command |
|---|---|
| Run tests (race detector on) | `make test P=7` |
| Verbose / one test | `make test P=7 V=1 RUN=TestName` |
| Benchmarks + allocations | `make bench P=7` |
| CPU/memory profile (pprof UI) | `make profile P=7` |
| Coverage | `make cover P=7` |
| Format, vet, lint | `make lint P=7` |
| Start over (restore the starter files) | `make reset P=7` |
| Try another approach on a new branch | `make attempt P=7 NAME=v2` |
| Commit your progress | `make save P=7 MSG="..."` |

Stuck? Ask Claude **"hint for go problem 7"**. Done? Ask **"review go problem 7"**.
