---
title: "Dynamo (Amazon, 2007): always say yes to the shopping cart"
description: "How Amazon's Dynamo chose availability over strong consistency with consistent hashing, sloppy quorums, hinted handoff and vector clocks, and became the blueprint for Cassandra, Riak and DynamoDB."
lastReviewed: "2026-12-02"
sidebar:
  order: 2007
  label: "Dynamo · 2007"
---

:::tip[At a glance]
**Amazon** · *Dynamo: Amazon's Highly Available Key-value Store* (SOSP 2007, DeCandia et al., including Werner Vogels)
:::

## The problem
At Amazon, a page render called **over 150 services**, and some of them, like the shopping cart, had to accept writes
**even when machines, disks or whole data centres were failing**. Rejecting an "add to cart" because of a network
partition loses money and trust. Traditional databases chose consistency and became unavailable during failures. The paper mentions the
cart service handling **well over 3 million checkouts in a single day**.

## The key idea
Build a key-value store that is **always writeable**, and resolve conflicts later. Dynamo deliberately sacrifices
consistency under certain failure scenarios, and pushes conflict resolution to read time, sometimes to the application
(the cart merges conflicting versions: an item added in either version stays).

## How it works (the techniques in the paper's table)
| Problem | Technique |
|---|---|
| Partitioning | **Consistent hashing** with virtual nodes |
| High availability for writes | **Vector clocks**, reconciliation on read |
| Temporary failures | **Sloppy quorum** and **hinted handoff** |
| Permanent failures | **Anti-entropy with Merkle trees** |
| Membership and failure detection | **Gossip** |

Each key is stored on N replicas; a write needs W acknowledgements and a read R responses. A common configuration was
**(N, R, W) = (3, 2, 2)**: since R + W > N, a read usually overlaps the latest write, but during failures replicas can
diverge and must be reconciled. Services set SLAs at the **99.9th percentile**, for example 99.9% of reads and writes
within 300 ms, rather than on averages.

## Trade-offs they accepted
- **Eventual consistency:** clients can see stale or conflicting data and must handle it.
- **Application-level conflict resolution:** powerful, but it pushes complexity onto every service.
- **Operational complexity:** every team ran its own Dynamo instance. That burden is why Amazon later built DynamoDB.

## What it changed
Dynamo defined the "AP" side of distributed data stores and became the architectural blueprint for **Cassandra**
(combined with Bigtable's data model), **Riak** and **Voldemort**. Its techniques (consistent hashing, quorums, hinted
handoff, Merkle trees, gossip) are now standard vocabulary. Tail-latency SLAs at p99.9 became standard practice too.
**DynamoDB** (2012) offered the ideas as a managed service.

## Build a toy version
- Consistent hashing with virtual nodes: [Go 12](/problem-set/problems/go/problem-12/).
- Quorums, replication and failure: compare with leader-based replication in [Go 23 (Raft)](/problem-set/problems/go/problem-23/).

## Sources
- [Amazon's Dynamo](https://www.allthingsdistributed.com/2007/10/amazons_dynamo.html) — Werner Vogels's post with the full SOSP 2007 paper.
