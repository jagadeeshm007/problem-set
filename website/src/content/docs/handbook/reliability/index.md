---
title: "Reliability & on-call"
description: "SRE fundamentals, SLOs and error budgets, observability, on-call practice, incident management, blameless postmortems, failure playbooks and public incident case studies."
sidebar:
  order: 0
  label: Overview
---

Every system fails; reliable ones fail in small, understood, recoverable ways. This section covers how teams define reliability, see what their systems are doing, run on-call humanely, handle incidents, and learn from them, with playbooks for common failure situations.

## In this section

- **[SRE fundamentals: SLIs, SLOs, error budgets and toil](/problem-set/handbook/reliability/slos/)** — How site reliability engineering defines reliability: choosing SLIs users feel, setting SLOs, using error budgets to balance features and stability, burn-rate alerting, and reducing toil.
- **[Observability: metrics, logs, traces and OpenTelemetry](/problem-set/handbook/reliability/observability/)** — How to see inside running systems: the three signals (metrics, logs, traces), RED and USE methods, cardinality, structured logging, distributed tracing with OpenTelemetry, and dashboards that help during incidents.
- **[On-call that works: rotations, alerts, runbooks and handoffs](/problem-set/handbook/reliability/on-call/)** — How to run a sustainable on-call rotation: rotation design, alert hygiene, runbooks, escalation, handoffs, compensation and preventing burnout, plus what a good first week on call looks like.
- **[Incident management: roles, severities and communication](/problem-set/handbook/reliability/incidents/)** — How to run an incident: severity levels, incident commander and other roles, mitigation-first response, status communication, and closing the incident, based on Google SRE and PagerDuty practice.
- **[Blameless postmortems and RCAs that prevent repeats](/problem-set/handbook/reliability/postmortems/)** — How to write a blameless postmortem: timeline, impact, contributing factors instead of a single root cause, what went well, action items that actually prevent recurrence, and a ready-to-use template.
- **[Failure playbooks: what to do when things break](/problem-set/handbook/reliability/failure-playbooks/)** — Step-by-step playbooks for the most common production failure situations: bad deploy, dependency down or slow, overload and cascading failure, database problems, data corruption, thundering herds and region loss.
- **[Public incident case studies: what broke, why, and what changed](/problem-set/handbook/reliability/case-studies/)** — Seven well-documented public incidents — Knight Capital 2012, GitLab 2017, Cloudflare 2019 and 2025, Facebook 2021, CrowdStrike 2024, AWS us-east-1 2025 — summarised from official postmortems with the lessons each teaches.
