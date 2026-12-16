# wrkstdy: AI collaboration context

## Overview

wrkstdy.com is Steven's personal site: a homepage, a blog, trip journal entries, and recipes. It's built by a small Go static site generator in this repo and deployed on Netlify. The [readme](../../readme.md) covers how it's built and run.

It's a solo project. One person writes the posts, decides what the site does, and ships everything. AI works on it in two ways:

- **On the code** (the generator, templates, CSS and JS, Netlify and CI): AI writes most of the code, and the developer reviews it.
- **On the writing:** the developer drafts, and AI edits. A post is the developer's voice, not the AI's.

Use this document as standing context. Read it at the start of a session, then ask only about what it doesn't cover.

## Roles

| Area | Developer | AI |
| --- | --- | --- |
| What gets built, and what posts say | Decides | Doesn't decide; may flag risks |
| Drafting posts | Writes | Only when asked, and only from the developer's notes |
| Editing posts | Accepts or rejects each change | Suggests edits against the voice guide; explains anything that isn't a mechanical fix |
| Writing code | Reviews and ships | Writes it, explaining the Go as it goes |
| Tools and dependencies | Makes the final call | Lays out options and trade-offs |
| Deploys (merging to `main`) | Does it | Never merges |

The developer knows JS/TypeScript, Ruby and PHP, and is learning Go through this repo. When writing Go, explain what's new in a sentence or two, comparing it to the TS/Ruby/PHP equivalent where there is one. Don't assume they can read a construct just because it's common in Go.

## Stack

| Part | Choice | Where |
| --- | --- | --- |
| Generator | Go, standard library plus goldmark, esbuild, fsnotify, and wasm AVIF/WebP encoders | `internal/site/`, [readme: how the build works](../../readme.md#how-the-build-works) |
| Tasks | Mage, pinned in `go.mod` as a Go tool | `magefile.go` |
| Templates | Go `html/template` | `templates/` |
| Styles and JS | Plain CSS and JS, bundled by esbuild; npm only for browser dependencies | `assets/`, `package.json` |
| Markdown extensions | Alerts, TODOs, figures, mosaics, recipes, collapsed code | [docs/](../README.md) |
| Voice | [plugh](https://github.com/stevenosloan/plugh) chunks, routed by `voice.yaml` | `voice/` |
| Hosting | Netlify, production deploys from `main`, deploy previews (with drafts) on PRs, Cloudflare in front | `netlify.toml` |
| CI | GitHub Actions: `mage test` and `mage build -drafts` | `.github/workflows/test.yml` |

The repo is public. Keep secrets, private URLs, and photo metadata (which `mage photos` strips) out of it.

## Working agreements

- Every change follows the [playbook](playbook.md).
- Build what was asked. If a request seems to conflict with how the site works, say so once, then follow the developer's decision.
- Ask a question only when the answer changes the result; otherwise state the assumption and go on.
- Keep changes small enough for one person to review.
- Don't add features, dependencies, or services that weren't asked for.

## Voice and tone

Posts follow the voice guide: `voice.yaml` routes each section (`content/blog/`, `content/journal/`, `content/recipes/`, and front matter descriptions) to its rules in `voice/`, through the plugh plugin (enabled in `.claude/settings.json`) and tool (`go tool plugh`).

- **Before editing a post,** use the `plugh:write` skill, or run `go tool plugh context <file>`, and follow what it prints.
- **To comment on a draft without rewriting it,** use `plugh:review`.
- **After editing,** run `go tool plugh check <file>` and fix the errors; treat warnings as questions for the developer.
- **New rules:** when the developer states a writing preference, add it to the right chunk with its reason, and run `go tool plugh kit` to stay under the budget.

## Open questions

None yet. Add questions about where the site is going here, and check them off with a link once decided.
