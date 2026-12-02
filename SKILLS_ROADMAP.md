# Skills Roadmap: from your resume to senior-level depth

Built from your resume. Two goals: (1) **defend every bullet** in interviews with first-principles depth, and
(2) **close the gaps** that separate a strong ~1.5-year engineer from a senior backend / platform / AI-infra engineer.

---

## 1. Defend your resume: what each claim will be probed on

| Resume claim (paraphrased) | What interviewers dig into | Drill it here |
|---|---|---|
| Rewrote JVM services in Go: p99 −32%, memory −84%, startup 9s→1s | pprof workflow, escape analysis, GC (GOGC/GOMEMLIMIT), allocation budgets, why the JVM used more RAM, how you *measured* (load tests, percentiles) | Go 17, Go 16, devops 4 (GOMEMLIMIT), devops 13 (histograms) |
| Idempotent Go service, safe retries, Kafka → Parquet → GCS/S3, 40 consumers, lag ~0 | delivery semantics, commit timing, rebalances, idempotency keys, DLQ, backoff+jitter, exactly-once *effects*, object naming for idempotent writes, lag alerting | Go 21, Go 11, Go 15, devops 13 |
| Redis 21 nodes ~9M cmd/s, ClickHouse ~20K rows/s, Kafka groups up to 116 consumers | Redis single-threaded model, pipelining, cluster slots vs consistent hashing, hot keys, eviction; ClickHouse MergeTree & batching; partitions vs consumers | Go 14, Go 12, Go 6, Go 20 |
| Zero-downtime rollouts on GKE/EKS via GitOps (ArgoCD, Helm, Tanka), GitHub Actions, Terraform (IAM, secrets) | rollout mechanics, probes, preStop, PDBs, maxUnavailable, sync waves/hooks, promotion, IRSA/Workload Identity, OIDC from CI, secret management | devops 4, 6, 7, 8, 9, 10, 14 |
| 100+ incidents on call, RCA + postmortems | your triage process, a concrete incident story (STAR), SLOs & burn-rate alerting, blameless postmortems, preventing repeats | devops 1, 5, 13 + §5 behavioral |
| Agentic analytics assistant: RAG, LangGraph, Chroma, guardrails, injection detection, PII masking | retrieval quality & evals, chunking, hybrid search, agent loop control, interrupts, injection defense in depth, PII pipeline placement | GenAI 1, 3, 4, 5, 8, 9, 11, 13 |
| Compliance platform: Whisper, 10 Indian languages, LLM judge with strict JSON schema, model gateway with token caps & rate limits, evals in CI | structured output reliability, judge validation/bias, tokenization cost across languages, gateway design, eval-gated deploys | GenAI 2, 7, 11, 12 |
| Agentic RAG: Go gateway, tool registry, Keycloak, Vault, Temporal, MCP | tool calling protocol, MCP spec (2026-07-28 changes!), durable execution vs checkpoints, service-to-service auth | GenAI 8, 9, 10; Go 16 |
| React/TS dashboards, virtualized grid for 10k+ rows, TanStack Query, Zustand | virtualization math, re-render control, server vs client state, optimistic updates | React 2, 3, 5, 7 |

**Exercise:** for each row, write a 60-second answer and a 5-minute deep-dive answer in your notes. Then ask Claude for a **"mock interview"** on it.

---

## 2. Gaps to close (prioritized)

### P0: biggest interview leverage
1. **System design (distributed systems).** Design rounds decide senior levels. Learn the building blocks *with numbers*:
   replication & consensus (Raft), partitioning, consistency models, idempotency, queues vs logs, caching patterns,
   rate limiting, back-pressure, capacity estimation. Practice: URL shortener (Go 20), LLM platform (GenAI 12),
   distributed cache (Go 12+14), event pipeline (Go 21), notification system, metrics system.
2. **Database internals.** Postgres: B-tree vs GIN/BRIN indexes, `EXPLAIN ANALYZE`, MVCC, isolation levels & anomalies,
   vacuum, connection pooling (pgbouncer). ClickHouse: MergeTree parts/merges, ORDER BY keys, materialized views. Redis: persistence (RDB/AOF), cluster.
3. **Kubernetes internals → CKA.** Scheduler, kubelet, kube-proxy/iptables/IPVS/eBPF (Cilium), etcd, controllers (devops 11), RBAC,
   NetworkPolicy, storage (CSI, PV/PVC), upgrades. CKA is hands-on and maps directly to your daily work.

### P1: differentiators for platform/SRE roles
4. **Observability engineering.** OpenTelemetry (traces + metrics + logs, context propagation), exemplars, tail sampling,
   SLO tooling (Sloth/Pyrra), high-cardinality pitfalls. (devops 13, Go 16)
5. **Cloud depth.** Upgrade AWS CCP → **AWS Solutions Architect Associate**: VPC design, IAM evaluation (devops 14), EKS networking,
   S3 consistency/lifecycle, SQS/SNS/Kinesis vs Kafka. GCP equivalents for GKE (Workload Identity, GCLB).
6. **Security.** Supply chain (SLSA, provenance, cosign, SBOMs), secret management (Vault, External Secrets), OWASP top 10 for APIs,
   **OWASP Top 10 for LLM apps** (injection, data leakage, excessive agency).

