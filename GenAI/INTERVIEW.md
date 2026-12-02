# GenAI Engineering Interview Bank

Most asked in 2026 AI-engineer loops: RAG design & evaluation, hybrid search, chunking, structured output,
tool calling/agents (and loop control), MCP, guardrails/prompt injection, cost and latency, LLM system design.

## RAG & retrieval
<details><summary>1. Design a RAG system for internal docs. Walk through ingestion and query time. → P3, P4, P5</summary>

Ingestion: parse (PDF/HTML/Markdown), clean, chunk with structure + metadata, embed, index (vector + BM25), version docs.
Query: rewrite/expand, hybrid retrieve (dense + sparse) with metadata filters, fuse (RRF), re-rank (cross-encoder), diversify (MMR),
build a cited context within the token budget, generate with grounding instructions, post-check citations/faithfulness. Evaluate retrieval and generation separately.
</details>

<details><summary>2. How do you choose chunk size? → P3</summary>

It depends on the content and the question types. Start from structure (sections/headings), aim for self-contained units (~200–800
tokens), and add overlap only where boundaries cut meaning. Tune with a retrieval eval set (recall@k/MRR), not intuition.
Small-to-big (sentence windows / parent docs) gets precise matching with full context.
</details>

<details><summary>3. Why hybrid search? How do you fuse results? → P4, P5</summary>

Dense handles paraphrase/semantics; BM25 nails exact identifiers, codes and rare terms. Fuse ranks with RRF (score-scale independent),
or a weighted sum of normalized scores, then a cross-encoder re-ranker on the top ~50.
</details>

<details><summary>4. How do you evaluate a RAG system? → P4, P11</summary>

Retrieval: recall@k, MRR, nDCG on labeled (query, relevant chunks) pairs. Generation: faithfulness/groundedness, answer relevance,
correctness vs a reference (EM/F1 or LLM judge), citation accuracy. Online: thumbs, task success, escalations. Gate prompt/model changes on offline evals in CI.
</details>

<details><summary>5. ANN indexes: HNSW vs IVF-PQ vs LSH → P5</summary>

HNSW: graph-based, high recall/low latency, memory heavy, incremental inserts. IVF(-PQ): cluster + compress, memory efficient, needs
training, tunable nprobe. LSH: simple, hash-based, weaker recall at the same memory. All trade recall for speed, so measure recall vs exact search.
</details>

## LLM fundamentals
<details><summary>6. Explain attention and why it's O(n²). What is the KV cache? → P6</summary>

Each token's query attends to all keys: softmax(QKᵀ/√d)V, an n×n score matrix. During generation, K/V of past tokens are cached so each
new token costs O(n) instead of recomputing everything. That trades memory (grows with context × layers × heads) for speed.
</details>

<details><summary>7. Tokenization: why do Indian languages cost more tokens? → P2</summary>

BPE vocabularies are trained mostly on English/Latin text, so Devanagari/Telugu split into more byte-level pieces → more tokens per word
→ higher cost and less effective context. Mitigate with models that have better multilingual vocabularies and by measuring tokens per language.
</details>

<details><summary>8. Temperature, top-p, and when to use each</summary>

Temperature scales logits (randomness); top-p samples from the smallest set covering probability p. Use low temperature for extraction, classification
and JSON; higher for brainstorming. Determinism still isn't guaranteed across providers/hardware.
</details>

## Structured output, tools, agents, MCP
<details><summary>9. How do you get reliable JSON from an LLM? → P7</summary>

Native structured outputs / constrained decoding when available; otherwise JSON mode + schema in the prompt; always validate (schema),
run a bounded repair loop feeding the errors back, have defaults/fallbacks, and log failures with metrics.
</details>

<details><summary>10. Describe the tool-calling loop. How do you stop runaway agents? → P8</summary>

Model emits tool_calls → app validates args and executes → returns tool messages with ids → repeat until a final answer. Guards: step and
token budgets, loop detection (repeated calls), timeouts, tool allow-lists, confirmation for side effects, errors returned as observations.
</details>

<details><summary>11. What is MCP and what changed in the 2026-07-28 spec? → P10</summary>

A JSON-RPC protocol that standardizes how apps expose tools/resources/prompts to AI clients (N×M → N+M). 2026-07-28 removed the
`initialize`/`initialized` handshake and session IDs; servers must implement `server/discover`; each request carries protocolVersion and
clientCapabilities in `params._meta`; unsupported versions return -32022. Tool errors are results with `isError`, not protocol errors.
</details>

