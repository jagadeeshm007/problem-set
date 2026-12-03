---
title: "Glossary of software engineering terms"
description: "Short definitions of the terms used across this handbook — from ADR and backpressure to SLO, saga and walking skeleton — each linked to the page that explains it."
lastReviewed: "2026-12-03"
sidebar:
  order: 4
  label: "Glossary"
---

| Term | Meaning |
|---|---|
| **ADR** | Architecture Decision Record: a short document capturing one decision, its context and consequences. [More](/problem-set/handbook/docs/adr/) |
| **Aggregate** | DDD: a cluster of objects changed together in one transaction, with one root enforcing invariants. [More](/problem-set/handbook/practices/ddd/) |
| **At-least-once** | Delivery that retries until acknowledged; duplicates possible. [More](/problem-set/handbook/distributed/delivery-and-idempotency/) |
| **Backpressure** | A slow consumer signalling producers to slow down instead of buffering forever. [More](/problem-set/handbook/distributed/resilience/) |
| **Blast radius** | How much of the system or how many users a failure affects. [More](/problem-set/handbook/architecture/serverless-and-cells/) |
| **Bounded context** | DDD: a boundary within which a model and its words have one meaning. [More](/problem-set/handbook/practices/ddd/) |
| **Burn rate** | How fast an error budget is being spent relative to plan. [More](/problem-set/handbook/reliability/slos/) |
| **CAP / PACELC** | Trade-offs between consistency, availability and latency in replicated systems. [More](/problem-set/handbook/distributed/consistency/) |
| **Canary release** | Sending a small share of traffic to a new version first. [More](/problem-set/handbook/sdlc/continuous-delivery/) |
| **Cell** | An independent copy of the whole stack serving a subset of customers. [More](/problem-set/handbook/architecture/serverless-and-cells/) |
| **Circuit breaker** | Stops calling a failing dependency for a while, then probes. [More](/problem-set/handbook/distributed/resilience/) |
| **Consensus** | Agreement among nodes on a value or log despite failures (Raft, Paxos). [More](/problem-set/handbook/distributed/consensus-and-time/) |
| **Consistent hashing** | Partitioning where adding a node moves only a small share of keys. [More](/problem-set/handbook/distributed/replication-partitioning/) |
| **CQRS** | Separate models for writes and reads. [More](/problem-set/handbook/architecture/event-driven/) |
| **DORA metrics** | Five delivery metrics for throughput and instability. [More](/problem-set/handbook/sdlc/measuring/) |
| **Error budget** | The allowed unreliability under an SLO (100% − SLO). [More](/problem-set/handbook/reliability/slos/) |
| **Event sourcing** | Storing events as the source of truth; state is derived by replay. [More](/problem-set/handbook/architecture/event-driven/) |
| **Fencing token** | An increasing number that lets storage reject writes from a stale lock holder. [More](/problem-set/handbook/distributed/consensus-and-time/) |
| **Feature flag** | A runtime switch that separates deploying code from releasing behaviour. [More](/problem-set/handbook/sdlc/continuous-delivery/) |
| **Golden path** | The supported, opinionated way to do a common task on a platform. [More](/problem-set/handbook/sdlc/platform-engineering/) |
| **Hot key** | A key receiving a disproportionate share of traffic. [More](/problem-set/handbook/scale/data-at-scale/) |
| **Idempotency** | Doing an operation twice has the same effect as once. [More](/problem-set/handbook/distributed/delivery-and-idempotency/) |
| **Incident commander** | The person coordinating an incident response (not debugging). [More](/problem-set/handbook/reliability/incidents/) |
| **Linearizability** | Strongest consistency: behaves like a single copy with real-time order. [More](/problem-set/handbook/distributed/consistency/) |
| **Little's law** | Items in a system = arrival rate × time in system. [More](/problem-set/handbook/scale/estimation/) |
| **LSM tree** | Write-optimised storage: log + memtable + sorted files + compaction. [Story](/problem-set/stories/data/bigtable/) |
| **NFR** | Non-functional requirement: how well the system must perform. [More](/problem-set/handbook/docs/nfrs/) |
| **Outbox pattern** | Writing an event in the same transaction as the state change, published later. [More](/problem-set/handbook/architecture/event-driven/) |
| **PRD** | Product requirements document: what and why. [More](/problem-set/handbook/docs/prd/) |
| **Prompt injection** | Instructions hidden in input that hijack an LLM. [More](/problem-set/handbook/security/llm-security/) |
| **Quorum** | The number of replicas that must respond for an operation to count. [More](/problem-set/handbook/distributed/replication-partitioning/) |
| **RPO / RTO** | Recovery point objective (data you may lose) / recovery time objective (downtime allowed). [More](/problem-set/handbook/scale/multi-region/) |
| **Runbook** | Step-by-step guide for handling a specific alert or failure. [More](/problem-set/handbook/reliability/on-call/) |
| **Saga** | A multi-service workflow of local transactions with compensating actions. [More](/problem-set/handbook/architecture/event-driven/) |
| **SLI / SLO / SLA** | Indicator, objective, agreement: how reliability is measured, targeted and contracted. [More](/problem-set/handbook/reliability/slos/) |
| **Strangler fig** | Replacing a legacy system incrementally behind a facade. [More](/problem-set/handbook/architecture/choosing-and-migrating/) |
| **STRIDE** | Threat categories: spoofing, tampering, repudiation, information disclosure, DoS, elevation of privilege. [More](/problem-set/handbook/security/threat-modeling/) |
| **Toil** | Manual, repetitive, automatable operational work. [More](/problem-set/handbook/reliability/slos/) |
| **Trunk-based development** | Everyone integrates into one main branch frequently. [More](/problem-set/handbook/sdlc/continuous-delivery/) |
| **Walking skeleton** | A thin end-to-end version of a system, deployed early. [More](/problem-set/handbook/project/plan-and-build/) |
