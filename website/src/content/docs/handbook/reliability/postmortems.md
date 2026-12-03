---
title: "Blameless postmortems and RCAs that prevent repeats"
description: "How to write a blameless postmortem: timeline, impact, contributing factors instead of a single root cause, what went well, action items that actually prevent recurrence, and a ready-to-use template."
lastReviewed: "2026-12-03"
sidebar:
  order: 5
  label: "Postmortems"
---

**TL;DR** — A postmortem exists to **change the system** so the same class of failure is less likely or less harmful. It
is blameless because people act reasonably given what they knew; the question is why the system made the mistake easy and
the impact large.

## Blameless, not accountability-free
"Engineer ran the wrong command" is never the root cause; "a destructive command could run against production without a
safeguard, and backups had never been restore-tested" is. Blame makes people hide information, which makes the next
incident worse.

## Contributing factors, not one root cause
Real incidents come from several conditions lining up. Cloudflare's 2019 postmortem listed **eleven** contributing factors
behind one bad regular expression ([case studies](/problem-set/handbook/reliability/case-studies/)). Techniques: a careful
timeline, "5 whys" asked down several branches, and asking *what made this hard to detect, mitigate and recover from?*

## Template
````markdown
# Postmortem: <title> (SEV-n, <date>)
Status: draft | reviewed · Authors · Reviewers

## Summary
Two or three sentences: what happened, impact, how it was resolved.

## Impact
Who/what was affected, for how long, how much (requests, users, revenue, data). Detection time, mitigation time.

## Timeline (UTC)
Key events: change made, first symptom, alert, acknowledgement, mitigation steps, resolution.

## Contributing factors
Technical and process conditions that caused it, allowed it, or made it worse.

## What went well / what went poorly / where we got lucky

## Action items
| Action | Type (prevent / detect / mitigate) | Owner | Due | Ticket |
````

## Good action items
- Specific and owned, with a due date; tracked like product work.
- A mix of **prevent** (guardrails, validation, staged rollout), **detect** (better alerts) and **mitigate** (faster
  rollback, kill switches).
- Prefer **mechanisms** over intentions: "add a pre-deploy check that fails if…" beats "be more careful".

## Interview questions
1. Tell me about a postmortem you wrote. What changed because of it?
2. Why is "human error" not an acceptable root cause?
3. How do you make sure action items actually get done?

## Practice in this repo
- Write `RCA.md` for each [debug drill](/problem-set/problems/judgment/problem-4/) using this template.

## References
- Google *SRE Book*, [Postmortem Culture: Learning from Failure](https://sre.google/sre-book/postmortem-culture/).
- John Allspaw, *Blameless PostMortems and a Just Culture* (Etsy Code as Craft, 2012).