<details><summary>12. LangGraph vs a while-loop agent; checkpoints vs Temporal → P9, P13</summary>

LangGraph: explicit state graph, reducers, a checkpoint per step (resume, human-in-the-loop interrupts, time travel), streaming. Temporal:
durable execution by replaying event history, which needs deterministic workflow code and puts side effects in activities. Pick by durability needs and team skills.
</details>

## Safety, guardrails, cost
<details><summary>13. Prompt injection: direct vs indirect; defenses → P11</summary>

Direct: the user tries to override instructions. Indirect: instructions hidden in retrieved docs, web pages or tool outputs. No classifier is
sufficient. Use defense in depth: input/output filters, spotlighting untrusted content, least-privilege tools, human confirmation for
risky actions, no secrets in context, a dual-LLM pattern, monitoring.
</details>

<details><summary>14. Where do you put PII masking? → P1</summary>

Before anything leaves your trust boundary: before the LLM call, before embedding/indexing, before logs/traces. Use reversible
pseudonymization when the answer must contain the values (restore after generation), with the vault scoped per request/tenant.
</details>

<details><summary>15. How do you evaluate with an LLM judge and keep it honest? → P11</summary>

Clear rubrics, pairwise comparisons with order swapping (position bias), a different model than the generator when possible, calibration
against human labels (agreement/kappa), reference answers when available, and monitoring judge drift.
</details>

<details><summary>16. Design an internal LLM gateway / platform → P12</summary>

Auth + per-team keys, quotas/budgets, rate limits, model aliases & routing, provider fallback with circuit breakers, caching (exact +
semantic, scoped), PII redaction, prompt/response logging with retention, cost attribution, evals per model version, streaming support.
State in Redis for horizontal scale.
</details>

<details><summary>17. How do you cut LLM cost and latency without hurting quality?</summary>

Route easy requests to small models, cache, trim context (better retrieval, summarization), batch offline work, stream for
time-to-first-token, use prompt caching (stable prefixes), set max_tokens, and measure the quality impact with evals before and after.
</details>

<details><summary>18. RAG vs fine-tuning vs prompting</summary>

Prompting for behavior/format; RAG for fresh or private knowledge with citations; fine-tuning (LoRA) for style, format and domain
language, or to make small models good at a narrow task. Fine-tuning is a poor way to "add knowledge" that changes often.
</details>

## Inference, durability, evals, fine-tuning (problems 14–18)
<details><summary>19. How much KV cache does a request need, and how does vLLM manage it? → P14</summary>

2 × layers × kv_heads × head_dim × bytes per token (≈128 KiB/token for a Llama-3-8B-class model in fp16). PagedAttention
allocates fixed-size blocks on demand (no contiguous reservation), so fragmentation is near zero and batch sizes grow.
Continuous batching admits requests every decode step instead of waiting for a batch to finish.
</details>

<details><summary>20. Why is speculative decoding lossless? → P14</summary>

A draft model proposes k tokens. The target accepts each with probability min(1, p/q), and on rejection samples from
normalize(max(0, p − q)). The output distribution equals the target's exactly; the speedup depends on the acceptance rate.
</details>

<details><summary>21. How does durable execution survive a crash mid-agent? → P15</summary>

Every nondeterministic step (activity results, time, timers, signals) is appended to a history; on restart the workflow
code replays from the top and gets recorded results instead of re-running side effects. Activities are at-least-once,
so they need idempotency keys; workflow code must be deterministic.
</details>

<details><summary>22. Is a +2 point eval improvement real? → P16</summary>

Compute a paired bootstrap CI over per-example score differences. If it includes 0, you can't tell. Small sets have wide
CIs. Report judge-human agreement (Cohen's kappa) and control position bias by judging both orders.
</details>

<details><summary>23. How does an MCP client authorize against a remote server? → P17</summary>

401 → protected-resource metadata (RFC 9728) → authorization-server metadata (RFC 8414, issuer check) → authorization code
with PKCE S256, state and resource (RFC 8707) → token bound to that server → Bearer header; step-up on
insufficient_scope.
</details>

<details><summary>24. What does LoRA change, and why does it work? → P18</summary>

It freezes W and learns a low-rank update ΔW = (α/r)·B·A (B starts at zero), so trainable parameters fall by 10–100×
and adapters can be merged or swapped per tenant. It works because task-specific weight updates tend to be low-rank.
</details>

