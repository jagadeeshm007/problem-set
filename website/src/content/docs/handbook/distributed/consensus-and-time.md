---
title: "Consensus, leader election and ordering events"
description: "Why distributed systems need consensus, how Raft-style leader election and log replication work, quorums, fencing tokens, and how logical, vector and hybrid clocks order events without trusting wall clocks."
lastReviewed: "2026-12-02"
sidebar:
  order: 4
  label: "Consensus & time"
---

**TL;DR** — Consensus lets a group of machines agree on a value, or a sequence of values, even when some fail. It's the
foundation of leader election, distributed locks, configuration stores and strongly consistent databases. You'll rarely
implement it, but you'll depend on it constantly (etcd, ZooKeeper, Raft inside databases), so understand what it guarantees
and costs.

## What consensus provides
A **replicated log**: every node applies the same commands in the same order, so they compute the same state. With 2f + 1
nodes it tolerates f failures (3 nodes survive 1 failure, 5 survive 2). It needs a **majority** to make progress, so a
minority partition stops accepting writes, which is exactly what prevents split brain.

## Raft in one paragraph
Nodes are followers, candidates or a leader. If a follower hears no heartbeat before its randomised election timeout, it
becomes a candidate, increments the **term**, and asks for votes; nodes vote only for candidates whose log is at least as up
to date as theirs. The leader appends commands to its log and replicates them; an entry is **committed** once a majority
stores it. See [the Raft story](/problem-set/stories/data/raft/) and build it in [Go 23](/problem-set/problems/go/problem-23/).

## Leader election and distributed locks: the fencing problem
A process that holds a lock (or believes it's leader) can pause (GC, VM freeze) long enough for the lock to expire and
another process to take over. When it wakes, it still *believes* it holds the lock. Fix: the lock service issues a
monotonically increasing **fencing token** with each grant, and the storage layer rejects writes carrying an older token.
Leases without fencing are not safe for correctness, only for efficiency.

## Ordering without trusting clocks
| Clock | What it gives | Used in |
|---|---|---|
| **Lamport clock** | A counter: if A happened-before B, then L(A) < L(B) | Total ordering with tie-breaks |
| **Vector clock** | One counter per node; can tell "concurrent" from "before" | Detecting conflicting writes ([Dynamo](/problem-set/stories/data/dynamo/)) |
| **Hybrid logical clock (HLC)** | Physical time + logical counter, close to wall time but causally correct | CockroachDB, YugabyteDB |
| **Bounded-uncertainty time** | Interval guaranteed to contain true time | [Spanner's TrueTime](/problem-set/stories/data/spanner/) |

## Costs of consensus
- **Latency:** every write waits for a majority round trip; cross-region quorums cost tens to hundreds of milliseconds.
- **Throughput:** the leader is a bottleneck (partition the data into many consensus groups to scale).
- **Availability:** without a majority, no progress.
So use consensus for the **small, critical** decisions (who's leader, the config, the ledger), not for every piece of data.

## Interview questions
1. Why do consensus clusters have an odd number of nodes?
2. A leader pauses for 30 seconds and wakes up. What protects the data?
3. Lamport vs vector clocks: what can a vector clock tell you that a Lamport clock can't?

## Practice in this repo
- Raft with safety invariants checked on every step: [Go 23](/problem-set/problems/go/problem-23/).
- Controllers built on a consensus-backed store (Kubernetes/etcd): [DevOps 11](/problem-set/problems/devops/problem-11/).

## References
- Ongaro & Ousterhout, [Raft paper and visualisation](https://raft.github.io/).
- Martin Kleppmann, [How to do distributed locking](https://martin.kleppmann.com/2016/02/08/how-to-do-distributed-locking.html) (2016) — fencing tokens.
- Leslie Lamport, *Time, Clocks, and the Ordering of Events in a Distributed System* (1978).
