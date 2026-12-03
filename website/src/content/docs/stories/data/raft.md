---
title: "Raft (Stanford, 2014): consensus designed to be understood"
description: "Why Diego Ongaro and John Ousterhout designed Raft as an understandable alternative to Paxos, how leader election and log replication work, and why it now runs under etcd, Kafka and many databases."
lastReviewed: "2026-12-02"
sidebar:
  order: 2014
  label: "Raft · 2014"
---

:::tip[At a glance]
**Stanford** · *In Search of an Understandable Consensus Algorithm* (USENIX ATC 2014, Diego Ongaro & John Ousterhout) · Best Paper award
:::

## The problem
Consensus (getting a group of machines to agree on a sequence of values despite failures) underpins every reliable
replicated system. The standard answer, **Paxos**, was famously hard to understand and harder to turn into a complete
system; real implementations diverged from the paper in undocumented ways. If engineers can't understand the algorithm,
they can't build or debug it correctly.

## The key idea
Make **understandability** the primary design goal. Raft separates consensus into three relatively independent
sub-problems, **leader election**, **log replication** and **safety**, and reduces the number of states to consider (a
strong leader handles all client requests). The paper includes a user study showing **students learned Raft more easily
than Paxos**, while Raft is equivalent to Paxos in fault tolerance and performance.

## How it works (simplified)
```mermaid
stateDiagram-v2
  [*] --> Follower
  Follower --> Candidate: election timeout, no heartbeat
  Candidate --> Candidate: split vote, new term
  Candidate --> Leader: votes from a majority
  Candidate --> Follower: sees a higher term or a leader
  Leader --> Follower: sees a higher term
```
- **Terms** act as logical clocks; any node seeing a higher term steps down.
- A voter only votes for a candidate whose log is **at least as up to date** as its own, so a leader always holds every committed entry.
- A 5-node cluster keeps working with 2 nodes failed (it needs a majority of 3).

## Trade-offs
- **A single leader** is a throughput bottleneck and a latency hop for distant clients.
- **Majority quorums** mean writes wait for the slowest node of the fastest majority.
- Production needs extras the core paper only sketches: snapshots, membership changes, pre-vote.

## What it changed
Raft spread fast because people could implement it: **etcd** (under every Kubernetes cluster), Consul, CockroachDB, TiKV,
and Kafka's KRaft controller all use Raft. Its paper and visualisation at raft.github.io are how most engineers now learn
consensus.

## Build a toy version
- Leader election + log replication with a deterministic network simulator and safety checks: [Go 23](/problem-set/problems/go/problem-23/).

## Sources
- Ongaro & Ousterhout, [In Search of an Understandable Consensus Algorithm](https://www.usenix.org/conference/atc14/technical-sessions/presentation/ongaro) (ATC 2014).
- [raft.github.io](https://raft.github.io/) — the paper, an interactive visualisation and implementations.
