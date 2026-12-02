# Problem 25 — gRPC Interceptors: Trace Propagation, Retries with Jitter, Recovery, Error Mapping

Read **[question.md](question.md)**, then edit `src/*.go` (not the `_test.go` files).
Don't edit the provided tests in `src/*_test.go`; add your own tests in new files.

Run from `goLang/` (or from the repo root with `T=go`, e.g. `make test T=go P=25`):

| What | Command |
|---|---|
| Run tests (race detector on) | `make test P=25` |
| Verbose / one test | `make test P=25 V=1 RUN=TestName` |
| Benchmarks + allocations | `make bench P=25` |
| CPU/memory profile (pprof UI) | `make profile P=25` |
| Coverage | `make cover P=25` |
| Format, vet, lint | `make lint P=25` |
| Start over (restore the starter files) | `make reset P=25` |
| Try another approach on a new branch | `make attempt P=25 NAME=v2` |
| Commit your progress | `make save P=25 MSG="..."` |

Stuck? Ask Claude **"hint for go problem 25"**. Done? Ask **"review go problem 25"**.
