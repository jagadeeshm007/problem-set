# Problem 16 — Production-Ready HTTP Service (slog, request IDs, recover, probes, embed)

Read **[question.md](question.md)**, then edit `src/*.go` (not the `_test.go` files).
Don't edit the provided tests in `src/*_test.go`; add your own tests in new files.

Run from `goLang/` (or from the repo root with `T=go`, e.g. `make test T=go P=16`):

| What | Command |
|---|---|
| Run tests (race detector on) | `make test P=16` |
| Verbose / one test | `make test P=16 V=1 RUN=TestName` |
| Benchmarks + allocations | `make bench P=16` |
| CPU/memory profile (pprof UI) | `make profile P=16` |
| Coverage | `make cover P=16` |
| Format, vet, lint | `make lint P=16` |
| Start over (restore the starter files) | `make reset P=16` |
| Try another approach on a new branch | `make attempt P=16 NAME=v2` |
| Commit your progress | `make save P=16 MSG="..."` |

Stuck? Ask Claude **"hint for go problem 16"**. Done? Ask **"review go problem 16"**.
