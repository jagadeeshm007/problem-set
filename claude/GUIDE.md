# Mastering LLM harnesses and AI-assisted coding: the guide

Read one section before each lab. Facts about Claude Code were checked against code.claude.com/docs on 2026-12-02 and
against Claude Code itself on this machine. Features move fast: when something here disagrees with `claude --help`,
`/help` or the docs, trust those, then fix this file.

---

## 1. What a harness is (lab 1)

A model can only do one thing: given text, produce text, which may include **tool-use requests**. A *harness* turns that
into an agent:

```
              ┌──────────────── context window (the model's entire world) ────────────────┐
 user ──▶     │ system prompt · tool definitions · CLAUDE.md/memory · conversation · results │ ──▶ model
              └─────────────────────────────────────────────────────────────────────────────┘
                     ▲                                                     │ text + tool_use
                     │ tool_result (or "Permission denied", or an error)    ▼
                hooks ◀── permission check ◀── harness loop ──▶ run tool (Read/Edit/Bash/MCP/Agent…)
```

Claude Code is a harness with a very good loop, a curated toolset (Read, Edit, Write, Bash, Grep, Glob, WebFetch,
WebSearch, Agent for subagents, Skill, MCP tools …), a permission system, hooks, and context management (auto-compaction
near the limit, `/compact`, `/clear`). Cursor, Codex CLI, Cline, Aider and your LangGraph agents make different choices
on the same skeleton. **Everything you configure (CLAUDE.md, skills, hooks, MCP, subagents) is a way to change what
goes into that context window or what the loop is allowed to do.** Keep that sentence in mind and the features stop
looking like a random list.

Three consequences you'll feel in practice:
- **Context is the scarce resource.** Every file read, tool output, and installed skill description costs tokens and
  attention. Quality drops as the window fills, long before it is full. Hence `/clear` between tasks, subagents for
  exploration, and lean CLAUDE.md files.
- **The model doesn't remember; the harness re-sends.** Each turn re-sends the history (made cheap by prompt caching
  of the stable prefix). Compaction replaces history with a summary, so anything that must survive goes in files
  (CLAUDE.md, notes, `progress.txt`) or is re-injected by a SessionStart hook with source `compact` (lab 3).
- **Tools are the agent's hands, verification is its eyes.** An agent that can run `make test` can check its own
  work. One that can't is guessing. The single highest-leverage habit is giving the agent a way to verify.

## 2. Context engineering: CLAUDE.md, rules, memory (lab 7)

| Where | Loaded | Use for |
|---|---|---|
| `~/.claude/CLAUDE.md` | every session | your personal preferences across projects |
| `./CLAUDE.md` or `./.claude/CLAUDE.md` | at launch (and parents up to the root) | team-shared project instructions; commit it |
| `./CLAUDE.local.md` | at launch | your private project notes; gitignore it |
| `sub/dir/CLAUDE.md` | lazily, when Claude touches files there | track/module specifics (this repo uses this per track) |
| `.claude/rules/*.md` with `paths:` frontmatter | when matching files are touched | rules for `**/*.tsx` only, etc. |
| auto memory `~/.claude/projects/<proj>/memory/` | `MEMORY.md` index at start | things Claude learned about you/the project |

- `@path/to/file` inside CLAUDE.md imports another file (relative to the importing file, max 4 hops). This repo's global
  setup imports the AI-DLC rules that way.
- Target **under 200 lines** per CLAUDE.md. Write commands, architecture map, conventions, and how to verify. Leave
  out generic advice ("write clean code") and anything a linter already enforces. Never put secrets in it.
- `/init` drafts one, `/memory` edits memory, `/context` shows what's using the window.
- What goes where: *always true and project-wide* → CLAUDE.md; *only for some files* → `.claude/rules` with `paths`;
  *a procedure you invoke sometimes* → a skill; *must never be violated* → a hook or permission rule, not prose.

## 3. Permissions, modes, and isolation (lab 2)

Modes (Shift+Tab cycles them): `default` (asks before edits and commands), `acceptEdits`, `plan` (read-only research
until you approve a plan), `auto` (a classifier reviews actions), `dontAsk` (refuse whatever isn't pre-approved; good for
CI), `bypassPermissions` (only in sandboxes; deny rules still apply).

Rules in `settings.json` (user `~/.claude/settings.json` < shared `.claude/settings.json` < local
`.claude/settings.local.json` < CLI flags < managed policy):
```json
{ "permissions": { "allow": ["Bash(make test *)", "Bash(go test *)", "Read"],
                   "ask":   ["Bash(git push *)"],
                   "deny":  ["Read(./.env)", "Read(~/.aws/**)", "Bash(rm -rf *)"] } }
```
Evaluated deny → ask → allow; compound commands need every part allowed. **Prefix rules are not a security boundary**
(lab 2 proves `git -C . push` slips through). For hard guarantees use hooks (lab 3), the sandbox, containers, and
least-privilege credentials. Isolation for parallel work: `claude -w <name>` (git worktree), or `isolation: worktree`
on subagents.

