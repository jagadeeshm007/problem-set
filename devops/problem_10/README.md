# Problem 10 — CI/CD with GitHub Actions: Secure Pipelines + OIDC Deploys

Read **[question.md](question.md)**, then edit the files in `src/`.
Don't edit the provided tests in `tests/` (Go tests that check your configs/scripts); add your own tests in new files.

Run from `devops/` (or from the repo root with `T=devops`, e.g. `make test T=devops P=10`):

| What | Command |
|---|---|
| Run the checks | `make test P=10` |
| Verbose / one check | `make test P=10 V=1 RUN=TestName` |
| Start over (restore the starter files) | `make reset P=10` |
| Try another approach on a new branch | `make attempt P=10 NAME=v2` |
| Commit your progress | `make save P=10 MSG="..."` |

Stuck? Ask Claude **"hint for devops problem 10"**. Done? Ask **"review devops problem 10"**.
