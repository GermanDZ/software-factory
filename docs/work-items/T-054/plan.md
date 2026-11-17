# T-054 plan: An item's reviews are chained, not stacked; the tests judge, the acceptance reviewer and /code-review each get the earlier rounds' findings and fix commits, and every finding carries a severity, so only an Important one sends the item back

## Owner questions

None.

## Answers taken

- The engine never grades a finding's severity; the judge writes `verdict:` and the engine reads only that (D-001, D-005 §1, §2). Routing of a tests verdict is unchanged (D-017 §2, §4), so AC-6 holds by keeping `Engine.tested` as it is.
- The tests judge writes only `pass` or `fail`, and only the verdict file (D-017 §3, §6). A `Nit` or `Pre-existing` line stays in the verdict; the ship copies it under `ship-notes.md`'s `## Not checked` and never writes a verdict.
- The ship reviews only commits since the verdict's `sha`, and leaves findings under `## Not checked` without sending the branch back (T-028; `steps/ship.md:36-46`, `:66-72`). This item adds what those reviews are told, not when they run.
- A new part of the brief is the logical view's extension point "A part of the brief": a `reads` key and a block in `brief.Build` guarded by `wants`, closed with `mark` (`docs/architecture/logical-view.md:231`). Invariant kept: a verdict reaches the model only as a file on the item's branch the engine reads (logical view, "Invariants a change must not break"); the brief reads it from git, never from a worktree (`internal/brief/brief.go:6-7`).
- The item's draft decisions (three severities, the line format, no severity reads as `Important`, only `Important` fails) are taken as written; see D-079 below.
- Where the item's draft said the earlier round is carried "as files and commits the brief names ... unless the plan finds the brief already inlines judgments": the brief already inlines judgments (the `rounds` part, `internal/brief/brief.go:149-163`, T-055; a refuted item's findings as notes, `internal/state/state.go:752-753`). So the earlier rounds' findings are inlined, capped, with the files and the commit range named too (agent's choice, D-079 §5).

## Facts

- The rule to replace is in two places: the judgment bullet `steps/judge-tests.md:17` ("The verdict is fail exactly when a finding stands") and the body `steps/judge-tests.md:92-94` ("Write `verdict: fail` exactly when a finding stands"). The verdict template's finding line is `steps/judge-tests.md:89` (`- <file:line>: <what fails>; <the smallest fix>`). No decision states the rule (checked: `grep -rn "exactly when a finding" docs/decisions` finds nothing).
- `steps/judge-tests.md:11` reads `[item, plan, decisions, read_first]`; `steps/ship.md:11` reads `[item, plan, read_first, missing]`; `steps/build.md:10` reads `[item, plan, decisions, items, read_first, missing]`. `judge-tests.md` has 7 judgment bullets, `ship.md` 7, `build.md` 6; `steps.parse` refuses outside 3 to 8 (`steps/steps.go:119-120`), so judge-tests and ship can take at most one more bullet each: replace, don't add, where possible.
- The ship's review step is `steps/ship.md:36-56`: on `verified` it reads the verdict and runs `/code-review` only on `<sha>..HEAD` (`:40-46`); with no judge it starts sf-ac-reviewer and `/code-review` (`:54-56`). Left findings go under `## Not checked` in `ship-notes.md`, keeping the build's lines (`:66-72`). Nothing in it passes earlier findings to either reviewer.
- The build's refuted case is `steps/build.md:33-38`; its `/code-review` and `## Not checked` paragraph is `steps/build.md:64-73`.
- `agents/sf-ac-reviewer.md:48-49` ends "Report one line per finding: file:line, what fails, the smallest fix. If there are none, say "no findings"." `TestTheTestsJudgeCarriesTheReviewersRubric` (`steps/steps_test.go:235-275`) requires every numbered question and every `- ` bullet of the agent, word for word, in the judge step; the closing "Report one line" paragraph is neither, so it may differ, but a `- ` bullet added to the agent must be copied into `steps/judge-tests.md`.
- `Verdict.Findings` takes every `- ` and `* ` line of the body (`internal/state/state.go:694-705`); a severity prefix just travels inside the string. `Engine.tested` routes on `verdict` only: current `pass` reads `verified`, current `fail` `refuted` with the findings as notes, capped at 10 (`internal/state/state.go:746-758`, `findingNotes` `:944-953`). Nothing reads a finding's text.
- `Engine.rounds` (`internal/state/rounds.go:35-118`) already walks `judgments/<judge>.md` on ref's first-parent history with one `git log` and one `git cat-file --batch`, skipping deletions and unparsable files; it keeps only `fail`s since the last `pass` and is called only from `roundsRoute` when a current fail is at the limit (`rounds.go:135-148`). So `State.Rounds` is empty for a `built` item the judge is owed, and the `rounds` part never shows for sf-judge-tests or sf-ship. An earlier round for AC-1 is any version of the verdict, a `pass` included (its `Nit` lines matter), so it needs its own reader on the same walk.
- The brief's `## The rounds` part is `internal/brief/brief.go:149-163`; `wants` is `brief.go:584`. `brief` already imports `internal/tools` (`brief.go:20`).
- `## Not checked` lines are read by `splitNotChecked` (`internal/tools/pr.go:418-439`), unexported; it returns the section's `- `/`* ` lines.
- The ship's commit range command for code since the verdict is `git log --first-parent --no-merges --oneline <sha>..HEAD -- . ':(exclude){{.Items}}'` (`steps/ship.md:42`), asserted by T-028 AC-2's test (`internal/brief/brief_test.go:618-680`); reuse the same text for AC-1 so the two stay one command.
- Fixtures to reuse: `testsRoundsFixture` (`internal/brief/rounds_test.go:58-78`) builds a branch with n fail verdicts, each deleted by a build commit; `testsFixture` and `judge` (`internal/brief/brief_test.go:419-467`); the binary is driven by `factory(t, dir, args...)` (`cmd/factory/main_test.go:90`) as in `TestJudgeRoundsInBrief` (`cmd/factory/rounds_test.go:84-111`), and `readFirstBrief` (`cmd/factory/readfirst_test.go:13`) renders a brief by step through the binary with its parts (`cmd/factory/review_test.go:15-40`).
- The logical view lists the step `reads` keys and the brief's parts in two places: `docs/architecture/logical-view.md:145` and `:151`. Both must name the new part.
- Next free decision id at planning: D-079 (`factory next-id D`); take it again in the build, right before writing.

