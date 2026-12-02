---
title: "Cost as an engineering concern"
description: "How engineers design for cost: unit economics, the big cost drivers in cloud systems (compute, storage, data transfer, managed services, LLM tokens), FinOps practices and cost-aware architecture decisions."
lastReviewed: "2026-12-02"
sidebar:
  order: 5
  label: "Cost"
---

**TL;DR** — At scale, cost is a design property like latency. Measure **cost per unit of value** (per request, per order,
per active user, per million tokens), know the big drivers, and make cost visible to the teams that create it.

## Unit economics
Total spend is hard to act on. **Cost per unit** (₹ per 1,000 requests, per order, per tenant) tells you whether growth is
healthy and where to optimise. Tag resources by team, service and tenant so costs can be attributed.

## The usual drivers
| Driver | Typical surprises | Levers |
|---|---|---|
| **Compute** | Idle capacity, oversized instances, always-on dev environments | Right-sizing, autoscaling, spot/preemptible for batch, committed-use discounts |
| **Storage** | Infinite retention, unused snapshots, hot storage for cold data | Lifecycle policies, tiering, compression, retention limits |
| **Data transfer** | Cross-AZ and cross-region traffic, internet egress | Keep chatty services co-located, compress, cache at the edge |
| **Managed services** | Per-request pricing at high volume, idle provisioned capacity | Compare with self-managed at steady load; reserved capacity |
| **Observability** | High-cardinality metrics, verbose logs | Sampling, log levels, retention tiers, drop unused metrics |
| **LLM tokens** | Long prompts, retries, large models for easy tasks | Caching (prompt and response), routing to smaller models, shorter contexts, batching |

## Cost-aware design habits
- Put a **cost estimate** in every design doc alongside latency and availability ([NFRs](/problem-set/handbook/docs/nfrs/)).
- Prefer architectures where cost scales with usage, and set **budgets and alerts**.
- Delete things: unused environments, old data, abandoned features. Deletion is the cheapest optimisation.
- Measure before optimising; the biggest line item is often not where you expect.

## FinOps
FinOps is the practice of bringing engineering, finance and product together around cloud spend: visibility
(attribution and dashboards), optimisation (rightsizing, commitments) and operation (budgets, accountability). Engineers'
part is making cost visible in their own services and treating cost regressions like performance regressions.

## Interview questions
1. Your cloud bill doubled while traffic grew 20%. How do you investigate?
2. How would you attribute LLM API spend to the teams that cause it?
3. When is a managed service more expensive than running it yourself?

## Practice in this repo
- Token budgets, routing and caching in an LLM gateway: [GenAI 12](/problem-set/problems/genai/problem-12/); self-hosting cost per million tokens: [GenAI 14](/problem-set/problems/genai/problem-14/).
- Design with cost in mind: [system design 5 (LLM platform)](/problem-set/problems/system-design/problem-5/).

## References
- [FinOps Foundation: FinOps framework](https://www.finops.org/framework/).
- AWS Well-Architected, [Cost Optimization pillar](https://docs.aws.amazon.com/wellarchitected/latest/cost-optimization-pillar/welcome.html).
