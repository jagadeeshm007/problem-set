# System-design rubric (used by "review design N")

Score each 1–5. Weighted total → A ≥ 4.5 · B ≥ 3.8 · C ≥ 3.0 · D ≥ 2.0 · else F.

| Dimension | Weight | 5 looks like | 2 looks like |
|---|---|---|---|
| Requirements & scoping | 10% | Clarifies ambiguity, states non-goals, NFRs with numbers | Jumps to boxes |
| Estimates drive decisions | 10% | Numbers computed AND used ("1 GB/s ⇒ we can't…") | Numbers recited, never used |
| Core design | 20% | Simple, complete request paths; right store per data shape | Missing paths, buzzword stores |
| Deep dives | 25% | The hard part solved concretely (algorithm, consistency, hot path) | Hand-waves the hard part |
| Scaling & failure | 15% | Knows what breaks first; failure → impact → mitigation | "Add more servers", happy path only |
| Trade-offs | 10% | Named alternatives with costs; knows when the choice flips | One option presented as obvious |
| Communication | 10% | Structured, signposted, adapts to follow-ups | Rambling, can't defend choices |

Senior signal (mention in reviews): numbers-first reasoning, explicit consistency model, idempotency everywhere money/state
moves, operability (rollout, migration, observability), cost awareness.