## 4. Hooks: deterministic control (lab 3)

Shell commands (or HTTP/MCP/prompt handlers) that run at lifecycle events: `PreToolUse`, `PostToolUse`,
`UserPromptSubmit`, `SessionStart`, `Stop`, `SubagentStop`, `PreCompact`, `Notification`, `SessionEnd` and more (34 in
total). They receive JSON on stdin. Exit 2 blocks (on blocking events) with stderr fed back to Claude. JSON on stdout
can `deny`/`allow`/`ask` a tool call, rewrite its input, or add context. **Any other exit code fails open.**

Good hooks: block destructive commands, protect files (provided tests, migrations, lockfiles), scan for secrets,
auto-format after edits (`PostToolUse` on `Edit|Write`), run the tests before Claude may stop (`Stop`), notify you when
Claude needs input (`Notification`), and re-inject context after compaction (`SessionStart` with `compact`). Inspect
them with `/hooks`.

## 5. Skills: on-demand expertise (lab 4)

`.claude/skills/<name>/SKILL.md` (project), `~/.claude/skills/` (personal), or inside plugins. Only the `name` +
`description` are always in context. The body loads when the skill is invoked, and supporting files load only when the
body references them (**progressive disclosure**), so you can install many. Invoke with `/name args`, or let Claude
pick it from the description. Key frontmatter: `description` (WHEN to use it: the trigger), `disable-model-invocation:
true` (only you can run it: for anything with side effects, like deploy or commit), `allowed-tools`, `context: fork`
(run in a subagent), `arguments`/`$ARGUMENTS`, and `` !`cmd` `` to inject live output. Old `.claude/commands/*.md`
still work; skills are the superset.

## 6. Subagents: separate context windows (lab 4)

`.claude/agents/<name>.md`: frontmatter (`name`, `description`, `tools`, `model`, `permissionMode`, `isolation`,
`skills`, `mcpServers`, …) + a body that is the system prompt. Claude delegates via the Agent tool. Built-ins include
`Explore` (fast read-only search), `Plan`, and `general-purpose`.

Why use them: **context hygiene** (a subagent reads 40 files and returns a 20-line answer, so your main window stays
clean), **parallelism** (several at once), **specialisation** (a reviewer with read-only tools and a sharp prompt), and
**cost** (Haiku for searches). The cost is that they start cold (no conversation history) and their prompt must be
self-contained.

## 7. MCP and connectors (lab 4, GenAI 10 and 17)

MCP (Model Context Protocol) servers expose tools/resources/prompts from other systems (GitHub, Jira, Postgres, your
own). `claude mcp add --transport http github https://… --scope project` writes `.mcp.json` (team-shared); `--scope
user` makes it personal. Remote servers use OAuth (GenAI 17 is the client side of that flow). **Connectors** are
MCP servers configured in your claude.ai account (Gmail, Notion, Drive, …) that also show up in Claude Code. In
`/mcp` they appear next to local ones, and tools are named `mcp__<server>__<tool>`.

Security: every MCP tool result is untrusted input that can contain prompt injection, tool descriptions can be poisoned,
and a server runs with your credentials. Install servers like dependencies (review them, pin them, give them least
privilege), and use permission rules per tool (`mcp__github__get_*` allowed, `mcp__github__merge_*` ask).

## 8. Headless, SDK and CI (lab 5)

`claude -p "<task>"` runs once and exits: `--output-format json|stream-json`, `--json-schema` for structured output,
`--allowedTools`, `--permission-mode dontAsk`, `--max-budget-usd`, `--resume <session>`, `--bare` for reproducible runs
without local config. The **Agent SDK** (Python/TypeScript) is the same harness as a library, for building your own
agents on Claude Code's loop and tools. GitHub Actions integrations run it on PRs and issues.

## 9. Scaling yourself: worktrees, background tasks, workflows, loops (lab 6)

- **Worktrees** (`claude -w feature-x`): parallel sessions that can't trample each other's files.
- **Background tasks**: long commands and subagents run while you keep talking.
- **Workflows**: JS scripts orchestrating many subagents (`agent()`, `pipeline()`, `parallel()`, schemas, phases),
  saved in `.claude/workflows/`, watched in `/workflows`. Use them for big fan-outs (audit all routes, migrate 200 files).
- **`/loop`** (repeat a prompt on an interval or self-paced) and **scheduled tasks** (`/schedule`, cloud) for recurring work.
- **Plan mode** for anything non-trivial: research → plan → you edit the plan → implement.

## 10. Prompting coding agents: the playbook (lab 7)

