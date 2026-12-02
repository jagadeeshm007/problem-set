---
title: "SWE, SDE, SRE, platform, data and AI engineers: who does what"
description: "What the common software engineering roles actually do day to day, how SWE and SDE differ (mostly they don't), and which skills each role is hired for."
lastReviewed: "2026-12-02"
sidebar:
  order: 1
  label: "Roles: SWE, SDE, SRE, AI…"
---

**TL;DR** — "SWE" and "SDE" are two names for the same job: designing, building and owning software. The specialised
roles (SRE, platform, data, ML/AI engineer) share that core and add a focus area. Pick a focus by the *problems you enjoy*,
not the title, and keep the shared core strong: titles change, fundamentals don't.

## The shared core
Whatever the title, a professional software engineer is expected to:

- turn a fuzzy goal into working, tested, maintainable software;
- understand the system around their code (data stores, networks, deployment, observability);
- make and explain trade-offs (speed vs safety, build vs buy, simple vs flexible);
- own what they ship in production, including fixing it when it breaks;
- communicate in writing: design docs, code reviews, incident notes.

## The roles

| Role | Primary focus | Typical work | Hired for |
|---|---|---|---|
| **Software Engineer (SWE)** / **Software Development Engineer (SDE)** | Building product and backend systems | Features, APIs, data models, services, tests, reviews | Coding fluency, design sense, ownership |
| **Site Reliability Engineer (SRE)** | Reliability of running systems, using software to do operations | SLOs, automation, capacity, incident response, toil reduction | Systems + Linux + networking, debugging under pressure |
| **Platform / infrastructure engineer** | The internal platform other engineers build on | CI/CD, Kubernetes, golden paths, IaC, developer tooling | Making many teams faster and safer at once |
| **DevOps engineer** (title varies a lot) | Delivery pipelines and environments | Pipelines, cloud infra, release automation | Automation and cloud depth; often overlaps platform/SRE |
| **Data engineer** | Moving and modelling data reliably | Pipelines, warehouses, streaming, data quality | SQL, distributed processing, correctness at volume |
| **ML engineer** | Getting models trained, served and monitored | Feature pipelines, training infra, model serving | ML fundamentals plus production engineering |
| **AI engineer** (newer, LLM-era) | Building products on top of foundation models | RAG, agents, evals, guardrails, inference cost | Software engineering plus LLM behaviour and evaluation |
| **Frontend / full-stack engineer** | User-facing applications | UI, state, accessibility, performance, APIs | Product sense and UI engineering |
| **Security engineer** | Making systems hard to abuse | Threat models, reviews, detection, secure defaults | Attacker mindset plus engineering |

**SWE vs SDE:** some companies say Software Development Engineer (SDE), most say Software Engineer (SWE). The
expectations at the same level are effectively the same. Compare companies by level and scope, never by title.

## How the roles overlap in practice
Small companies blur the lines: a backend engineer also runs the Kubernetes cluster and is on call. Large companies
separate them so each can go deep. Moving between roles is common and easy in one direction: a strong backend engineer
can become an SRE or AI engineer much more easily than the reverse, because the software-engineering core transfers.

## When to specialise
- **Early career:** stay broad. Build, deploy and operate at least one real service end to end.
- **Mid-level:** pick a direction you enjoy and go deep enough to be the person others ask.
- **Senior and beyond:** depth in one area plus enough breadth to design across boundaries ("T-shaped").

## Interview questions
1. What's the difference between an SRE and a DevOps engineer at a company you know?
2. Why do companies create platform teams, and what makes one succeed or fail?
3. How would you explain the job of an AI engineer to a backend engineer?

## Practice in this repo
- Backend core: the [Go track](/problem-set/problems/go/).
- SRE/platform: the [DevOps & SRE track](/problem-set/problems/devops/).
- AI engineering: the [GenAI track](/problem-set/problems/genai/) and [AI-assisted coding](/problem-set/problems/claude/).

## References
- *The Site Reliability Workbook* and *Site Reliability Engineering* (Google, free online at [sre.google/books](https://sre.google/books/)) — what SRE means where the term was coined.
- CNCF [Platforms white paper](https://tag-app-delivery.cncf.io/whitepapers/platforms/) — what an internal platform is and its attributes.
