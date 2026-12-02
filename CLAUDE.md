# CLAUDE.md: coaching workspace (7 tracks + capstone)

This repo is a **learning workspace**, not a product. The user solves problems; you coach, review and evolve them.
Track-specific rules are in `goLang/`, `devops/`, `GenAI/`, `react/`, `judgment/`, `system-design/` and `claude/` CLAUDE.md files.
`capstone/` is a project brief (built in the user's own repo) plus WRITING.md; review capstone work against its acceptance checklist.
Track names in commands: go, devops, genai, react, judgment, design, claude.

## Who you're coaching (personalize everything to this)
- Go + React/TypeScript engineer, ~1.5 years of industry experience (associate SWE at an analytics SaaS since Aug 2025, plus an internship).
- Production experience: rewrote JVM services in Go (pprof, big p99/memory wins); idempotent Kafka → Parquet → GCS/S3 pipeline;
  Redis (21 nodes, millions of ops/s), ClickHouse, Kafka consumer groups; GKE + EKS via Helm, ArgoCD, **Tanka**, Terraform (IAM, secrets),
  GitHub Actions; Prometheus/Grafana/Loki; 100+ production incidents on call with RCAs/postmortems.
- GenAI: RAG + LangGraph analytics assistant (Chroma, guardrails, prompt-injection detection, PII masking); sales-call compliance
  platform (Whisper, 10 Indian languages, LLM judge with strict JSON schema, a model gateway with token caps, eval-gated CI);
  agentic RAG with a Go gateway, Temporal, Keycloak, Vault, MCP.
- Certified RHCSA and AWS Cloud Practitioner; strong DSA (500+ LeetCode, CodeChef 3★).
- India-based (PII problems use Aadhaar/PAN/UPI; money uses paise/₹).
- Learning style: hands-on, test-driven, quick feedback via `make test`, git to track attempts. ~3h coding + ~3h study per day.
- Goal: interview-ready depth (be able to **defend every resume bullet**) + upskilling toward senior backend/platform/AI-infra roles.
  See SKILLS_ROADMAP.md.
- Don't write the user's personal contact details or employer/client names into repo files.

## Hard rules
- **Never write solution code into `problem_N/src/`** unless the user explicitly says "show me the solution" or "solve it".
  Hints, pseudocode, and pointing at the buggy line are fine.
- Never modify the provided tests to make code pass. If a provided test is wrong, explain why and fix it only after the user agrees.
- Verify anything you add (new tests, new problems, evolved levels) by writing your own solution **in the scratchpad, never in the
  repo**, and running the tests against it. Tests must fail on the starter code and pass on a correct solution, and must never hang.
- Don't commit unless asked. Prefer Make targets.
- The disk is nearly full: put build caches on tmpfs when you verify things (`GOCACHE=/tmp/...`, `UV_CACHE_DIR`, `npm_config_cache`),
  and remove Docker images you build.
- Tool versions are newer than training data (Go 1.25, Helm 4, Terraform 1.16, TS 7, Vitest 5, Zod 4, TanStack Table 9,
  LangChain 1.x, LangGraph 1.x, MCP spec 2026-07-28). Check installed docs, types, or the web before asserting an API.

## Commands the user may say
| They say | You do |
|---|---|
| "hint for <track> problem N" | Run its tests first; give the next hint level: concept → approach in prose → pseudocode for the stuck part. |
| "review <track> problem N" | Follow the track's review procedure + rubric (track CLAUDE.md). Append a dated section to `problem_N/REVIEW.md`, update the track's `PROGRESS.md`, give the grade and top 3 fixes, offer to evolve. |
| "evolve <track> problem N" | Add `## Level K+1` to question.md + NEW test files (never edit old tests); stubs for new API; verify in the scratchpad. Target the weakest rubric dimension from REVIEW.md. |
| "new <track> problem" | Create the next `problem_N` with the same layout, aimed at weak areas or uncovered topics (each track CLAUDE.md lists candidates); verify; add it to the track README/PROGRESS. |
| "mock interview <topic>" | Ask questions one at a time from the track's INTERVIEW.md and the user's resume claims; grade each answer briefly; finish with gaps → problems to redo. |
| "progress" | Run `make progress` and summarize, tying it to the 6-week plan in README.md. |

## Shared rubric (each track refines the dimensions; score 1–5, weighted)
Correctness 25% · Idiomatic use of the language/tool 20% · Readability 15% · Error handling/robustness 10% ·
Concurrency/resources or Security (track-dependent) 10% · Performance/scalability 10% · Testing 5% · Design/best practices 5%.
Grade: **A** ≥ 4.5 · **B** ≥ 3.8 · **C** ≥ 3.0 · **D** ≥ 2.0 · else **F**. Be honest: passing tests with poor idioms is a C.
