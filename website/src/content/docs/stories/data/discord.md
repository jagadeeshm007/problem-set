---
title: "Discord's messages: MongoDB → Cassandra → ScyllaDB (2015–2023)"
description: "How Discord's message storage evolved from MongoDB to Cassandra to ScyllaDB with Rust data services, and the partitioning, hot-partition and latency lessons along the way."
lastReviewed: "2026-12-02"
sidebar:
  order: 2017
  label: "Discord's messages · 2017–23"
---

:::tip[At a glance]
**Discord** · *How Discord Stores Billions of Messages* (Jan 2017, Stanislav Vishnevskiy) · *How Discord Stores Trillions of Messages* (Mar 2023, Bo Ingram)
:::

A rare public, multi-year story of one system outgrowing two databases, with the reasoning written down each time.

## Act 1: MongoDB (to ~100 million messages)
Discord started on a single MongoDB replica set. Around **100 million stored messages**, the data and indexes no longer
fit in RAM and latency became unpredictable. They needed a store that scaled horizontally and handled a write-heavy,
read-recent workload.

## Act 2: Cassandra (billions of messages)
They chose Cassandra and modelled messages around the main query, "recent messages in a channel":
**partition key = (channel_id, time bucket)**, clustering by message id. Buckets kept partitions under about 100 MB.
The 2017 post describes a **12-node cluster with replication factor 3**, more than 120 million messages a day, and
lessons about Cassandra's eventual consistency and **tombstones** (they reduced the tombstone grace period from 10 days to 2).

## Act 3: ScyllaDB and Rust data services (trillions of messages)
By 2022 the Cassandra cluster had grown to **177 nodes** storing trillions of messages, with recurring problems:
**hot partitions** (a busy channel overwhelming its replicas), garbage-collection pauses, and expensive maintenance. In
2022 they migrated to **ScyllaDB** (Cassandra-compatible, written in C++, no JVM GC) and put **Rust "data services"**
between the API and the database that **coalesce identical requests**: if a thousand users open the same hot channel,
the database sees one query.

Results reported in 2023: **72 ScyllaDB nodes instead of 177** (with more disk per node), and historical-message fetch
p99 latency dropping from **40–125 ms to 15 ms**. The migration itself ran at up to 3.2 million messages per second.

## Lessons
1. **Model data around your queries** and bound partition size from day one.
2. **Hot keys are the real scaling problem**, not total volume. Request coalescing is often a better fix than more hardware.
3. **GC and maintenance overhead** become first-order concerns at large scale.
4. **Migrations are products:** dual writes, backfills and verification, planned carefully.

## Build a toy version
- Request coalescing with singleflight: [Go 11](/problem-set/problems/go/problem-11/).
- The LSM storage engine behind Cassandra/ScyllaDB: [Go 22](/problem-set/problems/go/problem-22/).
- Design a chat system yourself: [system design 2](/problem-set/problems/system-design/problem-2/).

## Sources
- [How Discord Stores Billions of Messages](https://discord.com/blog/how-discord-stores-billions-of-messages) (January 2017).
- [How Discord Stores Trillions of Messages](https://discord.com/blog/how-discord-stores-trillions-of-messages) (March 2023).
