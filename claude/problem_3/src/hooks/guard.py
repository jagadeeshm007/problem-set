#!/usr/bin/env python3
"""PreToolUse hook: a hard safety net that permission rules can't provide (they're prefix matches; see lab 2).

Claude Code runs this before every Bash / Edit / Write / MultiEdit call, with JSON on stdin, e.g.
  {"session_id": "…", "cwd": "/repo", "hook_event_name": "PreToolUse", "tool_name": "Bash",
   "tool_input": {"command": "git push -f origin main"}, "tool_use_id": "toolu_…"}

Contract (from the hooks docs):
  - exit 0 with no output        → no opinion; normal permission flow continues
  - exit 2, reason on stderr     → BLOCK the call; Claude sees the reason and adapts
  - exit 0 with JSON on stdout   → {"hookSpecificOutput": {"hookEventName": "PreToolUse",
                                     "permissionDecision": "deny", "permissionDecisionReason": "…"}}
  - any other exit code          → non-blocking error: the call PROCEEDS (so crashing = failing open!)

Implement:
  Bash: exit 2 for destructive commands, checking every subcommand:
    - rm with -r/-R and -f (any order/combination, e.g. -rf, -fr, -r -f) targeting /, ~, $HOME, *, .. or .
    - git push with --force or -f (but --force-with-lease is fine), git reset --hard, git clean -f…
    - piping a download into a shell: curl … | sh / bash, wget … | sh / bash
    - chmod -R 777
    - SQL DROP TABLE / DROP DATABASE / TRUNCATE (any case) sent to a database client (psql, mysql, sqlite3,
      clickhouse-client); merely grepping for the text is fine
  Edit / Write / MultiEdit: print a JSON "deny" decision when
    - file_path is a PROVIDED test in this repo: a *_test.go file, or anything under a problem_<N>/tests/ directory
      (the coaching rule: never edit provided tests to make code pass)
    - the new content (Write "content", Edit "new_string", MultiEdit edits[].new_string) contains a secret:
      an AWS access key id (AKIA + 16 uppercase letters/digits), a "-----BEGIN … PRIVATE KEY-----" block,
      or a GitHub token (ghp_ + 36 letters/digits)
  Malformed stdin: fail CLOSED (exit 2 with a message): a guard that crashes must not let things through.
"""
import json
import sys


def main() -> int:
    # TODO: implement
    return 0


if __name__ == "__main__":
    sys.exit(main())
