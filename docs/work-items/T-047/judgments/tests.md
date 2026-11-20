---
judge: tests
verdict: pass
sha: 2d93ca08eb25441e770752304e717c31a1165211
step_hash: c2caaee33505
release: v0.1.1-0.20261120180711-0577980bafec
model: opus
effort: medium
---

## Criteria

| AC | Test (file:line) | Result line |
|----|------------------|-------------|
| AC-1 | `cmd/factory/prtest/severity_test.go:48`, `:96`, `:117` (`TestPRCarriesTheVerdictsFindings`: the binary's `state` reads `verified → sf-ship`, the fake `gh`'s recorded body holds each line once with `(tests judge: <Severity>)`, a ship-notes bullet already holding it stands for it, a second `forge: none` run adds no commit, a stale pass or a fail carries nothing); On base red (fails) | `ok  github.com/GermanDZ/software-factory/cmd/factory/prtest 8.615s` |
| AC-2 | `internal/brief/chained_test.go:84` (the brief through `brief.Build` and `skills/sf-ship/SKILL.md` lack the copy sentence and keep "List there too each earlier round's finding you leave unfixed, with its reason."); On base red (fails) | `ok  github.com/GermanDZ/software-factory/internal/brief 5.429s` |
| AC-3 | `cmd/factory/statustest/severity_test.go:115` (a fail with Nit, Important, bare and Pre-existing lines: `--json state` notes, `factory status` and the build brief's `- Note:` lines in job-then-rest order, and the build brief's ship-notes sentence); On base red (fails) | `ok  github.com/GermanDZ/software-factory/cmd/factory/statustest 2.735s` |
| AC-4 | `internal/brief/chained_test.go:102` (the runner's brief: `sf-item`'s steps, `factory next-id T`, `factory new item <NEW>`, `docs/<NEW>-file`, "filed as <NEW>"; the skill: `factory file "<the line>"`); On base red (fails) | `ok  github.com/GermanDZ/software-factory/internal/brief 5.429s` |
| smoke | `make smoke` | not runnable in this session: `git push -q origin main` to the smoke's own temporary origin fails with `fatal: '.git/factory/no-push/nowhere.git' does not appear to be a git repository`, because the session's environment sets `remote.origin.pushurl` through `GIT_CONFIG_KEY_0` (the runner's push lock, D-096). The script never got to the factory binary, so this says nothing about the branch; the ship's gate runs the smoke outside the lock |

`go test -count=1 ./internal/state ./steps` is green too (`ok … internal/state 23.737s`, `ok … steps 0.513s`), so the step-to-skill drift check and `state.Severity`'s unit tests hold.

## Earlier findings

No tests verdict was written on this branch before. The build left these two lines under `## Not checked` in `ship-notes.md`, both in 601aa5d, and no commit since has changed the files they name:

| Finding (round's sha) | Now |
|-----------------------|-----|
| Nit: internal/tools/pr.go: a passing verdict's every `- ` or `* ` body line is carried, not only those under `## Findings` (601aa5d) | left: the reason holds (`Verdict.Findings` reads the whole body for every judge, D-017 §4), and `pr.go` has not changed since |
| Nit: docs/decisions/D-122.md: the id was taken while the fetch failed (601aa5d) | left: the ship's fetch settles it; D-122 has only the owner judge's commit since, and that commit does not touch the id |

## Review rules

| Rule | Holds |
|------|-------|
| R-1 | held: `hasWork` and the verdicts' currency are untouched. `state.go` adds `Verdict.Standing` and `refutedNotes`, notes only, and routes nothing |
| R-2 | held: `steps/build.md` and `steps/ship.md` change with their skills, and `go test ./steps` is green. No new `{{.Field}}` was added, and the judgment lists stay at their counts |
| R-3 | not held, in part: `cmd/factory/prtest/severity_test.go` is in `prtest` and calls `t.Parallel()` first, but its helpers are named `findingsVerdict` and `notChecked`, and its constants `nitLine` and `preLine`, none with the file's own prefix (see the Nit) |
| R-4 | held: `internal/tools/pr.go`'s `carryFindings` and `testsSection` print nothing and start no child |
| R-7 | held: under `internal/brief` only `chained_test.go` changes. No part is added and nothing is read from a working tree |

Docs: the logical view's verdict row, the development view, `design.md`, `docs/gotchas.md` (the corrected sentence and a new severity gotcha), the T-054 scenario's step 5 and a new T-047 scenario all describe the change. D-079 is appended to with a `Superseded in part by: D-122` line and not rewritten. D-122 is `accepted` by an owner verdict whose `sha` equals the decision's blob (`9fe4cae`). The item's `status: in-progress` claims nothing past what the tests show.

## Findings

- Nit: cmd/factory/prtest/severity_test.go:11: the helpers `findingsVerdict` and `notChecked` and the constants `nitLine` and `preLine` carry no prefix of the file's own (R-3), so a parallel branch's `prtest` file with a generic `notChecked` would collide at compile time; rename them with a `sev` prefix (`sevVerdict`, `sevNotChecked`, `sevNit`, `sevPre`)
