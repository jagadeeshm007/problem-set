---
title: "Site Reliability Engineering and error budgets (Google, published 2016)"
description: "How Google's SRE practice reframed reliability as an engineering budget: SLOs, error budgets that let teams balance features and stability, and why 100% reliability is the wrong target."
lastReviewed: "2026-12-02"
sidebar:
  order: 2016.5
  label: "SRE & error budgets · 2016"
---

:::tip[At a glance]
**Google** · *Site Reliability Engineering* (O'Reilly; free online at sre.google) · chapter *Embracing Risk*
:::

## The problem
Development teams want to ship features quickly; operations teams want nothing to change, because change causes outages.
Each side argues from opinion, and reliability targets drift toward "as high as possible", which is enormously expensive
and slows everything down. Users usually can't tell the difference between 99.99% and 99.999% anyway, because their own
networks and devices are less reliable than that.

## The key idea
Treat unreliability as a **budget**. Agree on a **service level objective (SLO)** with the product side, for example
99.9% of requests succeed over 30 days. The remaining 0.1% is the **error budget**. While budget remains, the team
releases freely; if it's spent, releases slow down or stop and the team works on reliability. The conflict between
"ship" and "stabilise" becomes a shared, data-driven decision.

The chapter's arithmetic makes this concrete: **99.99% availability allows about 52.56 minutes of downtime a year**, and
with a 99.999% SLO, an incident that fails 0.0002% of requests spends **20%** of the budget.

## Trade-offs
- **Picking the right SLI is hard:** measure what users experience (successful requests, latency), not CPU.
- **Budgets need teeth and trust:** without agreement to slow down when they're spent, they're just dashboards.
- **Not everything needs high reliability:** internal tools and batch jobs can have looser SLOs, and that's a feature.

## What it changed
SLOs, error budgets, **burn-rate alerting**, blameless postmortems and "toil" became industry vocabulary. Many companies
created SRE teams; others adopted the practices inside product teams. The *SRE Book* and *SRE Workbook* remain free online.

## Build a toy version
- SLO math and multi-window burn-rate alerts with Prometheus: [DevOps 13](/problem-set/problems/devops/problem-13/).
- Read more in [reliability and on-call](/problem-set/handbook/reliability/).

## Sources
- Google, [Site Reliability Engineering — Embracing Risk](https://sre.google/sre-book/embracing-risk/) and the [SRE books](https://sre.google/books/).