## Stages

### Stage 1: a severity on every finding, fail only on Important (AC-5, AC-6)

Changes:
- `steps/judge-tests.md`: replace judgment bullet 17 with "The verdict is fail exactly when an `Important` finding stands (a line with no severity is read as `Important`); a pass says "no findings" or lists only `Nit` and `Pre-existing` lines." Change the template's finding line to `- Important: <file:line>: <what fails>; <the smallest fix>`. Replace the paragraph at `:92-94` with: every finding line carries one severity first, `Important`, `Nit` or `Pre-existing`, defined as D-079 §1; a finding against a criterion's outcome is always `Important`; `verdict: fail` exactly when an `Important` finding stands, so a `Nit` or `Pre-existing` finding alone never sends the branch back; a line with no severity is read as `Important`; a pass with no findings keeps `- no findings`.
- `steps/ship.md` and `steps/build.md`: one sentence each, where findings are written (ship step 3 `:66-68`; build `:33-35` and `:71-73`), that every finding line carries one severity, `Important`, `Nit` or `Pre-existing`, and a line with no severity is read as `Important`.
- `agents/sf-ac-reviewer.md:48-49`: "Report one line per finding, its severity first (`Important`, `Nit` or `Pre-existing`): ...; a line with no severity is read as `Important`." Keep it a paragraph, not a `- ` bullet (see Facts on the rubric test).
- `go test ./steps -update` for `skills/sf-judge-tests`, `sf-ship`, `sf-build`.
- D-079 written (`docs/decisions/D-079.md`, `proposed`).
- Docs: `docs/design.md` "Judges" paragraph (line 106, the tests judge's sentence) gains the severity rule; the logical view needs no change in this stage.

Tests (`cmd/factory/severity_test.go`, new, through the binary):
- "T-054 AC-5: …" renders `factory brief T-1 --step judge-tests`, `--step ship` and `--step build` with `readFirstBrief` (or `factory(t, dir, "brief", …)`) and asserts each step part names `Important`, `Nit` and `Pre-existing` and says a line with no severity is read as `Important`; for judge-tests, that `verdict: fail` is written exactly when an `Important` finding stands and that a `Nit` or `Pre-existing` finding alone never sends the branch back, and the judgment no longer contains "exactly when a finding stands". Reads `agents/sf-ac-reviewer.md` from the repository and asserts the same three names and the no-severity rule.
- "T-054 AC-6: …" in the same file: a fixture branch whose `judgments/tests.md` is today's format (`verdict: fail`, `- x_test.go:3: assertion echoes input; assert on output`, no severity) runs `factory state T-7` and reads `refuted`, next `sf-build`, with the finding line verbatim as a note; the same with `verdict: pass` and `- Nit: x.go:1: name`, reads `verified`, next `sf-ship`. And the briefs' "read as `Important`" sentence (asserted once here for the judge, so AC-6 stands without AC-5's test). The manual half (this repository's items read the same as at the base) is under Verification.

Leaves alone: `internal/state` (no routing change), `Verdict.Findings`, `factory pr`'s Tests judge section, the spec, questions and owner judges.

### Stage 2: the tests judge gets the earlier rounds (AC-1)

Changes:
- `internal/state/rounds.go`: split the walk at `:37-87` into `verdictHistory(ref, paths ...string)` returning each version oldest first (commit, path, parsed `Verdict`, deleted or not); `rounds` keeps its exact behaviour on it (T-055's tests stay green). Add `Engine.Earlier(ref, id, judge string) ([]Round, error)`: every non-deleted, parsable version of `judgments/<judge>.md` with a `pass` or `fail` and a valid sha, a rerun at the same subject (`sameSubject`) replacing the earlier one, oldest first; `Round` gains `Verdict string` (json `verdict,omitempty`) so a pass round shows as one. No change to `Of`, `tested` or any state.
- `internal/tools/pr.go`: export `NotChecked(notes string) []string` (a wrapper over `splitNotChecked`'s second result).
- `internal/brief/brief.go`: a new part `earlier`, after `rounds` and before `step`, when `wants(st, "earlier")`. Heading `## Earlier rounds`. For each of the last 5 rounds from `e.Earlier(ref, id, "tests")`: `### The tests judge at <sha7>: <verdict> (verdict commit <commit7>, read it with `git show <commit7>:<items>/<ID>/judgments/tests.md`)` and its findings, at most 10, then a line naming the rest in that file; older rounds counted in one line. Then `### Left under Not checked` with `<items>/<ID>/ship-notes.md`'s `## Not checked` lines at the ref (`e.Show` + `tools.NotChecked`), when there are any. Then the fix commits: `git log --first-parent --no-merges --oneline <latest sha>..HEAD -- . ':(exclude)<items>'`. With neither a verdict in history nor Not checked lines: "None: the branch's history holds no earlier tests verdict and `ship-notes.md` has no `## Not checked` lines." A git error is a line in the part, never the brief's error (D-001).
- `steps/judge-tests.md`: `reads` gains `earlier`; the body gains, before "For each AC-n": read `## Earlier rounds` above; for each earlier finding (an `Important` one and each Not checked line) say in the verdict whether it is fixed, still stands, or was wrongly raised, in a table `## Earlier findings` (a table, not `- ` lines, since every `- ` line is read as a finding; `docs/gotchas.md`'s tests-verdict gotcha); one that still stands is also a finding line. Fit within 8 judgment bullets (one added: "Each earlier round's finding is marked fixed, still stands or wrongly raised.").
- `go test ./steps -update`.
- Docs: `docs/architecture/logical-view.md:145` (the `earlier` key) and `:151` (the `earlier` part in the parts list); `docs/architecture/scenarios/T-054.md`, new: the trigger (a judge or ship brief for an item with a tests verdict in its history), the path (`Engine.Earlier`, `brief.Build`'s `earlier` part), the guarantees (no state change, read from git) and the tests; `docs/architecture/development-view.md:38-39` names `tools.NotChecked`; the design doc's tests-judge sentence (`docs/design.md:106`) says the judge reads the earlier rounds.

Tests:
- `cmd/factory/earlier_test.go` (new, through the binary): "T-054 AC-1: …" with a clone where the branch holds two fail verdicts in its history (each deleted by a build commit, `testsRoundsFixture`'s shape moved or copied into `cmd/factory`) and a `ship-notes.md` with a `## Not checked` line; `factory brief T-7 --step judge-tests` has `## Earlier rounds`, both rounds' shas and findings, the Not checked line, the `git log … <last sha>..HEAD -- . ':(exclude)docs/work-items'` command, and the instruction to say of each whether it is fixed, still stands or was wrongly raised. A second subtest with a branch with no verdict ever and no ship-notes: the part reads "None: …". A third: a `pass` verdict at an older head with a `Nit` line shows as a round with `pass`.
- `internal/state/rounds_test.go`: T-055's tests unchanged and green (the refactor's guard); one unit test of `Earlier` (rerun at the same subject collapses; a pass is kept; a deleted file is skipped).

Leaves alone: `State.Rounds` and the owner judge's `rounds` part; `factory status` output.

### Stage 3: the ship hands the earlier rounds to its reviewers (AC-2, AC-3, AC-4)

Changes:
- `steps/ship.md` `reads` gains `earlier` (the same part as stage 2, so the ship session has the findings and the range to hand on; agent's choice).
- `steps/ship.md` step 2: wherever it starts sf-ac-reviewer or runs `/code-review` (`:45-46` and `:54-56`), it passes them the findings of the rounds before them on the item (the tests verdict at `{{.Items}}/{{.ID}}/judgments/tests.md`, the build's `## Not checked` lines in `ship-notes.md`, both under `## Earlier rounds` above) and the fix commits since (the range there); and tells both not to raise again a finding an earlier round left under `## Not checked` with a reason, unless a commit since that round changed the file the finding names.
- `steps/ship.md` step 3 (`:66-72`): list under `ship-notes.md`'s `## Not checked` each earlier finding left unfixed, with its reason, and copy there every `Nit` and `Pre-existing` line of the tests verdict, whether it passed or failed.
- Replace judgment bullet `:18` ("The reviewer's findings are fixed, or listed with the reason they were left; none is dropped.") with one that also covers the earlier rounds' findings and the verdict's `Nit` and `Pre-existing` lines, so the count stays 7 (stage 1 adds none to ship).
- `go test ./steps -update`.
- Docs: `docs/process.md` §4 needs no change; `docs/architecture/scenarios/T-054.md` gains the ship's half.

Tests (`internal/brief/brief_test.go`, beside T-028 AC-2, through `brief.Build` on a real git fixture, as T-028's are): `testsFixture` plus `judge(t, dir, "pass", "Nit: x.go:1: name")` gives a `verified` item; `Build(e, "T-7", "")` is sf-ship.
- "T-054 AC-2: …": the step part tells the session to hand sf-ac-reviewer and `/code-review` the findings of the rounds before them (naming the tests verdict and the `## Not checked` lines) and the fix commits since; and the brief has the `earlier` part with the verdict's `Nit` line.
- "T-054 AC-3: …": the step tells both not to raise again a finding left under `## Not checked` with a reason unless a commit since changed the file it names.
- "T-054 AC-4: …": the step tells the session to list each earlier finding it leaves unfixed with its reason under `## Not checked`, and to copy every `Nit` and `Pre-existing` line of the tests verdict there, passing or failing.
Each also checks `skills/sf-ship/SKILL.md` carries the same sentence (as T-028 AC-2 does).

Leaves alone: what `factory pr` writes, `/code-review` itself, when the ship merges (D-071).

## Decisions to record

### D-079 — A finding carries a severity, only an Important one fails a tests verdict, and each review round reads the earlier rounds

**Date**: (the build's date)

**status**: proposed

**Accepted by**: nobody yet. Origin: T-054's item and plan; every point is the agent's choice under D-005.

**Context**: the tests judge, the ship's sf-ac-reviewer and `/code-review` each started from nothing, and any finding failed a tests verdict (`steps/judge-tests.md`, "The verdict is fail exactly when a finding stands"), so taste and defects the base already had cost a judge and a ship each. No decision stated that rule; it lived in the step.

**Decision**:

1. Every finding line of the tests judge, sf-ac-reviewer, `/code-review` as the ship and build record it, and `ship-notes.md`'s `## Not checked` carries one severity (agent's choice, the source's vocabulary): `Important`, a defect in what the item changes that a criterion, a test or a user would trip on; `Nit`, taste, naming or wording that changes no behaviour; `Pre-existing`, a defect the base already has, which may be filed as its own item with `factory file`. A finding against a criterion's outcome is always `Important`. A numeric score was rejected: no session would apply it consistently.
2. A line is written `- <Severity>: <file:line>: <what fails>; <the smallest fix>`, the severity first (agent's choice). A line with no severity is read as `Important`, so every verdict written before keeps its meaning.
3. The tests judge writes `verdict: fail` exactly when an `Important` finding stands; a `Nit` or `Pre-existing` finding alone never sends the branch back. The judge decides the severity; the engine reads only `verdict:` and grades nothing (D-001, D-005). This replaces the step's former rule and supersedes no decision.
4. A `Nit` or `Pre-existing` line stays in the verdict, which only the tests judge writes (D-017 §6); the ship copies it under `ship-notes.md`'s `## Not checked`.
5. The briefs of sf-judge-tests and sf-ship read a new part, `earlier` (`## Earlier rounds`): every earlier version of the tests verdict on the branch's first-parent history (`Engine.Earlier`, a rerun at the same subject counted once, a pass kept), the last five with up to ten findings each and the rest named by file and commit, the `## Not checked` lines of `ship-notes.md`, and the command listing the branch's commits outside `items_dir` since the latest verdict's sha (agent's choice: the brief already inlines judgments, T-055, so it inlines these too, capped, and names their files).
6. The tests judge says of each earlier finding whether it is fixed, still stands or was wrongly raised, in a table, not in `- ` lines. The ship hands sf-ac-reviewer and `/code-review` the earlier findings and the fix commits, and tells them not to raise again a finding left under `## Not checked` with a reason unless a commit since changed the file it names (agent's choice).

**Consequences**: a branch whose only findings are `Nit` or `Pre-existing` passes the judge and ships in one pass, its findings in the pull request's Not checked. Risk: a judge may grade down to pass; point 1's rule on a criterion's outcome is the guard, and a retrospective (D-050) can count `Nit` lines a later round raised as `Important`. The spec, questions and owner judges are unchanged.

**Supersedes**: nothing.

## Verification

- Stage 1: `go test -count=1 ./steps ./cmd/factory -run 'TestTheTestsJudgeCarriesTheReviewersRubric|T-054|Severity'`; `go test ./steps -update` leaves no diff after; then manual AC-6 check: build the base's binary (`git worktree add /tmp/t054-base origin/main && (cd /tmp/t054-base && make build)`) and compare `factory status --all --offline` from both binaries on this repository; the STATE and NEXT columns are identical (`diff <(/tmp/t054-base/bin/factory status --all --offline | awk '{print $1,$2,$3}') <(bin/factory status --all --offline | awk '{print $1,$2,$3}')`), T-054's own row aside. Remove the temporary worktree after.
- Stage 2: `go test -count=1 ./internal/state ./internal/brief ./internal/tools ./cmd/factory`; T-055's `TestJudgeRounds*` stay green. Manual: on this repository, `bin/factory brief T-055 --step judge-tests` (a branch with tests verdicts in history, if still present; else any done item's branch) shows `## Earlier rounds`; `bin/factory brief --json T-054 --step judge-tests` lists an `earlier` part and the parts still tile the text.
- Stage 3: `go test -count=1 ./internal/brief -run 'T-054|T-028'`; `make skills` leaves no diff.
- Every stage: `make check` (lint, test, build; it fails when a view stops naming the code or skills drift).

## For the build session

- `steps/judge-tests.md` and `steps/ship.md` have 7 judgment bullets each; 8 is the cap (`steps/steps.go:119-120`). Stage 1 replaces judge-tests' bullet 17, stage 2 adds one there (8), stage 3 replaces ship's bullet 18. Adding a second one to judge-tests breaks `steps.parse`.
- Don't add a `- ` bullet to `agents/sf-ac-reviewer.md` for the severities: `TestTheTestsJudgeCarriesTheReviewersRubric` would then require it word for word in the judge step. Keep the severities in the closing paragraph.
- The judge's new "earlier findings" block in its verdict must be a table: every `- ` line of the verdict body is a finding (`Verdict.Findings`), so a bulleted "fixed" list would send the item back. Write this into `docs/gotchas.md`'s tests-verdict gotcha (the one ending "the step puts them in a table").
- The verdict template inside `steps/judge-tests.md` is in a fenced block; the example finding line there with `Important:` is fine, but the prose must not start a line with `- Important` outside the fence in a way a reader copies into the Criteria table.
- Phrases the T-028 tests assert verbatim in `steps/ship.md` (`internal/brief/brief_test.go:636-650`: "A finding you leave rather than fix goes, with the reason, as a list item under `## Not checked` in …, and does not send the branch back", "keeping the build's `## Not checked` lines", the `git log … <sha>..HEAD` command) must survive stage 3's edits; insert sentences around them, don't reword them.
- `rounds` must keep its behaviour after the split into `verdictHistory`; run `go test ./internal/state -run Rounds` before and after the refactor.
- `brief.Parts` must still tile the text: close the new part with `mark("earlier")` right after it, before `## The step` is written (`internal/brief/brief.go:163-164`); update the `Part` comment at `brief.go:41-42`.
- The `earlier` part reads at `ref` (the item's branch, the local one when strictly ahead), as everything else in the brief; a `git log` failure is a line in the part, not an error.
- Write `docs/architecture/scenarios/T-054.md` as its own file (D-052), never a numbered one.

## Read first

- `docs/architecture/logical-view.md#steps-skills-and-briefs`
- `docs/architecture/logical-view.md#for-the-next-milestones`
- `docs/architecture/scenarios/T-055.md`
- `docs/design.md#judges-d-005`
- `docs/gotchas.md#steps-and-skills`
- `docs/gotchas.md#writing-tests`
