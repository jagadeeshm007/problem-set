---
title: "Non-functional requirements: a checklist with numbers"
description: "A practical checklist of non-functional requirements (performance, availability, scalability, durability, security, privacy, operability, cost, accessibility) and how to make each one measurable."
lastReviewed: "2026-12-02"
sidebar:
  order: 4
  label: "Non-functional requirements"
---

**TL;DR** — Functional requirements say what the system does; non-functional requirements (NFRs, or "quality
attributes") say **how well**. They drive most architecture decisions, and they're only useful with numbers.

## The checklist

| Attribute | Question | Make it measurable, e.g. |
|---|---|---|
| **Latency** | How fast must it respond? | p50 < 50 ms, p99 < 300 ms at peak load |
| **Throughput** | How much load? | 5,000 requests/s sustained, 15,000 peak |
| **Availability** | How often may it fail? | 99.9% of requests successful over 30 days (≈ 43 min of budget) |
| **Durability** | Can data be lost? | Zero loss of acknowledged writes; RPO 0, RTO 15 min |
| **Consistency** | Can readers see stale data? | Read-your-writes for the author; others within 5 s |
| **Scalability** | How will it grow? | 10× users within 2 years without redesign |
| **Security** | Who can do what? Threats? | Authn via SSO; authz per tenant; OWASP ASVS level 2 |
| **Privacy & compliance** | What data, which laws? | PII encrypted at rest; deletion within 30 days; DPDP/GDPR |
| **Operability** | Can on-call run it? | Dashboards + runbooks for top 5 failures; deploy in < 15 min |
| **Observability** | Can we see inside it? | RED metrics per endpoint, traces on 100% of errors |
| **Cost** | What may it cost? | < ₹0.05 per request at expected volume |
| **Maintainability** | Can others change it safely? | New engineer ships a change in week 1; tests < 10 min |
| **Accessibility** | Can everyone use it? | WCAG 2.2 AA for user-facing UI |
| **Portability / lock-in** | Can we move it? | No proprietary APIs in the core domain |

## Turning NFRs into design
NFRs conflict, which is exactly why they matter: strong consistency costs latency and availability during partitions;
high durability costs write latency; low cost competes with headroom. Rank them for *this* system. A payments ledger
ranks durability and consistency first; a social feed ranks latency and availability first.

## Turning NFRs into tests and operations
- Latency and throughput → load tests in CI or before release.
- Availability → SLOs, error budgets and alerts ([reliability](/problem-set/handbook/reliability/)).
- Durability → backup *restore* drills, not just backups.
- Security → threat model, automated scans, review checklist.

## Acceptance criteria
Write them as **Given / When / Then** so they translate directly into tests:
*Given 10,000 concurrent streams, when one provider returns 503s for 60 seconds, then 99% of new requests succeed via
the fallback provider and no request is billed twice.*

## See also
- [Capacity estimation](/problem-set/handbook/scale/) for the numbers behind throughput and storage.
- Every [system design problem](/problem-set/problems/system-design/) starts with these questions.
