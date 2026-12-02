---
title: "Scale"
description: "Capacity estimation, load balancing, caching, sharding and hot keys, queues and logs, CDNs, multi-region design and cost, with public examples from large companies."
sidebar:
  order: 0
  label: Overview
---

Scaling is mostly about finding the next bottleneck before it finds you. This section covers estimation, the standard building blocks, and how large companies have published their approaches.

## In this section

- **[Back-of-the-envelope capacity estimation](/problem-set/handbook/scale/estimation/)** — How to estimate traffic, storage, bandwidth and memory quickly and usefully: the numbers to remember, a step-by-step method, Little's law, worked examples and how estimates drive design decisions.
- **[Scaling building blocks: load balancers, CDNs, caches, queues and rate limiters](/problem-set/handbook/scale/building-blocks/)** — The standard components used to scale systems — DNS and load balancing (L4 vs L7), CDNs and edge, caching tiers, queues and logs, rate limiting and autoscaling — what each solves and its failure modes.
- **[Data at scale: choosing stores, scaling reads and writes, hot keys](/problem-set/handbook/scale/data-at-scale/)** — How to choose a data store, the order in which to scale a database (indexes, caching, replicas, partitioning), handling hot keys and large tenants, and lessons from public scaling stories.
- **[Multi-region design: availability, latency and data placement](/problem-set/handbook/scale/multi-region/)** — When to go multi-region, active-passive vs active-active, data replication and conflict choices across regions, failover and its risks, data residency, and the costs involved.
- **[Cost as an engineering concern](/problem-set/handbook/scale/cost/)** — How engineers design for cost: unit economics, the big cost drivers in cloud systems (compute, storage, data transfer, managed services, LLM tokens), FinOps practices and cost-aware architecture decisions.
