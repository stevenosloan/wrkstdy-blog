# Retrospectives

A log of workflow retrospectives, newest first. Each entry is what a session found about how work runs and what changed because of it. The `retrospective` skill (`.claude/skills/retrospective/SKILL.md`) has the steps; check the last few entries for problems that come back.

## 2026-12-16: adapting the playbook from Tributary

- **Found:** `-addr` was planned without reading `Serve`, so `-out` came up during Build; hooks and a Netlify claim were carried over from Tributary unchecked (review found four hook bugs); a guard was nearly tested by pointing it at `content/`; the hook test cases were a throwaway shell loop.
- **Changed:** playbook Plan steps 4 and 5 (read the code before listing it; check what's carried over), `verify-change` step 1 (test deletion guards on scratch copies) and step 7 (where the preview link shows up); memory notes that duplicated `collaboration.md` and the playbook deleted. [#23](https://github.com/stevenosloan/wrkstdy-blog/pull/23).
- **Left:** saved hook tests, pending a choice between Python unittest and rewriting the hooks in Go.
