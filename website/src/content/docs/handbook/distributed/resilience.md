---
title: "Resilience patterns: timeouts, retries with jitter, circuit breakers, bulkheads, backpressure"
description: "The patterns that keep distributed systems up when dependencies fail: timeouts and deadlines, retries with exponential backoff and jitter, retry budgets, circuit breakers, bulkheads, load shedding, backpressure and graceful degradation."
lastReviewed: "2026-12-02"
sidebar:
  order: 6
  label: "Resilience patterns"
---

**TL;DR** — Most large outages are not a single failure but a **cascade**: something slows down, callers wait and retry,
load multiplies, and healthy parts fall over too. Resilience patterns stop the cascade: fail fast, retry carefully, isolate
damage, and shed load before collapsing.

## The patterns

| Pattern | Prevents | Key detail |
|---|---|---|
| **Timeouts & deadlines** | Threads/connections piling up on a slow dependency | Every network call has one; propagate the remaining deadline downstream |
| **Retries with exponential backoff + jitter** | Transient failures becoming user errors | Retry only idempotent operations and retryable errors; add randomness so clients don't retry in sync |
| **Retry budgets** | Retry storms multiplying load | e.g. retries ≤ 10% of requests; retry at one layer, not every layer |
| **Circuit breaker** | Hammering a dependency that's already failing | Closed → open after failures → half-open probe → closed |
| **Bulkheads** | One dependency exhausting shared resources | Separate pools/queues/concurrency limits per dependency or tenant |
| **Load shedding** | Overload turning into total failure | Reject early (429/503) when queues or latency exceed limits; prioritise important traffic |
| **Backpressure** | Fast producers overwhelming slow consumers | Bounded queues; block or signal upstream instead of buffering forever |
| **Graceful degradation / fallbacks** | Losing the whole feature when one part fails | Serve cached or partial results; hide non-critical widgets |
| **Request coalescing / hedging** | Duplicate work; tail latency | Collapse identical concurrent requests; send a backup request after the p95 |

## Circuit breaker states
```mermaid
stateDiagram-v2
  [*] --> Closed
  Closed --> Open: failures exceed threshold
  Open --> HalfOpen: cool-down elapses
  HalfOpen --> Closed: probe requests succeed
  HalfOpen --> Open: a probe fails
```

## Retry amplification, by example
A request passes through 3 layers, each retrying 3 times on failure. When the bottom dependency fails, one user request
becomes up to 3 × 3 × 3 = **27** calls to it, exactly when it's least able to cope. Retry at **one** layer (usually the
outermost that knows the operation is idempotent), use budgets, and honour `Retry-After`.

## Jitter
Exponential backoff alone makes all clients retry at the same moments after an outage, creating waves. **Full jitter**
waits a random time between 0 and the exponential cap (`sleep = random(0, min(cap, base · 2ⁿ))`), which spreads load and
recovers faster.

## Metastable failures
Some systems stay broken even after the trigger goes away: a brief slowdown causes retries and cache misses, which keep the
load above capacity, which keeps it slow. Breaking the loop requires shedding load, disabling retries, or warming caches
deliberately. Design so that load naturally falls when the system is unhealthy, not rises.

## Interview questions
1. A dependency's latency jumps from 50 ms to 5 s. Walk through what happens to your service, and which patterns limit the damage.
2. Why add jitter to retries?
3. Where should retries happen in a chain of five services?

## Practice in this repo
- Retry with backoff and jitter, circuit breaker, singleflight: [Go 11](/problem-set/problems/go/problem-11/).
- gRPC retries with deadlines and retry policy: [Go 25](/problem-set/problems/go/problem-25/).
- Rate limiting and load shedding: [Go 5](/problem-set/problems/go/problem-5/), [system design 1](/problem-set/problems/system-design/problem-1/).
- Concurrency limits and hedged requests: [Go 18](/problem-set/problems/go/problem-18/).

## References
- AWS Builders' Library, [Timeouts, retries, and backoff with jitter](https://aws.amazon.com/builders-library/timeouts-retries-and-backoff-with-jitter/).
- Michael Nygard, *Release It!* (2nd ed.) — stability patterns and anti-patterns.
- Google *SRE Book*, chapters "Handling Overload" and "Addressing Cascading Failures" ([sre.google/books](https://sre.google/books/)).
