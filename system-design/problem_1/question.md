# Design 1 — Distributed Rate Limiter for a Multi-Region API Gateway

**Medium · 45 min** (then 15 min of follow-ups with Claude)

## Why it matters
The most common design warm-up, and the follow-ups go deep: atomicity, multi-region accuracy, hot keys, and what
happens when Redis is down. Go problem 5 builds the single-node token bucket.

## Prompt
Design the rate limiter for a public API gateway: per-API-key and per-IP limits (e.g. 1,000 req/min per key, bursts allowed), configurable per plan, enforced across 40 gateway pods in 3 regions.

**Scale & constraints**: 50k RPS peak globally · 2M API keys · added latency budget p99 < 2 ms · limiter outage must not take the API down

## Must address
- token bucket / sliding window / leaky bucket / gcra
- redis
- lua / atomic / incr
- 429 / retry-after
- fail open / fail-open / fail closed / fail-closed
- region
- hot key / hotkey / local cache / local bucket

## Follow-ups the interviewer will ask
1. Token bucket vs sliding-window log vs sliding-window counter vs GCRA: memory and accuracy?
2. Redis is down. Fail open or closed, and for which customers?
3. How accurate is the limit across 3 regions with async replication? What would exact cost?
4. One key does 30% of all traffic. What happens to that Redis shard?
5. How do you return rate-limit headers, and how do clients back off?

## Hints
<details><summary>Hint 1</summary>

A Lua script (or a single INCRBY with TTL for fixed windows) makes check-and-update atomic.
</details>

<details><summary>Hint 2</summary>

Local per-pod buckets with periodic sync trade accuracy for latency; say how much you over-admit.
</details>

<details><summary>Hint 3</summary>

Separate 'abuse protection' (per IP, coarse, at the edge) from 'quota' (per key, billing).
</details>

## How to practise
1. Set a 45-minute timer. Write `src/DESIGN.md` (it starts as the template). Talk out loud as you write.
2. `make test P=1`: the structure lint (sections, numbers, a diagram, trade-offs, the topics above).
3. Ask Claude **"review design 1"** for the real grading, then **"mock interview design 1"** for the follow-ups.
