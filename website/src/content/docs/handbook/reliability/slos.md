---
title: "SRE fundamentals: SLIs, SLOs, error budgets and toil"
description: "How site reliability engineering defines reliability: choosing SLIs users feel, setting SLOs, using error budgets to balance features and stability, burn-rate alerting, and reducing toil."
lastReviewed: "2026-12-03"
sidebar:
  order: 1
  label: "SLIs, SLOs, error budgets"
---

**TL;DR** — Reliability is a feature with a target, not "as high as possible". Measure what users experience (**SLIs**),
agree a target (**SLO**), and spend the gap (**error budget**) on shipping. Alert on the budget burning, not on every
blip.

## The vocabulary
| Term | Meaning | Example |
|---|---|---|
| **SLI** (indicator) | A measurement of user experience, usually good events ÷ valid events | Share of checkout requests that succeed in < 300 ms |
| **SLO** (objective) | The target for an SLI over a window | 99.9% over a rolling 30 days |
| **Error budget** | 100% − SLO: how much unreliability is allowed | 0.1% ≈ 43 minutes of full outage per 30 days |
| **SLA** (agreement) | A contract with consequences (credits) if missed | Usually looser than the internal SLO |

## Choosing good SLIs
- **Availability:** successful requests ÷ total valid requests (exclude client errors you can't fix).
- **Latency:** requests faster than a threshold ÷ total (use percentiles, never averages).
- **Freshness / correctness** for pipelines: data processed within N minutes; records matching validation.
Measure as close to the user as practical (load balancer or client), and per critical user journey.

## Error budgets in practice
The [SRE story](/problem-set/stories/infra/sre-error-budgets/) explains the idea: while budget remains, ship; when it's
spent, slow down and invest in reliability. Write the policy down **before** you need it (what happens at 50%, 100%
burned) and agree it with product leadership.

## Alerting on burn rate
A burn rate of 1 spends the budget exactly over the window; 14.4 spends a 30-day budget in about 2 days. Page on **fast
burns** measured over two windows (for example 1 hour and 5 minutes, both above 14.4×) so alerts fire quickly and clear
quickly; open tickets for **slow burns** (for example 6 hours above 1×). This replaces dozens of threshold alerts with a
few that mean "users are being hurt".

## Toil
Toil is manual, repetitive, automatable operational work that scales with traffic (restarting things, rotating
certificates by hand, copy-paste deploys). Track it, cap it (Google's guidance is to keep it below about half of an SRE's
time), and automate the worst of it.

## Interview questions
1. Define an SLO for a payments API. How do you measure it?
2. Why alert on burn rate instead of error rate > 1%?
3. Your service burned its whole error budget in a week. What happens next?

## Practice in this repo
- SLO math, multi-window burn-rate alerts and a Prometheus histogram: [DevOps 13](/problem-set/problems/devops/problem-13/).

## References
- Google, [Site Reliability Engineering](https://sre.google/sre-book/table-of-contents/) and [The Site Reliability Workbook](https://sre.google/workbook/table-of-contents/) (free online), especially "Implementing SLOs" and "Alerting on SLOs".
- Alex Hidalgo, *Implementing Service Level Objectives* (O'Reilly, 2020).
