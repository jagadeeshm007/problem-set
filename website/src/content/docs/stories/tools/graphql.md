---
title: "GraphQL (Facebook, 2012–2015): let the client ask for exactly what it needs"
description: "How Facebook built GraphQL in 2012 for its native mobile apps so clients could query a typed graph of data in the shape they needed, and open-sourced it in 2015."
lastReviewed: "2026-12-02"
sidebar:
  order: 2015
  label: "GraphQL · 2015"
---

:::tip[At a glance]
**Facebook** · built from 2012 for the native mobile apps · open-sourced September 2015 (Lee Byron, *GraphQL: A data query language*)
:::

## The problem
When Facebook rebuilt its mobile apps as native apps in 2012, the News Feed needed deeply nested data (stories, authors,
comments, likes, photos) over slow mobile networks. REST-style endpoints returned **fixed shapes**: either too much data
(over-fetching) or too little, requiring many round trips (under-fetching). Every new screen meant a new or changed
endpoint, coordinated between client and server teams.

## The key idea
Expose data as a **strongly typed graph** with a schema, and let the **client write a query whose shape mirrors the
response** it wants. The server resolves each field, so one request returns exactly the nested data a screen needs. The
schema is **introspective** (tools can discover it), and new fields can be added without versioning the API. By 2015,
Facebook said GraphQL served **hundreds of billions of API calls a day**.

```graphql
{ user(id: "4") { name friends(first: 3) { name profilePic(size: 50) } } }
```

## Trade-offs
- **Server complexity and performance:** naive resolvers cause N+1 queries (hence batching tools like DataLoader); query
  cost must be limited to prevent abuse.
- **Caching is harder** than with plain HTTP GET resources.
- **Not always better than REST:** for simple CRUD APIs or public APIs with heavy caching, REST is often simpler.

## What it changed
GraphQL became a common choice for APIs serving many client types (web, iOS, Android) and for aggregating many backend
services behind one schema (federation). It popularised schema-first, typed API contracts.

## Build a toy version
- Design and review API contracts: the gRPC interceptors in [Go 25](/problem-set/problems/go/problem-25/) and the API sections of [system design](/problem-set/problems/system-design/).

## Sources
- Lee Byron, [GraphQL: A data query language](https://engineering.fb.com/2015/09/14/core-infra/graphql-a-data-query-language/) (Engineering at Meta, September 2015).
- [graphql.org](https://graphql.org/) — the specification.
