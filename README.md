# Learning in Public: Backend, Platform & AI Engineering

[![Website](https://img.shields.io/badge/website-problem--set-c96442)](https://jagadeeshm007.github.io/problem-set/)
[![GitHub stars](https://img.shields.io/github/stars/jagadeeshm007/problem-set?style=flat&color=c96442)](https://github.com/jagadeeshm007/problem-set/stargazers)
[![License: MIT](https://img.shields.io/badge/license-MIT-blue.svg)](LICENSE)
[![PRs welcome](https://img.shields.io/badge/PRs-welcome-brightgreen.svg)](CONTRIBUTING.md)

> **A free engineering handbook + 90+ test-driven problems**: modern SDLC (with AI), architecture, distributed systems,
> scale, reliability and on-call, security, 34 innovation stories, and hands-on problems in Go, DevOps/SRE, GenAI, React,
> system design, code review and AI-assisted coding.
> Fork it, run `make test`, level up. Read the **[handbook and all problems online](https://jagadeeshm007.github.io/problem-set/)**: SDLC, architecture,
> distributed systems, on-call, AI-assisted development, and innovation stories.
>
> ⭐ If it helps you, **star the repo** so other learners can find it.

This is my working notebook for growing from a mid-level engineer into a senior backend / platform / AI-infrastructure
engineer. It's a repo of problems I solve test-first, not a course I'm watching: about 90 problems across seven
tracks, each with starter code, a spec, and tests that run in one command. Every attempt, review and redo is in the git
history, so you can see how I actually learn, mistakes included.

**Why in public?** Writing for an audience makes me explain things properly. It also leaves a record I can point to:
the history shows the work, not just the claim.

## Read it online

**[jagadeeshm007.github.io/problem-set](https://jagadeeshm007.github.io/problem-set/)** has a searchable site with three parts:
- **[Engineering handbook](https://jagadeeshm007.github.io/problem-set/handbook/)**: 11 sections and about 70 pages. Each covers
  concepts, trade-offs, case studies, interview questions and sources: the profession and levels, modern SDLC (incl. AI),
  a project from PRD to production, design docs, architecture, practices (DDD, TDD, testing, review), distributed systems,
  scale, reliability and on-call (with public incident case studies), security and references.
- **[Innovation stories](https://jagadeeshm007.github.io/problem-set/stories/)**: 34 stories of how MapReduce, Dynamo, Kafka,
  Spanner, Raft, Kubernetes, the Transformer, FlashAttention, MCP, Git, React and others were invented. Each one is linked to a
  problem where you build a toy version.
- **Problems**: every spec in this repo, browsable and searchable.

## What's in here

| Track | Problems | What I'm practising | Checked by |
|---|---|---|---|
| [goLang/](goLang/README.md) | 26 | Go from fundamentals to internals: concurrency, HTTP, resilience, performance, Kafka semantics, a WAL/LSM storage engine, Raft, Postgres isolation, gRPC interceptors, auth | `go test -race` |
| [devops/](devops/README.md) | 14 | Linux, Docker, Kubernetes, Helm, Jsonnet/Tanka, ArgoCD, Terraform, CI/CD, controllers, SLOs, IAM | Go tests that drive the real tools |
| [GenAI/](GenAI/README.md) | 18 | LLM engineering from scratch: tokenizers, retrieval, attention, agents, MCP, guardrails, evals, inference economics, durable agents, fine-tuning | `pytest` (no API keys needed) |
| [react/](react/README.md) | 7 | React 19 + TypeScript: state, server state, forms, tables, virtualization | Vitest + Testing Library |
| [judgment/](judgment/README.md) | 6 | Reviewing AI-written pull requests and debugging production incidents | hashed answer keys / Go tests |
| [system-design/](system-design/README.md) | 8 | 45-minute designs: rate limiter, chat, feed, analytics pipeline, LLM platform, payment ledger, multi-tenant RAG, workflow engine | structure lint + rubric |
| [claude/](claude/README.md) | 8 | Working with coding agents: the agent loop, permissions, hooks, skills, subagents, MCP, plugins, headless CI, workflows, prompting | `pytest` (+ node) |
| [capstone/](capstone/README.md) | 1 | `llmgw`, a production-grade LLM gateway in Go that combines all of the above | its own repo |

Plus the supporting material I study from:
- [SKILLS_ROADMAP.md](SKILLS_ROADMAP.md): what I'm working towards and why
- each track's `INTERVIEW.md`: question banks with answers I check myself against
- [capstone/WRITING.md](capstone/WRITING.md): the blog posts I plan to write from this work

## How I work

1. **Test-first, always.** Every problem starts as a stub with failing tests. I don't edit the provided tests: if my code
   doesn't pass, the code is wrong. Each test suite was checked against a reference solution that isn't in the repo, so
   the tests are honest.
2. **One attempt, then review.** When a problem is green, it gets a rubric review (correctness, idioms, error handling,
   concurrency/security, performance, tests, design). The review goes into `problem_N/REVIEW.md` and the grade into
   the track's `PROGRESS.md`.
3. **Evolve the weak spots.** A low score on one dimension earns a "Level 2" of the same problem with new tests aimed
   at that weakness.
4. **Redo from scratch.** Git makes retries cheap: `make reset` restores the starter code, and `make attempt` branches off
   to try a different approach.
5. **Explain it.** If I can't write a short post or a 60-second interview answer about something, I don't understand it yet.

### How I use AI while learning
An AI assistant (Claude Code) is my **coach, not my ghostwriter**. Its rules live in [CLAUDE.md](CLAUDE.md): it gives
hints in levels (concept → approach → pseudocode), reviews against a rubric, writes new problems, and runs mock
interviews. It never writes solutions into my `src/` folders unless I explicitly ask. The [claude/](claude/README.md)
track goes further: I study how coding agents work by building the pieces myself (an agent loop, permission rules,
hooks that enforce "never edit the tests"), because being good with AI tools now means understanding them, not
just prompting them.

## Run it yourself

Fork it and use it for your own practice. Everything except the Docker/minikube labs runs offline after setup.

```bash
make doctor            # which tools are installed (Go 1.25, Python 3.12 + uv, Node, Docker…)
make setup             # Go modules, Python venvs, npm packages
make test T=go P=1     # run one problem's tests (or: cd goLang && make test P=1)
make progress          # ✅/❌ for every problem in every track
```
`T=` accepts `go`, `devops`, `genai`, `react`, `judgment`, `design`, `claude`. Inside a track folder you can drop `T=`.

Repo conventions:
- `problem_N/src/` is the solver's code. Tests live in `src/*_test.go` (Go) or `problem_N/tests/` (other tracks).
- The git tag **`stubs`** marks the original starter code. `make reset P=N` restores a problem, `make attempt P=N NAME=x`
  branches off for another approach, and `make save P=N MSG=...` commits progress.
- Shared Make targets are in `common.mk`; `scripts/progress.sh` builds the progress table.
- Some labs need extra tools: Go problem 24 starts a throwaway `postgres:17-alpine` container (and skips without Docker),
  and the DevOps live labs need `minikube start`.

## The plan

Roughly 12 weeks at about 3 hours of coding plus 3 hours of reading a day. I adjust it as I go, because depth matters
more than coverage.

| Weeks | Main track | Alongside |
|---|---|---|
| 1–2 | Go 1–21 | Claude labs 1–4 (understand the tool I code with) |
| 3–4 | DevOps 1–14 | Review drills, first system designs |
| 5–6 | GenAI 1–13, React 1–7 | Debug drills, system designs |
| 7–8 | Go 22–26 (storage, consensus, databases, RPC, auth) | System designs, Claude labs 5–6 |
| 9–10 | GenAI 14–18 (inference, durable agents, evals, MCP, fine-tuning) | System designs, Claude labs 7–8 |
| 11–12 | Capstone milestones 1–3, first blog posts | Mock interviews |

Progress is tracked in each track's `PROGRESS.md`. `make progress` shows the live test status.

## Contributing

Spot a wrong test, a better approach, or an explanation that doesn't hold up? Being corrected in public is part of
the point. Issues and pull requests are very welcome: fix a test, sharpen a spec, add a problem, or share how you used it in
[Discussions](https://github.com/jagadeeshm007/problem-set/discussions). Read [CONTRIBUTING.md](CONTRIBUTING.md) first.
The one rule: **problems, never solutions**.

## Credits

Built on the shoulders of great free resources: *Designing Data-Intensive Applications*, the
[Raft paper](https://raft.github.io/), the [Google SRE books](https://sre.google/books/), the
[Model Context Protocol](https://modelcontextprotocol.io/) spec, Karpathy's *Zero to Hero*, Chip Huyen's *AI Engineering*,
the Go, Kubernetes and Anthropic documentation, and every open-source project the problems exercise (pgx, grpc-go, Helm,
Tanka, Terraform, LangGraph, TanStack and more). Problems and tests were written with the help of Claude Code as a
collaborator and verified against reference solutions.

## License

[MIT](LICENSE): use the problems, tests and guides for your own practice, teaching or study groups.
