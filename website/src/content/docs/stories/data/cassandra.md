---
title: "Cassandra (Facebook, 2008): Dynamo's distribution meets Bigtable's data model"
description: "How Facebook built Cassandra for Inbox Search by combining Dynamo-style decentralisation with a Bigtable-style column data model, and how it shaped write-heavy databases."
lastReviewed: "2026-12-02"
sidebar:
  order: 2008
  label: "Cassandra · 2008"
---

:::tip[At a glance]
**Facebook** · *Cassandra – A Decentralized Structured Storage System* (Lakshman & Malik, LADIS 2009) · built for Inbox Search, launched June 2008
:::

## The problem
Facebook's **Inbox Search** had to handle a very high write throughput (the paper says billions of writes per day),
grow with the user base, and replicate across geographically distributed data centres to keep search latency low. It
launched in **June 2008 for around 100 million users**; by the time of the paper it was over 250 million. At that scale,
components fail continuously, so the system had to treat failure as normal and have **no single point of failure**.

## The key idea
Combine two proven designs. From **Dynamo** (one of Cassandra's authors, Avinash Lakshman, co-authored the Dynamo
paper): a peer-to-peer ring with consistent hashing, replication, gossip-based membership and failure detection, so every
node is equal. From **Bigtable**: a column-family data model and the commit-log → memtable → SSTable write path that
makes writes cheap. The paper notes it does not support a full relational model; it gives clients a simple data model
with control over layout.

## How it works (simplified)
- Nodes sit on a hash ring; each key is replicated to N nodes, with replica placement aware of racks and data centres.
- Clients choose a **consistency level per request** (for example ONE, QUORUM, ALL), trading latency for consistency.
- Writes append to a commit log and memtable, so they're fast regardless of data size; reads may touch several SSTables.

## Trade-offs
- **Tunable but not strong consistency** by default; correctness depends on choosing levels well.
- **Query-driven modelling:** you design tables around the queries; ad-hoc queries and joins are out.
- **Operational sharp edges:** tombstones, compaction and repair need care. Discord's well-documented experience running
  it at scale is a good example ([Discord's message storage](/problem-set/stories/data/discord/)).

## What it changed
Cassandra became an Apache project and one of the most widely used databases for write-heavy, always-on workloads
(messaging, time series, IoT), and inspired compatible re-implementations such as ScyllaDB.

## Build a toy version
- The storage engine: [Go 22](/problem-set/problems/go/problem-22/). The ring: [Go 12](/problem-set/problems/go/problem-12/).

## Sources
- Lakshman & Malik, [Cassandra – A Decentralized Structured Storage System](https://www.cs.cornell.edu/projects/ladis2009/papers/lakshman-ladis2009.pdf) (LADIS 2009).
