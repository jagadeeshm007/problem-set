# Problem 1 — how to work on it

Read [question.md](question.md), then edit `src/textstats.go`. **Don't edit the `_test.go` files**,
but do add your own tests in a new file (e.g. `src/my_test.go`).

All commands run from the **repo root**:

| What | Command |
|---|---|
| Run all tests (race detector on) | `make test P=1` |
| Verbose output | `make test P=1 V=1` |
| One test only | `make test P=1 RUN=TestTokenize` |
| One subtest only | `make test P=1 RUN='TestTokenize/unicode'` |
| Benchmarks + allocations | `make bench P=1` |
| Fuzz for 30s | `make fuzz P=1` |
| Coverage | `make cover P=1` (add `OPEN=1` for the HTML report) |
| Format / vet / lint | `make lint P=1` |
| Start over | `make reset P=1` |
| Try another approach on a branch | `make attempt P=1 NAME=heap` |
| Commit progress | `make save P=1 MSG="part A done"` |

Raw go commands if you prefer: `go test -race ./problem_1/...`, `go test -run TestTokenize -v ./problem_1/src`.

Done? Ask Claude: **"review problem 1"**.
