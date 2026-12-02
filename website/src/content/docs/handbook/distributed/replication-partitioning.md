---
title: "Replication and partitioning (sharding)"
description: "How data is replicated (leader-follower, multi-leader, leaderless quorums) and partitioned (range, hash, consistent hashing), with the failure modes, rebalancing, hot keys and trade-offs of each."
lastReviewed: "2026-12-02"
sidebar:
  order: 3
  label: "Replication & partitioning"
---

**TL;DR** — **Replication** keeps copies of the same data on several machines for availability and read scale.
**Partitioning** splits data across machines so each holds a part, for write scale and size. Real systems do both:
each partition is replicated.

## Replication
| Approach | How | Gains | Costs |
|---|---|---|---|
| **Leader–follower** (primary/replica) | All writes go to one leader; followers copy its log | Simple, consistent writes | Leader is a bottleneck; failover is delicate; replica lag |
| **Multi-leader** | Several leaders accept writes (often one per region) | Local writes in each region | Write conflicts need resolution |
| **Leaderless (quorum)** | Clients write to W of N replicas and read from R | No failover step; tolerant of slow nodes | Conflicts, read repair, tunable but tricky consistency |

**Synchronous vs asynchronous:** synchronous replication waits for followers (no data loss on leader failure, higher
latency); asynchronous returns immediately (fast, may lose recent writes on failover). Many systems use **semi-synchronous**
(one follower synchronous) or **consensus** (a majority must acknowledge, as in [Raft](/problem-set/stories/data/raft/)).

**Replica lag problems:** reading your own write from a lagging replica (fix: read from the leader for that user for a
while, or track the write's position); seeing time go backwards (fix: stick a user to one replica).

**Failover hazards:** a lagging follower promoted loses writes; two nodes both believing they're leader (**split brain**)
corrupt data. Use consensus or fencing tokens so a deposed leader's writes are rejected.

## Partitioning
| Scheme | How | Good at | Bad at |
|---|---|---|---|
| **Range** | Keys split into contiguous ranges | Range scans, ordered data | Hot spots on sequential keys (timestamps) |
| **Hash** | `hash(key) mod N` | Even spread | Range queries; changing N moves almost every key |
| **Consistent hashing** | Keys and nodes on a ring, with virtual nodes | Adding a node moves ~1/N of keys | Range queries |

**Choosing the partition key** is the most important decision: it decides load balance and which queries are cheap. Queries
that don't include the key must ask every partition (scatter-gather).

**Hot keys** (a celebrity user, a viral item, one huge tenant) defeat any scheme. Mitigations: split the key (append a random
suffix and merge on read), cache it aggressively, coalesce identical requests, or give it dedicated capacity.

**Rebalancing:** move data when nodes are added; prefer schemes with many small partitions (or virtual nodes) so moving them
is gradual; never rebalance automatically during an incident without a human in the loop.

## Interview questions
1. Leader–follower vs leaderless: what happens in each when a node dies?
2. Why does `hash(key) mod N` hurt when you add a server? What fixes it?
3. Your partition key is `created_at`. What goes wrong?

## Practice in this repo
- Consistent hashing with virtual nodes: [Go 12](/problem-set/problems/go/problem-12/).
- Leader-based replication with a consensus log: [Go 23](/problem-set/problems/go/problem-23/).
- Partition keys at scale: [the Discord story](/problem-set/stories/data/discord/), [system design 4](/problem-set/problems/system-design/problem-4/).

## References
- *Designing Data-Intensive Applications*, chapters "Replication" and "Partitioning".
- [The Dynamo story](/problem-set/stories/data/dynamo/) and [Cassandra](/problem-set/stories/data/cassandra/) for leaderless designs.
