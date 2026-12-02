# Problem 14 — Mini Redis: RESP Protocol + TCP Server

Read **[question.md](question.md)**, then edit `src/*.go` (not the `_test.go` files).
Don't edit the provided tests in `src/*_test.go`; add your own tests in new files.

Run from `goLang/` (or from the repo root with `T=go`, e.g. `make test T=go P=14`):

| What | Command |
|---|---|
| Run tests (race detector on) | `make test P=14` |
| Verbose / one test | `make test P=14 V=1 RUN=TestName` |
| Benchmarks + allocations | `make bench P=14` |
| Fuzz the parser | `make fuzz P=14` |
| CPU/memory profile (pprof UI) | `make profile P=14` |
| Coverage | `make cover P=14` |
| Format, vet, lint | `make lint P=14` |
| Start over (restore the starter files) | `make reset P=14` |
| Try another approach on a new branch | `make attempt P=14 NAME=v2` |
| Commit your progress | `make save P=14 MSG="..."` |

Stuck? Ask Claude **"hint for go problem 14"**. Done? Ask **"review go problem 14"**.
