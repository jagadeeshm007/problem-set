---
title: "Habits that compound: how good engineers keep getting better"
description: "Practical habits that accelerate an engineering career: deliberate practice, reading code, writing, owning production, building in public and using AI without losing skill."
lastReviewed: "2026-12-02"
sidebar:
  order: 5
  label: "Habits that compound"
---

**TL;DR** — Growth comes from doing hard things on purpose, getting feedback, and writing down what you learned. Small
habits, repeated for years, beat bursts of motivation.

## Habits worth building
1. **Deliberate practice, not repetition.** Work slightly beyond your ability, get feedback quickly, and repeat with a
   fix. A problem with tests and a review (like the ones in this repo) is exactly that loop.
2. **Read code you didn't write.** Good engineers read far more than they write. Read the standard library, popular
   open-source projects and your teammates' PRs. Ask "why is it built this way?"
3. **Own production.** Being on call for something you built teaches more about design than any book: you learn which
   decisions hurt at 3am.
4. **Write.** Design docs, postmortems, notes, blog posts. Writing exposes gaps in understanding and makes your work
   visible. See [writing in public](/problem-set/problems/capstone/writing/).
5. **Learn the layer below.** If you write Go, learn how the scheduler and GC work; if you use Kubernetes, learn what a
   controller does; if you call an LLM API, learn what a KV cache is.
6. **Measure before you optimise.** Profile, benchmark, check the dashboard. Opinions are cheap; numbers settle arguments.
7. **Keep a brag document and a learning log.** Short weekly notes compound into promotion cases and interview stories.

## Using AI without losing skill
AI assistants make experienced engineers faster at things they already understand, and can quietly stop beginners from
learning. Some rules that keep you growing:
- Use AI to **explain, review and quiz** you, not to hand you finished solutions while you're learning something.
- Write the first version yourself for skills you want to own; use AI to critique it.
- Always **verify** generated code: run it, test it, read every line you'll be responsible for.
- Learn how the tools work (the [AI-assisted coding track](/problem-set/problems/claude/)) so you can direct them well.

## A weekly rhythm (about 6 hours)
| Time | Activity |
|---|---|
| 3 × 1h | Solve or extend one problem; get it reviewed |
| 1h | Read one handbook page or paper; write a 5-line summary |
| 1h | Read code: one PR at work, one open-source file |
| 1h | Write or teach: a note, a post, an answer to someone else's question |

## References
- *A Philosophy of Software Design* (John Ousterhout) — how to think about complexity.
- *The Pragmatic Programmer* (Hunt & Thomas, 20th anniversary edition) — habits of effective programmers.
- *Peak* (Anders Ericsson) — the research behind deliberate practice.
