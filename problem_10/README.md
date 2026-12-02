# Problem 10 — how to work on it

Read [question.md](question.md), then edit `src/validate.go`. **Don't edit the `_test.go` files**,
but do add your own tests in a new file (e.g. `src/my_test.go`).

All commands run from the **repo root**:

| What | Command |
|---|---|
| Run all tests (race detector on) | `make test P=10` |
| Verbose output | `make test P=10 V=1` |
| One test only | `make test P=10 RUN=TestSliceOfStructs` |
| One subtest only | `make test P=10 RUN='TestSliceOfStructs/<subtest>'` |
| Benchmarks + allocations | `make bench P=10` |
| Coverage | `make cover P=10` (add `OPEN=1` for the HTML report) |
| Format / vet / lint | `make lint P=10` |
| Start over | `make reset P=10` |
| Try another approach on a branch | `make attempt P=10 NAME=type-cache` |
| Commit progress | `make save P=10 MSG="part A done"` |

Raw go commands if you prefer: `go test -race ./problem_10/...`, `go test -run TestSliceOfStructs -v ./problem_10/src`.

Done? Ask Claude: **"review problem 10"**.
