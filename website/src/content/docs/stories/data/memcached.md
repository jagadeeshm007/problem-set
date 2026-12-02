---
title: "Memcached (LiveJournal → Facebook): the cache that held up the social web"
description: "How memcached began as a small distributed cache for LiveJournal and grew into the layer Facebook used to serve billions of requests per second, with the lessons both teams learned."
lastReviewed: "2026-12-02"
sidebar:
  order: 2004
  label: "Memcached · 2004 / 2013"
---

:::tip[At a glance]
**LiveJournal (Brad Fitzpatrick)** · *Distributed Caching with Memcached* (Linux Journal, August 2004) ·
**Facebook** · *Scaling Memcache at Facebook* (NSDI 2013, Nishtala et al.)
:::

## The problem
LiveJournal, an early blogging and social site, was database-bound: the same expensive queries ran over and over.
Spare memory sat idle on many machines, but each process could only cache in its own memory, so caches were small and
duplicated.

## The key idea
Pool the spare memory of many machines into **one big cache**, with almost no intelligence on the servers. Each memcached
server is an independent in-memory key-value store with LRU eviction; servers don't talk to each other. The **client**
hashes each key to pick a server. Simple enough to be fast and easy to run.

The 2004 article reports LiveJournal (about 2.5 million accounts, about 70 machines) running 28 memcached instances on
ten hosts caching about **30 GB**, with a **hit rate around 92%** and servers averaging **7,000 queries per second**.

```text
app ─ hash(key) % N ─▶ memcached server k   (miss → query DB → set(key, value, ttl))
```

## Facebook's scale-up
By 2013 Facebook described memcached as a building block for a huge distributed key-value system that **handled billions
of requests per second and held trillions of items**. The NSDI paper is a catalogue of the problems that appear at that
scale and the fixes:
- **Thundering herds and stale sets** when a hot key is invalidated: they introduced *leases* so only one client refills a key.
- **Incast congestion** when one page fetches hundreds of keys at once: client-side flow control.
- **Cross-region consistency**: invalidations driven from the database's replication stream rather than from application code.
- **Pools and replication** for hot keys, and a gutter pool to absorb failed servers without stampeding the database.

## Trade-offs
- **Cache-aside** keeps the cache simple but makes invalidation the hard problem ("there are only two hard things…").
- **No persistence or replication** in the server: losing a node just means misses, which is fine until misses overload the database.
- **Modulo hashing** remaps almost every key when servers change; consistent hashing fixes that.

## What it changed
Distributed caching in front of databases became a default architecture, and Redis later added richer data structures,
persistence and replication on the same idea. Facebook's paper remains one of the best real-world lessons on caching at scale.

## Build a toy version
- An LRU cache: [Go 3](/problem-set/problems/go/problem-3/). A Redis-protocol server: [Go 14](/problem-set/problems/go/problem-14/).
- Consistent hashing so adding a node moves few keys: [Go 12](/problem-set/problems/go/problem-12/).
- Request coalescing (the idea behind leases): singleflight in [Go 11](/problem-set/problems/go/problem-11/).

## Sources
- Brad Fitzpatrick, [Distributed Caching with Memcached](https://www.linuxjournal.com/article/7451), Linux Journal, 2004.
- Nishtala et al., [Scaling Memcache at Facebook](https://www.usenix.org/conference/nsdi13/technical-sessions/presentation/nishtala), NSDI 2013.
