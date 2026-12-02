# Problem 12 — LLM Gateway: Budgets, Rate Limits, Fallbacks, Semantic Cache, Cost

**GenAI Day 6 · Hard · ~2h**

## Why this one is for you
Your compliance project describes *"a model gateway enforcing token caps and rate limits"*, and your RAG assistant runs on
**3 LLM providers**. This is also a top GenAI system-design question: "Design an internal LLM platform for 50 teams."
Implement the core and you can whiteboard it from real code: order of checks, what consumes budget, failover semantics,
cache keying, and cost attribution.

## What you implement — `src/gateway.py`
The pipeline in the `Gateway` docstring: auth → rate limit → semantic cache → budget → routing with fallback → accounting.
Tests inject a fake clock, fake providers (with scripted failures), and a toy embedder.

## Concepts
Token estimation vs actual usage · token-bucket rate limiting (you built one in Go problem 5!) · daily budget windows ·
model aliases and preference lists · retryable vs non-retryable errors (429/5xx vs 400) · semantic caching (normalize, embed,
cosine threshold, **scoped per model**) · cost accounting per key/team · the `Protocol` structural type

## Interview drill
1. Where would a semantic cache return a *wrong* answer? (time-sensitive or user-specific prompts) How do you scope or skip it?
2. Pre-call estimate vs post-call actual tokens: how do you avoid overspending with streaming responses?
3. Failover between providers: what breaks? (different tokenizers/prompts/tool formats, quality drift, data residency)
4. How would you scale this horizontally? (budgets/rate limits in Redis with atomic Lua or `INCRBY` + TTL)
5. What do you log for each request, and what must you NOT log (PII; problem 1)?

## Stretch
- Move the rate limiter and budgets to Redis (or your Go mini-redis from Go problem 14!) so several gateway replicas share state.
- Add a circuit breaker per provider (Go problem 11) and streaming pass-through with token counting as chunks arrive.
