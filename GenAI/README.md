# GenAI Track: 18 problems (from scratch first, frameworks last)

Each problem: `question.md`, `README.md`, `src/<module>.py` (yours), `tests/test_*.py`. No API keys: tests use scripted fake
LLMs, deterministic embedders and local subprocesses. Python ≥ 3.12 via [uv](https://docs.astral.sh/uv/).

```bash
cd GenAI
make setup            # uv sync (numpy + pytest)
make test P=1         # or from the root: make test T=genai P=1
make frameworks       # LangChain + LangGraph, needed for problem 13
```
Interview Q&A: [INTERVIEW.md](INTERVIEW.md)

| # | Problem | Why it matters |
|---|---|---|
| 1 | [PII detection & masking (Aadhaar/PAN/UPI…)](problem_1/question.md) | every LLM system touching user data needs it |
| 2 | [BPE tokenizer from scratch](problem_2/question.md) | token costs across 10 Indian languages |
| 3 | [Chunking strategies](problem_3/question.md) | #1 RAG interview topic |
| 4 | [RAG without AI: BM25 + retrieval metrics](problem_4/question.md) | exact identifiers (event names) + eval |
| 5 | [Vector search: embeddings, LSH, RRF, MMR](problem_5/question.md) | what Chroma does underneath; hybrid search |
| 6 | [Attention from scratch (numpy)](problem_6/question.md) | transformer fundamentals, KV cache |
| 7 | [Structured output, repair loop, SSE parsing](problem_7/question.md) | reliable JSON for judges and extractors |
| 8 | [Tool calling & agent loop](problem_8/question.md) | the loop every agent framework hides |
| 9 | [LangGraph-style runtime: reducers, checkpoints, interrupts](problem_9/question.md) | how LangGraph (and Temporal) work underneath |
| 10 | [MCP server from scratch (spec 2026-07-28)](problem_10/question.md) | the 2026 spec changed a lot |
| 11 | [Guardrails & evals: injection, judge bias](problem_11/question.md) | guardrails and eval-gated CI |
| 12 | [LLM gateway: budgets, rate limits, fallback, cache](problem_12/question.md) | every company builds one |
| 13 | [Same ideas with LangChain LCEL + LangGraph](problem_13/question.md) | framework vocabulary, verified on langchain-core 1.8 / langgraph 1.2 |
| 14 | [LLM inference engineering: KV cache, paging, batching, quantization, speculative decoding](problem_14/question.md) | self-hosting cost/latency; AI-infra interviews |
| 15 | [Durable agent runtime: replay, timers, signals, tool permissions](problem_15/question.md) | Temporal + agents that crash and wait for humans |
| 16 | [Evals harness: kappa, bootstrap CIs, paired regression gates, judge bias](problem_16/question.md) | eval-gated CI, done statistically |
| 17 | [MCP client: Streamable HTTP + OAuth 2.1](problem_17/question.md) | remote MCP servers behind auth (2026-07-28) |
| 18 | [Fine-tuning from first principles: LoRA + contrastive](problem_18/question.md) | "RAG vs fine-tuning", domain embedders |

Optional real-model play: `ollama pull qwen3:4b` (you have Ollama installed). Several problems' stretch goals use it.
