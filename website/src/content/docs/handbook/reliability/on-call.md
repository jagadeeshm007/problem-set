---
title: "On-call that works: rotations, alerts, runbooks and handoffs"
description: "How to run a sustainable on-call rotation: rotation design, alert hygiene, runbooks, escalation, handoffs, compensation and preventing burnout, plus what a good first week on call looks like."
lastReviewed: "2026-12-03"
sidebar:
  order: 3
  label: "On-call"
---

**TL;DR** — On-call should be **rare, actionable and supported**. Every page must mean users are (or will soon be) hurt
and that a human can do something about it. Measure the pager load, fix the causes of pages, and never let one person
carry it alone.

## Rotation design
- At least **6–8 people** per rotation so each person is on call about one week in six or eight.
- **Primary and secondary** (backup) on call; clear escalation to a team lead or incident commander.
- **Follow-the-sun** across time zones where possible, so nobody is paged at night regularly.
- Explicit **handoff** at shift change: open incidents, ongoing risks, recent deploys, silenced alerts.
- Fair compensation and time off after a rough night, decided by policy, not goodwill.

## Alert hygiene
Every alert should pass these tests:
1. **Is it urgent?** If it can wait until morning, make it a ticket, not a page.
2. **Is it actionable?** The person paged can do something specific.
3. **Is it about users?** Prefer symptom-based alerts ([SLO burn rates](/problem-set/handbook/reliability/slos/)) over cause-based ones (CPU 80%).
4. **Does it link to a runbook and dashboard?**
Review pages weekly: delete or fix any alert that fired without needing action. A noisy pager trains people to ignore it.

## Runbooks
A runbook is a short page per alert: what it means, how to confirm impact, the first safe mitigations (roll back, disable
a flag, scale up, fail over), how to escalate, and links. Write them for someone woken at 3am who has never seen this
service. Automate a runbook step once it's been done by hand a few times.

## When you're paged
1. **Acknowledge** quickly so the escalation stops and others know someone's on it.
2. **Assess impact:** who is affected, how badly, is it growing?
3. **Mitigate first, diagnose later:** roll back the last deploy, turn off the flag, shed load. Restoring service beats finding the root cause.
4. **Communicate** early: declare an incident if it's user-facing ([incident management](/problem-set/handbook/reliability/incidents/)).
5. **Write down** what you did and when, as you go.

## Your first week on call
Shadow a shift, read the runbooks for the top alerts, check you have access to every dashboard and tool (before you need
it), and know who to call. Asking for help early is the professional move, not a weakness.

## Interview questions
1. How do you reduce alert fatigue in a team getting 30 pages a week?
2. Walk me through the first 10 minutes after you're paged for elevated errors.
3. What makes a runbook useful?

## Practice in this repo
- Debug incident drills with RCAs: [judgment 4–6](/problem-set/problems/judgment/problem-4/).
- Kubernetes failure triage: [DevOps 5](/problem-set/problems/devops/problem-5/); Linux triage: [DevOps 1](/problem-set/problems/devops/problem-1/).

## References
- Google *SRE Workbook*, chapter "On-Call" ([sre.google](https://sre.google/workbook/on-call/)).
- [PagerDuty Incident Response guide](https://response.pagerduty.com/) — open-source on-call and incident documentation.
