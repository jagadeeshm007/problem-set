# Problem 6 — how to work on it

Read [question.md](question.md), then edit `src/store.go`, `src/handler.go`, `src/cmd/kvserver/main.go`. **Don't edit the `_test.go` files**,
but do add your own tests in a new file (e.g. `src/my_test.go`).

All commands run from the **repo root**:

| What | Command |
|---|---|
| Run all tests (race detector on) | `make test P=6` |
| Verbose output | `make test P=6 V=1` |
| One test only | `make test P=6 RUN=TestStore_Janitor` |
| One subtest only | `make test P=6 RUN='TestStore_Janitor/<subtest>'` |
| Run the program | `make run P=6` |
| Benchmarks + allocations | `make bench P=6` |
| Coverage | `make cover P=6` (add `OPEN=1` for the HTML report) |
| Format / vet / lint | `make lint P=6` |
| Start over | `make reset P=6` |
| Try another approach on a branch | `make attempt P=6 NAME=heap-expiry` |
| Commit progress | `make save P=6 MSG="part A done"` |

Raw go commands if you prefer: `go test -race ./problem_6/...`, `go test -run TestStore_Janitor -v ./problem_6/src`.

Done? Ask Claude: **"review problem 6"**.
