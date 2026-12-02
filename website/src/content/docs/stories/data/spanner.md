---
title: "Spanner and TrueTime (Google, 2012): global transactions by bounding clock uncertainty"
description: "How Google's Spanner offered externally consistent transactions across data centres on several continents by exposing clock uncertainty through the TrueTime API, backed by GPS and atomic clocks."
lastReviewed: "2026-12-02"
sidebar:
  order: 2012
  label: "Spanner · 2012"
---

:::tip[At a glance]
**Google** · *Spanner: Google's Globally-Distributed Database* (OSDI 2012, Corbett, Dean, Ghemawat et al.)
:::

## The problem
Bigtable scaled, but it only offered single-row transactions, and eventually consistent replication across regions was
painful for applications like Google's advertising backend, which needed **real transactions** and **SQL-like queries** on
data replicated across the world. Ordering transactions globally normally requires either a single coordinator (slow,
far from most users) or synchronised clocks (which never are perfectly synchronised).

## The key idea
Clocks can't be perfect, but their **uncertainty can be measured and bounded**. Spanner's **TrueTime API** returns not a
single time but an interval `[earliest, latest]` guaranteed to contain the real time, using GPS receivers and atomic clocks
in each data centre to keep that interval small. When a transaction commits with timestamp *t*, Spanner **waits until
TrueTime is sure *t* has passed** everywhere ("commit wait") before making it visible. Then timestamp order matches
real-time order. The paper describes Spanner as the first system to distribute data at global scale and support
**externally consistent** distributed transactions.

```text
commit at t ─▶ wait until TT.now().earliest > t ─▶ visible
(the wait is about the size of the clock uncertainty, kept small with GPS + atomic clocks)
```

Underneath: data is sharded, each shard replicated with **Paxos** across zones, and two-phase commit coordinates
transactions across shards.

## Trade-offs
- **Commit latency includes the uncertainty wait** and cross-region consensus: writes are slower than in a local database.
- **Special hardware** (time masters) is part of the design. Systems without it, like CockroachDB, use hybrid logical
  clocks and different trade-offs.
- **Complexity and cost** that most applications don't need.

## What it changed
Spanner showed that globally distributed SQL with strong consistency was practical, kicking off the "NewSQL" wave:
Cloud Spanner as a product, CockroachDB, YugabyteDB, TiDB. It also made **time and ordering** a mainstream engineering
topic (see [distributed systems](/problem-set/handbook/distributed/)).

## Build a toy version
- Consensus-replicated logs: [Go 23 (Raft)](/problem-set/problems/go/problem-23/).
- Transactions and isolation anomalies on a real database: [Go 24](/problem-set/problems/go/problem-24/).

## Sources
- [Spanner: Google's Globally-Distributed Database](https://research.google/pubs/spanner-googles-globally-distributed-database-2/) (OSDI 2012).
