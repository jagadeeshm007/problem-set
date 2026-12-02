---
title: "Chaos Monkey and chaos engineering (Netflix, 2010s): break it on purpose"
description: "Why Netflix started deliberately killing production instances with Chaos Monkey after moving to the cloud, and how that grew into the discipline of chaos engineering."
lastReviewed: "2026-12-02"
sidebar:
  order: 2011.5
  label: "Chaos engineering · 2011"
---

:::tip[At a glance]
**Netflix** · Chaos Monkey and the "Simian Army", described on the Netflix Tech Blog in 2011 · later the *Principles of Chaos Engineering*
:::

## The problem
When Netflix moved from its own data centres to AWS, individual virtual machines became **ephemeral**: they could
disappear at any time. Services were supposed to tolerate that, but the only way to know was to see it happen, and real
failures tended to arrive at the worst time, at peak traffic, in combinations nobody had tested.

## The key idea
**Cause the failures yourself, in production, during working hours, on purpose.** Chaos Monkey randomly terminated instances
in production. If a service couldn't survive losing an instance, the team found out on a Tuesday afternoon with engineers at
their desks, not at 3am during a holiday. Netflix extended the idea into a "Simian Army" of tools for other failure types,
up to simulating the loss of a whole AWS region.

Over time the practice was formalised as **chaos engineering**: form a hypothesis about steady-state behaviour, introduce a
realistic fault (instance loss, latency, dependency failure), compare against a control, and keep the blast radius small.

## Trade-offs
- **Real risk:** experiments can cause real customer impact; start small, have a stop button, and run during staffed hours.
- **Needs maturity first:** observability, automated recovery and on-call must exist, or chaos just causes outages.
- **Culture:** it works when finding weaknesses is rewarded, not blamed.

## What it changed
"Design for failure" stopped being a slogan and became something teams test. Fault injection is now built into service
meshes, cloud providers offer managed fault-injection services, and game days are a common practice.

## Build a toy version
- Inject faults into a test harness: the drop/partition/crash network in [Go 23 (Raft)](/problem-set/problems/go/problem-23/).
- Make a client survive dependency failure: retries, breakers and fallbacks in [Go 11](/problem-set/problems/go/problem-11/) and [Go 25](/problem-set/problems/go/problem-25/).

## Sources
- [Principles of Chaos Engineering](https://principlesofchaos.org/).
- Netflix Technology Blog, *The Netflix Simian Army* (2011) on [netflixtechblog.com](https://netflixtechblog.com/).
