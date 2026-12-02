# Design 7 — Multi-Tenant RAG Platform for 10k Customers

**Hard · 45 min** (then 15 min of follow-ups with Claude)

## Why it matters
"Chat with your company's documents" as a real product: ingestion pipelines, permissions-aware retrieval, freshness,
evals and cost at 10k tenants. AI-engineer loops in 2026 centre on this.

## Prompt
Design a 'chat with your company's documents' product: connectors (Drive, Confluence, Slack), continuous sync, document-level permissions respected at query time, cited answers, per-tenant analytics.

**Scale & constraints**: 10k tenants · 2B chunks total (largest tenant 200M) · 30 QPS avg, 300 peak · answer p95 < 6 s · a permission revocation must apply within 5 minutes

## Must address
- chunk
- embedding
- vector / hnsw / ann
- hybrid / bm25
- permission / acl
- tenant
- rerank / re-rank
- eval
- prompt injection / injection
- freshness / incremental / sync

## Follow-ups the interviewer will ask
1. One index per tenant, or shared with filters? Numbers for both.
2. Enforce ACLs: pre-filter vs post-filter, and what happens to recall?
3. A doc changes: incremental re-chunk/re-embed, and deleting stale chunks.
4. Measure answer quality per tenant without reading their data?
5. Switching embedding models across 2B chunks: the migration plan and cost.

## Hints
<details><summary>Hint 1</summary>

Pre-filtering in the ANN index (metadata/ACL filters) avoids leaks; post-filtering kills recall.
</details>

<details><summary>Hint 2</summary>

Store chunk ↔ doc ↔ ACL mapping separately so a revoke doesn't require re-embedding.
</details>

<details><summary>Hint 3</summary>

Dual-index during embedding migrations; shadow-query to compare.
</details>

## How to practise
1. Set a 45-minute timer. Write `src/DESIGN.md` (it starts as the template). Talk out loud as you write.
2. `make test P=7`: the structure lint (sections, numbers, a diagram, trade-offs, the topics above).
3. Ask Claude **"review design 7"** for the real grading, then **"mock interview design 7"** for the follow-ups.
