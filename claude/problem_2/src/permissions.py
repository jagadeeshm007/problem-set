"""Claude Code's permission rules, re-implemented. Knowing exactly what `Bash(git commit *)` does and doesn't match is
the difference between a safe autonomous setup and an agent that runs `rm -rf` because you allowed `echo *`.

Rules come from settings.json:  {"permissions": {"allow": [...], "ask": [...], "deny": [...]}}
A rule is "Tool" or "Tool(specifier)". Semantics implemented here (a faithful SUBSET of the docs, see question.md):

Order: deny, then ask, then allow; the first category with a match decides. No match → "default" (the permission
mode decides: prompt in Manual, classifier in auto, refuse in dontAsk, …). An allow can never override a deny.

Tool names: exact ("Read"), "mcp__<server>" = every tool of that server, globs with * ("mcp__*", "mcp__github__get_*").
A bare rule ("Bash") or "Tool(*)" matches every use of the tool.

Bash (input {"command": str}):
  - split the command into subcommands on  &&  ||  ;  |&  |  &  and newlines (outside single/double quotes)
  - per subcommand: strip leading VAR=value assignments and the wrappers `timeout <duration>`, `time`, `nohup`,
    `nice` (optionally `-n <N>`), `command`, `builtin`; trim whitespace
  - "*" matches any text including spaces; a trailing " *" also matches NOTHING ("ls *" matches "ls" and "ls -la" but
    not "lsof"; "ls*" matches "lsof"); a trailing ":*" means the same as " *"
  - deny if ANY subcommand matches a deny rule; else ask if any matches an ask rule; else allow only if EVERY
    subcommand matches some allow rule; else default
Paths (Read/Edit/Write input {"file_path"}; Grep/Glob input {"path"}, default cwd):
  - gitignore-style: "**" crosses directories, "*" and "?" don't. "//abs/path" is absolute, "~/x" is under home,
    "./x", "/x" and "x" are relative to cwd. A pattern with no "/" (e.g. "*.pem", ".env") matches the basename at any depth.
  - Read rules govern Read, Grep and Glob. Edit rules govern Edit AND Write. A Read DENY also denies Edit/Write.
WebFetch (input {"url"}): "domain:example.com" exact host, "domain:*.example.com" subdomains only, "domain:*" any.
"""
from __future__ import annotations


def decide(rules: dict[str, list[str]], tool: str, tool_input: dict, *, cwd: str = "/work/repo", home: str = "/home/dev") -> str:
    """Return "deny" | "ask" | "allow" | "default"."""
    raise NotImplementedError  # TODO
