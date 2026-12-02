---
title: "Distributed systems fundamentals: partial failure, latency and the fallacies"
description: "Why distributed systems are hard: partial failure, unreliable networks and clocks, latency numbers every engineer should know, the fallacies of distributed computing, and the mindset that follows."
lastReviewed: "2026-12-02"
sidebar:
  order: 1
  label: "Fundamentals"
---

**TL;DR** — On one machine, a call either works or the program crashes. Across machines, a call can succeed, fail, or
**leave you not knowing which**. Every distributed-systems technique exists to cope with that uncertainty: messages get
lost, delayed or duplicated; machines pause; clocks disagree.

## Partial failure
When you send a request and get no reply, any of these may be true: the request was lost, the server is down, the server
is slow, it processed the request and the **reply** was lost, or the server is paused (GC, VM migration) and will answer
later. You can't distinguish them, so you must design for all of them: **timeouts**, **retries that are safe**
(idempotency), and **deduplication**.

## The fallacies of distributed computing
A classic list (L. Peter Deutsch and others at Sun) of assumptions that are false and cause bugs:
1. The network is reliable.
2. Latency is zero.
3. Bandwidth is infinite.
4. The network is secure.
5. Topology doesn't change.
6. There is one administrator.
7. Transport cost is zero.
8. The network is homogeneous.

## Latency orders of magnitude
Exact numbers change with hardware; the **ratios** are what matter (popularised by Jeff Dean and Peter Norvig).

| Operation | Rough time |
|---|---|
| L1 cache reference | ~1 ns |
| Main memory reference | ~100 ns |
| Read 1 MB sequentially from memory | ~tens of µs |
| Round trip within a data centre | ~0.5 ms |
| Read 1 MB sequentially from SSD | ~hundreds of µs to ~1 ms |
| Disk seek (spinning disk) | ~10 ms |
| Round trip between continents | ~100–150 ms |

Consequences: chatty protocols across regions are slow; caching in memory beats any network call; batching amortises
round trips; you can't make physics faster, only avoid it.

## Time and ordering
Machine clocks drift and get corrected (sometimes backwards). Never use wall-clock timestamps from different machines to
decide which event happened first. Use **logical clocks** (Lamport clocks, vector clocks), sequence numbers from a single
leader, or bounded-uncertainty clocks ([Spanner's TrueTime](/problem-set/stories/data/spanner/)). Use monotonic clocks for
measuring durations.

## The mindset
- Assume every remote call can fail, hang or succeed twice.
- Put **timeouts** on everything; propagate deadlines.
- Make operations **idempotent** so retries are safe.
- Prefer designs where nodes can make progress independently.
- Test failure: kill processes, drop packets, partition the network ([chaos engineering](/problem-set/stories/infra/chaos-engineering/)).

## Interview questions
1. A request times out. Did it succeed? How do you design the client and server so it doesn't matter?
2. Why can't you use timestamps from two servers to order events?
3. Name three fallacies of distributed computing and a bug each causes.

## Practice in this repo
- Simulated drops, partitions and crashes with safety checks: [Go 23 (Raft)](/problem-set/problems/go/problem-23/).
- Timeouts, retries, circuit breakers: [Go 11](/problem-set/problems/go/problem-11/), [Go 25](/problem-set/problems/go/problem-25/).

## References
- Martin Kleppmann, *Designing Data-Intensive Applications* (2nd ed.), chapter "The Trouble with Distributed Systems".
- Kleppmann's [Distributed Systems lecture series](https://www.cl.cam.ac.uk/teaching/2122/ConcDisSys/) (Cambridge, free notes and videos).
