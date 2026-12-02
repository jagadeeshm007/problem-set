#!/usr/bin/env python3
"""SessionStart hook: inject fresh, cheap context at the start of every session AND after compaction.

stdin: {"hook_event_name": "SessionStart", "source": "startup" | "resume" | "clear" | "compact", "cwd": "/repo", …}

Print one JSON object:
  {"hookSpecificOutput": {"hookEventName": "SessionStart", "additionalContext": "<text>"}}

additionalContext: one line per track directory under cwd that has a PROGRESS.md (sorted by directory name):
  "<dir>: <done>/<total> problems started"
where total = number of table rows whose first cell is a number, and done = those whose "Status" column is not
"not started" (find the Status column from the header row). Add a first line "Coaching workspace progress:".
Keep it short: this text costs tokens in every session. If no PROGRESS.md exists, print nothing and exit 0.
"""
import json
import sys


def main() -> int:
    # TODO: implement
    return 0


if __name__ == "__main__":
    sys.exit(main())
