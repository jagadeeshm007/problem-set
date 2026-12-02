# Judgment Track: reviewing AI-written code, debugging production incidents

In 2026 an agent writes the first draft. Your value is **judgment**: spotting what's wrong in a PR that "passes all
tests", and finding the root cause when production misbehaves. Both are now explicit interview rounds
(code-review and debugging interviews replace some LeetCode rounds), and both are exactly what on-call taught you.

| # | Drill | Kind | What it trains |
|---|---|---|---|
| 1 | [Payment webhook (Go)](problem_1/question.md) | Review | signature verification, idempotency across pods, money types, SQL injection, error → retry semantics, PCI logging |
| 2 | [RAG `/ask` endpoint (Python)](problem_2/question.md) | Review | multi-tenant isolation, prompt injection, `eval` on model output, secrets, async + retries, PII |
| 3 | [k8s Deployment + RBAC (YAML)](problem_3/question.md) | Review | rollout safety, probes, securityContext, RBAC blast radius, label/port wiring |
| 4 | [Goroutine leak: OOM every 6h](problem_4/question.md) | Debug | pprof goroutine dumps, cancellation, bounded concurrency, tickers |
| 5 | [Log indexer: slow + huge in an outage](problem_5/question.md) | Debug | accidentally quadratic code, substring retention, defensive copies, benchmarks |
| 6 | [Flaky CI: "just re-run it"](problem_6/question.md) | Debug | data races, `-race -count`, `sync.OnceValue`, deterministic ordering |

```bash
make test P=1 V=1      # review drills: score line "found X/Y issues…"
make test P=4          # debug drills: tests reproduce the incident; fix until green
make progress
```

**How review drills are graded:** `src/FINDINGS.md` lines (`- file:line: [severity] explanation`) are matched against
salted hashes of the planted issues (±1 line), so the tests don't reveal the answers. The tests check *where*;
Claude checks *why* ("review judgment problem N").

**Review checklist to internalise** (the order seniors scan in):
1. Trust boundaries: what's attacker-controlled? Is it validated, authenticated, size-limited?
2. Data integrity: races, idempotency, transactions, money types, partial failure.
3. Failure semantics: what does the caller do with each error and status code? Retries? Timeouts?
4. Blast radius: secrets, permissions, logging of PII, multi-tenancy.
5. Operability: can on-call see it, roll it back, and survive a dependency outage?
6. Only then: naming, structure, style.
