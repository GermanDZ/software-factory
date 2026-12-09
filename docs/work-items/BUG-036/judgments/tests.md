---
judge: tests
verdict: pass
sha: 92f5b95ff050bc8c390b6b5880fd37e93d23dd5e
step_hash: 3a0a46bb10a8
release: v0.3.1-0.20261208154759-b7be53b6750e
model: opus
effort: medium
---

## Criteria

| AC | Test (file:line) | Result line |
|----|------------------|-------------|
| AC-1 | `cmd/factory/statustest/released_test.go:98` (merged and closed), `:115` | `ok github.com/GermanDZ/software-factory/cmd/factory/statustest 4.163s`; on base every AC-1 subtest fails its assertion (reads `ready`, and `done` past a merged request) |
| AC-2 | `cmd/factory/statustest/released_test.go:134`, `:146`, `:154`, `:167` | `ok github.com/GermanDZ/software-factory/cmd/factory/statustest 4.163s`; green on base subtest by subtest (the file reads red there for AC-1 and AC-3): AC-2 describes the base's behaviour ("reads as today"), so these are regression guards, as they should be |
| AC-3 | `cmd/factory/statustest/released_test.go:177` | `ok github.com/GermanDZ/software-factory/cmd/factory/statustest 4.163s`; on base the brief reads the branch's copy and fails |
| smoke | `make smoke` | `smoke: pass` |

The tests run the factory command on a real clone and bare origin with a fake `gh` that gives the pull request's state and head; the assertions read `factory state` and `factory brief` output the engine produced (state, branch, the "commits past it" note, the item heading's ref and title). The head handed to the fake is a commit the fixture made, not an expected value. `internal/state`, `internal/brief`, `internal/tools`, `internal/runner`, every `cmd/factory` and `tools/...` package (git-start counts included) pass; `make lint` is clean.

Callers of `Engine.Ref` checked against the change (it now returns the base, still naming the branch, for a released item): `brief`, `merge` (a released item never reads `shipped`), `dashboard/view.go:299` (skips the base), `claim`, `push`, `openpr`, `replies`, `runner` use the name alone or read the base as `Of` does.

| Rule | Holds |
|------|-------|
| R-1 | held: `hasWork` and the verdicts' currency are unchanged; release compares the tip with the request's head (`merge-base --is-ancestor`), not a commit count |
| R-3 | held: the file is in `statustest`, `TestReleasedBranch` and each subtest call `t.Parallel()`; one helper is not prefixed (Nit below) |

## Earlier findings

| Finding (round's sha) | Now |
|-----------------------|-----|
| Not checked: `Engine.Ref` asks the forge for a claimed item's branch; a caller of `Ref` alone pays one lookup per claimed item; T-122 removes it (92f5b95) | left |
| Not checked, Pre-existing: a released item whose base copy says `parked` or `done` while the branch's does not is read past done and parked on the branch's copy (92f5b95) | left |

## Findings

- Nit: cmd/factory/statustest/released_test.go:196: the helper `itemHeading` (and the type `released`) carries no prefix of its file, as R-3 and gotchas ask so files from parallel branches compile together; rename to `relItemHeading` and `relRepo`.
