---
title: "Observability: metrics, logs, traces and OpenTelemetry"
description: "How to see inside running systems: the three signals (metrics, logs, traces), RED and USE methods, cardinality, structured logging, distributed tracing with OpenTelemetry, and dashboards that help during incidents."
lastReviewed: "2026-12-03"
sidebar:
  order: 2
  label: "Observability"
---

**TL;DR** — Monitoring tells you *that* something is wrong; observability lets you ask *why* without shipping new code.
Emit **metrics** for trends and alerts, **structured logs** for details, and **traces** to follow a request across services,
connected by shared IDs. OpenTelemetry is the vendor-neutral standard for producing all three.

## The signals
| Signal | Best for | Watch out for |
|---|---|---|
| **Metrics** (counters, gauges, histograms) | Dashboards, alerting, trends, SLOs | **Cardinality**: a label per user ID explodes storage |
| **Logs** (structured JSON events) | The details of one event or error | Volume and cost; PII leaking into logs |
| **Traces** (spans with parent/child links) | Following one request across services; finding where time goes | Sampling strategy; context propagation |
| **Profiles** (continuous profiling) | Which code burns CPU/memory in production | Overhead; tooling maturity |

Connect them: put the **trace ID** in every log line, and use exemplars to jump from a latency histogram to a trace.

## What to measure
- **RED** for services: **R**ate (requests/s), **E**rrors, **D**uration (latency histograms).
- **USE** for resources: **U**tilisation, **S**aturation (queues, waiting), **E**rrors.
- **Golden signals** (Google SRE): latency, traffic, errors, saturation.
- Business signals: orders/minute, payments succeeded. Often the earliest sign something's wrong.

## Tracing and context propagation
A trace is a tree of **spans**. When service A calls B, it passes the trace context in a header (the W3C `traceparent`:
version, trace ID, parent span ID, flags), and B creates child spans. Without propagation through every hop (including
queues and async jobs), traces break into pieces.

## OpenTelemetry
OpenTelemetry (a CNCF project) provides APIs, SDKs and a **Collector** to produce and route metrics, logs and traces to any
backend (Prometheus, Grafana stack, Jaeger, commercial vendors). Instrument once, choose or change backends later.

## Dashboards that help at 3am
One overview per service: SLO status, RED metrics, saturation, dependencies' health, recent deploys marked on the graphs.
Link alerts directly to the relevant dashboard and runbook.

## Interview questions
1. A request is slow, but every service's p50 looks fine. How do you find the problem?
2. Why are high-cardinality metric labels dangerous?
3. How does a trace ID get from the frontend to a Kafka consumer?

## Practice in this repo
- Structured logging, request IDs and probes: [Go 16](/problem-set/problems/go/problem-16/).
- W3C traceparent propagation in gRPC interceptors: [Go 25](/problem-set/problems/go/problem-25/).
- Prometheus metrics and histograms by hand: [DevOps 13](/problem-set/problems/devops/problem-13/).

## References
- [OpenTelemetry documentation](https://opentelemetry.io/docs/).
- Charity Majors, Liz Fong-Jones, George Miranda, *Observability Engineering* (O'Reilly, 2022).
- [W3C Trace Context](https://www.w3.org/TR/trace-context/).
