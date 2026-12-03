---
title: "Failure playbooks: what to do when things break"
description: "Step-by-step playbooks for the most common production failure situations: bad deploy, dependency down or slow, overload and cascading failure, database problems, data corruption, thundering herds and region loss."
lastReviewed: "2026-12-03"
sidebar:
  order: 6
  label: "Failure playbooks"
---

**TL;DR** — Most incidents fall into a handful of patterns. For each, know the **first safe action** (usually reversible
and fast) and the signals that confirm it worked. Mitigate first; investigate after.

## 1. Bad deploy (the most common cause)
**Signals:** errors or latency rise shortly after a deploy, often in one version or canary.
**First action:** roll back (or turn off the feature flag). Don't debug forward under pressure.
**Then:** compare versions, check config changes too (many "deploys" are config). **Prevent:** canaries with automatic
rollback, smaller changes, config validated like code.

## 2. Dependency down or slow
**Signals:** timeouts and errors concentrated on calls to one dependency; threads/connections piling up.
**First action:** fail fast (timeouts, open the circuit breaker), serve degraded responses (cache, defaults, hide the
feature), stop retry storms. **Prevent:** [resilience patterns](/problem-set/handbook/distributed/resilience/), bulkheads per dependency.

## 3. Overload and cascading failure
**Signals:** latency rises everywhere, queues grow, autoscaling can't keep up, errors spread to healthy services.
**First action:** **shed load** (rate-limit, reject low-priority traffic), disable expensive features, block abusive
clients, add capacity if it helps quickly. **Watch for** metastable states where the system stays down after the trigger
is gone; you may need to cut traffic hard and bring it back gradually.

## 4. Database trouble
**Signals:** connection pool exhausted, slow queries, replication lag, disk full, lock contention.
**First action:** kill runaway queries, pause batch jobs, fail reads over to replicas, add an emergency index only if you
understand the lock it takes. **Check** whether a deploy introduced a new query. **Prevent:** query review, statement
timeouts, pool limits, capacity alerts well before disks fill.

## 5. Data corruption or loss
**Signals:** wrong data reported by users or reconciliation jobs; a bad migration or script.
**First action:** **stop the writer** that's corrupting data (disable the job/feature), preserve evidence (snapshots), and
assess scope before changing anything. Restore carefully (point-in-time recovery into a separate place, then repair).
**Prevent:** tested restores, guardrails on destructive scripts, reversible migrations. See GitLab 2017 in the
[case studies](/problem-set/handbook/reliability/case-studies/).

## 6. Thundering herd / cache stampede
**Signals:** a cache flush, restart or expiry followed by a database spike.
**First action:** throttle, coalesce requests, warm caches gradually. **Prevent:** TTL jitter, singleflight, leases
([caching](/problem-set/handbook/distributed/caching/)).

## 7. Losing a zone or region
**Signals:** a whole AZ/region unhealthy or unreachable; often other companies affected too.
**First action:** shift traffic away (if you've rehearsed it), freeze deploys, communicate. **Prevent:** multi-AZ by
default; [multi-region](/problem-set/handbook/scale/multi-region/) only with tested failover.

## 8. Certificates, DNS and expiring things
Expired TLS certificates, domains and credentials cause surprisingly many outages. **Prevent:** automate renewal and alert
weeks before expiry.

## Practice in this repo
- Goroutine leak, memory blowup, flaky race incidents: [judgment 4](/problem-set/problems/judgment/problem-4/), [5](/problem-set/problems/judgment/problem-5/), [6](/problem-set/problems/judgment/problem-6/).
- Kubernetes failure scenarios: [DevOps 5](/problem-set/problems/devops/problem-5/).
- Breakers, retries and fallbacks: [Go 11](/problem-set/problems/go/problem-11/).

## References
- Google *SRE Book*, "Addressing Cascading Failures" and "Handling Overload" ([sre.google/books](https://sre.google/books/)).
- Bronson et al., *Metastable Failures in Distributed Systems* (HotOS 2021).
