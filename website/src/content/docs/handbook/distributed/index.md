---
title: "Distributed systems"
description: "Core distributed-systems concepts: latency, CAP and PACELC, consistency models, replication, partitioning, consensus, time, idempotency, delivery semantics and resilience patterns."
sidebar:
  order: 0
  label: Overview
---

Once a system spans more than one machine, partial failure becomes normal. This section builds the vocabulary and mental models used in every backend and system-design conversation, each tied to a problem in this repo where you implement the idea.

## In this section

- **[Distributed systems fundamentals: partial failure, latency and the fallacies](/problem-set/handbook/distributed/fundamentals/)** — Why distributed systems are hard: partial failure, unreliable networks and clocks, latency numbers every engineer should know, the fallacies of distributed computing, and the mindset that follows.
- **[Consistency: CAP, PACELC and consistency models explained](/problem-set/handbook/distributed/consistency/)** — What CAP actually says, why PACELC is more useful, and the consistency models engineers meet in practice — linearizable, sequential, causal, read-your-writes, eventual — plus isolation levels in databases.
- **[Replication and partitioning (sharding)](/problem-set/handbook/distributed/replication-partitioning/)** — How data is replicated (leader-follower, multi-leader, leaderless quorums) and partitioned (range, hash, consistent hashing), with the failure modes, rebalancing, hot keys and trade-offs of each.
- **[Consensus, leader election and ordering events](/problem-set/handbook/distributed/consensus-and-time/)** — Why distributed systems need consensus, how Raft-style leader election and log replication work, quorums, fencing tokens, and how logical, vector and hybrid clocks order events without trusting wall clocks.
- **[Delivery semantics, idempotency and exactly-once effects](/problem-set/handbook/distributed/delivery-and-idempotency/)** — At-most-once, at-least-once and exactly-once delivery, why exactly-once delivery is a myth but exactly-once effects are achievable, idempotency keys, deduplication, the outbox pattern and sagas.
- **[Resilience patterns: timeouts, retries with jitter, circuit breakers, bulkheads, backpressure](/problem-set/handbook/distributed/resilience/)** — The patterns that keep distributed systems up when dependencies fail: timeouts and deadlines, retries with exponential backoff and jitter, retry budgets, circuit breakers, bulkheads, load shedding, backpressure and graceful degradation.
- **[Caching: patterns, invalidation, stampedes and consistency](/problem-set/handbook/distributed/caching/)** — Caching patterns (cache-aside, read-through, write-through, write-behind), eviction policies, invalidation strategies, cache stampedes and how to prevent them, and the consistency trade-offs of caching.
