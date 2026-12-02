# Problem 8 — how to work on it

Read [question.md](question.md), then edit `src/logstat.go`, `src/cli.go`. **Don't edit the `_test.go` files**,
but do add your own tests in a new file (e.g. `src/my_test.go`).

All commands run from the **repo root**:

| What | Command |
|---|---|
| Run all tests (race detector on) | `make test P=8` |
| Verbose output | `make test P=8 V=1` |
| One test only | `make test P=8 RUN=TestRun_JSON` |
| One subtest only | `make test P=8 RUN='TestRun_JSON/<subtest>'` |
| Run the program | `make run P=8 ARGS="problem_8/testdata/sample.log"` |
| Benchmarks + allocations | `make bench P=8` |
| Coverage | `make cover P=8` (add `OPEN=1` for the HTML report) |
| Format / vet / lint | `make lint P=8` |
| Start over | `make reset P=8` |
| Try another approach on a branch | `make attempt P=8 NAME=zero-alloc` |
| Commit progress | `make save P=8 MSG="part A done"` |

Raw go commands if you prefer: `go test -race ./problem_8/...`, `go test -run TestRun_JSON -v ./problem_8/src`.

Done? Ask Claude: **"review problem 8"**.
