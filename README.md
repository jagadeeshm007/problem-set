# Go Prep: 10 problems, 5 days, basic → advanced

Hands-on Go practice for a mid-level engineer. Each problem gives you **starter code, a full test suite,
and a spec**. You write the code until `make test` is green, then ask Claude to review it and give you
the next, harder level.

## Setup
- Go **1.25+** (`go version`). The tests use `testing/synctest`, `wg.Go`, `b.Loop`, and range-over-func.
- Optional: `golangci-lint` for `make lint`.

## Plan (3h coding/day, plus your 3h of study)

| Day | # | Problem | Level | Core concepts |
|---|---|---|---|---|
| 1 | [1](problem_1/question.md) | Text statistics engine | Medium | strings, unicode, maps, sorting, `io.Reader`, `bufio`, fuzzing, benchmarks |
| 1 | [2](problem_2/question.md) | Concurrent bank ledger | Medium | structs/methods, receivers, `iota`, custom errors, `errors.Is/As`, `sync.Mutex` |
| 2 | [3](problem_3/question.md) | Generic toolkit + LRU cache | Medium-Hard | generics, constraints, `iter.Seq`, zero values, `container/list` |
| 2 | [4](problem_4/question.md) | Worker pool & pipelines | Hard | goroutines, channels, `select`, `context`, `WaitGroup`, leaks |
| 3 | [5](problem_5/question.md) | Rate limiter + middleware | Hard | interfaces for DI, `time`, HTTP middleware, `httptest` |
| 3 | [6](problem_6/question.md) | KV store with TTL + REST API | Hard | `RWMutex`, `net/http` routing, JSON, `synctest`, graceful shutdown |
| 4 | [7](problem_7/question.md) | Concurrent web crawler | Hard | BFS, semaphores, `net/url`, `regexp`, HTTP client |
| 4 | [8](problem_8/question.md) | Log analyzer CLI | Medium-Hard | parsing, `flag`, exit codes, testable `main`, percentiles |
| 5 | [9](problem_9/question.md) | Generic pub/sub broker | Hard | channel ownership, closing, non-blocking send, race detector |
| 5 | [10](problem_10/question.md) | Struct validator | Medium-Hard | `reflect`, struct tags, recursion, error aggregation |

Each problem folder has `question.md` (the spec, hints, and stretch goals), `README.md` (how to run it),
and `src/` (your code plus the tests).

## Commands (from the repo root)

```bash
make                 # list all targets
make test P=1        # run problem 1 tests (race detector on)
make test P=1 V=1 RUN=TestTokenize
make bench P=1       # benchmarks + allocations
make cover P=1       # coverage
make lint P=1        # gofmt + vet + golangci-lint
make run P=6         # problems 6 and 8 have runnable programs
make progress        # pass/fail table for every problem
make test-all
```

## Tracking progress & trying different approaches (git)

The first commit is tagged **`stubs`** (the untouched starter code).

```bash
make save P=2 MSG="ledger with single mutex"   # commit your work on problem 2
make attempt P=2 NAME=rwmutex                  # new branch p2-rwmutex with problem 2 reset to the starter code
make reset P=2                                 # throw away problem 2's code (tests are kept)
git diff stubs -- problem_2/src                # everything you wrote
git diff main p2-rwmutex -- problem_2/src      # compare two approaches
```

## Working with Claude
See [CLAUDE.md](CLAUDE.md). Things to say:
- **"hint for problem 4"**: a nudge, without the solution
- **"review problem 4"**: graded review written to `problem_4/REVIEW.md`, and `PROGRESS.md` updated
- **"evolve problem 4"**: adds a harder Level 2 to the problem, with new tests
- **"new problem"**: generates problem 11+ aimed at your weakest rubric areas

## Rules for yourself
1. Don't edit the given `_test.go` files. Add your own tests in new files.
2. Run `make test` with `-race` (it's the default). Passing once without `-race` doesn't count.
3. Read the hints only after 20 minutes stuck.
4. Before asking for a review: `make lint P=N`.
