# Design: Distributed Rate Limiter for a Multi-Region API Gateway

<!-- 45-minute interview pace: ~5 min per section 1–4, 10 for 5, 15 for 6, the rest briefly.
     Write it like you'd talk: decisions + reasons + numbers. HTML comments don't count toward word limits. -->

## 1. Requirements
<!-- Functional (3–5 core features, explicitly OUT of scope too). Non-functional: latency targets (p99), availability,
     consistency needs, durability, scale, cost, compliance. Ask/assume clarifying answers and write them down. -->

## 2. Capacity estimates
<!-- DAU → QPS (avg and peak), read:write ratio, storage per day/year, bandwidth, memory for hot set/cache.
     Show the arithmetic, round aggressively. Say which number drives the design. -->

## 3. API
<!-- The main endpoints/RPCs/events with request/response shapes, idempotency keys, pagination, auth. -->

## 4. Data model
<!-- Entities, keys, indexes, partitioning/sharding key, and WHICH store each lives in and why. -->

## 5. High-level design
<!-- Components and the request path(s). A diagram in a ``` block (mermaid or ASCII). Walk the main flows. -->

## 6. Deep dives
<!-- 2–3 hardest parts in depth: the algorithm, the consistency story, the hot path. This is where seniors are separated. -->

## 7. Scaling & bottlenecks
<!-- What breaks first at 10× and 100×? Sharding, caching, async, hot keys, fan-out. -->

## 8. Failure modes & reliability
<!-- Bullets: what fails → impact → mitigation (timeouts, retries + jitter, idempotency, replication, backpressure, DR, RPO/RTO). -->

## 9. Trade-offs & alternatives
<!-- Bullets: "Chose X over Y because …; cost: …". At least 3. -->

## 10. Observability & operations
<!-- SLIs/SLOs, key metrics and alerts, dashboards, rollout/migration plan, runbooks, cost. -->
