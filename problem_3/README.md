# Problem 3 — how to work on it

Read [question.md](question.md), then edit `src/funcs.go`, `src/set.go`, `src/lru.go`. **Don't edit the `_test.go` files**,
but do add your own tests in a new file (e.g. `src/my_test.go`).

All commands run from the **repo root**:

| What | Command |
|---|---|
| Run all tests (race detector on) | `make test P=3` |
| Verbose output | `make test P=3 V=1` |
| One test only | `make test P=3 RUN=TestLRU` |
| One subtest only | `make test P=3 RUN='TestLRU/<subtest>'` |
| Benchmarks + allocations | `make bench P=3` |
| Coverage | `make cover P=3` (add `OPEN=1` for the HTML report) |
| Format / vet / lint | `make lint P=3` |
| Start over | `make reset P=3` |
| Try another approach on a branch | `make attempt P=3 NAME=own-list` |
| Commit progress | `make save P=3 MSG="part A done"` |

Raw go commands if you prefer: `go test -race ./problem_3/...`, `go test -run TestLRU -v ./problem_3/src`.

Done? Ask Claude: **"review problem 3"**.
