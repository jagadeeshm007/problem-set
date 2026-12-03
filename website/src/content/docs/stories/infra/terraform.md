---
title: "Terraform (HashiCorp, 2014): infrastructure as code across every provider"
description: "How HashiCorp's Terraform popularised declarative infrastructure as code across many cloud providers with plans, a dependency graph and state, and the trade-offs that came with it."
lastReviewed: "2026-12-02"
sidebar:
  order: 2014.5
  label: "Terraform · 2014"
---

:::tip[At a glance]
**HashiCorp (Mitchell Hashimoto)** · *Terraform* announcement, July 28, 2014
:::

## The problem
Infrastructure was created by clicking in consoles or with one-off scripts. Nobody could see the whole setup, review a
change before it happened, or reproduce an environment reliably. Cloud-specific tools existed, but real systems spanned
several providers (a cloud, a DNS/CDN provider, a PaaS, monitoring).

## The key idea
Describe the **complete infrastructure as code** in a declarative configuration, across multiple providers, and let the
tool work out how to get there. The announcement highlighted three things:
- **Execution plans:** `terraform plan` shows exactly what will be created, changed or destroyed before anything happens.
- **A resource graph:** dependencies are inferred, so independent resources are created in parallel.
- **Many providers in one config:** the announcement's examples combined AWS, CloudFlare and Heroku.

```mermaid
flowchart LR
  C["*.tf (desired state)"] --> P{{terraform plan}}
  S[(State file)] --> P
  R[Real infrastructure] --> P
  P -- "diff: + create, ~ change, − destroy" --> A{{terraform apply}}
  A --> R
  A --> S
```

It was HashiCorp's fifth tool, after Vagrant, Packer, Serf and Consul.

## Trade-offs
- **State is precious and sensitive:** the state file maps code to real resources and often contains secrets. It needs
  remote storage, locking and access control.
- **Drift:** changes made outside Terraform make plans surprising.
- **HCL is not a full programming language:** great for readability, awkward for complex logic (hence modules, `for`
  expressions and, elsewhere, tools like Pulumi and CDKs).
- **Licensing:** HashiCorp changed Terraform's licence in 2023, and the community forked the last open-source version as **OpenTofu**.

## What it changed
Infrastructure became reviewable, versioned and testable: pull requests for networks and IAM policies, modules shared like
libraries, and `terraform plan` output as a deployment safety check. "Infrastructure as code" moved from a practice of a
few teams to an expectation.

## Build a toy version
- A tested Terraform module for cloud IAM, with native `terraform test`: [DevOps 9](/problem-set/problems/devops/problem-9/).
- Evaluating IAM policies yourself: [DevOps 14](/problem-set/problems/devops/problem-14/).

## Sources
- Mitchell Hashimoto, [Terraform announcement](https://www.hashicorp.com/en/blog/terraform-announcement) (July 28, 2014).
- [OpenTofu](https://opentofu.org/) — the open-source fork.
