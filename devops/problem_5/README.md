# Problem 5 — Kubernetes Troubleshooting: 8 Incidents

Read **[question.md](question.md)**, then edit the files in `src/`.
Don't edit the provided tests in `tests/` (Go tests that check your configs/scripts); add your own tests in new files.

Run from `devops/` (or from the repo root with `T=devops`, e.g. `make test T=devops P=5`):

| What | Command |
|---|---|
| Run the checks | `make test P=5` |
| Verbose / one check | `make test P=5 V=1 RUN=TestName` |
| Optional live lab (minikube start first) | `make live P=5` |
| Start over (restore the starter files) | `make reset P=5` |
| Try another approach on a new branch | `make attempt P=5 NAME=v2` |
| Commit your progress | `make save P=5 MSG="..."` |

Stuck? Ask Claude **"hint for devops problem 5"**. Done? Ask **"review devops problem 5"**.
