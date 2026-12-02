---
title: "Consistency: CAP, PACELC and consistency models explained"
description: "What CAP actually says, why PACELC is more useful, and the consistency models engineers meet in practice — linearizable, sequential, causal, read-your-writes, eventual — plus isolation levels in databases."
lastReviewed: "2026-12-02"
sidebar:
  order: 2
  label: "CAP, PACELC, consistency"
---

**TL;DR** — When data is replicated, readers can see different versions. **Consistency models** define what they're allowed
to see. Stronger models are easier to program against and cost latency and availability. Pick per use case, not per system.

## CAP, precisely
The CAP theorem (Brewer's conjecture, proven by Gilbert and Lynch in 2002): when a **network partition** happens, a
replicated system must choose between **consistency** (here meaning linearizability: every read sees the latest write) and
**availability** (every request to a non-failed node gets a response). Partitions aren't optional, so the real choice is
**CP** (refuse some requests during a partition) or **AP** (answer, possibly with stale data).

CAP is narrow: it says nothing about latency or about the system when there's no partition.

## PACELC: the everyday trade-off
Daniel Abadi's extension: **if Partition**, choose **A**vailability or **C**onsistency; **Else** (normal operation), choose
**L**atency or **C**onsistency. Even without failures, waiting for replicas to agree costs latency. Dynamo-style stores
lean PA/EL; Spanner-style databases lean PC/EC.

## Consistency models you'll meet
| Model | Guarantee | Example use |
|---|---|---|
| **Linearizable** (strong) | Behaves like a single copy; reads see the latest completed write | Leader election, locks, account balances, unique usernames |
| **Sequential** | All see operations in the same order (not necessarily real-time order) | Replicated state machines |
| **Causal** | If A caused B, everyone sees A before B | Comments and replies, collaborative apps |
| **Read-your-writes** | A user always sees their own updates | Profile edits, settings |
| **Monotonic reads** | A user never sees time go backwards | Feeds, timelines |
| **Eventual** | If writes stop, replicas converge eventually | Counters, likes, caches, DNS |

Session guarantees (read-your-writes, monotonic reads) are cheap to provide and fix most user-visible weirdness.

## Isolation levels (inside one database)
Consistency across replicas and **isolation** between concurrent transactions are different problems. SQL isolation
levels trade anomalies for concurrency:

| Level | Prevents | Still allows |
|---|---|---|
| Read committed (Postgres default) | Dirty reads | Lost updates (if read-modify-write), write skew |
| Repeatable read / snapshot | + non-repeatable reads, lost updates (Postgres) | Write skew |
| Serializable | All of the above | (retries needed on serialization failures) |

## How to choose
Ask what a stale or conflicting read **costs**. Money moving, inventory, and uniqueness constraints need strong guarantees
at least at the point of decision. Social counts and recommendations tolerate eventual consistency. Many systems mix both:
strong for the ledger, eventual for the analytics derived from it.

## Interview questions
1. Explain CAP in one minute, then explain why it's less useful than people think.
2. A user updates their profile and refreshes, but sees the old version. Which guarantee is missing, and how do you fix it?
3. Write skew: give an example and the fix.

## Practice in this repo
- Lost updates and write skew on real Postgres, with SERIALIZABLE retries: [Go 24](/problem-set/problems/go/problem-24/).
- Linearizable replicated log: [Go 23](/problem-set/problems/go/problem-23/). AP design: [the Dynamo story](/problem-set/stories/data/dynamo/).

## References
- Martin Kleppmann, *Designing Data-Intensive Applications*, chapters on replication, transactions and consistency.
- [Jepsen consistency models](https://jepsen.io/consistency) — a clear map of models and how real databases behave.
- Daniel Abadi, *Consistency Tradeoffs in Modern Distributed Database System Design* (IEEE Computer, 2012) — PACELC.
