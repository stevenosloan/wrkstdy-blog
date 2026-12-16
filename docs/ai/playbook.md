# wrkstdy: AI work playbook

## Overview

Every piece of AI work on this repo goes through three phases, in order:

1. **Plan:** agree with the developer on what will change. Always ends with an explicit go-ahead.
2. **Build:** make the change on a branch, staying inside the agreed plan.
3. **Verify:** run the checks that show the change is ready for review, then open a PR.

[collaboration.md](collaboration.md) covers who decides what. This playbook covers how a task runs. It applies to every change, including small fixes and docs.

Work comes in two kinds, and they run the phases differently:

- **Code:** the generator, templates, CSS and JS, Netlify, CI, and `.claude/`. All three phases, in full.
- **Writing:** posts in `content/`, voice rules in `voice/`. The developer drafts, so Plan and Build are short; Verify does most of the work. See [Writing](#writing).

Nothing here is big enough to span sessions, so there are no plan files. If a task looks bigger than one PR, say so in Plan and split it into PRs the developer can take one at a time.

The workflow improves through retrospectives: the `retrospective` skill reviews a session, proposes changes to this playbook and its skills, and logs each one in [retrospectives.md](retrospectives.md).

## 1. Plan

The goal is a plan the developer approved before any file is edited. Reading code and docs and creating the branch are fine during Plan; changing files is not.

1. **Gather context.** Read [collaboration.md](collaboration.md), the [readme](../../readme.md), the [markdown docs](../README.md) if the change touches posts or their syntax, and the code itself.
2. **Start the branch,** following the `new-branch` skill.
3. **Restate the task** in a sentence or two.
4. **Draft the plan** using the template below: which files change, what tests are added, and which docs need updating. Read the code in each file before listing it under Changes, so constraints it carries (a build wipes its output folder, a flag is hardcoded) show up now, not during Build. When the plan carries over a constant or limit (an image width, a cache age, a quality setting), say why it has that value, so the developer can weigh it instead of having to ask.
5. **Check what's carried over.** When the change copies from another project (code, docs, skills, hooks), check each command, path, and behavior it relies on against this repo, and list what doesn't carry over. Copied code gets the same review as new code; it may have bugs its old home never hit.
6. **Surface open questions and alternatives.** List anything you'd otherwise have to guess. Where there's a real choice of approach, give two or three options with their trade-offs, including the simplest, and say which you'd pick.
7. **Flag changes that need extra care:**
   - a new dependency (Go module or npm package), service, or language
   - anything that changes published URLs, feeds, or the sitemap, since readers and feed readers already point at them
   - anything that changes how photos are processed or published (metadata stripping, the cache key in CI)
   - anything touching `netlify.toml`, secrets, or `.github/workflows`
8. **Wait for the go-ahead.** Present the plan and stop, even for small changes. Answer questions and revise until the developer approves. If the plan changed during discussion, restate the final version so it's clear what was agreed.

Plan template:

```markdown
**Task:** what's changing and why, in a sentence or two
**Area:** generator / templates and styles / markdown syntax / tooling / writing
**Approach:** how it will work
**Changes:** files
**Tests:** what's added or changed
**Docs:** which docs get updated
**Open questions:** what the developer needs to decide
**Assumptions:** what you're taking as given unless told otherwise
```

## 2. Build

Build on the branch from Plan step 2. The checkout may have moved back to `main` between turns, so check the branch before every commit.

The main session writes the code itself; there are no build agents. The developer is learning Go through this repo, so explain new Go as you write it (see [collaboration.md](collaboration.md#roles)): briefly, at the point it comes up, not as a lecture at the end.

While building, keep track of:

- **Scope.** Build what was agreed. If the plan stops working (the approach fails, the change turns out bigger, or a question comes up whose answer changes the code), stop and check in. For small calls that don't change the design, make the call and note it.
- **Unanswered questions.** If the developer hasn't answered a question after it's been raised twice, add it to [collaboration.md's open questions](collaboration.md#open-questions) with enough context to pick it up, say so once, and stop asking.
- **A running log for the PR.** Write down decisions made, assumptions, departures from the plan, and follow-ups you noticed but didn't do. They go in the PR description.
- **Tests alongside code.** Add or update tests in `internal/site/` with each change. Tests build the real site, so they can be slow when photos change; that's expected.
- **Docs alongside code.** Update docs in the same change as the code they describe:

  | Change | Doc |
  | --- | --- |
  | A mage task or its flags | the command list in `readme.md`, and the task's doc comment (it's the `mage -h` text) |
  | How the build works, or the repo layout | `readme.md`'s "How the build works" and "Layout" |
  | Photos: import, resizing, formats, caching | `readme.md`'s "Journal entries and photos" |
  | Markdown syntax (a new extension or a change to one) | `docs/<extension>.md` and its row in `docs/README.md` |
  | Styles | the styleguide draft (`content/blog/2026-10-11-styleguide/`), if the change adds an element it doesn't show |
  | Netlify, caching, CI | the comments in `netlify.toml` or `test.yml`, and `readme.md` |
  | A writing preference the developer states | its chunk in `voice/`, then `go tool plugh kit` |
  | How AI work runs | this playbook, `collaboration.md`, or the skill in `.claude/skills/` |
  | What a hook allows or denies | the doc comment on `Push` or `Kill` in `internal/hooks/`, and a test case for it |

- **Consistency.** Match the surrounding code's naming, structure, and comment density. Don't add dependencies or features beyond the plan.
- **Commit messages.** `content:` for commits that only touch writing (`content/`, `voice/`, `voice.yaml`, `data/`). Code and tooling use conventional types: `feat:`, `fix:`, `build:`, `refactor:`, `docs:`, `chore:`. If a commit mixes the two, split it.
- **Shell globs.** Quote globs in commands (`grep --include='*.go'`): the shell is zsh, which aborts a command when a glob matches nothing.

## Writing

Posts are the developer's voice. They draft; AI edits, and only when asked.

- **Plan** is the request itself: which post, and what kind of help (a voice pass, a tightening, a check before publishing). Confirm the scope in a line and wait for the go-ahead if it's anything beyond a mechanical check. Don't start on a whole-post rewrite without one.
- **Build:** load the post's rules with the `plugh:write` skill (or `go tool plugh context <file>`) before changing anything. Keep edits to what was asked. Anything beyond a mechanical fix (a cut, a reordered section, a changed claim) is a suggestion: make it as a separate commit or list it for the developer, with the rule or reason behind it. Use `plugh:review` when the developer wants comments without edits.
- **Facts stay theirs.** Don't add details about a trip, a recipe, or what someone did that aren't in the draft or the developer's notes. Leave a `<!-- TODO: ... -->` instead.
- **Verify** is the `verify-change` skill, which has a writing step.

## 3. Verify

Verify shows that the change is ready for review and ends with an open PR. Follow the `verify-change` skill (`.claude/skills/verify-change/SKILL.md`), running the skill itself, not just its checks.

For a change readers see (a post, a template, styles), the developer looks at it before the PR is merged, on the PR's Netlify deploy preview (it includes drafts) or their own `mage serve`. Their notes go back into Build, then through Verify again for what changed.

When a long session wraps up, offer a retrospective in one line (the `retrospective` skill). Don't run it unless the developer says so.
