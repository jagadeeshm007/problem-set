---
title: "Back-of-the-envelope capacity estimation"
description: "How to estimate traffic, storage, bandwidth and memory quickly and usefully: the numbers to remember, a step-by-step method, Little's law, worked examples and how estimates drive design decisions."
lastReviewed: "2026-12-02"
sidebar:
  order: 1
  label: "Capacity estimation"
---

**TL;DR** — Estimation isn't about precision; it's about knowing **which number forces the design**. Ten minutes of
arithmetic tells you whether you need one database or a hundred, a cache or not, a queue or not.

## Numbers worth memorising
| Quantity | Value |
|---|---|
| Seconds per day | ~86,400 ≈ 10⁵ |
| Seconds per month | ~2.6 × 10⁶ |
| 1 million requests/day | ≈ 12 requests/s average |
| Peak-to-average ratio | often 2–10× (state your assumption) |
| 1 KB × 1 billion | 1 TB |
| 99.9% availability over 30 days | ≈ 43 minutes of downtime allowed |
| 99.99% over a year | ≈ 52.6 minutes |

## Method
1. **Users and actions:** daily active users × actions per user per day.
2. **Requests per second:** total per day ÷ 86,400, then × a peak factor.
3. **Read/write ratio:** determines whether you scale reads (replicas, caches) or writes (partitioning, logs).
4. **Storage:** objects per day × size × retention × replication factor; add indexes and overhead.
5. **Bandwidth:** requests/s × payload size, in and out.
6. **Memory:** the **hot set** you want cached (often a small fraction of total data).
7. **Say which number drives the design**, and design for it.

## Little's law
**L = λ × W**: items in the system = arrival rate × time each spends there. If a service handles 2,000 requests/s and each
takes 50 ms, about **100 requests are in flight** at any moment, which sizes connection pools, worker counts and queues. It
works for teams too: work-in-progress = throughput × lead time.

## Worked example: a URL shortener
- 100 M new short links/month → ~40 writes/s average; at 5× peak, ~200/s.
- Reads 100:1 → ~4,000 reads/s average, ~20,000 peak.
- Storage: 100 M × 12 months × 5 years × ~500 B ≈ **3 TB** (before replication).
- Hot set: 20% of links get most traffic → cache a few hundred GB at most, likely much less.
Conclusion: writes are easy; **reads dominate**, so cache aggressively and serve redirects from the edge. One primary
database with replicas is plenty; sharding is not needed yet.

## Common mistakes
- Giving numbers without using them in the design.
- Ignoring peak traffic and replication factor.
- False precision ("4,166.67 QPS"). Round aggressively.

## Practice in this repo
- Every [system design problem](/problem-set/problems/system-design/) requires a capacity section with numbers (the lint checks it).
- LLM capacity math (KV cache, GPUs, cost per token): [GenAI 14](/problem-set/problems/genai/problem-14/).

## References
- Alex Xu, *System Design Interview* vol. 1, chapter "Back-of-the-envelope estimation".
- Google *SRE Book*, chapter "Embracing Risk" for availability math ([sre.google](https://sre.google/sre-book/embracing-risk/)).
