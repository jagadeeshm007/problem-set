# Problem 2 — how to work on it

Read [question.md](question.md), then edit `src/ledger.go`. **Don't edit the `_test.go` files**,
but do add your own tests in a new file (e.g. `src/my_test.go`).

All commands run from the **repo root**:

| What | Command |
|---|---|
| Run all tests (race detector on) | `make test P=2` |
| Verbose output | `make test P=2 V=1` |
| One test only | `make test P=2 RUN=TestTransfer` |
| One subtest only | `make test P=2 RUN='TestTransfer/<subtest>'` |
| Benchmarks + allocations | `make bench P=2` |
| Coverage | `make cover P=2` (add `OPEN=1` for the HTML report) |
| Format / vet / lint | `make lint P=2` |
| Start over | `make reset P=2` |
| Try another approach on a branch | `make attempt P=2 NAME=rwmutex` |
| Commit progress | `make save P=2 MSG="part A done"` |

Raw go commands if you prefer: `go test -race ./problem_2/...`, `go test -run TestTransfer -v ./problem_2/src`.

Done? Ask Claude: **"review problem 2"**.
