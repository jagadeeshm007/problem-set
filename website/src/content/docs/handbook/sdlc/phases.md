---
title: "The SDLC: phases, feedback loops and what's changed"
description: "The software development life cycle explained as it's practised today: the phases from discovery to operation, why modern teams run them as short loops, and what each phase produces."
lastReviewed: "2026-12-02"
sidebar:
  order: 1
  label: "Phases & feedback loops"
---

**TL;DR** — The software development life cycle (SDLC) is the path from "we should build something" to software running
in production, and back again with what you learned. The phases haven't changed much in 50 years. What changed is that
modern teams run them as **many small, fast loops** instead of one long pass, because feedback from real use is the most
valuable input there is.

## The phases

```text
  discover ─▶ define ─▶ design ─▶ build ─▶ test ─▶ release ─▶ operate ─▶ learn
      ▲                                                                   │
      └────────────────────────── feedback ───────────────────────────────┘
```

| Phase | Question it answers | Typical outputs |
|---|---|---|
| **Discover** | What problem is worth solving, for whom? | Problem statement, user research, success metrics |
| **Define** | What exactly will we build, and what won't we? | PRD / requirements, acceptance criteria, non-goals |
| **Design** | How will it work? What are the risks? | Design doc, ADRs, API contracts, data model |
| **Build** | Make it real | Code, tests, reviews, small merged increments |
| **Test** | Does it work, and keep working? | Automated tests at several levels, test environments |
| **Release** | How does it reach users safely? | CI/CD pipeline, feature flags, canary/progressive rollout |
| **Operate** | Is it healthy in production? | Dashboards, SLOs, alerts, runbooks, on-call |
| **Learn** | Did it solve the problem? What next? | Metrics review, postmortems, roadmap changes |

## Then vs now

| | Classic (plan-driven) | Modern (iterative + continuous) |
|---|---|---|
| Batch size | Large: months of work released together | Small: changes released daily or more often |
| Feedback | At the end | Continuous: tests, reviews, canaries, metrics, users |
| Risk | Concentrated in a "big bang" release | Spread across many small, reversible releases |
| Requirements | Fixed up front | Refined as you learn |
| Who operates | A separate ops team | The team that built it ("you build it, you run it") |
| Docs | Heavy, written once | Lighter, living: design docs, ADRs, runbooks |

The modern version wins when requirements are uncertain and change is cheap to deploy, which describes most software
today. Plan-driven approaches still make sense where change is expensive or regulated: hardware, medical devices,
avionics, some banking systems. See [delivery models](/problem-set/handbook/sdlc/delivery-models/).

## Non-functional work belongs in every phase
Security, reliability, performance, privacy and cost are not phases at the end. They're requirements in *define*,
decisions in *design*, tests in *build/test*, gates in *release* and SLOs in *operate*. Teams that bolt them on
at the end pay for it in incidents. This is the idea behind "shift left" (catch problems earlier) and
"shift right" (keep verifying in production).

## Where AI fits
AI assistants and agents now touch every phase: drafting requirements and designs, writing code and tests,
reviewing PRs, summarising incidents. The phases stay the same; the bottleneck moves from typing code to
**specifying intent and verifying results**. See [SDLC with AI](/problem-set/handbook/sdlc/sdlc-with-ai/).

## Interview questions
1. Walk me through how a feature goes from idea to production at your company. Where are the bottlenecks?
2. Why do small batches reduce risk?
3. Where should security and performance be addressed in the life cycle?

## Practice in this repo
- Walk all phases on one project: [A project, end to end](/problem-set/handbook/project/) and the [capstone](/problem-set/problems/capstone/).
- Release and operate: [DevOps 4](/problem-set/problems/devops/problem-4/), [DevOps 8](/problem-set/problems/devops/problem-8/), [DevOps 13](/problem-set/problems/devops/problem-13/).

## References
- *Accelerate* (Forsgren, Humble, Kim, 2018) — the research linking delivery practices to organisational performance.
- *Continuous Delivery* (Humble & Farley, 2010) and [continuousdelivery.com](https://continuousdelivery.com/).
