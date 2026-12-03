---
title: "Incident management: roles, severities and communication"
description: "How to run an incident: severity levels, incident commander and other roles, mitigation-first response, status communication, and closing the incident, based on Google SRE and PagerDuty practice."
lastReviewed: "2026-12-03"
sidebar:
  order: 4
  label: "Incident management"
---

**TL;DR** — An incident is a coordination problem as much as a technical one. Declare early, give one person the job of
**coordinating** (not fixing), mitigate before root-causing, and communicate on a schedule.

## Severity levels
Severities tell everyone how much to drop. A common scale (adapted from PagerDuty's public guide):

| Severity | Meaning | Response |
|---|---|---|
| **SEV-1** | Critical: core product down or data at risk for many customers | All hands, incident commander, executive and public comms |
| **SEV-2** | Critical system issue affecting many customers | Incident commander, frequent updates |
| **SEV-3** | Stability or minor customer-impacting issue | On-call handles, may escalate |
| **SEV-4/5** | Minor or cosmetic, no impact on using the product | Normal ticket |

PagerDuty treats anything above SEV-3 as a major incident and advises: **if unsure, pick the higher severity**. Downgrading
later is cheap; under-reacting is expensive.

## Roles
The Google SRE book describes roles borrowed from emergency services' Incident Command System; PagerDuty's guide uses a
similar set:
- **Incident commander (IC):** owns the overall state and decisions; delegates; does **not** debug.
- **Operations lead / subject-matter experts:** the only people changing the system.
- **Communications lead / liaisons:** internal and customer updates on a fixed cadence.
- **Scribe / planning:** keeps the timeline, tracks follow-ups and handoffs.
In a small incident one person may hold several roles; the point is that someone is explicitly coordinating.

## The response loop at a glance
```mermaid
flowchart LR
  D[Declare + set severity] --> S[Stabilise / mitigate]
  S --> C[Communicate on a cadence]
  C --> X[Diagnose]
  X --> R[Resolve + monitor]
  R --> P[Postmortem]
  C -. "next update" .-> C
```

## The response loop
1. **Declare** the incident, set severity, open a channel and a timeline document.
2. **Stabilise:** stop the bleeding with the safest reversible action (rollback, flag off, failover, shed load).
3. **Communicate** what's known, what's being done, and when the next update is, even if "no news".
4. **Diagnose** once impact is contained; avoid changing many things at once.
5. **Resolve** and monitor; confirm with metrics, not hope.
6. **Hand over** cleanly if it runs long; nobody should run an incident for 12 hours straight.
7. **Close** with a [postmortem](/problem-set/handbook/reliability/postmortems/) for anything SEV-2 or above.

## Communication template
*"[SEV-2] Elevated checkout errors since 14:05 UTC. ~8% of payments failing in India. Cause under investigation; we've rolled
back the 13:50 deploy and are monitoring. Next update 14:45 UTC or sooner."*

## Interview questions
1. You're the IC and two engineers disagree on the fix while errors climb. What do you do?
2. Why shouldn't the incident commander debug?
3. What goes in the first customer-facing update?

## Practice in this repo
- Incident write-ups for the [debug drills](/problem-set/problems/judgment/problem-4/) (`RCA.md`).
- Read the [public incident case studies](/problem-set/handbook/reliability/case-studies/).

## Sources
- Google, [Managing Incidents](https://sre.google/sre-book/managing-incidents/) (*Site Reliability Engineering*, chapter 14).
- PagerDuty, [Severity levels](https://docs.pagerduty.com/ops-guides/incident-response-guide/severity-levels) and [Different roles](https://docs.pagerduty.com/ops-guides/incident-response-guide/different-roles).
