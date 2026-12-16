#!/usr/bin/env python3
"""PreToolUse hook: deny Bash commands that stop processes by name or pattern.

AI sessions share this machine with the developer's own `mage serve`, and a
`pkill` by name would stop it too. The verify-change skill says to stop only
the PIDs you started; this enforces it.

Denies:
- `pkill` and `killall`
- `kill` given a name, or PID 1 or lower (0 and negative numbers signal whole
  process groups, -1 every process)
- `kill` in the same command as a process lookup by name (`ps`, `pgrep`,
  `pidof`), as in `ps aux | grep node | awk '{print $2}' | xargs kill`

Allows `kill` with numeric PIDs, `kill -l`, and PIDs from a variable or a
substitution that doesn't look processes up by name (`kill $PID`,
`kill $(lsof -t ...)`, `lsof -t ... | xargs kill -9`).

It reads the command as the shell does: quoted text and heredoc bodies are
data, not commands, so a commit message that mentions `pkill` passes.
Substitutions, `bash -c` strings and wrappers (`sudo`, `timeout`, ...) are
checked too. A command it can't parse is allowed; the shell would reject it.
"""
import json
import os
import re
import sys

from shellwords import SHELLS, commands, program

BY_NAME = {"pkill", "killall"}
LOOKUPS = {"ps", "pgrep", "pidof"}


class Found(Exception):
    """Raised with the reason a command is denied."""


def targets(args):
    """The PIDs or names a kill command signals. The first dash argument is the
    signal (-9, -TERM, or -s/-n with a value); every later argument is a target,
    so in `kill -9 -1` the -1 is a target."""
    if args and args[0] in ("-s", "-n"):
        args = args[2:]
    elif args and args[0].startswith("-") and args[0] != "--":
        args = args[1:]
    if args and args[0] == "--":
        args = args[1:]
    return args


def check(text, seen):
    """Raise Found if the shell string stops processes by name. `seen` collects
    the programs run, for the lookup-and-kill check across the whole command."""
    for words in commands(text):
        words = program(words)
        if not words:
            continue
        name = os.path.basename(words[0])
        seen.add(name)
        if name in SHELLS and "-c" in words[1:-1]:
            check(words[words.index("-c") + 1], seen)
        elif name == "eval":
            check(" ".join(words[1:]), seen)
        elif name in BY_NAME:
            raise Found(f"`{name}` stops every process that matches a name or pattern")
        elif name == "kill" and not {"-l", "-L"} & set(words):
            for t in targets(words[1:]):
                if t[:1] in ("$", "%") or t == "{}":
                    continue  # a variable, substitution, job or xargs placeholder
                if not re.fullmatch(r"-?\d+", t):
                    raise Found(f"`kill {t}` names a process instead of a PID")
                if int(t) <= 1:
                    raise Found(f"`kill {t}` signals a whole process group or every process")


def deny(reason):
    json.dump(
        {
            "hookSpecificOutput": {
                "hookEventName": "PreToolUse",
                "permissionDecision": "deny",
                "permissionDecisionReason": (
                    f"Blocked: {reason}, which can stop the developer's own servers. "
                    "Stop only the PIDs you started: note them with "
                    "`lsof -nP -iTCP:<port> -sTCP:LISTEN -t` and `kill <pid>` "
                    "(see the verify-change skill)."
                ),
            }
        },
        sys.stdout,
    )


def main():
    try:
        command = json.load(sys.stdin)["tool_input"]["command"]
    except (ValueError, KeyError, TypeError):
        return  # not a Bash call this hook understands
    if not isinstance(command, str) or "kill" not in command:
        return
    seen = set()
    try:
        check(command, seen)
    except Found as found:
        return deny(str(found))
    except ValueError:
        return  # unbalanced quotes: the shell would reject it too
    if "kill" in seen and seen & LOOKUPS:
        lookup = sorted(seen & LOOKUPS)[0]
        return deny(f"`{lookup}` and `kill` in one command pick processes by name")


if __name__ == "__main__":
    main()
