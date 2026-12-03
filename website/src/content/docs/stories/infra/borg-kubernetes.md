---
title: "Borg → Kubernetes (Google, 2003–2014): a decade of cluster management, open-sourced"
description: "How Google's internal Borg cluster manager ran hundreds of thousands of jobs, what Google learned from Borg and Omega, and how those lessons became Kubernetes in 2014."
lastReviewed: "2026-12-02"
sidebar:
  order: 2014
  label: "Borg → Kubernetes · 2014"
---

:::tip[At a glance]
**Google** · *Large-scale cluster management at Google with Borg* (EuroSys 2015, Verma et al.) · *Borg, Omega, and
Kubernetes* (ACM Queue 2016, Burns, Grant, Oppenheimer, Brewer, Wilkes) · Kubernetes open-sourced in 2014
:::

## The problem
Running a service on a fixed set of dedicated machines wastes most of their capacity and makes failures manual work. Google
needed to run **hundreds of thousands of jobs** from thousands of applications across clusters of **up to tens of thousands
of machines** each, packing them tightly, restarting them when machines failed, and letting engineers stop thinking about
individual machines.

## The key idea (Borg)
Users **declare** what they want to run (the job, how many tasks, resources needed, priority), and the cluster manager
decides where it runs and keeps it running. Borg's paper highlights admission control, efficient **task packing**,
**over-commitment** of resources, machine sharing with process-level isolation, and treating failures as routine.
High-priority production work and lower-priority batch work share the same machines, which raises utilisation.

## From Borg to Kubernetes
Borg was internal and tied to Google's infrastructure. The *Borg, Omega, and Kubernetes* article describes the lessons
carried into an open-source successor, Kubernetes, which Google released in 2014:
- **Containers** as the unit of packaging and isolation, and **pods** to group tightly coupled containers.
- **Labels** instead of rigid job hierarchies, so services, rollouts and monitoring can select groups of pods flexibly.
- A **declarative API** with **controllers** that continuously reconcile actual state toward desired state.
- One IP address per pod, avoiding port-allocation headaches from Borg.

```mermaid
flowchart LR
  Y[Desired state, YAML] --> API[API server] <--> E[(etcd)]
  API --> CT[Controllers:<br/>observe → diff → act]
  API --> SC[Scheduler:<br/>place pods on nodes]
  CT -- reconcile --> API
  SC --> N[Nodes / kubelets]
```

## Trade-offs
- **Complexity:** a powerful general system with a steep learning curve and many moving parts.
- **Eventual convergence:** reconciliation is robust but not instantaneous; you reason in terms of desired state.
- **The platform becomes critical infrastructure** that needs its own team, upgrades and security work.

## What it changed
Kubernetes became the standard way to run containers across clouds and data centres, created the CNCF ecosystem
(Prometheus, Envoy, Helm, Argo, and many more), and made "declarative desired state + reconciliation loops" a general
pattern for infrastructure (GitOps, operators, Crossplane).

## Build a toy version
- A reconcile loop with finalizers and drift correction: [DevOps 11](/problem-set/problems/devops/problem-11/).
- Pods, probes and rollouts: [DevOps 4](/problem-set/problems/devops/problem-4/), [DevOps 5](/problem-set/problems/devops/problem-5/).

## Sources
- Verma et al., [Large-scale cluster management at Google with Borg](https://research.google/pubs/large-scale-cluster-management-at-google-with-borg/) (EuroSys 2015).
- Burns et al., [Borg, Omega, and Kubernetes](https://research.google/pubs/borg-omega-and-kubernetes/) (ACM Queue, 2016).
- [The history of Kubernetes & the community behind it](https://kubernetes.io/blog/2018/07/20/the-history-of-kubernetes-the-community-behind-it/) (Kubernetes blog, 2018).
