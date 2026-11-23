# T-076 plan: A build that stops again on an item whose criteria the revise left unchanged goes to the owner judge after a set number of stops, not back to build

## Owner questions

None.

## Answers taken

- What counts as "the revise did not change it": the item's `acceptance` list, its strings compared trimmed and in order, at the item blob each stop pinned. Not the blob, not the findings text, since the engine never grades prose (item Notes, first draft; D-001, D-005). Written as D-NNN below.
- The limit reuses `judge_rounds`; no new adapter field (item Notes, second draft; T-055, D-078). D-NNN.
- An owner `answered` restarts the count from its commit, and a `person` after the last stop reads `needs-person`, the same as `Engine.rounds` (item Notes, third draft; T-055 AC-5, D-078). D-NNN.
- The owner judge's options for this loop are T-046's four plus "rewrite the criteria" and "pass it to a person" (item Notes, fourth bullet; T-046, D-054 §2).
- D-116 §7 is superseded in part by the new decision. D-116 gets a `**Superseded in part by**: D-NNN, for §7` line, the form D-035 and D-079 use. The rest of D-116 stands.
- Agent's choices made here, under D-005 §3, all in D-NNN below. (a) Stops are counted on the branch's first-parent line since the base (`<ref> --not <base>`, as `Engine.Earlier` reads), not over the whole history. (b) A historical stop counts only if its sha was current at its own commit. (c) A stop rewritten at the same item sha is a rerun, not a new stop. (d) An item that does not parse at a stop's commit breaks the chain. (e) The `build` and `judge-owner` steps' `back`/`to` lists widen so the runner reads the new routes as moves.

## Facts

