---
title: "Bigtable (Google, 2006): a sorted map the size of a data centre"
description: "How Google's Bigtable stored petabytes of structured data on thousands of servers with a simple sorted key-value model and an LSM-tree storage engine, and the databases it inspired."
lastReviewed: "2026-12-02"
sidebar:
  order: 2006
  label: "Bigtable · 2006"
---

:::tip[At a glance]
**Google** · *Bigtable: A Distributed Storage System for Structured Data* (OSDI 2006, Chang, Dean, Ghemawat et al.)
:::

## The problem
GFS stored files; many products needed **structured data with fast lookups**: web pages by URL and crawl time,
satellite imagery tiles, per-user data. Relational databases of the time couldn't scale to petabytes across thousands of
commodity machines, and every product had different size and latency needs.

## The key idea
Don't build a full relational database. Offer a **simple data model**: a sparse, distributed, persistent, sorted map
from `(row key, column, timestamp)` to bytes. Because rows are kept **sorted**, clients control locality through key
design (for example reversed domain names so pages from one site sit together). The paper describes it as giving clients
dynamic control over data layout and format, managing **petabytes of data across thousands of commodity servers** for
web indexing, Google Earth and Google Finance.

## How it works (simplified)
- The key space is split into contiguous ranges called **tablets**, each served by one tablet server; tablets split as they grow.
- Writes go to a commit log and an in-memory sorted buffer (memtable). When it fills, it's written out as an immutable
  sorted file (SSTable) in GFS. Background **compactions** merge SSTables.
- Reads merge the memtable and SSTables; per-SSTable **Bloom filters** skip files that can't contain the key.
- A lock service (Chubby) ensures one master and tracks live tablet servers.

```mermaid
flowchart LR
  W[Write] --> CL[Commit log] & MT[Memtable]
  MT -- flush --> S1[SSTable 1] & S2[SSTable 2]
  S1 & S2 -- compaction --> S3[Bigger SSTable]
  RD[Read] --> MT
  RD -. "Bloom filters skip most files" .-> S1 & S2 & S3
```

## Trade-offs they accepted
- **Single-row transactions only:** no multi-row ACID (later addressed by Spanner).
- **Key design is the user's job:** a bad row key creates hot spots.
- **Write-optimised storage:** fast appends, at the cost of compaction work and read amplification.

## What it changed
The write-ahead log + memtable + SSTable + compaction design, the **LSM tree**, became the standard storage engine for
write-heavy systems: HBase and Cassandra (directly inspired), LevelDB and RocksDB (from Google and Facebook engineers),
and the storage layers under CockroachDB, TiKV and many more. Wide-column "NoSQL" as a category starts here.

## Build a toy version
- WAL + memtable + SSTables + Bloom filters + compaction: [Go 22](/problem-set/problems/go/problem-22/).

## Sources
- [Bigtable: A Distributed Storage System for Structured Data](https://research.google/pubs/bigtable-a-distributed-storage-system-for-structured-data/) (OSDI 2006).
