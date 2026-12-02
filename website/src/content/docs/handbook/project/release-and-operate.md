---
title: "Step 4: release safely, operate it, and learn"
description: "Launching a project without drama: launch checklists, progressive rollout, SLOs and dashboards from day one, on-call readiness, and closing the loop with metrics and retrospectives."
lastReviewed: "2026-12-02"
sidebar:
  order: 4
  label: "4. Release & operate"
---

**TL;DR** — A launch is a controlled experiment, not a celebration. Roll out progressively behind flags, watch the
metrics you defined in the PRD, have a rollback ready, and make sure the people on call can operate what you built.
Then measure whether you actually solved the problem.

## Before launch: a readiness checklist
- [ ] **SLOs defined** and dashboards show them (latency, errors, saturation).
- [ ] **Alerts** on symptoms users feel, routed to an on-call rotation that knows the system.
- [ ] **Runbooks** for the top failure modes: dependency down, bad deploy, overload.
- [ ] **Rollback** tested: flag off, previous version redeploy, data migration reversible.
- [ ] **Capacity** tested with load at expected peak plus headroom.
- [ ] **Security and privacy** review done: authz, secrets, PII handling, threat model.
- [ ] **Dependencies** know you're coming (rate limits, quotas, downstream teams).
- [ ] **Support and comms** ready: docs, internal announcement, who to contact.

## Progressive rollout
Internal users → 1% → 10% → 50% → 100%, with a hold at each step long enough to see real traffic patterns. Automate
the comparison where you can (canary analysis on error rate and latency). Define the **abort criteria before** you start:
"if p99 latency rises above X or errors above Y, roll back without discussion."

## Operating it
"You build it, you run it": the team that built the system carries the pager for it, at least at first. That feedback
loop is what makes the next design better. Expect a burst of small fixes in the first weeks; schedule time for them.
See [reliability and on-call](/problem-set/handbook/reliability/).

## Closing the loop
1. **Measure the success metrics** from the PRD against the baseline after a few weeks.
2. **Retrospective**: what went well, what didn't, what we'll change. Blameless, written, with owners for actions.
3. **Update docs**: mark the design doc as implemented, record new ADRs, refresh runbooks.
4. **Decide what's next**: iterate, expand, or stop. Stopping a project that didn't work is a good outcome too.

## Trade-offs
| Choice | Faster | Safer |
|---|---|---|
| Big-bang launch vs progressive | Big bang | Progressive |
| Manual vs automated canary analysis | Manual (to start) | Automated |
| New team on call vs builders on call | New team | Builders, at least initially |

## Interview questions
1. What would you check before launching a new service to all users?
2. Your launch doubled the error rate for 5% of users. Walk me through the next 30 minutes.
3. How do you know a project succeeded a month after launch?

## Practice in this repo
- SLOs and burn-rate alerts: [DevOps 13](/problem-set/problems/devops/problem-13/).
- Rollouts and probes: [DevOps 4](/problem-set/problems/devops/problem-4/).
- Incident debugging: [judgment 4–6](/problem-set/problems/judgment/problem-4/).

## References
- Google's *SRE Book*, chapter "Reliable Product Launches at Scale" ([sre.google/books](https://sre.google/books/)).
- *Release It!* by Michael Nygard (2nd ed.) — stability patterns and production-readiness.
