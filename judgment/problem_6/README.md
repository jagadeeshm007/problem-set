# Debug drill — DEV-881: "metrics tests are flaky, just re-run CI"

Read **[question.md](question.md)**. Fix `src/*.go` (not the `_test.go` files) and write `src/RCA.md`.

Run from `judgment/` (or from the repo root with `T=judgment`):

| What | Command |
|---|---|
| Grade / run tests (race detector on) | `make test P=6` |
| See the score line | `make test P=6 V=1` |
| Start over (restore the starter files) | `make reset P=6` |
| Commit your progress | `make save P=6 MSG="..."` |

Done? Ask Claude **"review judgment problem 6"**.