The loop that works: **explore → plan → implement → verify → commit**.
1. *Explore*: "Read X and Y and tell me how Z works; don't change anything yet." Use subagents for broad searches.
2. *Plan*: plan mode. Push back on the plan; it's cheaper to fix there than in the code.
3. *Implement* with **verification criteria in the prompt**: "…then run `make test P=3` and fix failures; don't edit
   tests." Give the target: failing test, screenshot, expected output.
4. *Verify*: make it prove it (tests, a run, a curl). Distrust "should work".
5. Commit small and often, so git is your undo (plus checkpoints/rewind in the session).

Prompt craft (current Anthropic guidance): be **specific** (files, functions, constraints, edge cases); give **context
and motivation** ("this runs on 6 pods, so in-memory dedupe won't work" beats "be careful"); show **examples** of the
output; structure long prompts with **XML tags**; put **long documents first, the question last**; ask for **quotes**
before answers on documents; say **what to do when unsure**; tell it what to do rather than what not to do. **Don't
shout**: current models take instructions literally, and "CRITICAL: MUST" makes them overapply the rule. Course-correct
early (Esc), `/clear` between unrelated tasks, and when it goes in circles, start a fresh session with a better prompt
and what you learned.

Known agent failure modes and their counters:
| Failure | Counter |
|---|---|
| Makes tests pass by editing/hardcoding tests | say so explicitly; a PreToolUse hook (lab 3); review the diff |
| Overeager: refactors beyond the ask, creates extra files | scope the prompt ("only change X"); review; CLAUDE.md conventions |
| Hallucinated APIs for new library versions | point it at installed docs/types; MCP docs servers; verify by compiling |
| Claims success without running anything | verification step in the prompt; a Stop hook that runs tests |
| Context rot in long sessions | `/clear`, subagents, notes files, smaller tasks |
| Prompt injection from web/MCP/tool output | least-privilege tools, ask-rules for side effects, hooks, sandbox |

## 11. Structured, spec-driven AI development: AI-DLC (lab 8)

AI-DLC (installed here: `aidlc 2.11`, `/aidlc`) runs a lifecycle (initialization → ideation → inception →
construction → operation) with stages like requirements, units generation, code generation and build-and-test, delegated
expert agents, **human approval gates** between stages, layered rules (`org.md → team.md → project.md → phase`), and an
audit trail per *intent*. Spec-driven tools (Kiro, spec-kit) share the idea: make requirements and design explicit
artifacts *before* code, so the agent builds against a reviewed spec and humans review intent, not just diffs.
The trade-off is ceremony and tokens versus predictability, traceability and team alignment. Lab 8 makes you measure it.

## 12. Reviewing AI output (judgment track)

Read every line you'll own. Review in this order: tests first (do they test the right thing? were they changed?), then
trust boundaries, data integrity, failure semantics, and only then style. Ask the agent to explain its change and
check that the explanation matches the diff. For large changes, have a fresh-context subagent or `/code-review`
review it, and still review it yourself. The judgment track is the practice for this.

## 13. Which feature for which need

| Need | Use |
|---|---|
| Project facts and conventions, always | CLAUDE.md (lean) + `.claude/rules` with `paths` |
| A repeatable procedure ("review", "release notes") | Skill (`disable-model-invocation` if it has side effects) |
| An invariant that must never break | Hook (PreToolUse) or deny rule, plus sandbox for real security |
| Big reads/searches without polluting context | Subagent (Explore) |
| A specialist with restricted tools/model | Custom subagent |
| Talk to GitHub/Jira/DB/your service | MCP server (or a connector) |
| Share all of the above with a team | Plugin (+ marketplace) |
| Run in CI or a script | `claude -p` / Agent SDK |
| Fan out over 100 files deterministically | Workflow |
| Parallel independent tasks | Worktrees / background agents |
| Recurring checks | `/loop`, scheduled tasks |
| Traceable, gated delivery of a feature | AI-DLC / spec-driven flow |

## 14. Practice plan (2 weeks, alongside the other tracks)

- **Days 1–2**: GUIDE §1–3, labs 1–2. Write your real `~/.claude/settings.json` rules.
- **Days 3–4**: §4, lab 3. Install your hooks in this repo for real.
- **Days 5–6**: §5–7, lab 4. Use your plugin for a week; tune the skill descriptions when they don't trigger.
- **Day 7**: §8, lab 5. Run a real headless review on one of your solved problems.
- **Day 8**: §9, lab 6. Run your workflow over a whole track.
- **Days 9–10**: §10, lab 7. Rewrite your work project's CLAUDE.md the same way.
- **Days 11–13**: §11, lab 8 (two runs, then the journal).
- **Day 14**: mock interview ("mock interview claude") + write a blog post (see `../capstone/WRITING.md`).
