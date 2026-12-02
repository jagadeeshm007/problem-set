# Problem 5 — how to work on it

Read [question.md](question.md), then edit `src/ratelimit.go`. **Don't edit the `_test.go` files**,
but do add your own tests in a new file (e.g. `src/my_test.go`).

All commands run from the **repo root**:

| What | Command |
|---|---|
| Run all tests (race detector on) | `make test P=5` |
| Verbose output | `make test P=5 V=1` |
| One test only | `make test P=5 RUN=TestTokenBucket_FractionalRate` |
| One subtest only | `make test P=5 RUN='TestTokenBucket_FractionalRate/<subtest>'` |
| Benchmarks + allocations | `make bench P=5` |
| Coverage | `make cover P=5` (add `OPEN=1` for the HTML report) |
| Format / vet / lint | `make lint P=5` |
| Start over | `make reset P=5` |
| Try another approach on a branch | `make attempt P=5 NAME=sharded` |
| Commit progress | `make save P=5 MSG="part A done"` |

Raw go commands if you prefer: `go test -race ./problem_5/...`, `go test -run TestTokenBucket_FractionalRate -v ./problem_5/src`.

Done? Ask Claude: **"review problem 5"**.
