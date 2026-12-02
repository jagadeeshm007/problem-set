---
title: "Test strategy: pyramid, trophy, contract tests and what to test"
description: "How to choose a test strategy: the test pyramid and the testing trophy, unit vs integration vs end-to-end, contract testing between services, flaky tests, and testing with real dependencies."
lastReviewed: "2026-12-02"
sidebar:
  order: 3
  label: "Test strategy"
---

**TL;DR** — Tests exist to give **confidence per unit of time**. Have many fast tests for logic, enough integration tests
with real dependencies to trust the wiring, a few end-to-end tests for critical journeys, and contract tests where services
meet. Treat flaky tests as bugs.

## Two famous shapes
- **Test pyramid** (Mike Cohn; popularised in Ham Vocke's *The Practical Test Pyramid*, 2018): many small, fast **unit**
  tests at the base, fewer **service/integration** tests, very few **UI/end-to-end** tests at the top.
- **Testing trophy** (Kent C. Dodds): **static analysis** at the base, then unit, a large **integration** layer, and a few
  end-to-end tests, framed around return on investment: confidence gained for time spent.

They agree more than they disagree: both say end-to-end tests are expensive and should be few. The trophy reflects that in
many applications (especially frontends and service glue) bugs live in the **integration** between pieces, and that modern
tools make integration tests fast enough to write many.

## The levels
| Level | Checks | Speed | Use for |
|---|---|---|---|
| Static (types, linters) | Whole classes of mistakes | Instant | Every change |
| Unit | Logic in isolation | ms | Algorithms, rules, edge cases |
| Integration | Real DB/queue/HTTP in containers | s | Repositories, consumers, handlers |
| Contract | API expectations between consumer and provider | s | Service boundaries owned by different teams |
| End-to-end | A user journey across the system | min | A handful of critical paths |
| Non-functional | Load, chaos, security | varies | Before risky launches; regularly |

## Contract testing
When team A's service calls team B's API, end-to-end tests are slow and brittle. **Consumer-driven contract tests** record
what the consumer expects (requests and response shapes) and verify the provider against those expectations in the
provider's own CI (Pact is the best-known tool). Breaking changes are caught before deploy, without a shared environment.

## What to test (and not)
- Test **behaviour through public interfaces**, not private methods or implementation details.
- Prioritise: money, security, data integrity, things that broke before, complex logic.
- Don't test the framework or trivial getters.
- One assertion idea per test; names that read like specifications.

## Flaky tests
A test that sometimes fails without a code change is a **bug in the test or the code**: races, shared state, time and
ordering assumptions, network dependencies. Quarantine it quickly, fix it soon, and never normalise "just re-run CI".

## Interview questions
1. Your end-to-end suite takes 90 minutes and fails randomly. What do you do?
2. How do you test a service that depends on another team's API?
3. Pyramid or trophy for a React app? For a payments service?

## Practice in this repo
- Integration tests with real dependencies: [Go 24 (Postgres)](/problem-set/problems/go/problem-24/), [GenAI 17 (real HTTP + OAuth server)](/problem-set/problems/genai/problem-17/).
- Fix a flaky race: [judgment 6](/problem-set/problems/judgment/problem-6/). Testing Library by role/label: [React track](/problem-set/problems/react/).

## Sources
- Ham Vocke, [The Practical Test Pyramid](https://martinfowler.com/articles/practical-test-pyramid.html) (2018).
- Kent C. Dodds, [The Testing Trophy and Testing Classifications](https://kentcdodds.com/blog/the-testing-trophy-and-testing-classifications) (2021).
- [Pact](https://docs.pact.io/) — consumer-driven contract testing.
