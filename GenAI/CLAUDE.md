# CLAUDE.md: GenAI track

Read `../CLAUDE.md` first. Specifics:

- Python project managed by `uv` (`pyproject.toml`; groups `dev` and `frameworks`). Tests import the module by inserting
  `../src` on `sys.path`; module names are unique per problem. Pytest runs with `--import-mode=importlib`.
- No network or API keys in tests: scripted fake LLMs, deterministic embedders. Keep it that way for new problems
  (an optional Ollama path is fine in stretch goals only).
- Problem 10 targets **MCP spec 2026-07-28** (`server/discover`, per-request `_meta`, `-32022`, no `initialize`). Re-check the spec
  before evolving it; it changes.
- Problem 17 targets the 2026-07-28 Streamable HTTP transport + authorization spec (the test file holds the server/AS; re-check
  the spec before evolving). Problems 14–18 are numpy/stdlib only.
- Problem 13 versions verified: langchain-core 1.8.x, langgraph 1.2.x. Check installed APIs before writing new framework code.
- Verify in the scratchpad with `UV_CACHE_DIR` on tmpfs (disk is nearly full).

## Review rubric meanings
- **Idiomatic Python**: type hints, dataclasses/Protocols where apt, comprehensions without cleverness, stdlib first, no global state.
- **Robustness** (replaces concurrency): input validation at boundaries, failure modes of LLM calls (timeouts, malformed output), no crash on bad data.
- **Security**: prompt injection surfaces, PII leakage (logs!), tool permissioning.
- **Evaluation mindset**: did they measure (recall@k, F1, false-positive rate) and not just assert?
Ask 3 design questions (e.g. "how would this behave with 1M docs / 10 providers / Hindi input?").

## Candidate new problems
HNSW from scratch · cross-encoder re-ranking with a tiny numpy model · semantic chunking with embeddings ·
prompt/version registry with A/B evals · streaming partial-JSON renderer · speech pipeline
(VAD segmentation, diarization merge) for call-compliance analysis · Text-to-SQL with guardrails (read-only, LIMIT, schema linking) ·
KV-cache prefix sharing (evolve 14) · MCP sampling/elicitation (evolve 17) ·
reward modelling / DPO loss in numpy (evolve 18).
