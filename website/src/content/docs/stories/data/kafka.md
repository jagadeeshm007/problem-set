---
title: "Kafka (LinkedIn, 2011): what if the message queue were just a log?"
description: "How LinkedIn built Kafka to move activity and operational data in real time by modelling messaging as a partitioned, replicated append-only log, and why the log became the backbone of data platforms."
lastReviewed: "2026-12-02"
sidebar:
  order: 2011
  label: "Kafka · 2011"
---

:::tip[At a glance]
**LinkedIn** · *Kafka: a Distributed Messaging System for Log Processing* (NetDB 2011, Jay Kreps, Neha Narkhede, Jun Rao)
:::

## The problem
LinkedIn generated huge volumes of **log data**: page views, clicks, searches, service metrics. Some of it fed offline
analytics (Hadoop), but more and more fed **real-time** features: recommendations, search relevance, abuse detection,
news feeds. Existing log aggregators (Scribe, Flume) were built mainly for loading data into a warehouse, and traditional
enterprise message queues offered rich delivery guarantees and per-message acknowledgements that were overkill for logs and
didn't focus on throughput. The paper notes that losing a few page-view events occasionally "is certainly not the end of
the world", while throughput is essential.

## The key idea
Treat a topic as a **partitioned, append-only log** on disk. Producers append; consumers read sequentially and track their
own **offset** (position) instead of the broker tracking per-message acknowledgements. Because messages stay on disk for a
retention period, many independent consumer groups can read the same data at their own pace, and a consumer can rewind to
replay history. Sequential disk I/O, batching and zero-copy transfer make it fast.

```mermaid
flowchart LR
  P1[Producer] -->|append| L
  P2[Producer] -->|append| L
  subgraph L["topic page-views · partition 0"]
    direction LR
    m0[0] --- m1[1] --- m2[2] --- m3[3] --- m4[4] --- m5[5] --- m6[6]
  end
  L -->|"offset 2"| A[Consumer group A]
  L -->|"offset 5"| B[Consumer group B]
```

By the time of the paper Kafka had been in production at LinkedIn for more than six months, processing hundreds of
gigabytes of new data each day. A 2014 LinkedIn benchmark (Jay Kreps) later showed about **2 million writes per second on
three cheap machines** with three-way replication, and described a topic as "just a sharded write-ahead log".

## Trade-offs
- **Ordering only within a partition,** not across a topic; keys decide which partition (and order) a message gets.
- **Consumers own their position:** flexible and cheap, but "exactly once" needs care on the consumer side (idempotency).
- **Retention, not deletion on consume:** great for replay, costs disk.

## What it changed
Kafka became the default event backbone for data platforms and event-driven architectures, and popularised the idea that
the **log is the source of truth** from which databases, caches, search indexes and analytics are derived. Its authors went
on to found Confluent; Kafka later replaced ZooKeeper with a built-in Raft-based controller (KRaft).

## Build a toy version
- Consumer semantics: at-least-once, commits, DLQ, idempotency: [Go 21](/problem-set/problems/go/problem-21/).
- A WAL from scratch: [Go 22](/problem-set/problems/go/problem-22/). Pub/sub: [Go 9](/problem-set/problems/go/problem-9/).

## Sources
- Kreps, Narkhede, Rao, *Kafka: a Distributed Messaging System for Log Processing* (NetDB '11, June 2011).
- Jay Kreps, [Benchmarking Apache Kafka: 2 Million Writes Per Second (On Three Cheap Machines)](https://engineering.linkedin.com/kafka/benchmarking-apache-kafka-2-million-writes-second-three-cheap-machines) (LinkedIn Engineering, April 2014).
