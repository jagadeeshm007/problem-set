---
title: "Git (Linus Torvalds, 2005): version control built in a hurry for the Linux kernel"
description: "How the Linux kernel lost free access to BitKeeper in 2005 and Linus Torvalds built Git around speed, simple design, cheap branching and full distribution, and how it became the foundation of modern collaboration."
lastReviewed: "2026-12-02"
sidebar:
  order: 2005
  label: "Git · 2005"
---

:::tip[At a glance]
**Linus Torvalds and the Linux kernel community** · April 2005 · *Pro Git*, "A Short History of Git"
:::

## The problem
From 2002 the Linux kernel used **BitKeeper**, a proprietary distributed version-control system offered free to the
project. In 2005 that free arrangement ended. The kernel, one of the largest collaborative software projects in the world,
needed a replacement immediately, and the existing open-source tools (centralised systems like CVS and Subversion) couldn't
handle its scale or its highly distributed workflow.

## The key idea
Build a tool around what the kernel actually needed. *Pro Git* lists the goals: **speed**, **simple design**, strong support
for **non-linear development** (thousands of parallel branches), **fully distributed**, and able to handle large projects
efficiently.

The core is a simple data model: a **content-addressed object store**. Files are *blobs*, directories are *trees*,
snapshots are *commits*, each named by the hash of its content. A branch is just a pointer to a commit, so branching and
merging are cheap, and every clone is a complete repository with full history.

```text
commit c3 ─parent─▶ commit c2 ─parent─▶ commit c1
   │ tree                │ tree
   ▼                     ▼
 blobs (file contents, addressed by hash: identical content stored once)
 main ──▶ c3          feature ──▶ c5 (another chain sharing c2)
```

## Trade-offs
- **A famously difficult interface:** the model is simple, the commands are not.
- **Large binary files and huge monorepos** need extra tooling (Git LFS, partial clone, sparse checkout).
- **History is mutable locally** (rebase, amend), which is powerful and easy to misuse on shared branches.

## What it changed
Cheap branching enabled pull requests, code review workflows, trunk-based development and CI on every change. GitHub
(2008) built a social platform on top of Git, and Git became the near-universal version-control system for open source and
industry, as well as the foundation of GitOps.

## Build a toy version
- Content addressing and hashing: the WAL checksums in [Go 22](/problem-set/problems/go/problem-22/) use the same "integrity by hash" idea.
- Use Git like a pro: the attempt/reset workflow in this repo ([how it works](/problem-set/start-here/)).

## Sources
- [Pro Git: A Short History of Git](https://git-scm.com/book/en/v2/Getting-Started-A-Short-History-of-Git).
