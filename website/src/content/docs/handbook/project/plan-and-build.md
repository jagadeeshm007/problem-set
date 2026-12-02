---
title: "Step 3: plan milestones, build a walking skeleton, and test as you go"
description: "Estimating and slicing work into milestones, building a thin end-to-end walking skeleton first, choosing a test strategy, and keeping a project moving with small merged increments."
lastReviewed: "2026-12-02"
sidebar:
  order: 3
  label: "3. Plan & build"
---

**TL;DR** — Slice the project into milestones that each deliver something usable, build the thinnest end-to-end
version first (a **walking skeleton**), and merge small, tested increments every day. Risk goes down fastest when the
riskiest part is built first and everything is integrated early.

## Estimation, honestly
Estimates are guesses with error bars. Make them useful:
- Estimate in **ranges** ("2–4 weeks"), and state the assumptions.
- Break work down until each piece is a few days; unknowns get a **spike** (a time-boxed investigation) first.
- Re-estimate as you learn; report changes early.
- Prefer **appetite** for uncertain work: decide how much time it's worth and shape the scope to fit
  ([Shape Up](/problem-set/handbook/sdlc/delivery-models/)).

## Slicing into milestones
Slice **vertically** (each milestone works end to end and delivers value), not horizontally (all of the database, then
all of the API, then the UI). Order by **risk and value**: do the part most likely to kill the project first.

> *Capstone milestones:* M1 proxy with streaming → M2 auth + budgets → M3 rate limits, routing, fallback → M4 caching +
> PII redaction → M5 observability + SLOs → M6 ship it (Helm, CI, eval gate). M1 is the walking skeleton; M3 holds the
> riskiest design (distributed counters, failover without double-billing).

## The walking skeleton
A tiny implementation that touches every layer: a request flows from the client through the service to a dependency
and back, deployed through the real pipeline, with a health check and a log line. It's ugly and does almost nothing, but
it proves the architecture, the deployment path and the team's workflow on day 3 instead of week 8.

## Test strategy
| Level | What it checks | Speed | Typical share |
|---|---|---|---|
| Unit | One function/module in isolation | ms | Many |
| Integration | Real dependencies (DB in a container, Kafka, HTTP) | seconds | Some |
| Contract | Service-to-service API expectations | seconds | Where services meet |
| End-to-end | A user journey through the whole system | minutes | Few, critical paths |
| Non-functional | Load, chaos, security scans | varies | Targeted |

Choose the mix by where your bugs actually come from (see [engineering practices](/problem-set/handbook/practices/)).
Tests are part of the feature: "done" means merged *with* tests.

## Day-to-day flow
- Small PRs (under ~400 lines changed is a good guide), reviewed within a day.
- Trunk-based development with feature flags for unfinished work.
- CI on every PR; main is always releasable.
- A visible board of work in progress, with WIP limits.
- A short written update each week: done, next, risks, decisions needed.

## Interview questions
1. Your project is 40% over its estimate halfway through. What do you do?
2. What would the walking skeleton be for a payments service?
3. How do you decide what not to test?

## Practice in this repo
- Every problem here is a walking skeleton exercise: tests first, then make them pass.
- The [capstone](/problem-set/problems/capstone/) milestone table.
- Testing at several levels: [Go 24](/problem-set/problems/go/problem-24/) (real Postgres), [GenAI 17](/problem-set/problems/genai/problem-17/) (real HTTP server).

## References
- *Growing Object-Oriented Software, Guided by Tests* (Freeman & Pryce) — origin of the walking skeleton idea.
- *Software Estimation: Demystifying the Black Art* (Steve McConnell).
