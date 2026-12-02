# Lab 4 — Package Your Setup as a Plugin: Skills, a Subagent, Hooks, MCP Servers

**~2.5h · GUIDE.md §5–7**

## Why
Skills, subagents, hooks and MCP servers are the four ways to extend a harness. A **plugin** bundles them so a whole
team gets the same setup with one `/plugin install`. You'll build `goprep-coach`: the coaching behaviour of this repo
(hints without solutions, rubric reviews) as a reusable plugin.

## What you build — `src/goprep-coach/`
```
.claude-plugin/plugin.json        name goprep-coach, semver version, description
skills/hint/SKILL.md              auto-invocable; uses $ARGUMENTS; long rules in a supporting file via ${CLAUDE_SKILL_DIR}
skills/review/SKILL.md            disable-model-invocation: true (it has side effects); allowed-tools for make test;
                                  injects live context with !`git status --short`
agents/go-reviewer.md             read-only tools (no Edit/Write), explicit model, a real system prompt in the body
hooks/hooks.json + hooks/guard.py your lab 3 guard, referenced via ${CLAUDE_PLUGIN_ROOT}
.mcp.json                         ≥1 server (e.g. your GenAI 10 server over stdio); secrets only via ${VAR}
```

## Concepts
Skill = instructions + resources loaded on demand (only the description sits in context: **progressive disclosure**) ·
model-invoked vs user-invoked skills · subagent = separate context window + own tools/model (isolation, parallelism,
keeping the main context clean) · hooks in plugins · MCP = tools from external systems; scopes local/project/user ·
connectors (claude.ai) vs MCP servers · least privilege everywhere

## Try it for real
`claude --plugin-dir claude/problem_4/src/goprep-coach`, then `/goprep-coach:hint go 3`, `/agents`, `/mcp`, `/hooks`.
`claude plugin validate claude/problem_4/src/goprep-coach` if your version has it.

## Interview drill
1. Skill vs subagent vs MCP server vs hook vs CLAUDE.md: pick one for each of 5 requirements and justify it.
2. Why is a skill's description so important? What happens with 40 skills installed?
3. Why give a reviewer subagent read-only tools? What else would you restrict for a "deploy" agent?
