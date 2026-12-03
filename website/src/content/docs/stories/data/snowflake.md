---
title: "Snowflake (2012–2016): separating storage from compute in the data warehouse"
description: "How Snowflake rebuilt the data warehouse for the cloud by keeping data in object storage and running independent, elastic compute clusters on it, and why that architecture spread."
lastReviewed: "2026-12-02"
sidebar:
  order: 2016
  label: "Snowflake · 2012–16"
---

:::tip[At a glance]
**Snowflake** (founded 2012) · *The Snowflake Elastic Data Warehouse* (SIGMOD 2016, Dageville et al.)
:::

## The problem
Traditional data warehouses tied **storage and compute together** on the same machines (shared-nothing clusters). That
made them expensive and rigid in the cloud: to get more query power you had to add nodes and redistribute data; to store
more data you paid for compute you didn't need; and one team's heavy job slowed everyone else's dashboards.

## The key idea
Use the cloud's cheap, durable **object storage** as the single home for data, and run **independent compute clusters**
("virtual warehouses") that read from it. Each team or workload gets its own cluster, sized and started or stopped on
demand, all querying the same data. A separate cloud-services layer handles metadata, optimisation, transactions and
security.

```mermaid
flowchart TB
  CS["Cloud services: metadata, optimiser, transactions, security"]
  BI[BI team] --> WA["Warehouse A (XS)"]
  ETL[ETL jobs] --> WB["Warehouse B (XL)"]
  DS[Data science] --> WC["Warehouse C (M)"]
  CS --- WA & WB & WC
  WA & WB & WC --> ST[("Shared data in object storage<br/>columnar, compressed")]
```

## Trade-offs
- **Remote storage is slower than local disks**, so caching and columnar formats matter a lot.
- **Elasticity is billed:** easy to scale, easy to overspend; cost governance becomes a discipline.
- **A managed service:** less control and portability than running your own engine.

## What it changed
"Separate storage and compute" became the reference architecture for cloud analytics: BigQuery, Redshift's later designs,
Databricks' lakehouse, and open table formats (Iceberg, Delta, Hudi) that let several engines share data in object storage.

## Build a toy version
- Design the ingestion and query side of an analytics platform: [system design 4](/problem-set/problems/system-design/problem-4/).
- Idempotent writes of immutable files to object storage: [Go 21](/problem-set/problems/go/problem-21/).

## Sources
- Dageville et al., *The Snowflake Elastic Data Warehouse*, SIGMOD 2016 ([ACM DL](https://dl.acm.org/doi/10.1145/2882903.2903741)).
