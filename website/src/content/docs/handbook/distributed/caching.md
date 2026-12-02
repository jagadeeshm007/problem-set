---
title: "Caching: patterns, invalidation, stampedes and consistency"
description: "Caching patterns (cache-aside, read-through, write-through, write-behind), eviction policies, invalidation strategies, cache stampedes and how to prevent them, and the consistency trade-offs of caching."
lastReviewed: "2026-12-02"
sidebar:
  order: 7
  label: "Caching"
---

**TL;DR** — A cache trades **freshness** for **speed and load reduction**. The pattern is easy; invalidation, stampedes and
the failure of the cache itself are where systems break.

## Where caches live
Browser → CDN → API gateway → application memory → distributed cache (Redis/Memcached) → database buffer pool. Each layer
closer to the user is faster and harder to invalidate.

## Patterns
| Pattern | Read path | Write path | Trade-off |
|---|---|---|---|
| **Cache-aside** | App checks cache; on miss, reads DB and fills cache | App writes DB, then deletes/updates cache | Simple and common; races can leave stale data |
| **Read-through** | Cache loads from DB on miss itself | — | Cleaner app code; cache must know the data source |
| **Write-through** | — | Write to cache and DB synchronously | Fresh cache; slower writes |
| **Write-behind** | — | Write to cache; DB updated asynchronously | Fast writes; risk of data loss |

## Invalidation
- **TTL:** simplest; bounds staleness; choose per data type.
- **Delete on write:** after updating the database, delete the key (deleting is safer than setting, which can race).
- **Event-driven:** invalidate from the database change stream (CDC), so every writer is covered.
- **Versioned keys:** include a version in the key (`user:42:v7`); old entries simply expire.

## Stampedes (thundering herd)
When a hot key expires, thousands of requests miss at once and all hit the database. Fixes:
- **Request coalescing / singleflight:** one request recomputes, others wait for its result.
- **Leases or locks** on refill (what [Facebook added to memcache](/problem-set/stories/data/memcached/)).
- **Early (probabilistic) refresh** before expiry, and **TTL jitter** so keys don't expire together.
- **Serve stale while revalidating.**

## Eviction
LRU (least recently used) is the common default; LFU keeps frequently used items; TTL-based expiry bounds staleness.
Size the cache from the **working set**, and watch the hit ratio and eviction rate.

## When the cache fails
If the database can't handle the load without the cache, the cache is part of your **availability**, not an optimisation.
Plan for cold starts (warm-up, gradual traffic), cache-node loss (replication, consistent hashing), and protect the
database with concurrency limits.

## Interview questions
1. Cache-aside: show a race where the cache ends up stale forever, and fix it.
2. A celebrity's profile key expires and the database falls over. Walk through the fix.
3. How do you decide TTLs?

## Practice in this repo
- LRU cache: [Go 3](/problem-set/problems/go/problem-3/). KV store with TTL: [Go 6](/problem-set/problems/go/problem-6/).
- Singleflight: [Go 11](/problem-set/problems/go/problem-11/). Redis protocol: [Go 14](/problem-set/problems/go/problem-14/).
- LLM response/semantic caching: [GenAI 12](/problem-set/problems/genai/problem-12/).

## References
- Nishtala et al., [Scaling Memcache at Facebook](https://www.usenix.org/conference/nsdi13/technical-sessions/presentation/nishtala) (NSDI 2013).
- AWS Builders' Library, [Caching challenges and strategies](https://aws.amazon.com/builders-library/caching-challenges-and-strategies/).
