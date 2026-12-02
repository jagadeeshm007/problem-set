# Problem 9 — how to work on it

Read [question.md](question.md), then edit `src/broker.go`. **Don't edit the `_test.go` files**,
but do add your own tests in a new file (e.g. `src/my_test.go`).

All commands run from the **repo root**:

| What | Command |
|---|---|
| Run all tests (race detector on) | `make test P=9` |
| Verbose output | `make test P=9 V=1` |
| One test only | `make test P=9 RUN=TestConcurrentChaos` |
| One subtest only | `make test P=9 RUN='TestConcurrentChaos/<subtest>'` |
| Benchmarks + allocations | `make bench P=9` |
| Coverage | `make cover P=9` (add `OPEN=1` for the HTML report) |
| Format / vet / lint | `make lint P=9` |
| Start over | `make reset P=9` |
| Try another approach on a branch | `make attempt P=9 NAME=rwmutex` |
| Commit progress | `make save P=9 MSG="part A done"` |

Raw go commands if you prefer: `go test -race ./problem_9/...`, `go test -run TestConcurrentChaos -v ./problem_9/src`.

Done? Ask Claude: **"review problem 9"**.
