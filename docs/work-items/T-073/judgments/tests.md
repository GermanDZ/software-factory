---
judge: tests
verdict: pass
sha: eea1a974f01f7cbf730bd9fdbde0c5ab80225642
step_hash: 3a0a46bb10a8
release: v0.2.1-0.20261122193841-84315acb810a
model: opus
effort: medium
---

## Criteria

| AC | Test (file:line) | Result line |
|----|------------------|-------------|
| AC-1 | `tools/smoke/smoke_test.go:86` `TestSmokeIgnoresGitConfigEnvironment/T-073 AC-1: …` | `--- PASS: …/T-073_AC-1:_… (1.04s)`; `ok github.com/GermanDZ/software-factory/tools/smoke 2.372s` |
| AC-2 | `tools/smoke/smoke_test.go:95` `TestSmokeIgnoresGitConfigEnvironment/T-073 AC-2: …` | `--- PASS: …/T-073_AC-2:_… (1.19s)`; `ok github.com/GermanDZ/software-factory/tools/smoke 2.372s` |
| smoke | `make smoke` at eea1a97 | `smoke: pass` (gate.md `## Smoke` at 3b5811e: pass, exit 0) |

Both criteria are green on the base (54c1318) in `factory evidence T-073`. That is the base behaviour the item names: the fix landed in 9e32666 (T-050), and this item only pins it with a test (`docs/work-items/T-073.md` Why and Scope). To check the test would catch a regression, I extracted HEAD with `git archive` into a temporary directory outside the worktree, removed the unset block (`i=0` … `unset GIT_CONFIG_COUNT GIT_CONFIG_PARAMETERS`) from that copy's `smoke.sh` and ran `go test -count=1 ./tools/smoke` there. Both subtests failed (`--- FAIL: …/T-073_AC-1`, `--- FAIL: …/T-073_AC-2`, `FAIL github.com/GermanDZ/software-factory/tools/smoke 2.188s`). The test reaches the system: it runs the real `tools/smoke/smoke.sh` (the whole body of `make smoke`, `Makefile:42-43`) against a real bare repository whose `pre-receive` hook refuses pushes. `refusedHere` first proves that the variables do redirect a plain push, and the test then checks that the refusing repository received no ref. AC-1 puts the pushurl in the second pair (`KEY_1`), so it also covers the loop over every n.

## Earlier findings

| Finding (round's sha) | Now |
|-----------------------|-----|
| Not checked: origin/main could not be fetched in this session (no forge credentials), so the merge was against the last fetched tip (ship-notes) | left |
| Not checked: a done item's criteria must be named in a literal `t.Run("T-073 AC-n ...")` line; the test was restructured into two literal `t.Run`s (ship-notes) | left. 3b5811e changed only `smoke_test.go`, which I checked: same assertions, now in `smokeIgnores`, no behaviour change. |

## Findings

- Nit: docs/work-items/T-073/ship-notes.md:3: the summary says "No commit outside `docs/work-items` since that verdict", which 3b5811e made untrue; reword it at ship to name 3b5811e and this round.
