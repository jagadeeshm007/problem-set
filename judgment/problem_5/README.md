# Debug drill — INC-2307: log-indexer falls behind during an outage, then OOMs

Read **[question.md](question.md)**. Fix `src/*.go` (not the `_test.go` files) and write `src/RCA.md`.

Run from `judgment/` (or from the repo root with `T=judgment`):

| What | Command |
|---|---|
| Grade / run tests (race detector on) | `make test P=5` |
| See the score line | `make test P=5 V=1` |
| Start over (restore the starter files) | `make reset P=5` |
| Commit your progress | `make save P=5 MSG="..."` |

Done? Ask Claude **"review judgment problem 5"**.
