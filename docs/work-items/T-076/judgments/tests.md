---
judge: tests
verdict: pass
sha: 09c86217c3ef895ed4b9c92825b00319220793ac
step_hash: 3a0a46bb10a8
release: v0.2.1-0.20261123085422-a21c4ab079ee
model: opus
effort: medium
---

## Criteria

Every criterion's test runs the factory command in-process on a real fixture clone with a bare origin (`newStopLoop`), commits each stop and revise through git, and asserts the engine's own output: the state and next, notes naming the shas and commits the fixture's git produced, `status --json`'s `rounds`, and the rendered judge-owner brief. `factory evidence T-076` reads every one red on the base (a21c4ab) with the branch's tests laid over it, each a failed assertion (unready, next sf-revise-item, where the criterion wants needs-owner), not `does not build`. So none passes without the change.

| AC | Test (file:line) | Result line |
|----|------------------|-------------|
| AC-1 | `cmd/factory/statustest/stopcount_test.go:140` `TestBuildStopCount/T-076 AC-1` (two stops read unready with no loop note; three read needs-owner, next sf-judge-owner; the note names each stop's sha7 and commit7; only stop 3's findings are in the notes; `rounds` has three `judge: build` entries; the text status line) | `ok github.com/GermanDZ/software-factory/cmd/factory/statustest 25.617s`; evidence: pass, On base red (fails) |
| AC-2 | `cmd/factory/statustest/stopcount_test.go:183` `TestBuildStopCount/T-076 AC-2` (edited, added and removed subcases; also shows the third stop after the change reads needs-owner) | same run, pass; evidence: pass, On base red (fails) |
| AC-3 | `cmd/factory/statustest/stopcount_test.go:208` `TestBuildStopCount/T-076 AC-3` (`judge_rounds: 5`: unready at 3 and 4, needs-owner at 5; `judge_rounds: 0`: unready at 6) | same run, pass; evidence: pass, On base red (fails) |
| AC-4 | `cmd/factory/statustest/stopcount_test.go:227` `TestBuildStopCount/T-076 AC-4` (answered gives unready with the stop current and building, next sf-build, once it is stale; three further stops read needs-owner and name only the later stops; a person after three stops reads needs-person, next person) | same run, pass; evidence: pass, On base red (fails) |
| AC-5 | `cmd/factory/statustest/stopcount_test.go:262` `TestBuildStopOwnerBrief/T-076 AC-5` (`brief T-7 --step judge-owner`: build-worded rounds part, `### Stop n: at item <sha7> (stop commit <commit7>)` in order with each stop's findings, and the six options in the build-stop section) | same run, pass; evidence: pass, On base red (fails) |
| smoke | `make smoke` | `smoke: pass` |

Supporting runs: `go test -count=1 ./internal/state ./internal/brief ./internal/runner ./steps ./tools/process` were all `ok`. `TestBuildStopCountRules` covers reruns, other kinds, stale shas, unparsed items, a base merge's stop or owner verdict, and the owner judge being left out. `TestABuildThatStops` covers the build's `back` reading the third stop as sent back. `TestRoundsBrief` keeps the judges' wording. `steps` shows no skill drift.

## Earlier findings

No earlier tests verdict is on this branch. One line was left under `## Not checked`.

| Finding (round's sha) | Now |
|-----------------------|-----|
| Nit: internal/state/stop.go: a stop rewritten at the last stop's item sha after an owner `person` keeps the `person` (ship-notes, a48365c) | left: no commit since a48365c changes `internal/state/stop.go`, and the reason (D-078 §4's rule applied unchanged; a build is never routed to a `needs-person` item) stands |

## Checks changed

`steps/judge-owner.md` (+54 −1) is named by D-138, which the branch adds. §5 widens the step's `to` with `building`, `commented` and `conflicted`. The Consequences name the `judge-owner` step and its skill as changed for the new build-stop section. Its reasons (the states a branch with work can read once the owner judge's edit stales the stop) match the step's closing sentence.

## Review rules

| Rule | Holds |
|------|-------|
| R-1 | held: `internal/state/state.go` changes only the `case stop:` route. `hasWork` and the verdicts' currency are untouched. |
| R-2 | held: `skills/sf-judge-owner/SKILL.md` changes with `steps/judge-owner.md`, `go test ./steps` passes (no drift), and `.ID`, `.Items` and `.Runner` are existing `steps.Ctx` fields. |
| R-6 | held: the new judge-owner section numbers its options and asks for no `- ` list in a verdict. |
| R-7 | held: there is no new brief part. The existing `rounds` part changes its wording only when `Rounds[0].Judge == "build"`, and it is still read through the engine. |

## Findings

- Nit: internal/state/stop.go:93: the `stopRounds` doc comment is broken mid-sentence ("(of either / file), a deleted / file"); reflow the paragraph.
