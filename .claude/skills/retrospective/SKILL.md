---
name: retrospective
description: Review how a session went and propose changes to the workflow (playbook, collaboration doc, skills, hooks). Use when the developer asks for a retro or retrospective, asks how a session went, or asks to improve the playbook or workflow from experience.
---

# Retrospective

A retrospective turns what happened in a session into changes to the workflow: [the playbook](../../../docs/ai/playbook.md), [collaboration.md](../../../docs/ai/collaboration.md), the skills in `.claude/skills/`, and the hooks in `internal/hooks/` (wired up in `.claude/settings.json`). It's for the workflow, not the site: what was learned about the code goes in its docs, and a writing preference goes in its `voice/` chunk.

Run it when the developer asks. When a long session wraps up, offer it in one line; don't run it unasked.

## 1. Gather evidence

Work from what happened, not from an impression of how it went. Sources:

- **The conversation.** After a context reset, read the transcript file the summary points to; search it rather than reading it whole.
- **The record:** `git log` and the PRs the session opened, closed or combined.
- **Memory:** the memory folder's `MEMORY.md` and the notes written this session.
- **The last retros:** [retrospectives.md](../../../docs/ai/retrospectives.md), to spot a problem coming back after it was "fixed".

Look for:

- **The developer's corrections and redirects.** Each one is a candidate gap: something the workflow didn't say, or said wrong. In writing work, an edit the developer rejected or rewrote counts too.
- **Redone work:** reverted or rewritten commits, extra review rounds, PRs reshaped or closed.
- **Failures:** tool errors, failed commands or pushes, denied actions, and anything that harmed the developer's setup (a stopped server, an overwritten `public/`, a lost edit).
- **Late surprises:** anything that changed the approach after Plan.
- **What worked:** steps that caught real problems, so they stay.

## 2. Sort each finding

- **Workflow gap:** the playbook, a skill or a hook should change. This is what the retro is for.
- **Voice learning:** a writing preference. It goes in its `voice/` chunk (with `go tool plugh kit`), not the workflow.
- **Code learning:** goes in the readme or `docs/`.
- **One-off:** a passing outage or a fluke. Note it; change nothing.

Count a finding that also appeared in an earlier retro as a gap even if it looked like a one-off; it's back, so the earlier fix didn't hold.

## 3. Draft changes

For each workflow gap, name the exact file and section and what it says after the change. Before adding a rule:

- **Check what's there.** Tighten or fix an existing rule rather than adding a near-duplicate next to it.
- **Put it where it's read.** A rule for a step goes in the skill that step runs, not only in the session's memory.
- **Cut too.** Propose removing rules that went unused or got in the way.

Then triage memory: a durable rule that lives only in memory moves into the repo, and its memory note is deleted once the change merges.

## 4. Report and wait

Report in this shape:

- **What went well**, briefly, with what it caught
- **What cost time**, each with its evidence
- **Proposed changes**, a table: what, and the file and section
- **Questions** only the developer can answer

Then **wait for the go-ahead.** The developer may cut, change or add to the list.

## 5. Make the changes

Follow the playbook like any other change: a `chore/` branch (the `new-branch` skill), one PR, and the `verify-change` skill.

In the same PR, add an entry at the top of [retrospectives.md](../../../docs/ai/retrospectives.md):

```markdown
## YYYY-MM-DD: short name of the session's work

- **Found:** the gaps, one line each
- **Changed:** what changed and where; PR link once it exists
- **Left:** findings not acted on, and why
```

Keep each entry to a few lines; the PR has the detail.
