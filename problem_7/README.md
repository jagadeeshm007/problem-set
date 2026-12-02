# Problem 7 — how to work on it

Read [question.md](question.md), then edit `src/crawler.go`, `src/fetcher.go`. **Don't edit the `_test.go` files**,
but do add your own tests in a new file (e.g. `src/my_test.go`).

All commands run from the **repo root**:

| What | Command |
|---|---|
| Run all tests (race detector on) | `make test P=7` |
| Verbose output | `make test P=7 V=1` |
| One test only | `make test P=7 RUN=TestCrawl_ShortestDepthWins` |
| One subtest only | `make test P=7 RUN='TestCrawl_ShortestDepthWins/<subtest>'` |
| Benchmarks + allocations | `make bench P=7` |
| Coverage | `make cover P=7` (add `OPEN=1` for the HTML report) |
| Format / vet / lint | `make lint P=7` |
| Start over | `make reset P=7` |
| Try another approach on a branch | `make attempt P=7 NAME=worker-queue` |
| Commit progress | `make save P=7 MSG="part A done"` |

Raw go commands if you prefer: `go test -race ./problem_7/...`, `go test -run TestCrawl_ShortestDepthWins -v ./problem_7/src`.

Done? Ask Claude: **"review problem 7"**.
