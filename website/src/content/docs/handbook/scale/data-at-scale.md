---
title: "Data at scale: choosing stores, scaling reads and writes, hot keys"
description: "How to choose a data store, the order in which to scale a database (indexes, caching, replicas, partitioning), handling hot keys and large tenants, and lessons from public scaling stories."
lastReviewed: "2026-12-02"
sidebar:
  order: 3
  label: "Data at scale"
---

**TL;DR** — Choose the data store from your **access patterns and consistency needs**, scale it in the cheapest order
(query fixes → caching → replicas → partitioning), and expect **hot keys**, not total volume, to be what breaks first.

## Choosing a store
| Need | Typical choice |
|---|---|
| Transactions, constraints, flexible queries | Relational (Postgres, MySQL) — the default |
| Global strong consistency at large scale | Distributed SQL (Spanner, CockroachDB, YugabyteDB) |
| Very high write throughput, simple key access | Wide-column (Cassandra, ScyllaDB), key-value (DynamoDB) |
| Low-latency lookups, counters, ephemeral data | In-memory (Redis) |
| Analytics over billions of rows | Columnar (ClickHouse, BigQuery, Snowflake) |
| Full-text search | Search engines (OpenSearch/Elasticsearch) |
| Similarity search on embeddings | Vector indexes (pgvector, dedicated vector stores) |
| Large files and blobs | Object storage (S3-compatible) |

Most products need a relational database plus one or two specialised stores fed from it. Every additional store is another
consistency boundary and on-call surface.

## Scaling a database, cheapest first
1. **Fix queries:** indexes that match the queries, `EXPLAIN` the slow ones, remove N+1 patterns, keyset pagination.
2. **Connection pooling** (pgbouncer, pool limits): databases often die from connections before CPU.
3. **Caching** for hot reads.
4. **Read replicas** for read-heavy workloads (mind replica lag).
5. **Vertical scaling:** bigger machines go surprisingly far and keep everything simple.
6. **Partitioning by tenant, user or time** (native table partitioning first; sharding across servers last).
7. **Move workloads out:** analytics to a columnar store, search to a search engine, queues to a queue.

## Hot keys and noisy tenants
Uniform load is a myth: one celebrity, one viral post, one enterprise customer can generate a large share of traffic. Options:
request coalescing ([Discord](/problem-set/stories/data/discord/) put coalescing services in front of the database), dedicated
cache replicas for hot keys, splitting a hot key into sub-keys, per-tenant rate limits, and isolating the largest tenants
(dedicated partitions or [cells](/problem-set/handbook/architecture/serverless-and-cells/)).

## What public scaling stories teach
- **Model around queries** and bound partition sizes ([Discord](/problem-set/stories/data/discord/)).
- **Caches become part of availability**, and stampedes are the failure mode ([Memcache at Facebook](/problem-set/stories/data/memcached/)).
- **Logs decouple producers from many consumers** ([Kafka](/problem-set/stories/data/kafka/)).
- **Separate storage from compute** for analytics ([Snowflake](/problem-set/stories/data/snowflake/)).
- **Prefer a well-modularised single database for as long as it works** ([Shopify's modular monolith](/problem-set/handbook/architecture/monolith-vs-microservices/)).

## Interview questions
1. Your Postgres primary is at 90% CPU. What do you check and try, in order?
2. One tenant generates 30% of traffic. How do you protect the others?
3. When would you add a second database technology, and what does it cost?

## Practice in this repo
- Indexes checked with `EXPLAIN`, isolation, keyset pagination: [Go 24](/problem-set/problems/go/problem-24/).
- Design an analytics store: [system design 4](/problem-set/problems/system-design/problem-4/); a multi-tenant RAG platform: [system design 7](/problem-set/problems/system-design/problem-7/).
- Storage engine internals: [Go 22](/problem-set/problems/go/problem-22/).

## References
- *Designing Data-Intensive Applications* (Kleppmann) — the whole book, really.
- Use The Index, Luke (Markus Winand), [use-the-index-luke.com](https://use-the-index-luke.com/) — SQL indexing explained.
