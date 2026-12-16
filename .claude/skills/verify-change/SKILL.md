---
name: verify-change
description: Check that a change is ready for review, then open the PR. Use when building or editing is done and before committing, pushing, or opening a PR for any change in this repo, including post edits, small fixes and docs changes.
---

# Verify a change

This is the last phase of the [playbook](../../../docs/ai/playbook.md). Run every step that applies, report results as they happened (including failures and anything skipped), and fix problems before handing off.

## 1. Test and build

Run the steps in `.github/workflows/test.yml` locally. Read the workflow each time rather than working from memory, so new CI steps get picked up. Today they are:

```sh
gofmt -l .                                        # not in CI, but must print nothing
go tool mage test                                 # go vet + tests
go tool mage build -drafts -out=<scratchpad>/build   # never into public/: the developer's server uses it
```

Test a guard against deleting or overwriting files (an output folder check, a no-overwrite rule) in a unit test or a scratch copy, never by pointing it at the real repo's folders.

Read the build's warnings. A photo-size warning on a file the change added is a finding; one on an older post isn't, but mention it.

## 2. Writing

For any change to `content/` or `voice/`:

- **Voice:** run `go tool plugh check <each changed post>` and fix the errors. Treat warnings as questions for the developer, not fixes to make silently.
- **Voice rules:** if `voice/` or `voice.yaml` changed, run `go tool plugh kit`.
- **TODOs:** `grep -n 'TODO' <post>`. They're fine in a draft. In a post being published (no `draft: true`), list each one for the developer; published pages hide them, so they'd leave silent gaps.
- **Draft flag:** say whether each changed post is a draft or will publish on merge. Publishing is the developer's call; don't remove `draft: true` unless asked.
- **Description:** every post has a `description:` in its front matter (it's shown on the homepage). If it changed, load its rules with `go tool plugh context description` and check it against them.
- **Photos:** every photo the post refers to is in its folder, was imported with `go tool mage photos` (not copied in from a camera), and has a caption on the line under it if the post's others do. The build fails on a missing photo, so step 1 catches that one.
- **Facts:** every detail you added (a place, a time, an amount) came from the draft or the developer. Anything that didn't is listed for them to confirm.

## 3. See it running

For changes readers can see (a post, templates, styles, markdown syntax), check the rendered page, not just the build.

The developer usually has their own `go tool mage serve` on **:1313**, building into `public/`. **Never use, start, or stop anything on :1313, and never build into `public/`.** Run your own server on another port and folder, in the background:

```sh
lsof -nP -iTCP:1314 -sTCP:LISTEN                  # should print nothing; if taken, use 1315
go tool mage serve -drafts -addr=localhost:1314 -out=<scratchpad>/serve
```

Then fetch the pages the change affects with `curl` and check the HTML: the new markup is there, links resolve, nothing renders as `<!-- raw HTML omitted -->` that shouldn't. For a styles change, check `/blog/styleguide/` too.

When done, stop only what you started. Note the listening PID and its parent (the compiled mage binary), and kill those two:

```sh
lsof -nP -iTCP:1314 -sTCP:LISTEN -t               # the server
ps -o ppid= -p <server pid>                       # its mage parent
kill <server pid> <parent pid>
```

A background-task "failed" notice after that is expected. **Never** use `pkill`, `killall`, or `kill` with a name or pattern; a hook (`.claude/hooks/block-kill-by-name.py`) refuses them.

The developer looks at anything readers see before it merges: give them the deploy preview link once the PR exists (step 7), or the path to check on their own server. Their notes go back to Build.

Say what you checked and what you saw. If something couldn't be checked, say so.

## 4. Read the diff

Read the whole change since the branch split from `main`, including uncommitted and new files:

```sh
git fetch origin main:main                  # also brings local main up to date
git diff $(git merge-base origin/main HEAD) # committed and uncommitted changes
git status --short                          # read any untracked (??) files in full
```

Look for:

- changes unrelated to the plan
- debug output, commented-out code, or leftover TODOs in code
- secrets, tokens, or private URLs (the repo is public)
- photos added any way but `mage photos`, which could carry location metadata

## 5. Check the docs

Go through the docs table in the playbook's Build section, and confirm each affected doc matches the code: commands and flags, file and folder names, sizes, qualities and cache ages. Search the docs (`readme.md`, `docs/`, `docs/ai/`, `CLAUDE.md`) for any name the diff renamed or removed. Check relative links in changed docs point at files that exist.

If a design call the developer made isn't written down anywhere it'll be found, put the reason next to the code or in the doc it affects (the readme explains its choices inline; follow that).

## 6. Review the code

For changes to code (not writing-only or docs-only changes), run `/code-review` on the diff. Fix the confirmed findings, then rerun steps 1, 3 and 4 for what the fixes touched. If you're leaving a finding unfixed, say why in the PR.

## 7. Open the PR

1. Check the branch (`git branch --show-current`); the checkout may have moved back to `main`. If it has, move the work onto a branch before committing, following the `new-branch` skill.
2. Commit, with the prefix the playbook's Build section gives (`content:` for writing, conventional types for code). Split commits that mix the two.
3. Push with `git push -u origin <branch>`. Never push to `main`.
4. Open the PR with `gh pr create --base main`, with a description written from the Plan and Build notes:
   - **Summary:** what changed and why
   - **Plan:** the approved approach, plus any departures and the reasons
   - **Verification:** each check run and its result, and what was checked in the running site
   - **Follow-ups:** things noticed but not done

   For a writing-only PR, Summary and Verification are enough, plus anything the developer needs to confirm (facts, TODOs, plugh warnings).
5. Once the `deploy/netlify` check passes, give the developer its deploy preview link (`gh pr checks <n>` lists it; Netlify also comments it on the PR), along with the PR link and a short summary. Don't merge: merging deploys, and that's the developer's call.
