---
judge: tests
verdict: pass
sha: b1ff56564012e13e92b73f04ac49d325d6aba702
step_hash: 5def8a236b95
release: v0.4.2-0.20270102161133-54b9086be49c
model: opus
effort: medium
---

## Criteria

| AC | Test (file:line) | Result |
|----|------------------|--------|
| AC-1 | cmd/factory/statustest/briefwhere_test.go:98, :120, :143, :156, :171, :192, :207, :222, :237 | pass; red on base by failed assertion; mutants 6/7. Real clones of a bare origin; the printed command is run through `sh -c` from another directory, with a space and a quote in the path, then branch, upstream, tip and the note's absence are read back; :120 runs the built binary |
| AC-2 | cmd/factory/statustest/briefwhere_test.go:255, :269 | pass; red on base by failed assertion; mutants 6/7. The claim and its worktree are made by `factory claim`, and the note is read from stderr |
| AC-3 | cmd/factory/statustest/briefwhere_test.go:280, :325, :350 | pass; red on base by failed assertion; mutants 6/7. For the claimed cases stdout is compared with the brief printed in the worktree, where no note is made; for the unclaimed one it is searched for the note. `--json` is decoded and a fake `claude` records the prompt `factory step` gives |
| smoke | `make smoke` | `smoke: pass` |
| wider tests | `go test` on cmd/factory and its six command-test packages, internal/tools, internal/brief, tools/process | ok. A first run through `make test-fast FAST_PKGS=...` failed TestNextIDReadsWhatBranchesHold in tools/process; the same package run by `go test` without that override passes, so it is not counted against the branch |
| by hand | the branch's `factory brief` in this checkout | no note for BUG-059 on its own branch; for T-155 `no branch claims T-155, which is done` |

## Earlier findings

No earlier tests verdict exists on this branch; these are the lines left under Not checked.

| Finding (round's sha) | Now |
|-----------------------|-----|
| Nit: a branch whose pull request was squash-merged or closed is still said to claim the item (ship-notes.md) | left: `Engine.Ref` documents that it still names such a branch, for claim and the worktree to reuse |
| Nit: the printed command does not run `commands.worktree` (ship-notes.md) | left: AC-1 asks for one command, and D-293 states it under Consequences |

## Review rules

| Rule | Holds |
|------|-------|
| R-3 | held: the new file is in statustest, its helpers are prefixed `where`, the test and its subtests call `t.Parallel()` |
| R-4 | held: the note is returned and printed on the command's own stderr writer; only git children are started, through the package's existing helper |

## Docs and decisions

| Check | Result |
|-------|--------|
| Decisions | D-293 is new and supersedes nothing; no accepted decision is edited |
| Docs | the development, logical and process views and docs/gotchas.md are updated with the change |
| Item status | `in-progress`, no more than the tests show |

## Findings

- no findings
