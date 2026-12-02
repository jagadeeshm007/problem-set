# CLAUDE.md: System-design track

Read `../CLAUDE.md` first. Specifics:

- Go module `sysdesign`; `internal/lint` is a STRUCTURE check only (sections, word counts, numbers with units, a diagram,
  bullets, must-address topics from question.md). Passing it means "complete enough to grade", not "good".
- The user writes `problem_N/src/DESIGN.md`. Never write a design for them unless asked ("show me a model answer").

## "review design N"
1. `make test P=N`. If the lint fails, list what's missing first.
2. Grade with `RUBRIC.md`. Check the estimates' arithmetic. Find the 2–3 places where the design would break in production
   (hot keys, consistency holes, retries without idempotency, unbounded fan-out, missing backpressure) and say why.
3. Compare with what a strong senior answer covers (question.md follow-ups + hints) without dumping a full model answer.
4. Append to `problem_N/REVIEW.md` (dated: scores, grade, top 3 improvements, 3 follow-up questions), update `PROGRESS.md`.

## "mock interview design N"
Act as the interviewer: open with the prompt, ask clarifying-question bait, then the follow-ups from question.md one at a
time, adapting to weak answers. Interrupt rambling. End with a hire/no-hire signal per rubric dimension.

## Candidates for new designs
Distributed cache (Redis Cluster internals) · object storage (S3-like) · search autocomplete · ride matching / geo index ·
video upload + transcoding pipeline · feature-flag service · CI/CD system (artifact store, runners) · observability stack
(Prometheus/Loki/Mimir at scale) · web crawler · ad click aggregation · speech-compliance pipeline (Whisper, multilingual).
