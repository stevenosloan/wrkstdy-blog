#!/usr/bin/env python3
"""PreToolUse hook: deny any Bash command that would `git push` to main.

main deploys wrkstdy.com on Netlify, so this stands in for branch protection.
Changes go through a branch and a PR, which also gets a deploy preview.

Blocks a push that names main (main, HEAD:main, refs/heads/main, +main, ...),
pushes HEAD or @ while the checkout is on main, pushes everything (--all,
--mirror), or has no refspec while the checkout it runs in is on main.

Commands are read with shellwords, so pushes inside `bash -c`, `$(...)` or
behind wrappers (`env`, `nohup`, `command`, ...) are checked too, and quoted
text such as a commit message that mentions `git push` is not.
"""
import json
import os
import subprocess
import sys

from shellwords import SHELLS, commands, program

PROTECTED = "main"
# git push options that take their value as the next word.
VALUED = {"-o", "--push-option", "--repo", "--receive-pack", "--exec"}


def current_branch(cwd):
    try:
        out = subprocess.run(
            ["git", "-C", cwd, "symbolic-ref", "--short", "-q", "HEAD"],
            capture_output=True, text=True, timeout=5,
        )
        return out.stdout.strip()
    except Exception:
        return ""


def destination(refspec):
    """Where a refspec pushes to: the part after the colon, or the whole thing."""
    return refspec.lstrip("+").split(":")[-1]


def check_push(args, cwd):
    """Return a reason if `git <args>` pushes to main, else None."""
    # Global options before the subcommand; -C changes where it runs.
    while args and args[0].startswith("-"):
        opt = args.pop(0)
        if opt == "-C" and args:
            cwd = os.path.join(cwd, args.pop(0))
        elif opt in ("-c", "--git-dir", "--work-tree", "--namespace") and args:
            args.pop(0)
    if not args or args[0] != "push":
        return None
    flags, positional, rest = [], [], args[1:]
    while rest:
        word = rest.pop(0)
        if word.startswith("-"):
            flags.append(word)
            if word in VALUED and rest:
                rest.pop(0)
        else:
            positional.append(word)
    if any(f in ("--all", "--mirror") for f in flags):
        return "pushes every branch, including main"
    refspecs = positional[1:]  # the first positional is the remote
    on_main = current_branch(cwd) == PROTECTED
    for r in refspecs:
        dst = destination(r)
        if dst in (PROTECTED, f"refs/heads/{PROTECTED}"):
            return f"pushes to {PROTECTED}"
        if dst in ("HEAD", "@") and on_main:
            return f"pushes HEAD, and the checkout in {cwd} is on {PROTECTED}"
    if not refspecs and on_main:
        return f"the checkout in {cwd} is on {PROTECTED}, so a bare push goes to {PROTECTED}"
    return None


def check(text, cwd):
    """Return a reason if any command in the shell string pushes to main."""
    for words in commands(text):
        words = program(words)
        if not words:
            continue
        name = os.path.basename(words[0])
        if name == "cd" and len(words) > 1:
            cwd = os.path.join(cwd, words[1])
        elif name in SHELLS and "-c" in words[1:-1]:
            reason = check(words[words.index("-c") + 1], cwd)
            if reason:
                return reason
        elif name == "eval":
            reason = check(" ".join(words[1:]), cwd)
            if reason:
                return reason
        elif name == "git":
            reason = check_push(list(words[1:]), cwd)
            if reason:
                return reason
    return None


def main():
    try:
        data = json.load(sys.stdin)
        command = data["tool_input"]["command"]
    except (ValueError, KeyError, TypeError):
        return  # not a Bash call this hook understands
    if not isinstance(command, str) or "push" not in command:
        return
    try:
        reason = check(command, data.get("cwd") or ".")
    except ValueError:
        return  # unbalanced quotes: the shell would reject it too
    if reason:
        json.dump({
            "hookSpecificOutput": {
                "hookEventName": "PreToolUse",
                "permissionDecision": "deny",
                "permissionDecisionReason": (
                    f"Blocked: this command {reason}. Never push directly to main "
                    "(it deploys the site). Create a branch (<type>/<topic>, see the "
                    "new-branch skill), push that, and open a PR."
                ),
            }
        }, sys.stdout)


if __name__ == "__main__":
    main()
