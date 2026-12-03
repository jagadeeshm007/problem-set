---
title: "Serverless and cell-based architectures"
description: "When serverless functions and managed services are the right call and when they get expensive, and how cell-based architecture limits the blast radius of failures at very large scale."
lastReviewed: "2026-12-02"
sidebar:
  order: 4
  label: "Serverless & cells"
---

## Serverless
**Serverless** means you deploy functions or containers and use managed services (queues, databases, storage) while the
provider handles servers, scaling and patching. You pay per invocation or per use.

| Good fit | Poor fit |
|---|---|
| Spiky or unpredictable traffic, long idle periods | High, steady throughput (often cheaper on reserved capacity) |
| Event glue: "when a file lands, process it" | Latency-critical paths sensitive to cold starts |
| Small teams that shouldn't run infrastructure | Long-running or stateful processes, heavy in-memory caching |
| Prototypes and internal tools | Workloads moving lots of data between many small functions |

Watch for: cold starts, execution time and payload limits, per-request pricing at scale, vendor lock-in, and
**orchestration overhead** when many tiny functions pass data around (the lesson behind several teams consolidating
serverless pipelines into larger services). Local testing and observability need deliberate effort.

## Cell-based architecture
At very large scale, the biggest risk is a single failure (a bad deploy, a poison request, a hot customer) taking down
**everyone**. **Cell-based architecture** partitions the system into many independent, identical **cells**, each a complete
copy of the stack (services, data stores, queues) serving a subset of customers. A thin **routing layer** maps each
customer or request to its cell.

```mermaid
flowchart LR
  R{{"Router (by tenant)"}} --> C1["Cell 1: full stack<br/>customers A–F"]
  R --> C2["Cell 2: full stack<br/>customers G–M"]
  R --> C3["Cell 3: full stack<br/>customers N–Z"]
  C2:::bad
  classDef bad stroke:#c96442,stroke-width:3px
```

AWS describes this as applying the fault-isolation concepts it uses for Availability Zones to a workload's own
architecture. Benefits: **limited blast radius**, deploys rolled out cell by cell, predictable scaling (add cells, each with
known, tested capacity), and noisy tenants contained. Costs: a routing layer that must be extremely reliable, duplicated
infrastructure, harder cross-cell features (global search, analytics, tenant migration between cells), and more operational
tooling.

Use cells when an outage of the whole service is unacceptable and you're already at a scale where one deployment is too big
to fail safely. For most systems, good AZ redundancy and progressive rollouts are enough.

## Interview questions
1. Your Lambda-based pipeline costs more than a fleet of containers would. How do you decide whether to move?
2. What is blast radius, and name three techniques to reduce it.
3. How would you move a large customer from one cell to another without downtime?

## Practice in this repo
- Multi-tenant isolation and noisy neighbours: [system design 7](/problem-set/problems/system-design/problem-7/), [system design 5](/problem-set/problems/system-design/problem-5/).
- Progressive rollout mechanics: [DevOps 4](/problem-set/problems/devops/problem-4/).

## Sources
- AWS Well-Architected, [Reducing the Scope of Impact with Cell-Based Architecture](https://docs.aws.amazon.com/wellarchitected/latest/reducing-scope-of-impact-with-cell-based-architecture/reducing-scope-of-impact-with-cell-based-architecture.html) (2023).
