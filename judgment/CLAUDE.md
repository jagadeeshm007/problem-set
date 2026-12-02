# CLAUDE.md: Judgment track

Read `../CLAUDE.md` first. Specifics:

- Go module `judgment` (no external deps). Shared grader: `internal/findings` (parses FINDINGS.md, matches salted hashes).
- Drills 1–3: the PR under review lives in `problem_N/pr/` (PROVIDED; the user must NOT fix it). The user edits `src/FINDINGS.md`.
  `src/findings_test.go` holds the hashed answer key. Never print the answer key or the list of planted issues
  before the user has submitted; hints may name a *category* ("look at what happens on a duplicate delivery").
- Drills 4–6: buggy production code in `src/*.go` (the user fixes it) + `src/RCA.md` (the user writes it). Tests reproduce the incident.

## "review judgment problem N"
1. `make test P=N V=1` for the score line.
2. Drills 1–3: read `pr/` yourself and derive the issue list; for each FINDINGS line judge whether the explanation is right
   and whether the fix would actually work. List the missed issues *with line numbers and explanations* only after the
   attempt. Score with the rubric below, append to `problem_N/REVIEW.md`, update `PROGRESS.md`.
3. Drills 4–6: review the fix like a normal Go review (root CLAUDE.md rubric) AND the RCA (blameless? mechanism explained at
   file:line? prevention actionable?).

## Review-drill rubric (1–5 each)
Recall of criticals 30% · Accuracy of explanations 25% · Quality of proposed fixes 20% · Prioritisation (severity right,
no noise) 15% · Communication (would the author learn from the comment?) 10%. Same grade bands as the root CLAUDE.md.

## Adding drills ("new judgment problem")
Review drill: write `pr/` with 10–14 planted issues (≥5 critical) that a 2026 AI agent plausibly produces; keep the key as JSON
in the scratchpad: `{"min": N, "maxfp": 3, "issues": [{"sev", "file", "lines": [...], "why"}]}` and generate the test with the
same hash scheme as `internal/findings.Hash` (sha256 of `salt|file:line`, first 8 bytes hex). Verify that an all-but-minors
FINDINGS passes and the empty one fails.
Candidates: Terraform IAM PR · React form PR (XSS via dangerouslySetInnerHTML, unvalidated redirects) · Kafka consumer PR ·
SQL migration PR (locking ALTER on a hot table, no backfill plan) · GitHub Actions workflow PR (`pull_request_target`, unpinned actions).
Debug drill candidates: connection-pool exhaustion (rows not closed) · retry storm · clock-skew JWT failures · DNS caching in Go · GC pressure from fmt in hot path.
