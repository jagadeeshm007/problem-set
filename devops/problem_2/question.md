# Problem 2 — Git Rescue Missions

**DevOps Day 1 · Medium · ~1h30m**

## Why
GitOps (ArgoCD, which you use) means **git is your deploy API**. A bad rebase or a leaked secret
becomes a production problem. These 8 scenarios are the ones people actually panic about.

## How it works
For each scenario the test builds a fresh repo in a temp dir, puts it in the broken state, and runs
**your script** `src/NN-name.sh` inside it. Write plain git commands. **Non-interactive only**: no editor and no `-i`
prompts (hint: `GIT_SEQUENCE_EDITOR`, `git reset --soft`, `git commit --no-edit`).

Run one scenario: `make test P=2 RUN=Scenario04`

| # | Broken state | Your script must leave the repo with |
|---|---|---|
| 01 | Last commit message is `fix: typo in ruadme` | message `fix: typo in readme`, same content, no extra commit |
| 02 | Last commit `WIP: debugging` shouldn't exist | HEAD at the previous commit, its changes still in the working tree |
| 03 | Branch `feature` was force-deleted | `feature` restored to its last commit |
| 04 | 3 commits `wip 1/2/3` on top of `init` | one commit `feat: add parser` with the identical final tree |
| 05 | `main` has a hotfix (last commit) that `release/1.4` needs | `release/1.4` gets **only** the hotfix commit; main untouched |
| 06 | `config.ini` broke somewhere in 40 commits; `./check.sh` passes on good commits; tag `v1.0` is good | print the first bad commit's SHA (automate with `git bisect run`); end on `main` |
| 07 | merging `tune-timeout` into `main` conflicts on `config.yaml` | merge commit where the file is `timeout: 30s` (theirs) and `retries: 3` (ours) |
| 08 | `.env` with an AWS key was committed 2 commits ago | key gone from **all** history; other files kept; `.env` in `.gitignore` |

## Concepts
reflog · `reset --soft/--mixed/--hard` · `commit --amend` · `cherry-pick` · `bisect start/good/bad/run/reset` ·
merge conflicts & index stages · history rewriting (`filter-branch` / `git filter-repo` / `rebase --exec`) · `--force-with-lease`

<details><summary>Hint — 06 bisect</summary>

```bash
git bisect start HEAD v1.0
git bisect run ./check.sh | tee /tmp/bisect.log
git rev-parse refs/bisect/bad   # the first bad commit
git bisect reset
```
</details>

<details><summary>Hint — 08 purge</summary>

`git filter-repo` is the modern tool (`pip install git-filter-repo`), but `filter-branch` is built in:
`git filter-branch --index-filter 'git rm --cached --ignore-unmatch .env' -- --all`. Then delete
`refs/original/`, expire the reflog, and gc. **And in real life: rotate the key first.** History rewriting doesn't un-leak it.
</details>

## Interview drill
1. `merge` vs `rebase`: when would you refuse to rebase?
2. What does `git push --force-with-lease` protect you from?
3. A teammate's force-push wiped your commits from `main`. How do you recover?
4. Trunk-based development vs GitFlow: which fits GitOps and continuous deployment, and why?
5. How do signed commits / branch protection / CODEOWNERS fit into a secure delivery pipeline?
