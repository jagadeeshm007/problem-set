# Problem 4 — how to work on it

Read [question.md](question.md), then edit `src/pool.go`, `src/pipeline.go`. **Don't edit the `_test.go` files**,
but do add your own tests in a new file (e.g. `src/my_test.go`).

All commands run from the **repo root**:

| What | Command |
|---|---|
| Run all tests (race detector on) | `make test P=4` |
| Verbose output | `make test P=4 V=1` |
| One test only | `make test P=4 RUN=TestProcess_FirstErrorCancelsRest` |
| One subtest only | `make test P=4 RUN='TestProcess_FirstErrorCancelsRest/<subtest>'` |
| Benchmarks + allocations | `make bench P=4` |
| Coverage | `make cover P=4` (add `OPEN=1` for the HTML report) |
| Format / vet / lint | `make lint P=4` |
| Start over | `make reset P=4` |
| Try another approach on a branch | `make attempt P=4 NAME=errgroup` |
| Commit progress | `make save P=4 MSG="part A done"` |

Raw go commands if you prefer: `go test -race ./problem_4/...`, `go test -run TestProcess_FirstErrorCancelsRest -v ./problem_4/src`.

Done? Ask Claude: **"review problem 4"**.
