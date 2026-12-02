# System-Design Track: 8 designs from your own production world

System design decides the level you're hired at (associate vs senior). Each prompt is a 45-minute interview built on
systems you've run or are expected to defend: rate limiting (Redis), chat, feeds, YOUR analytics pipeline (Kafka →
Parquet/ClickHouse), YOUR LLM gateway, a UPI-scale ledger, multi-tenant RAG, and a Temporal-style scheduler.

| # | Design | Level | Where it connects |
|---|---|---|---|
| 1 | [Distributed rate limiter](problem_1/question.md) | Medium | go 5, Redis at work |
| 2 | [Real-time chat & notifications](problem_2/question.md) | Medium-Hard | go 14, WebSockets |
| 3 | [News feed / timeline](problem_3/question.md) | Medium-Hard | caching, fan-out |
| 4 | [Analytics ingestion & query store](problem_4/question.md) | Hard | **your Kafka → Parquet → ClickHouse pipeline**, go 21 |
| 5 | [Internal LLM platform / gateway](problem_5/question.md) | Hard | **your model gateway**, GenAI 12 |
| 6 | [Payment ledger & wallet](problem_6/question.md) | Hard | go 2, 24, judgment 1 |
| 7 | [Multi-tenant RAG for 10k customers](problem_7/question.md) | Hard | **your RAG assistant**, GenAI 3–5 |
| 8 | [Job scheduler / durable workflows](problem_8/question.md) | Hard | **Temporal**, go 13, 23 |

## Workflow per design
1. 45-minute timer → write `problem_N/src/DESIGN.md` (sections from [TEMPLATE.md](TEMPLATE.md)).
2. `make test P=N` → structure lint: every section present and substantive, ≥5 numbers with units, a diagram,
   ≥3 trade-offs, ≥4 failure modes, and the problem's must-address topics. It can't tell good from bad.
3. **"review design N"** → Claude grades with [RUBRIC.md](RUBRIC.md) and appends to `problem_N/REVIEW.md`.
4. **"mock interview design N"** → Claude plays the interviewer: the follow-ups, one at a time, pushing on weak spots.
5. Redo it a week later from a blank template, in 35 minutes.

## The 45-minute shape
`0–5` requirements & numbers → `5–10` API + data model → `10–20` high-level diagram + main flows → `20–35` deep
dives (the interviewer picks or you propose) → `35–45` scaling, failures, trade-offs, wrap-up.

Reading list (study hours): *Designing Data-Intensive Applications* (2nd ed.), Alex Xu vol. 1–2, the Google SRE
book chapters on load balancing and overload, Marc Brooker's blog (retries, jitter, metastability).
