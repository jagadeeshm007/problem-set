---
title: "Scaling building blocks: load balancers, CDNs, caches, queues and rate limiters"
description: "The standard components used to scale systems — DNS and load balancing (L4 vs L7), CDNs and edge, caching tiers, queues and logs, rate limiting and autoscaling — what each solves and its failure modes."
lastReviewed: "2026-12-02"
sidebar:
  order: 2
  label: "Building blocks"
---

**TL;DR** — Most large systems are assembled from the same few building blocks. Know what each one solves, what it costs,
and how it fails.

## The blocks
| Block | Solves | Watch out for |
|---|---|---|
| **DNS** | Mapping names to endpoints; coarse geographic routing | Caching delays changes (TTLs); not a fast failover tool |
| **Load balancer, L4** (TCP/UDP) | Spreading connections; very high throughput | No awareness of HTTP paths or headers |
| **Load balancer, L7** (HTTP/gRPC) | Routing by path/header, TLS termination, retries, per-request balancing | More CPU; long-lived connections (gRPC/HTTP/2) need request-level balancing |
| **CDN / edge** | Serving static and cacheable content close to users; absorbing traffic spikes and attacks | Cache invalidation; personalised content isn't cacheable |
| **Application cache / distributed cache** | Cutting read latency and database load | Invalidation, stampedes, cache becoming a dependency ([caching](/problem-set/handbook/distributed/caching/)) |
| **Read replicas** | Scaling reads | Replication lag, read-your-writes |
| **Queue** (SQS, RabbitMQ) | Decoupling, smoothing bursts, async work | Backlog growth, poison messages, ordering |
| **Log** (Kafka, Kinesis) | Many consumers, replay, ordered streams | Partition hot spots, consumer lag, retention cost |
| **Object storage** | Cheap, durable storage of blobs | Latency; listing large prefixes; egress cost |
| **Rate limiter** | Protecting services and fairness between clients | Distributed counting accuracy, fail-open vs fail-closed |
| **Autoscaling** | Matching capacity to load | Scaling lag; scaling on the wrong signal; cold starts |

## Load-balancing algorithms
Round robin (simple, ignores load), least connections / least outstanding requests (adapts to slow backends),
**power of two random choices** (pick two random backends, use the less loaded: nearly as good as global knowledge, very
cheap), and consistent hashing (sticky routing for caches and stateful services). Always pair with **health checks** and
**outlier ejection**.

## Queues vs logs
Use a **queue** when each task should be done once by one worker (send this email). Use a **log** when many consumers need
the same events, replay matters, or order within a key matters (order events feeding billing, search and analytics).

## Interview questions
1. L4 vs L7 load balancing: when do you need L7?
2. Why can gRPC traffic end up unbalanced behind a simple load balancer?
3. Queue or log for processing uploaded images? For order events?

## Practice in this repo
- Rate limiter + middleware: [Go 5](/problem-set/problems/go/problem-5/); distributed rate limiter design: [system design 1](/problem-set/problems/system-design/problem-1/).
- Consistent hashing: [Go 12](/problem-set/problems/go/problem-12/). Consumers of a log: [Go 21](/problem-set/problems/go/problem-21/).
- Networking fundamentals: [DevOps 12](/problem-set/problems/devops/problem-12/).

## References
- Google *SRE Book*, chapters "Load Balancing at the Frontend" and "Load Balancing in the Datacenter" ([sre.google/books](https://sre.google/books/)).
- Mitzenmacher, *The Power of Two Choices in Randomized Load Balancing* (2001).
