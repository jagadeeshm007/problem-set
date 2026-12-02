# CLAUDE.md: Claude track (LLM harnesses & AI-assisted coding)

Read `../CLAUDE.md` first. Specifics:

- Python via uv (`pyproject.toml`, pytest only); lab 6 also needs node. Tests insert `../src` on sys.path; module names are
  unique per lab. Labs 7–8 are lint + Claude-graded.
- Facts about Claude Code in GUIDE.md, docstrings and tests were checked against code.claude.com/docs on 2026-12-02. Claude Code
  changes weekly: before evolving a lab or answering "how does X work", check `claude --help`, `/help`, or the docs
  (the claude-code-guide agent or a docs fetch). Fix GUIDE.md when it's stale.
- Lab 5's stream-json fixture was written from the docs, not recorded. If the user records a real run that disagrees,
  the real run wins: update the fixture and tests together, and tell them.
- Never install the user's lab hooks/plugins into their real `~/.claude` or this repo's `.claude/` without asking.

## Review procedure ("review claude problem N")
1. `make test P=N`. 2. Read their code/prompts. 3. Score with the root rubric, using these meanings:
   - **Idiomatic** = matches the documented Claude Code contract (event names, exit codes, frontmatter fields) and Python idioms
   - **Security** (replaces concurrency) = fail-closed where it matters, least privilege, no secrets, injection awareness
   - Labs 7–8: use the rubric in each question.md instead.
4. Append to `problem_N/REVIEW.md`, update `PROGRESS.md`, give the grade + top 3 fixes, and suggest how to use the artifact
   on this repo for real.

## "mock interview claude"
Questions from INTERVIEW.md + their resume (RAG/LangGraph, MCP, Temporal, eval-gated CI, LLM gateway). Push on
trade-offs: autonomy vs safety, context management, verification, cost.

## Candidate new labs
Agent SDK app (Python) that reuses lab 1's ideas on the real loop · an MCP server for this repo's progress (tools: list problems,
run tests) · a Stop hook that requires green tests · output styles · statusline script from the stdin JSON · evals for a skill's
trigger rate · GitHub Actions PR-review bot end to end · computer-use/browser automation safety.
