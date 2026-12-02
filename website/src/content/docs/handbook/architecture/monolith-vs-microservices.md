---
title: "Monolith, modular monolith or microservices? Trade-offs and real case studies"
description: "When a monolith, a modular monolith or microservices fits, the real costs of each, and what Shopify, Segment and Uber learned moving between them."
lastReviewed: "2026-12-02"
sidebar:
  order: 2
  label: "Monolith vs microservices"
---

**TL;DR** — Start with a well-structured monolith. Split out services when there's a concrete reason: independent teams
blocked on each other, parts with very different scaling or reliability needs, or a technology mismatch. Microservices buy
**independent deployment and ownership** at the price of **distributed-systems complexity**. Several well-known companies
have moved in both directions.

## Definitions
- **Monolith:** one deployable application. Not inherently bad; most successful products started as one.
- **Modular monolith:** one deployable with **enforced internal boundaries**: modules own their data and expose explicit
  interfaces, and the build fails if a module reaches into another's internals.
- **Microservices:** Lewis and Fowler (2014) describe "an approach to developing a single application as a suite of small
  services", with characteristics including componentisation via services, organisation around business capabilities,
  decentralised data management, infrastructure automation and design for failure.

## The trade-off table

| | Monolith | Modular monolith | Microservices |
|---|---|---|---|
| Deploy | Everything together | Everything together | Each service independently |
| Team independence | Low as teams grow | Medium–high | High (if boundaries are right) |
| Data consistency | Local transactions | Local transactions | Sagas, outbox, eventual consistency |
| Debugging | One process, one stack trace | One process | Distributed tracing across services |
| Performance | In-process calls | In-process calls | Network calls, serialisation, partial failure |
| Ops cost | One pipeline, one runtime | One pipeline | Many pipelines, service mesh, more on-call surfaces |
| Wrong boundaries cost | Refactor | Refactor | Distributed refactor (very expensive) |

Martin Fowler's *MonolithFirst* (2015) argues you shouldn't start a new project with microservices even if you expect it to
grow big: boundaries are hard to get right early, and moving them across services is far costlier than inside one codebase.

## Case studies

**Shopify: the modular monolith (2019–2020).** Shopify's Rails monolith had grown for over a decade with more than 1,000
developers, and its downsides had started to outweigh its benefits. Instead of splitting into services, they chose
"increased modularity without increasing the number of deployment units": about 6,000 classes were assigned to components,
and boundaries were enforced with tooling (Packwerk). Their 2020 update reported 2.8 million lines of Ruby in 37 components,
and noted that at the start, every component depended on more than half of the others. Lesson: **modularity is a code
property; you don't need a network to get it.**

**Segment: "Goodbye Microservices" (2018).** Segment had split delivery to each analytics destination into its own service
and queue, mainly to stop one slow destination from blocking the rest. Over time, with a small team, they found themselves
"mired in exploding complexity": shared library versions diverged, load patterns differed per service, and three
full-time engineers spent most of their time keeping the system alive. They consolidated the destinations into a single
service. Lesson: **the number of services should match the number of teams and real independence needs, not the number of
features.**

**Uber: Domain-Oriented Microservice Architecture (2020).** With about 2,200 critical microservices, Uber didn't go back to a
monolith; it **organised** the services into about 70 domains, five layers (infrastructure, business, product, presentation,
edge), gateways per domain and extension points. Reported results included onboarding time reduced by 25–50%. Lesson: **at
very large scale, the problem shifts from "how many services" to "how are they grouped and owned".**

**Amazon Prime Video (2023).** A Prime Video team published a widely discussed post about moving an audio/video monitoring
service from distributed serverless components back into a single process, because orchestration and data transfer between
components dominated cost and limited scale. Lesson: **the right granularity depends on the workload's data flow.**

## When to split a service out
- A distinct team will own it end to end.
- It has very different **scaling, availability or security** requirements.
- It changes on a different cadence and its interface is stable.
- You can name its **data ownership** clearly, so no other service writes its tables.

## Anti-patterns
- **Distributed monolith:** services that must be deployed together or share a database. All the costs, none of the benefits.
- **Nano-services:** a service per function, where most work is network plumbing.
- **Splitting by technical layer** (a "database service", a "validation service") instead of by business capability.

## Interview questions
1. Your monolith's deploys take 2 hours and teams block each other. Walk me through your options.
2. How do you handle a transaction that spans two microservices?
3. What's a distributed monolith, and how do you recognise one?

## Practice in this repo
- Design boundaries: [system design 6 (payment ledger)](/problem-set/problems/system-design/problem-6/), [system design 8 (job scheduler)](/problem-set/problems/system-design/problem-8/).
- Cross-service failure handling: [Go 11](/problem-set/problems/go/problem-11/), [Go 25](/problem-set/problems/go/problem-25/).

## Sources
- Lewis & Fowler, [Microservices](https://martinfowler.com/articles/microservices.html) (2014); Fowler, [MonolithFirst](https://martinfowler.com/bliki/MonolithFirst.html) (2015).
- Shopify Engineering, [Deconstructing the Monolith](https://shopify.engineering/deconstructing-monolith-designing-software-maximizes-developer-productivity) (2019) and [Under Deconstruction](https://shopify.engineering/shopify-monolith) (2020).
- Alexandra Noonan, [Goodbye Microservices](https://www.twilio.com/en-us/blog/developers/best-practices/goodbye-microservices/) (Segment, 2018).
- Adam Gluck, [Introducing Domain-Oriented Microservice Architecture](https://www.uber.com/blog/microservice-architecture/) (Uber, 2020).
