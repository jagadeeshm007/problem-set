# Design 5 — Internal LLM Platform / Model Gateway

**Hard · 45 min** (then 15 min of follow-ups with Claude)

## Why it matters
Model gateways with token caps, routing and eval-gated rollouts are now standard AI-infra. AI-infra roles ask exactly
this, with the cost, latency and safety numbers.

## Prompt
Design a company-wide LLM gateway: one API for 40 internal teams over several providers + self-hosted models; per-team quotas and budgets, routing/fallback, caching, PII redaction, logging for evals, streaming.

**Scale & constraints**: 3k RPS peak · avg 2k input / 400 output tokens · streaming TTFT p95 < 800 ms added overhead < 20 ms · monthly spend ₹4 Cr must be attributable per team

## Must address
- token
- quota / budget
- fallback / circuit breaker
- cache / caching
- stream / sse
- pii / redact
- eval
- cost
- rate limit

## Follow-ups the interviewer will ask
1. Token-based rate limiting when you only know output tokens at the end of a stream?
2. Semantic caching: when is it safe? Tenant/permission scoping?
3. Provider A is degraded (slow, not failing). How do you detect and route away?
4. How do eval results gate a model/prompt rollout?
5. Self-host vs API: at what volume, and what about GPU utilisation (batching, KV cache)?

## Hints
<details><summary>Hint 1</summary>

Reserve estimated tokens up front, reconcile actual usage when the stream ends.
</details>

<details><summary>Hint 2</summary>

Prompt caching (stable prefixes) vs response caching vs semantic caching are different layers.
</details>

<details><summary>Hint 3</summary>

Log prompts/responses with PII redaction and retention policy, which feeds offline evals.
</details>

## How to practise
1. Set a 45-minute timer. Write `src/DESIGN.md` (it starts as the template). Talk out loud as you write.
2. `make test P=5`: the structure lint (sections, numbers, a diagram, trade-offs, the topics above).
3. Ask Claude **"review design 5"** for the real grading, then **"mock interview design 5"** for the follow-ups.
