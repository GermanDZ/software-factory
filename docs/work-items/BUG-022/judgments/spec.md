---
judge: spec
verdict: pass
sha: 9d67bd5dcfd4d75c6cccf71811ba189269035dcf
step_hash: 39a04210de02
release: v0.2.1-0.20261123094315-a2e65f57a890
model: opus
effort: medium
---

| Point | Holds | Where |
|---|---|---|
| 1 testable from outside | yes | AC-1 is two git commands' exit and output; AC-2 is a check's report on fixture lists and a failing conformance test naming the path; AC-3 is a bullet in `docs/gotchas.md` and a test that fails without it |
| 2 one session's worth | yes | a `.gitignore` edit, one test file in `tools/process`, one gotcha bullet and its test |
| 3 scope in and out | yes | Scope lists the four files; out: the engine (D-001), steps and skills, other stray files (`.orig`, swap files) |
| 4 no open call | yes | the ignore patterns, the stem pairing, where the check lives and how the gotcha is kept are drafted in Notes as agent's choices |
| 5 within the vision | yes | a repository test, not an engine check, as D-005 and vision.md's out-of-scope line on the engine judging have it |

## Findings

None. Checked at f205029: `.gitignore` holds only `/bin/`, `/dist/`, `.claude/settings.local.json`, `/judgeeval`; no tracked path ends in `-e` or `.bak`, so AC-1's `git ls-files -ci --exclude-standard` and AC-2's repository run can hold; `docs/gotchas.md` has `## Working in this checkout` (line 46) and names BSD/GNU only for `date`; `tools/process/review_test.go:42` runs `git -C root ls-files` as the Notes say.
