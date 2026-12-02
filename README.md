# Engineering Prep: Go · DevOps/SRE · GenAI · React

A hands-on learning workspace built around **your** profile: a Go + React engineer who runs Kafka/Redis/ClickHouse
at scale, ships to GKE/EKS with Helm/ArgoCD/Tanka/Terraform, handles production on-call, and builds RAG/agent systems.
Every problem has starter code, **tests you run in one command**, a spec with hints, and interview drills.
Every test suite was verified against a reference solution (kept outside this repo).

| Track | Problems | Stack | Tests run with |
|---|---|---|---|
| [goLang/](goLang/README.md) | 21 | Go 1.25 stdlib (+ pure-Go SQLite) | `go test -race` |
| [devops/](devops/README.md) | 14 | Bash, Git, Docker, K8s, Helm, Tanka/Jsonnet, ArgoCD, Terraform, GitHub Actions, Go | Go tests that drive real tools |
| [GenAI/](GenAI/README.md) | 13 | Python 3.12+, numpy, (LangChain/LangGraph for #13) | `pytest` via `uv` |
| [react/](react/README.md) | 7 | React 19, TS 7, Zod 4, Zustand 5, TanStack Query 5 / Table 9, RHF | Vitest + Testing Library |

Also read: **[SKILLS_ROADMAP.md](SKILLS_ROADMAP.md)** (what to master next, based on your resume) and each track's
`INTERVIEW.md` (the most-asked questions, with answers to check yourself against).

## Quick start
```bash
make doctor            # which tools are installed
make setup             # Go modules, Python venv (uv), npm packages
make test T=go P=1     # or: cd goLang && make test P=1
make progress          # ✅/❌ for every problem in every track
```
`T=` accepts `go`, `devops`, `genai`, `react`. Inside a track folder you can drop `T=`.

## 6-week plan (3h coding/day, plus your 3h study block, see SKILLS_ROADMAP.md)
| Week | Days 1–5 (2 problems/day where small, 1 where marked hard) | Focus |
|---|---|---|
| 1 | Go 1–10 | Go fundamentals → concurrency → HTTP |
| 2 | Go 11–21 | Resilience, distributed systems, protocols, perf, DB, Kafka semantics |
| 3 | DevOps 1–7 | Linux, Git, Docker, K8s manifests & troubleshooting, Helm, Tanka |
| 4 | DevOps 8–14 | GitOps, Terraform, CI/CD, controllers, networking, SLOs, IAM |
| 5 | GenAI 1–8 | PII, tokenizer, chunking, BM25, vectors, attention, structured output, agents |
| 6 | GenAI 9–13 + React 1–7 | Graph runtime, MCP, guardrails/evals, gateway, frameworks; frontend refresh |

Slipping is fine. Depth beats coverage. After each problem: **"review <track> problem N"** with Claude, then
**"evolve <track> problem N"** for a harder Level 2 when you want more.

## How the repo works
- `problem_N/src/` is **yours**. Tests live in `src/*_test.go` (Go) or `problem_N/tests/` (other tracks). Don't edit the tests.
- Git tag **`stubs`** marks the original starter code:
  `make reset P=N` restores it, `make attempt P=N NAME=x` branches off to try another approach, `make save P=N MSG=...` commits.
- Shared Make targets live in `common.mk`; `scripts/progress.sh` builds the progress table.
- `CLAUDE.md` tells Claude how to coach you (hints, reviews with a rubric, evolving problems, adding new ones).

## Notes for this machine
- Your root disk was ~100% full when this was set up. `make setup` needs ~200 MB (`.venv` + `node_modules`), and Docker
  problem 3 builds a small image. Free space first: `go clean -cache` (~3.7 GB), `docker system prune` (≈6 GB reclaimable).
- DevOps live labs (`make live P=4|5`) need `minikube start`. Everything else runs offline after setup.