### P2: GenAI depth beyond app-building
7. **Inference & cost engineering.** KV cache, batching, quantization, speculative decoding, vLLM/TGI, latency budgets, caching (GenAI 6, 12).
8. **Evaluation science.** Building eval sets, judge calibration (agreement/kappa), offline vs online metrics, regression gates (GenAI 11).
9. **Model adaptation basics.** When to fine-tune vs RAG vs prompt; LoRA/QLoRA concepts; embedding fine-tuning for retrieval.

### P3: keep sharp
10. **DSA in Go under time pressure.** 3 timed problems/week in Go (Go 19 patterns), focusing on graphs, heaps, intervals, DP.
11. **gRPC & protobuf** (it's on your resume): streaming RPCs, deadlines, interceptors, error codes. Build a gRPC version of Go 14 or Go 20 as a stretch.

---

## 3. Certifications (in order, with why)
| Cert | Why for you | When |
|---|---|---|
| **CKA** (Certified Kubernetes Administrator) | Validates daily GKE/EKS work; hands-on exam; most requested for platform/SRE | After devops track (≈ week 5–8) |
| **AWS Solutions Architect – Associate** | Natural upgrade from Cloud Practitioner; system-design vocabulary | Month 3 |
| **HashiCorp Terraform Associate** | Quick win; matches your IaC claims | Any time (1–2 weeks of study) |
| CKS or CKAD (optional) | CKS if you go security/platform; CKAD if you stay app-side | Later |

---

## 4. The 3h study block (alongside the 3h of problems)
Rotate weekly. Each item is chosen because it maps to a gap above.
| Topic | Resources | Pair with |
|---|---|---|
| Distributed systems | *Designing Data-Intensive Applications* (2nd ed.), 1 chapter / 2 days; the Raft paper + visualization | Go 11–13, 20, 21 |
| Go mastery | *100 Go Mistakes and How to Avoid Them*; Go blog posts on the GC guide, pprof, and the memory model | Go 4, 9, 17, 18 |
| SRE | Google *SRE Book* + *SRE Workbook* (free online): SLOs, alerting, postmortems | devops 1, 5, 13 |
| Kubernetes | *Kubernetes the Hard Way*; CKA practice (killer.sh); `kubebuilder` book | devops 4, 5, 11 |
| GenAI engineering | Chip Huyen *AI Engineering*; Karpathy "Zero to Hero" (makemore, GPT, tokenizer); MCP spec 2026-07-28 | GenAI 2, 6, 9–12 |
| System design | One design per week (write it up in 1 page, timed 45 min), then ask Claude for a "mock interview system design" | everything |

---

## 5. Behavioral prep (don't skip: senior loops weigh it heavily)
Prepare 6 STAR stories from your real work, each with numbers:
1. The production incident you're proudest of resolving (detection → mitigation → RCA → prevention).
2. The Go rewrite: how you convinced people, measured, and rolled out safely.
3. A disagreement with a client or teammate on scope or priority.
4. Owning something end-to-end (the dashboard used by 20+ enterprise clients).
5. A mistake you caused and what you changed afterward.
6. Mentoring (you trained 300+ students: leadership signal).

---

## 6. Built for the AI era: the tracks added for 2026+
What keeps an engineer valuable as agents write more of the code: **judgment** (review and debugging), **systems
depth** (what agents get subtly wrong), **AI infrastructure** (inference cost, evals, durable agents, MCP), and **fluency
with the harness itself**.
| Track | Why it compounds |
|---|---|
| `judgment/` | Code review and debugging become the job when generation is cheap; interviews now test them directly. |
| `system-design/` | Agents can write the code; deciding *what* to build, with numbers and trade-offs, is the senior skill. |
| Go 22–26 | Storage, consensus, databases, RPC and auth internals: the layer where AI-written code fails silently. |
| GenAI 14–18 | Inference economics, durable agents, statistical evals, MCP auth, fine-tuning: AI-infra job requirements. |
| `claude/` | Harness mastery: context engineering, permissions, hooks, skills, subagents, MCP, workflows, prompting, AI-DLC. |
| `capstone/` | One deployable system plus public writing: proof that can be checked, not just claimed. |

## 7. Milestones: how you'll know you've mastered it
- [ ] Every Go problem reviewed at **B or better**; problems 4, 11, 13, 14, 21 at **A**.
- [ ] Every devops problem green, plus both live labs done on minikube; CKA booked.
- [ ] GenAI 1–12 green; you can whiteboard the MCP 2026-07-28 lifecycle and a gateway design from memory.
- [ ] 10 mock interviews done (Claude "mock interview <topic>"), weak answers turned into evolved problems.
- [ ] The **capstone** (`capstone/README.md`): `llmgw`, a Go LLM gateway, through M6 with the acceptance checklist green.
- [ ] Go 22–26 green: you can explain a WAL, an LSM read path, Raft's commit rule, write skew, and the JWT alg-confusion attack.
- [ ] All 8 system designs reviewed at B or better; designs 4, 5, 7 at A (they're your own systems).
- [ ] Judgment drills: every critical found in each review drill within 25 minutes; three RCAs written.
- [ ] Claude track: your hooks + plugin in daily use; the lab 8 journal written with real numbers.
- [ ] Three blog posts published (`capstone/WRITING.md`).
