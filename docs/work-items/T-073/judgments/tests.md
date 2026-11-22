---
judge: tests
verdict: pass
sha: 79a42a040e3fa000640c0f7854e98c518723b127
step_hash: 3a0a46bb10a8
release: v0.2.1-0.20261122193841-84315acb810a
model: opus
effort: medium
---

## Criteria

| AC | Test (file:line) | Result line |
|----|------------------|-------------|
| AC-1 | `tools/smoke/smoke_test.go:86` `TestSmokeIgnoresGitConfigEnvironment/T-073 AC-1: …` | `--- PASS: …/T-073_AC-1:_… (1.01s)`; `ok github.com/GermanDZ/software-factory/tools/smoke 2.127s` |
| AC-2 | `tools/smoke/smoke_test.go:95` `TestSmokeIgnoresGitConfigEnvironment/T-073 AC-2: …` | `--- PASS: …/T-073_AC-2:_… (0.99s)`; `ok github.com/GermanDZ/software-factory/tools/smoke 2.127s` |
| smoke | `make smoke` at 79a42a0 | `smoke: pass` (gate.md `## Smoke` at 0a23e68: pass, exit 0) |

`factory evidence T-073` at 79a42a0 reads both criteria green on the base (84315ac). That is the base behaviour the item names: the fix landed in 9e32666 (T-050) and this item only pins it with a test (`docs/work-items/T-073.md` Why and Scope). Round 1 showed the test fails with the unset block removed from `smoke.sh`, and `smoke_test.go` is unchanged since round 2 (eea1a97). The test runs the real `tools/smoke/smoke.sh` against a bare repository whose `pre-receive` refuses pushes, first proves the variables redirect a plain push (`refusedHere`), and checks the refusing repository got no ref. The only fix commit since eea1a97, 79a42a0, deletes `docs/architecture/development-view.md-e`, a sed backup the base merge 9153f8e had committed; no `*-e` file remains tracked, and the branch's diff outside `docs/work-items` is again `development-view.md` (the `tools/smoke` row and the `make smoke` line, both current) and `smoke_test.go`.

## Earlier findings

| Finding (round's sha) | Now |
|-----------------------|-----|
| Nit: ship-notes.md:3 summary says "No commit outside `docs/work-items` since that verdict", untrue after 3b5811e (eea1a97) | fixed in 0a23e68: the summary names round 2 and 3b5811e |
| Not checked: origin/main could not be fetched in this session, so the merge was against the last fetched tip (ship-notes) | left |
| Not checked: a done item's criteria must be named in a literal `t.Run("T-073 AC-n ...")` line; restructured into two literal `t.Run`s (ship-notes) | left: `smoke_test.go` unchanged since eea1a97 |

## Findings

- Nit: docs/work-items/T-073/ship-notes.md:3: "No commit outside `docs/work-items` since eea1a97" is untrue again: the merge 9153f8e committed `docs/architecture/development-view.md-e` and 79a42a0 removed it; reword at ship to name 79a42a0 and this round.
