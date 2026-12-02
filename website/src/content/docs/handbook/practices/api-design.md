---
title: "API design: REST, gRPC, GraphQL, versioning and the details that matter"
description: "Practical API design: choosing REST, gRPC or GraphQL, resource and error design, pagination, idempotency, versioning and backward compatibility, rate limits and documentation."
lastReviewed: "2026-12-02"
sidebar:
  order: 6
  label: "API design"
---

**TL;DR** — An API is a promise you'll keep for years. Design it from the consumer's use cases, make errors and edge cases
explicit, make writes safe to retry, and evolve it without breaking existing clients.

## Choosing a style
| | REST/HTTP + JSON | gRPC + Protobuf | GraphQL |
|---|---|---|---|
| Best for | Public APIs, broad compatibility, caching | Internal service-to-service, streaming, strict contracts | Many client types needing different data shapes |
| Strengths | Ubiquitous, cacheable, easy to debug | Fast, typed, code generation, deadlines and streaming | Client asks for exactly what it needs; one round trip |
| Costs | Over/under-fetching, loose contracts unless you add OpenAPI | Browser support needs a proxy; binary is harder to debug | Server complexity, caching, query cost limits |

## Details that separate good APIs
- **Resources and verbs:** nouns for resources (`/orders/123`), HTTP methods for actions; consistent naming and casing.
- **Errors:** a consistent error body (machine-readable code, human message, details), correct status codes, and never
  internal details (stack traces, SQL) in responses. RFC 9457 "problem details" is a good standard format.
- **Pagination:** prefer **cursor (keyset)** pagination over offsets for large or changing collections.
- **Idempotency:** `GET`, `PUT`, `DELETE` are idempotent by definition; make `POST`s that create or move money accept an
  **Idempotency-Key** ([the Stripe story](/problem-set/stories/infra/stripe-idempotency/)).
- **Limits:** request size limits, timeouts, rate limits with `429` and `Retry-After`.
- **Time and money:** ISO 8601 timestamps in UTC; money as integer minor units (paise/cents) with a currency code.
- **Security:** authenticate every request, authorise every object (broken object-level authorisation is the top API
  vulnerability in OWASP's API Security Top 10).

## Evolving without breaking clients
- **Additive changes are safe:** new optional fields, new endpoints. Clients must ignore unknown fields.
- **Breaking changes** (removing/renaming fields, changing types or semantics) need a new version or a long, communicated
  deprecation with usage tracking.
- Versioning options: URL (`/v2/`), header, or (gRPC/protobuf) never reuse field numbers and only add fields.
- Use **contract tests** ([test strategy](/problem-set/handbook/practices/test-strategy/)) to catch accidental breaks.

## Documentation
An OpenAPI (REST) or `.proto` (gRPC) spec as the source of truth, examples for every endpoint, error catalogue, and a
changelog. Good docs are part of the API.

## Interview questions
1. Design the API for creating a payment, including retries and errors.
2. Offset vs cursor pagination: when does offset break?
3. How do you remove a field from a public API used by 500 customers?

## Practice in this repo
- Keyset pagination and idempotent creates: [Go 24](/problem-set/problems/go/problem-24/).
- gRPC interceptors, status codes and retries: [Go 25](/problem-set/problems/go/problem-25/). REST service: [Go 6](/problem-set/problems/go/problem-6/).
- Spot API mistakes in a PR: [judgment 1](/problem-set/problems/judgment/problem-1/).

## References
- [Google API Design Guide](https://cloud.google.com/apis/design) — resource-oriented design, used for gRPC and REST.
- [OWASP API Security Top 10](https://owasp.org/API-Security/).
- [RFC 9457: Problem Details for HTTP APIs](https://www.rfc-editor.org/rfc/rfc9457).
