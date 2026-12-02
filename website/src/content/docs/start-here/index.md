---
title: How to use this site
description: How the handbook, innovation stories and practice problems fit together, and the fastest way to get value from them.
sidebar:
  order: 1
---

This site has three parts that feed each other:

| Part | What it is | Use it for |
|---|---|---|
| **Handbook** | Concept pages with trade-offs, case studies, interview questions and references | Understanding *why* systems and teams work the way they do |
| **Innovation stories** | How landmark systems were invented: the problem, the idea, the trade-offs | Building intuition (and good interview stories) from real history |
| **Problems** | 90+ specs with starter code and tests in the [GitHub repo](https://github.com/jagadeeshm007/problem-set) | Turning knowledge into skill: you only own it once you've built it |

Every handbook page ends with **Practice in this repo**, linking the problems that exercise the idea. Every problem
page links back to the concepts it needs.

## A good loop
1. Read one handbook page (20–30 minutes). Write down the two trade-offs you'd explain in an interview.
2. Solve the linked problem in the repo. `make test` tells you when you're done; a review tells you how well.
3. Read the matching innovation story to see the same idea at the scale of a real company.
4. Once a week, explain something you learned in writing: a note, a post, or a pull request improving a page here.

## Getting the code
```bash
git clone https://github.com/jagadeeshm007/problem-set   # or "Use this template" on GitHub for your own copy
cd problem-set && make doctor && make setup
make test T=go P=1
```
