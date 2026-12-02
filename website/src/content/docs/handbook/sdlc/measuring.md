---
title: "Measuring delivery: the five DORA metrics, SPACE and developer experience"
description: "How to measure software delivery without gaming it: DORA's five metrics (throughput and instability), the SPACE framework, developer experience, and common metric anti-patterns."
lastReviewed: "2026-12-02"
sidebar:
  order: 4
  label: "Measuring: DORA, SPACE"
---

**TL;DR** — Measure **outcomes of the delivery system**, not individual activity. DORA's metrics tell you how fast and
how safely changes flow to production; SPACE and developer-experience surveys tell you why. Never turn these numbers into
targets for individuals.

## DORA's software delivery metrics
[DORA](https://dora.dev/guides/dora-metrics-four-keys/) (DevOps Research and Assessment) now names **five** metrics,
grouped into throughput and instability (guide last updated January 2026):

| Group | Metric | Definition (DORA) |
|---|---|---|
| Throughput | **Change lead time** | Time for a change to go from committed to version control to deployed in production |
| Throughput | **Deployment frequency** | Number of deployments over a period, or time between deployments |
| Throughput | **Failed deployment recovery time** | Time to recover from a deployment that fails and needs immediate intervention |
| Instability | **Change fail rate** | Ratio of deployments that need immediate intervention after deploying |
| Instability | **Deployment rework rate** | Ratio of deployments that are unplanned, made because of an incident in production |

Two changes from the older "four keys": *time to restore service* became **failed deployment recovery time**, and
**deployment rework rate** was added. DORA's long-running finding is that **speed and stability are not trade-offs**:
high performers do well on both.

## SPACE: productivity has more than one dimension
The SPACE framework (Forsgren, Storey and others, ACM Queue, 2021) argues no single number captures developer
productivity. Its five dimensions: **S**atisfaction and well-being, **P**erformance, **A**ctivity, **C**ommunication and
collaboration, **E**fficiency and flow. Use metrics from at least three dimensions, and mix system data with surveys.

## Developer experience (DevEx)
DevEx research focuses on what developers *experience* while working. Common framings (for example from DX) group it into
**feedback loops** (how fast you learn if something works), **cognitive load** (how much you must hold in your head) and
**flow state** (uninterrupted, focused time). Slow builds, flaky tests, unclear ownership and constant interruptions show up
here long before they show up in DORA numbers.

## Anti-patterns
- **Goodhart's law:** when a measure becomes a target, it stops being a good measure. Targeting deployment frequency
  produces meaningless deploys; targeting lines of code or PR counts rewards noise.
- **Measuring individuals** with team metrics: it destroys trust and collaboration.
- **Measuring activity instead of outcomes:** commits, story points and hours say little about value delivered.
- **Averages without distributions:** a mean lead time hides the changes stuck for weeks. Look at percentiles.

## Getting started
1. Measure the five DORA metrics for one service from your CI/CD and incident data.
2. Run a short quarterly developer survey (satisfaction, biggest friction).
3. Pick **one** bottleneck, fix it, and watch whether the numbers move.

## Interview questions
1. How would you measure whether a platform investment made teams faster?
2. Why is "lines of code per engineer" a bad metric?
3. Your change fail rate went up after adopting AI coding tools. What do you look at?

## References
- [DORA metrics guide](https://dora.dev/guides/dora-metrics-four-keys/) and the yearly [DORA research reports](https://dora.dev/research/).
- *The SPACE of Developer Productivity* (ACM Queue, 2021) — [Microsoft Research page](https://www.microsoft.com/en-us/research/publication/the-space-of-developer-productivity-theres-more-to-it-than-you-think/).
- *Accelerate* (Forsgren, Humble, Kim) — the research foundation of the DORA metrics.
