# Debug drill — DEV-881: "metrics tests are flaky, just re-run CI"

**Not an outage, yet.** The `feature-flags` service's CI fails ~1 in 6 runs, so engineers click "re-run".
Somebody proposes `t.Skip()` on `TestTopIsDeterministic`. Meanwhile:

- the "top flags" admin page sometimes swaps two flags with equal counts on every refresh, confusing PMs
- in production, counts on the dashboard are occasionally lower than the number of evaluations in the access logs
- one pod crashed last month with `fatal error: concurrent map read and map write` (nobody followed up)

## Your job
1. Make `make test P=6` pass reliably: run it with `go test -race -count=50 ./problem_6/...` from `judgment/`.
   Don't touch the tests.
2. Fill in `src/RCA.md`. Include why "re-run CI" is the wrong fix, and what a flaky test usually tells you.
