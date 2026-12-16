# wrkstdy.com

@docs/ai/collaboration.md

Every change, however small, follows `docs/ai/playbook.md` (plan, build, verify). Read it before planning, and **wait for the developer's go-ahead** before editing files. Before every commit or PR, run the `verify-change` skill itself (the Skill tool), not just the checks: it carries the rules for servers, writing, and docs that the checks don't.

A personal site and blog built by a Go static site generator in this repo, deployed on Netlify. See `readme.md`.

- Merging to `main` deploys. Never push to `main` directly; work on a branch (`<type>/<topic>`) and open a PR. The `new-branch` skill has the steps.
- The developer may have `go tool mage serve` running on :1313 from `public/`. Don't touch either: use `-addr` and `-out` for your own server and builds (see the `verify-change` skill).
- Posts are the developer's writing. Edit them only as asked, through the plugh skills; never invent facts.
