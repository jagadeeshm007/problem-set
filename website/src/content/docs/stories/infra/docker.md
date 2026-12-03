---
title: "Docker (dotCloud, 2013): \"it works on my machine\" becomes \"ship the machine\""
description: "How Docker, born inside the dotCloud platform-as-a-service company and shown at PyCon 2013, made Linux containers easy to build, share and run, and started the container era."
lastReviewed: "2026-12-02"
sidebar:
  order: 2013
  label: "Docker · 2013"
---

:::tip[At a glance]
**dotCloud (Solomon Hykes)** · first shown publicly at PyCon in March 2013 and open-sourced the same month
:::

## The problem
Software that worked on a developer's laptop broke on the test server and again in production, because the operating
system, libraries and configuration differed. Virtual machines solved isolation but were heavy and slow to start.
Linux already had the building blocks for lightweight isolation, **namespaces** (what a process can see) and **cgroups**
(what it can use), but using them directly was hard. dotCloud, a platform-as-a-service company, had built internal tooling
to run customers' applications in containers.

## The key idea
Make containers **easy and portable**. Package an application with everything it needs into an **image**, built from a
simple, reproducible recipe (the **Dockerfile**), stored in layers so shared parts are reused, and pushed to and pulled from a
**registry**. Any machine with Docker can run the same image the same way.

```mermaid
flowchart LR
  D[Dockerfile] -- docker build --> I["Image (layers)"]
  I -- docker push --> R[(Registry)]
  R -- docker pull / run --> C1[Container on a laptop]
  R -- docker pull / run --> C2[Container in CI]
  R -- docker pull / run --> C3[Container in production]
```

Early versions used LXC underneath; in 2014 Docker introduced its own Go library (libcontainer) to talk to the kernel directly.

## Trade-offs
- **Shared kernel:** containers isolate less strongly than VMs, which matters for multi-tenant security.
- **Image hygiene becomes your job:** bloated images, outdated base layers and leaked secrets in layers are common mistakes.
- **Packaging, not orchestration:** running many containers across machines needed another layer, which became Kubernetes.

## What it changed
Docker made the container the standard unit of software delivery. Its image format and runtime were later standardised
in the **Open Container Initiative (OCI)**, so today's images run on containerd, CRI-O, Podman and every major cloud.
CI pipelines, local development environments and microservices all assume containers now.

## Build a toy version
- Write a production Dockerfile (multi-stage, distroless, non-root, PID 1 and signals): [DevOps 3](/problem-set/problems/devops/problem-3/).

## Sources
- [Docker (software) — Wikipedia](https://en.wikipedia.org/wiki/Docker_(software)), which cites dotCloud's PyCon 2013 talk and the March 2013 open-source release.
- [Open Container Initiative](https://opencontainers.org/) — the image and runtime specifications.
