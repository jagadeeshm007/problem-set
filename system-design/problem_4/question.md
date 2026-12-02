# Design 4 — Analytics Event Ingestion & Query Store (1M events/s)

**Hard · 45 min** (then 15 min of follow-ups with Claude)

## Why it matters
The classic data-platform design: Kafka → object storage (Parquet) → a columnar store (ClickHouse) for interactive
queries. Data and platform interviews grill every choice in it; be able to design it from scratch and defend each one.

## Prompt
Design an analytics platform: SDKs send product events; dashboards query counts, funnels and percentiles over the last 90 days, interactively; raw data retained 2 years for reprocessing.

**Scale & constraints**: 1M events/s peak, ~1 KB each · 5k tenants (one has 30% of volume) · dashboard queries p95 < 2 s over 90 days · late events up to 72 h

## Must address
- kafka
- partition
- columnar / clickhouse / parquet
- idempot / exactly-once / exactly once / dedup
- late / watermark
- tenant
- rollup / materialized view / pre-aggregat
- retention / ttl / tiered
- backpressure / consumer lag / lag

## Follow-ups the interviewer will ask
1. Kafka partitioning key: tenant, user, or random? Consequences for ordering and hot partitions.
2. How do you make the S3/GCS writer idempotent across consumer restarts and rebalances?
3. ClickHouse table design: ORDER BY key, partitioning, materialized views for rollups.
4. A huge tenant's queries slow everyone down. Isolation options?
5. How do you reprocess 2 years of raw data after a bug in enrichment?

## Hints
<details><summary>Hint 1</summary>

Bytes first: 1M × 1 KB = 1 GB/s ≈ 86 TB/day raw; compression ratio drives cost.
</details>

<details><summary>Hint 2</summary>

Deterministic file names from (topic, partition, start offset) make object writes idempotent.
</details>

<details><summary>Hint 3</summary>

Lambda vs kappa: the raw log in object storage is the replay source.
</details>

## How to practise
1. Set a 45-minute timer. Write `src/DESIGN.md` (it starts as the template). Talk out loud as you write.
2. `make test P=4`: the structure lint (sections, numbers, a diagram, trade-offs, the topics above).
3. Ask Claude **"review design 4"** for the real grading, then **"mock interview design 4"** for the follow-ups.
