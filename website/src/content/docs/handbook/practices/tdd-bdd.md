---
title: "TDD, BDD and ATDD: test-first development, how and when"
description: "Test-driven development (red-green-refactor), behaviour-driven development (Given/When/Then), acceptance-test-driven development, what each is good for, common misconceptions, and when test-after is fine."
lastReviewed: "2026-12-02"
sidebar:
  order: 2
  label: "TDD, BDD, ATDD"
---

**TL;DR** — TDD is a **design technique** that happens to produce tests: write a failing test, make it pass simply,
refactor. BDD and ATDD apply the same idea at the level of behaviour and acceptance criteria, shared with non-engineers.
Use test-first where the logic is intricate or the requirements are clear; test-after is fine for exploratory code, as long
as the tests get written.

## TDD: red → green → refactor
1. **Red:** write a small test for the next bit of behaviour; watch it fail (proves the test can fail).
2. **Green:** write the simplest code that passes.
3. **Refactor:** clean up code and tests with the safety net in place.
Repeat in minutes-long cycles.

**What it buys you:** small, testable units with clear interfaces (hard-to-test code usually has a design problem), a fast
feedback loop, a regression suite as a side effect, and confidence to refactor.

**Misconceptions:** TDD doesn't mean 100% coverage, testing private methods, or never thinking about design up front. It's
weak for exploratory spikes and UI layout, and tests that mirror implementation details make refactoring *harder*.

## BDD: behaviour in shared language
Behaviour-driven development describes behaviour as examples in a language business people can read:
```gherkin
Scenario: Team over budget
  Given team "search" has spent its monthly token budget
  When it sends a chat completion request
  Then the gateway responds 429 with a Retry-After header
  And no provider is called
```
The conversation that produces the examples is the main value: it surfaces misunderstandings before code exists. Tools like
Cucumber can execute these scenarios, but plain tests named in this style work too.

## ATDD: acceptance tests first
Acceptance-test-driven development writes the **acceptance tests for a feature before building it**, agreed by product,
QA and engineering. The feature is done when they pass. Inner TDD cycles happen inside each acceptance test.

## Choosing
| Situation | Approach |
|---|---|
| Algorithmic or rule-heavy code (pricing, parsing, ledgers) | TDD |
| Feature with clear business rules and stakeholders | BDD/ATDD for acceptance + TDD inside |
| Exploring an unknown API or prototype | Spike without tests, then rewrite test-first or add tests |
| Bug fix | Write a failing regression test first, always |
| UI layout | Visual review + a few behaviour tests (by role/label) |

## TDD with AI assistants
Tests are an excellent **specification for an agent**: write (or approve) the failing tests, let the agent make them pass,
and protect the tests from being edited. This repo works exactly that way, and the [hooks lab](/problem-set/problems/claude/problem-3/)
enforces it mechanically.

## Interview questions
1. Walk me through TDD on a small function, out loud.
2. When have tests made refactoring harder, and why?
3. How do you write a test for a bug before fixing it?

## Practice in this repo
- Every problem is test-first: the tests exist, you make them green. Add your own tests in new files as you go.
- Given/When/Then acceptance criteria: [PRD template](/problem-set/handbook/docs/prd/).

## References
- Kent Beck, *Test-Driven Development: By Example* (2002).
- Freeman & Pryce, *Growing Object-Oriented Software, Guided by Tests* (2009).
- Dan North, [Introducing BDD](https://dannorth.net/introducing-bdd/) (2006).
