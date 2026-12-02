---
title: "Chubby and ZooKeeper (2006–2010): a small service that keeps big systems agreeing"
description: "Why Google built the Chubby lock service and Yahoo! built ZooKeeper: leader election, configuration and coordination as a shared service backed by consensus."
lastReviewed: "2026-12-02"
sidebar:
  order: 2006.5
  label: "Chubby & ZooKeeper · 2006–10"
---

:::tip[At a glance]
**Google** · *The Chubby lock service for loosely-coupled distributed systems* (OSDI 2006, Mike Burrows) ·
**Yahoo!** · *ZooKeeper: Wait-free coordination for Internet-scale systems* (USENIX ATC 2010, Hunt, Konar, Junqueira, Reed)
:::

## The problem
Distributed systems constantly need to **agree** on small things: who is the master, which servers are alive, what the
current configuration is. Consensus algorithms like Paxos solve this but are notoriously hard to implement correctly,
and every team implementing its own would produce subtle, different bugs. GFS and Bigtable both needed a single master
elected reliably.

## The key idea
Implement consensus **once**, in a small, highly available service, and expose it through a familiar interface. Chubby
offers something like a small distributed file system with **advisory locks**: whoever holds the lock on a file is the
master, and the file's contents can hold configuration. Its design explicitly values **availability and reliability
over performance**. The paper reports instances serving a few tens of thousands of clients concurrently.

ZooKeeper, built at Yahoo! and later an Apache project, took the same need open source: a replicated, hierarchical
namespace of small data nodes with watches, used to build leader election, locks, group membership and configuration
in the Hadoop ecosystem (and, for many years, Kafka).

## Trade-offs
- **Small data only:** these are coordination services, not databases.
- **A critical dependency:** if the coordination service is down, many systems can't elect leaders or change config.
- **Coarse-grained locks:** held for minutes or hours, not per request.

## What it changed
"Use a coordination service" became the standard answer for leader election and config. **etcd** (built on Raft) plays
this role under every Kubernetes cluster today, and Kafka eventually replaced ZooKeeper with its own Raft-based
controller (KRaft).

## Build a toy version
- Consensus underneath: [Go 23 (Raft)](/problem-set/problems/go/problem-23/).
- Controllers that react to state changes, like Kubernetes on etcd: [DevOps 11](/problem-set/problems/devops/problem-11/).

## Sources
- [The Chubby lock service](https://research.google/pubs/the-chubby-lock-service-for-loosely-coupled-distributed-systems/) (OSDI 2006).
- [ZooKeeper: Wait-free coordination for Internet-scale systems](https://www.usenix.org/conference/usenix-atc-10/zookeeper-wait-free-coordination-internet-scale-systems) (USENIX ATC 2010).
