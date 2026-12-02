---
title: "Worked example: building an LLM gateway from idea to production"
description: "One project walked through every SDLC stage: problem framing, PRD, design decisions with ADRs, milestones, walking skeleton, testing, rollout, SLOs and the retrospective, using the capstone LLM gateway."
lastReviewed: "2026-12-02"
sidebar:
  order: 5
  label: "Worked example: LLM gateway"
---

This page follows one realistic project through the whole life cycle. It's the repo's [capstone](/problem-set/problems/capstone/),
so you can build it yourself. Each stage links to the handbook page that explains it.

## 1. Frame ([framing and PRD](/problem-set/handbook/project/framing-and-prd/))
**Problem:** many teams call LLM providers directly; spend is invisible, keys leak, outages cascade, no budgets.
**Users:** product engineers, team leads, platform team, security, finance.
**Success:** 90% of LLM traffic via the gateway within a quarter; added p95 latency < 20 ms; 100% of spend attributed.
**Non-goals (v1):** fine-tuning, prompt-management UI, multi-region active-active.

## 2. Design ([design and decisions](/problem-set/handbook/project/design-and-decisions/))
```text
clients ──HTTP/SSE──▶ gateway (Go) ──▶ providers (hosted APIs, self-hosted models)
                         │ auth · budgets · rate limits · routing · fallback · cache · PII redaction
                         ├──▶ Redis     (counters, cache)
                         ├──▶ Postgres  (keys, teams, usage ledger)
                         └──▶ OpenTelemetry → metrics, logs, traces
```
**ADRs written:**
1. *OpenAI-compatible API surface* — clients migrate by changing a base URL. Consequence: we follow another company's schema.
2. *Redis + Lua for rate limits and budget reservations* — fast and shared; fail-open for paid tiers if Redis is down.
3. *Reserve tokens up front, reconcile at stream end* — budgets can't be overspent by concurrent streams; refunds happen
   asynchronously.
4. *Postgres usage ledger, idempotent per request id* — retries and stream disconnects can't double-bill.

## 3. Plan and build ([plan and build](/problem-set/handbook/project/plan-and-build/))
Walking skeleton (week 1): one provider, `/v1/chat/completions` pass-through with streaming, deployed via the real
pipeline with a health check. Then the milestones M2–M6, riskiest first (M3: distributed counters and failover).
Tests per milestone: unit tests for the budget math, integration tests with Redis/Postgres containers, a chaos test that
kills a provider mid-stream and checks nobody is billed twice.

## 4. Release and operate ([release and operate](/problem-set/handbook/project/release-and-operate/))
- **SLOs:** 99.5% availability of the gateway itself; added latency p95 < 20 ms; burn-rate alerts on both.
- **Rollout:** the platform team's own traffic → one product team → everyone, behind a per-team flag.
- **Runbooks:** provider outage (automatic fallback, how to force a route), Redis down (fail-open behaviour), budget disputes.

## 5. Learn
After a month: what share of traffic moved? Did any team hit a budget unexpectedly? Did fallback trigger, and did it
work? Which alerts were noise? Each answer becomes a backlog item, a runbook update, or a new ADR.

## What makes this a good portfolio project
Every layer can be questioned in an interview: streaming and back-pressure, idempotent billing, distributed rate
limiting, failure handling, observability, rollout. Build it, write the ADRs, and write about it
([writing in public](/problem-set/problems/capstone/writing/)).
