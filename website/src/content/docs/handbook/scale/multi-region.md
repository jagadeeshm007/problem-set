---
title: "Multi-region design: availability, latency and data placement"
description: "When to go multi-region, active-passive vs active-active, data replication and conflict choices across regions, failover and its risks, data residency, and the costs involved."
lastReviewed: "2026-12-02"
sidebar:
  order: 4
  label: "Multi-region"
---

**TL;DR** — Multiple availability zones in one region handle most failures. Going **multi-region** is a big step in cost
and complexity, justified by strict availability targets, latency for a global user base, or data-residency laws. The hard
part is always the **data**.

## Why go multi-region
1. **Availability:** survive the loss of a whole region.
2. **Latency:** serve users from a nearby region (cross-continent round trips are 100+ ms).
3. **Data residency:** laws or contracts require some data to stay in a country or region.

## Patterns
| Pattern | How | Pros | Cons |
|---|---|---|---|
| **Backup & restore** | Backups copied to another region | Cheap | Hours of downtime; data loss since last backup |
| **Active–passive (warm standby)** | One region serves; another replicates and can take over | Simpler data model | Failover is risky and rarely tested; idle cost |
| **Active–active, partitioned** | Each user/tenant "lives" in one region; all regions serve their own users | Local writes, no conflicts | Routing, cross-region features, moving users between regions |
| **Active–active, shared data** | Any region accepts writes for any data | Best latency and availability | Conflicts (multi-leader) or cross-region consensus latency |

Partitioning users by home region (like [cells](/problem-set/handbook/architecture/serverless-and-cells/) at a geographic
level) is usually the best balance.

## Data choices
- **Asynchronous replication:** fast writes, possible data loss (non-zero RPO) on regional failure.
- **Synchronous / consensus across regions:** zero data loss, every write pays cross-region latency ([Spanner](/problem-set/stories/data/spanner/)).
- **Conflict resolution** for multi-leader: last-writer-wins (simple, loses data), CRDTs, or application-level merge.

Define **RPO** (how much data you can lose) and **RTO** (how long recovery may take) per data type; they decide the design.

## Failover
Automatic regional failover is dangerous: a false positive can cause a worse outage than the one it reacts to. Many teams
use automated detection with a **human decision** to fail over, rehearsed regularly with game days. An untested failover plan
is a hope, not a plan.

## Costs
Duplicate infrastructure, **cross-region data transfer** fees, more complex deploys (region by region), and engineering
time for every feature that touches global data. Make sure the availability or latency gain is worth it.

## Interview questions
1. Active–passive or active–active for a payments system? Defend your choice.
2. What's the difference between RPO and RTO, and how do they shape the design?
3. How would you handle a user who travels from India to the US?

## Practice in this repo
- Multi-region accuracy trade-offs in a rate limiter: [system design 1](/problem-set/problems/system-design/problem-1/).
- Consensus and its latency: [Go 23](/problem-set/problems/go/problem-23/).

## References
- AWS, [Disaster recovery options in the cloud](https://docs.aws.amazon.com/whitepapers/latest/disaster-recovery-workloads-on-aws/disaster-recovery-options-in-the-cloud.html) (backup/restore, pilot light, warm standby, active-active).
- *Designing Data-Intensive Applications*, chapter "Replication" (multi-leader and conflicts).