- A current `spec-mismatch` stop is read first on the branch and routes `unready`, next `sf-revise-item`, unconditionally: `internal/state/state.go:836-840` (`stop := e.stopped(...)`; `case stop: s.State, routedNext = Unready, "sf-revise-item"`; `s.Missing = nil`).
- `Engine.stopped` reads only the current `stop.md`. It checks kind, sha form and currency against the item blob (`e.current`) and appends "the build stopped: …" plus the findings as notes: `internal/state/stop.go:54-84`. Nothing reads its history today.
- `Engine.current(sha, ref, path)` is a prefix test against the blob at `ref:path`: `internal/state/state.go:1609-1616`. A revise's edit to the item file therefore stales the stop it follows. So in any fixture only the last stop is current, as the item's last Note says.
- `verdictHistory` runs one `git log --first-parent --diff-merges=first-parent --reverse --name-only` and then one `cat-file` per version: `internal/state/rounds.go:36-75`. It parses each version's frontmatter into `Verdict`, and `Verdict` has no `kind` field (`internal/state/state.go:906-917`). A stop's `kind` is lost unless the version keeps its raw body or parses it as `Stop` (`internal/state/stop.go:18-24`).
- `Engine.rounds`, the model for the new count: `answered` in `owner.md` resets, `person` after the last round is kept, and a fail at the last subject (`sameSubject`, a prefix either way) is a rerun that replaces findings and keeps the first commit: `internal/state/rounds.go:87-122`, `166-171`.
- `Engine.Earlier` reads "since the base" with revs `[ref, "--not", base]`: `internal/state/rounds.go:135-136`.
- `roundsRoute` holds the shared part of the route: limit from `Adapter.Rounds()` (`<= 0` means off), `s.Rounds = rs`, the note "the %s judge failed it in %d rounds, at <subject> (<commit>), …: the owner judge decides", and the person check against the current `owner.md`: `internal/state/rounds.go:179-211`. Its note wording is judge-specific, so the build-stop route needs its own sentence.
- `Adapter.Rounds()` is 3 when `judge_rounds` is unset and otherwise its value: `internal/adapter/adapter.go:345-350`.
- `e.next` sends `NeedsOwner` to `sf-judge-owner` when the owner judge runs: `internal/state/state.go:1626-1628`. `routedNext` overrides `e.next` only when set (`internal/state/state.go:724-734`), so the new route leaves it `""`.
- `State.Rounds` is already in `status --json` (`internal/state/state.go:125-128`, `json:"rounds,omitempty"`). `Round` has `Judge`, `Subject`, `Commit`, `Findings`: `internal/state/rounds.go:16-22`.
- The brief's rounds part is worded for a judge: "The %s judge failed it in %d rounds in a row" and "### Round %d: the %s judge at %s (verdict commit %s)": `internal/brief/brief.go:189-203`. `judge-owner` reads `rounds` (`steps/judge-owner.md:12`).
- `steps/judge-owner.md:122-182` covers the spec and tests loops only (T-055, T-046). Its `to` (`steps/judge-owner.md:11`) lacks `building`, `commented` and `conflicted`, the states a branch with work can read once the owner judge's item edit stales the stop.
- The runner counts a session as `sent back` only when it ends in one of the step's `back` states (`internal/runner/runner.go:473-476`). Otherwise, outside `to`, it resumes or is stuck (`:486-497`). `steps/build.md:12` is `back: [unready]`, so a third stop that reads `needs-owner` would be resumed as a failed build.
- `items.Item.Acceptance` is the raw list (`internal/items/items.go:32`). `items.Parse` parses a blob (`internal/items/items.go:180`).
- Existing tests to model on: `internal/state/stop_test.go:9-62` (`stopRecord`, `itemBlob`, `claimedRepo`, `TestBuildStopRules`), `internal/state/rounds_test.go:43` (`TestJudgeRounds`), `cmd/factory/statustest/stop_test.go:13-64` (`stopClone`, `commitPush`, `stopFile`, `TestBuildStop`), and `cmd/factory/statustest/rounds_test.go:32,87,148,155` (`TestJudgeRoundsInStatus`, `TestJudgeRoundsInBrief`, `ownerAnswered`, `TestOwnerJudgeOptions` with `brief T-7 --step judge-owner`).
- Stale text this changes: `docs/architecture/logical-view.md:253` ("Build stops are not counted toward `judge_rounds` … only `factory run`'s budget caps"), `docs/architecture/scenarios/T-070.md:13` (same sentence), `docs/architecture/process-view.md:232` ("Bounded": `judge_rounds` per judge's fix loop), `docs/design.md:53,56,102,109` (the needs-owner and unready rows, the graph line, the loop paragraph), and `docs/architecture/logical-view.md:117,149,182` (the needs-owner row, `back`, `judge_rounds`).

## Stages

### Stage 1: the engine counts unchanged stops and routes the last to the owner judge (AC-1, AC-2, AC-3, AC-4)

Changes:
- `internal/state/stop.go`: add `Engine.stopRounds(ref, id) ([]Round, *Verdict, error)`. It walks `stop.md` and `judgments/owner.md` since the base (`verdictHistory([]string{ref, "--not", e.Adapter.Base}, stopPath, ownerPath)`), oldest first. Have the version keep its raw body (or add a small variant) so a stop version parses as `Stop`. For each stop version, skip it if it was deleted, does not parse, is another kind, has a bad sha, or its sha is not a prefix of the item blob at its own commit (`e.current(sha, c.commit, itemPath)`). A sha with the same subject as the last stop (prefix either way) is a rerun: replace the findings, keep the first commit. Otherwise parse the item at `c.commit` (`items.Parse`), and compare its `Acceptance` (each string trimmed, in order) with the last stop's. If they are equal, append. If they differ, or either does not parse, restart at this stop. `owner.md` `answered` resets to none. `person` after at least one stop is kept, and a new stop clears it, as `rounds` does. Each `Round` gets `Judge: "build"`, `Subject` = the pinned item sha, `Commit` = the stop commit, and `Findings`.
- `internal/state/rounds.go`: split `roundsRoute` so the limit check, `s.Rounds`, the person check and the decides wording are shared, and the round source and the note sentence are parameters. The spec and tests notes stay byte-for-byte (T-055's tests assert them). The build-stop note: `the build stopped on it %d times with its criteria unchanged, at <item sha7> (stop <commit7>), …: the owner judge decides` (`the owner decides` without the owner judge).
- `internal/state/state.go:838`: `case stop:` calls the new route first. With `ok`, `s.State = n`, `routedNext` stays `""`. Otherwise it reads `Unready, "sf-revise-item"` as now. `s.Missing = nil` either way. Only a current stop pays for the history walk.
- `steps/build.md`: `back: [unready, needs-owner, needs-person]`. `steps/judge-owner.md` `to`: add `building, commented, conflicted`. Then `go test ./steps -update` (skills regenerate).
- The decision file D-NNN, and the `**Superseded in part by**` line on D-116.
- Views in the same commit: `docs/architecture/logical-view.md` (needs-owner row; `Engine.Of` order paragraph at :134; `back` row; `judge_rounds` row; the known limit at :253 rewritten), `docs/architecture/process-view.md:232` (Bounded), `docs/design.md:53,56,102,109`, `docs/architecture/scenarios/T-070.md` (a step 6 for the count, the Guarantees sentence, and the new tests), and the T-076 tests added to scenario T-070's Tests list. A second scenario file is not needed: this is T-070's flow with one more branch.

Tests (how they reach the system):
- `cmd/factory/statustest/stopcount_test.go` (new), `TestBuildStopCount`, runs the built `factory` binary on a fixture clone, as `TestBuildStop` does. Each stop is committed with `stopFile("spec-mismatch", <blob>)`, and each revise is an edit of the item's Notes line only, then a push:
  - "T-076 AC-1: three spec-mismatch stops with unchanged criteria, the last current, read needs-owner, next sf-judge-owner, in status and status --json, with the stops and the last stop's findings; two read unready, next sf-revise-item". It asserts the note names each stop's commit7 and item sha7, that `rounds` in the JSON has three entries with `judge: build`, and that the text status line reads needs-owner.
  - "T-076 AC-2: a revise that changed the acceptance list between the first and second stops restarts the count: three stops read unready, next sf-revise-item". The first revise edits one AC's text. A second case adds a criterion, and a third removes one.
  - "T-076 AC-3: judge_rounds 5 reads unready at three unchanged stops and needs-owner at five; judge_rounds 0 never reads needs-owner". The adapter is written with `judge_rounds:` in the fixture.
  - "T-076 AC-4: an owner answered after the stops reads unready, next sf-revise-item, while the stop is current and its usual next once stale; three further unchanged stops read needs-owner again; an owner person after the last stop reads needs-person". This one uses `ownerAnswered` from `rounds_test.go` and an owner `person` file.
- `internal/state/stop_test.go`, `TestBuildStopCountRules` (in-package, on `claimedRepo`), covers the edges. A rewritten stop at the same item sha is one stop. A stop of another kind in the history is skipped. A stop whose sha was stale at its own commit does not count. A stop merged in from the base does not count. With the owner judge out of `judges:`, the route reads `needs-owner`, next `owner`.
- `internal/runner/buildstop_test.go`, `TestABuildThatStops`, gets a case: "a build session whose third unchanged stop reads needs-owner is sent back, not resumed". This shows the `back` change is what the runner reads.

Leaves alone: how a stop is written and read under the limit (`stopped`'s notes), the spec and tests round counting and their notes, the brief, and the judge-owner step's text (stage 2).

### Stage 2: the owner judge's brief and step for a build-stop loop (AC-5)

Changes:
- `internal/brief/brief.go:189-203`: when `s.Rounds[0].Judge == "build"`, the part reads `The build stopped on it %d times with its criteria unchanged; each stop's findings, oldest first.`, with `### Stop %d: at item %s (stop commit %s)`. The judges' wording is unchanged.
- `steps/judge-owner.md`: a new `### An item the build stopped on judge_rounds times` after the rounds section (`:122`), for the note "the build stopped on it <n> times". It names the options, each with the state it ends at:
  1. Build again with a call the build reads: write it in the item's Notes, which stales the stop; next `sf-build`.
  2. Rewrite the criteria, so the stop is stale and the count restarts at the next changed list.
  3. Re-plan: rewrite the plan's stages, with a Notes line so the stop goes stale.
  4. Split, as T-046's split.
  5. Park.
  6. Pass it to a person, naming the D-054 §2 case or "an artifact only a person can produce" (T-051's case). Rewriting the criterion as `[tried]` (D-085) is the alternative.

  The verdict is `answered` with `sha` = `git hash-object` of the item after the last edit, or `person`. The judge changes nothing outside `items_dir`. Update the closing "`factory state` reads …" sentence. Run `go test ./steps -update`.
- `docs/architecture/scenarios/T-070.md`: the owner judge's step and the stage-2 tests. `docs/architecture/logical-view.md` "Steps, skills and briefs" if it describes the rounds part's wording.

Tests:
- `cmd/factory/statustest/stopcount_test.go`, `TestBuildStopOwnerBrief`, "T-076 AC-5: factory brief <ID> --step judge-owner for an item the build stopped on three times shows every stop's findings under its commit and item sha, and names build again with a call, rewrite the criteria, re-plan, split, park and pass it to a person". It runs the binary on the AC-1 fixture, as `TestOwnerJudgeOptions` does.
- `internal/brief/rounds_test.go`, `TestRoundsBrief`: a case that a judge's rounds keep "The <judge> judge failed it" wording.

Leaves alone: the spec and tests loop sections of `judge-owner.md`, and `revise-item`.

## Decisions to record

### D-NNN — A build that stops on an item whose `acceptance` list the revise left unchanged counts toward `judge_rounds`; the `judge_rounds`-th such stop in a row reads `needs-owner`, next `sf-judge-owner`

**Origin**: T-076's Notes (three drafts) and plan. Every point is the agent's choice under D-005 §3.

**Context**: D-116 §7 kept build stops out of `judge_rounds`. Its Consequences admit that a build that stops again and again is capped only by `factory run`'s budget. T-051's build stopped 10 times on one finding while `sf-revise-item` answered 8 times that the criteria stand: 18 steps and $8.98 with nothing built.

**Decision**:
1. A **stop** is a version of `<items_dir>/<ID>/stop.md` on the branch's first-parent line since the base. It must have `kind: spec-mismatch`, and its sha must be current at its own commit. A version at the last stop's item sha is a rerun that replaces its findings. A deleted file, another kind, a bad or stale sha, or one that does not parse is skipped.
2. A stop **repeats** the last when the item's `acceptance` list at its commit equals the list at the last stop's: the same strings, trimmed, in order. Any other list, or an item that does not parse, starts the count again at that stop. The engine compares data, never the findings' prose (D-001).
3. The limit is `judge_rounds` (3 when unset, `0` for no limit); there is no new field. When the current stop is the `judge_rounds`-th in a row, the item reads `needs-owner`. The next step is `sf-judge-owner`, or the owner when `judges:` leaves the owner judge out. The note names each stop's item sha and commit, the last stop's findings stay in the notes, and `State.Rounds` carries every stop with `judge: build`.
4. An owner `answered` in `judgments/owner.md` restarts the count from its commit. A `person` committed after the last stop, while `owner.md` still says `person`, reads `needs-person`. Both work as for the judges' rounds (D-078).
5. The `build` step's `back` gains `needs-owner` and `needs-person`. The `judge-owner` step's `to` gains `building`, `commented` and `conflicted`.

**Consequences**: a build-stop loop costs at most `judge_rounds` builds and revises before the owner judge decides. The steps `build` and `judge-owner`, their skills, the brief's rounds part, the logical and process views, design.md and scenario T-070 change.

**Supersedes**: D-116 §7 (in part).

## Verification

- `make test-fast` while working. `go test -count=1 ./internal/state -run 'TestBuildStop|TestJudgeRounds'` for stage 1's in-package tests, and `go test -count=1 ./cmd/factory/statustest -run 'TestBuildStop|TestJudgeRounds|TestOwnerJudgeOptions'` for the command tests. Also run `./internal/runner -run TestABuildThatStops` and `./internal/brief -run TestRoundsBrief`.
- `go test ./steps -update`, then `make skills`. A clean `git status` afterwards shows no drift.
- `make check` before pushing. It includes `tools/process` (the scenarios' test names, the views naming the code, conformance).
- Manual check: `bin/factory status --json --all` on this repository shows no item's state changed. No item here holds a current stop with three unchanged versions. `git log --oneline -- docs/work-items/T-051/stop.md` on the base shows T-051's history, which is merged and so is not counted (since the base).

## For the build session

- `verdictHistory` parses into `Verdict`, which drops `kind`. Keep the raw body on `version`, or parse stop versions as `Stop`, but don't add `kind` to `Verdict`, since a verdict has none.
- The T-055 tests assert the spec and tests notes' exact text ("the %s judge failed it in %d rounds"). Keep those sentences when you split `roundsRoute`.
- In a fixture, each revise must change the item file (a Notes line) or the earlier stop never goes stale. Take each stop's sha with `git hash-object` after the previous revise commit. A stop written at the same blob is a rerun, not a stop.
- The runner case matters. Without `back: [.., needs-owner, needs-person]` the third stop is resumed as a failed build (`internal/runner/runner.go:473-497`), which is the spend this item removes.
- The gotcha to add to `docs/gotchas.md` under "The engine reads git": "**A build stop counts toward `judge_rounds` only when the `acceptance` list is unchanged since the last stop** (T-076, D-NNN). A revise that edits only Notes or Scope is a repeat. Stops are counted since the base, a rerun at the same item sha is one stop, and an owner `answered` restarts the count. The history walk runs only when a stop is current."
- Remove the stale sentences listed in Facts' last bullet in the same commit as the code.
- Use `make next-id P=D` for the decision's id at build time. Add D-116's `**Superseded in part by**` line in the same commit.

## Read first

- `internal/state/stop.go`
- `internal/state/rounds.go`
- `docs/architecture/scenarios/T-070.md`
- `docs/architecture/scenarios/T-055.md`
- `docs/architecture/scenarios/T-046.md`
- `docs/architecture/logical-view.md#states-and-the-graph`
- `docs/architecture/logical-view.md#steps-skills-and-briefs`
- `docs/architecture/logical-view.md#for-the-next-milestones`
- `docs/architecture/process-view.md#for-the-next-milestones`
- `docs/decisions/D-116.md`
- `docs/decisions/D-078.md`
- `docs/gotchas.md#the-engine-reads-git-not-your-checkout`
