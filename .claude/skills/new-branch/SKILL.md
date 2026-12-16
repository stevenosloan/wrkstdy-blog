---
name: new-branch
description: Start every change to this repo on a fresh branch off origin/main. Use before editing files, committing, or opening a PR, including small fixes, docs changes, and post edits.
---

# Start changes on a new branch

Merging to `main` deploys wrkstdy.com on Netlify, and pushes to `main` are blocked by `.claude/hooks/block-push-main.py`. Each change happens on its own branch and lands through a PR, which also gets a deploy preview.

## Before making changes

1. Check where the checkout is: `git branch --show-current` and `git status --short`. The checkout may have moved back to `main` between turns, so check even if you created a branch earlier.
2. If you're on `main`, or on a branch for unrelated work, start a new branch from the latest `main`:

   ```sh
   git fetch origin
   git switch -c <type>/<topic> origin/main
   git branch --unset-upstream
   ```

   Name it `<type>/<topic>`, with a short kebab-case topic:

   | Type | For | Example |
   | --- | --- | --- |
   | `post/` | a blog post | `post/leaning-in` |
   | `journal/` | a journal entry | `journal/okefenokee` |
   | `recipe/` | a recipe | `recipe/ssamjang-wings` |
   | `feat/` | a new feature in the generator or site | `feat/new-section-starters` |
   | `fix/` | a bug fix | `fix/feed-dates` |
   | `chore/` | tooling, config, docs, `.claude/` | `chore/ai-playbook` |

   Unsetting the upstream keeps a plain `git push` from targeting `main`; set the real upstream with `git push -u origin <type>/<topic>`.
3. If there are uncommitted changes that belong to the new work, carry them over with `git switch -c` (it keeps the working tree). If they belong to other work, stop and ask rather than mixing them in.

## Finishing

- Keep one change per branch. Unrelated follow-ups get their own branch and PR.
- Open the PR against `main` with `gh pr create --base main`.
