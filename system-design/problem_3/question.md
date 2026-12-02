# Design 3 — News Feed / Activity Timeline

**Medium-Hard · 45 min** (then 15 min of follow-ups with Claude)

## Why
The classic fan-out trade-off: push vs pull vs hybrid, celebrities, ranking, cache design. Interviewers use it to see whether you reason from numbers.

## Prompt
Design the home feed for a social/professional network: users follow others; the feed shows recent posts from followees, roughly ranked; infinite scroll; new-post indicator.

**Scale & constraints**: 100M DAU · avg 300 followees, some accounts with 50M followers · 5 feed loads/user/day · 2 posts/user/day · feed p99 < 200 ms

## Must address
- fan-out on write / fanout on write / push model
- fan-out on read / fanout on read / pull model
- celebrit / hybrid
- cache / redis
- ranking / rank
- cursor / pagination / keyset
- timeline

## Follow-ups the interviewer will ask
1. Compute the write amplification of pure fan-out-on-write for a 50M-follower account.
2. Where do you store materialized timelines, how many entries, and what happens for inactive users?
3. How do deletes/edits/blocks propagate into already-fanned-out timelines?
4. How does ranking change the design (candidate generation → scoring)?
5. Cursor-based pagination when the feed reorders?

## Hints
<details><summary>Hint 1</summary>

Hybrid: push for normal accounts, pull-and-merge for celebrities at read time.
</details>

<details><summary>Hint 2</summary>

Store post IDs in timelines, hydrate posts from a cache; only build timelines for active users.
</details>

<details><summary>Hint 3</summary>

Ranking = candidate generation (a few hundred) → lightweight model → re-rank.
</details>

## How to practise
1. Set a 45-minute timer. Write `src/DESIGN.md` (it starts as the template). Talk out loud as you write.
2. `make test P=3`: the structure lint (sections, numbers, a diagram, trade-offs, the topics above).
3. Ask Claude **"review design 3"** for the real grading, then **"mock interview design 3"** for the follow-ups.
