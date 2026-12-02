# Claude Track: master LLM harnesses and AI-assisted coding

How coding agents actually work, and how to get the best out of them: the agent loop, context engineering, permissions,
hooks, skills, subagents, MCP and connectors, plugins, headless/CI, workflows, prompt engineering, and structured
AI development (AI-DLC). Each lab makes you **build or configure the real thing**, checked by tests against the
documented contracts (code.claude.com/docs, Dec 2026). Then you use it on this repo.

Start with **[GUIDE.md](GUIDE.md)**: the mental model, one section per lab.

| # | Lab | You build | Tests check |
|---|---|---|---|
| 1 | [Agent loop](problem_1/question.md) | a harness: tools, parallel calls, permissions, truncation, loop guard, compaction | 8 behaviours with a scripted model |
| 2 | [Permission rules](problem_2/question.md) | Claude Code's allow/ask/deny matcher | 40+ cases incl. the documented gotchas |
| 3 | [Hooks](problem_3/question.md) | fail-closed guard, test protection, secret scan, SessionStart context | real stdin/stdout/exit-code contract |
| 4 | [Plugin](problem_4/question.md) | `goprep-coach`: skills, read-only subagent, hooks, `.mcp.json` | manifest + frontmatter + security lint |
| 5 | [Headless & CI](problem_5/question.md) | stream-json run summarizer + safe `claude -p` argv | fixtures of real event shapes |
| 6 | [Workflows](problem_6/question.md) | a fan-out/summarize workflow script | runs on a mock of the runtime (node) |
| 7 | [Prompt engineering](problem_7/question.md) | 4 rewritten production prompts incl. a CLAUDE.md | structure lint, then Claude grades |
| 8 | [AI-DLC vs plain Claude Code](problem_8/question.md) | two real runs of one task + a measured journal | structure lint, then Claude grades |

```bash
cd claude && make setup
make test P=1            # or from the root: make test T=claude P=1
```
Interview bank: [INTERVIEW.md](INTERVIEW.md). Use labs 3–4 on this repo for real: by lab 4 your own Claude Code
setup enforces this repo's rules.
