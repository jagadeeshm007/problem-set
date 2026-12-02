# Debug drill — INC-2291: pricing-aggregator OOMKilled every ~6 hours

Read **[question.md](question.md)**. Fix `src/*.go` (not the `_test.go` files) and write `src/RCA.md`.

Run from `judgment/` (or from the repo root with `T=judgment`):

| What | Command |
|---|---|
| Grade / run tests (race detector on) | `make test P=4` |
| See the score line | `make test P=4 V=1` |
| Start over (restore the starter files) | `make reset P=4` |
| Commit your progress | `make save P=4 MSG="..."` |

Done? Ask Claude **"review judgment problem 4"**.
