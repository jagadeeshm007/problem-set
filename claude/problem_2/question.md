# Lab 2 — Permission Rules, Exactly: Re-implement Claude Code's allow / ask / deny Matching

**~2h · GUIDE.md §3**

## Why
Autonomy is configured, not trusted. Your `.claude/settings.json` permission rules decide what the agent can do without
asking. They have sharp edges, and the docs call them out: compound commands, `ls *` vs `ls*`, wrappers like
`timeout`, and `git -C . push` slipping past `Bash(git push *)`. Implementing the matcher is the fastest way to
write rules you can trust, and to know when you need a hook or a sandbox instead.

## What you implement — `src/permissions.py` → `decide`
The semantics in the module docstring (a faithful subset of https://code.claude.com/docs/en/permissions).

<details><summary>Hint 1 — Bash</summary>

Write a quote-aware splitter (walk the string; track the open quote; match the multi-char operators first), then
strip env assignments and wrappers per subcommand. For the pattern, turn a trailing " *" into the regex `(?: .*)?`
and every other `*` into `.*`; `re.fullmatch`.
</details>

<details><summary>Hint 2 — paths</summary>

Translate the glob to a regex: `**/` → `(?:.*/)?`, `**` → `.*`, `*` → `[^/]*`, `?` → `[^/]`. Resolve the pattern
against cwd/home/root first; patterns without a `/` match the basename only.
</details>

## Interview drill
1. Why is "deny, then ask, then allow" safer than "most specific rule wins"?
2. Write the permission rules for a CI review bot that may read anything, run tests, and nothing else.
3. Why can't prefix matching be a security boundary? What can (sandboxing, hooks, containers, least-privilege creds)?

## Stretch
- Add `Agent(<name>)` and input-parameter rules (`Bash(run_in_background:true)`).
- Write a `settings.json` for this repo that lets Claude run `make test`/`make lint` in any track without prompting.
