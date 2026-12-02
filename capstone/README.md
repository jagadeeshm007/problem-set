# Capstone: `llmgw`, a production-grade LLM gateway in Go

One portfolio project that pulls the tracks together and that you can demo, deploy and defend line by line. It is
the system you already describe on your resume (a model gateway with token caps), rebuilt in the open with everything
the problem sets taught you. Build it in your own public repo, not in this one.

**Why this project:** it hits backend (Go, Postgres, Redis), platform (Kubernetes, GitOps, SLOs) and AI infra
(token economics, streaming, evals) at once. Recruiters can run it, and interviewers can drill into any layer.

## Architecture (target)
```
clients ──HTTP/SSE──▶ llmgw (Go) ──▶ providers: OpenAI-compatible APIs, Anthropic API, Ollama (local)
                        │  auth (JWT/API keys) · quotas & budgets · rate limits · routing + fallback
                        │  circuit breakers · cache (exact + prefix) · PII redaction · tracing · metrics
                        ├──▶ Redis   (rate limits, budgets, cache)
                        ├──▶ Postgres (keys, teams, usage ledger)
                        └──▶ OTel collector → Prometheus/Grafana/Loki/Tempo
eval runner (Python) ──▶ llmgw ── gates model/prompt routes in CI
```

## Milestones (each ends with a tag, a README section, and a short demo GIF)
| # | Milestone | Reuses | Acceptance |
|---|---|---|---|
| M1 | OpenAI-compatible `/v1/chat/completions` proxy with streaming (SSE pass-through), one provider + Ollama | go 6, 15, 16; GenAI 7 | `curl` streaming works; graceful shutdown drains streams; slog JSON logs with request ids |
| M2 | Auth + teams: API keys (hashed) and JWT (JWKS); per-team token budgets in a Postgres ledger (paise!) | go 2, 20, 24, 26 | budget exhaustion → 429 with Retry-After; ledger is idempotent per request id; concurrency test with `-race` |
| M3 | Rate limits (token bucket in Redis + Lua), routing by model alias, fallback on 5xx/timeouts, circuit breaker, retries with full jitter | go 5, 11, 25; design 1 | chaos test: kill a provider mid-stream → fallback without double billing; limiter fails open by policy |
| M4 | Caching (exact, prompt-prefix aware) + PII redaction before egress (Aadhaar/PAN/UPI) + audit log | go 3; GenAI 1, 14 | cache hit ratio metric; redaction unit tests incl. Indic text; no PII in logs (test greps them) |
| M5 | Observability: OTel traces across gateway → provider, RED metrics, SLOs (99.5% availability, TTFT p95) with burn-rate alerts; Grafana dashboards as code | go 13, 25; devops 6, 7, 13 | k6 load test report; alert fires in a fault-injection drill; runbook in `docs/` |
| M6 | Ship it: Dockerfile (distroless, non-root), Helm chart, ArgoCD app, GitHub Actions (lint, test, SBOM, sign), plus an eval-gated route change | devops 2–10; GenAI 16; claude 5 | `kind`/minikube deploy from a clean clone with one command; a PR changing a route's model fails CI when the eval regresses |

## Acceptance checklist (the "would I hire this" bar)
- [ ] `make up` from a clean clone runs everything locally (docker compose) in < 5 minutes
- [ ] Tests: unit + integration (testcontainers) + race; coverage ≥ 70% on core packages; `go vet` + golangci-lint clean
- [ ] Load test: sustained 500 RPS on a laptop with p99 overhead < 15 ms (excluding provider latency); results in the README
- [ ] Every design decision has a short ADR (`docs/adr/`), including at least 2 rejected alternatives
- [ ] Security: no secrets in git, least-privilege DB user, request size limits, timeouts everywhere, `govulncheck` clean
- [ ] A 5-minute architecture walkthrough video, or a written tour with diagrams
- [ ] Three blog posts written from the project (see [WRITING.md](WRITING.md))

## Use AI the way the claude track taught you
Set up the repo with your lab 3 hooks and lab 4 plugin from day 1. Write CLAUDE.md as in lab 7. Use plan mode for
every milestone, and run one milestone through AI-DLC (lab 8). Review every AI-written PR with the judgment-track
checklist. Keep notes on what worked: they're interview stories.

## Interview stories this produces
"Walk me through a request." · "How do you bill tokens for a stream that disconnects?" · "What happens when Redis
dies?" · "How did you choose the cache key?" · "Show me a trace of a fallback." · "How do you know a model change didn't
make answers worse?"
