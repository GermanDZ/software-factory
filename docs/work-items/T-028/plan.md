# T-028 plan: The code review runs before the tests judge, so a ship that finds nothing new ships in one pass instead of sending the branch back

## Owner questions

None.

## Answers taken

- **The engine routes and grades nothing new** (D-001 §3, D-005): the change is two steps' text and the tests that read their rendered briefs. No state, field, tool or check is added; `verified`, `built`, `refuted` keep D-017's derivation.
- **A fix the ship makes outside `items_dir` still sends the branch back** (D-017 §1, D-024, BUG-008): the judge must see the code it vouches for. Only a finding the ship *leaves* stays out of the loop, under `## Not checked`.
- **How the ship tells what the build reviewed: the tests verdict's `sha`** (item Notes leave it to the plan; drafted below as D-NNN, agent's choice). The engine already checks that sha (D-017 §1: hex, names a commit, nothing outside `items_dir` changed since), so `verified` *means* the judge saw every line outside `items_dir` the head has; a sha the build writes into ship notes would be a second, unchecked record of the same thing. The build reviews before it ends, so the head the judge saw is the reviewed head plus the build's own test-first fixes, which the judge also saw.
- **The build reviews once, after the last stage it builds goes green** (agent's choice), not once per stage: AC-1's "after the stage's criteria pass and before the session ends" holds for every stage a session builds, and one review of the whole branch against the base costs one review instead of one per stage (BUG-010 made a build one session for every stage).
- **A refuted round reviews only its own fix commits**: `/code-review` on the commits since the refuted verdict's `sha` (read before the fix commit deletes the verdict, `steps/build.md:35`), not the whole branch again (agent's choice). The judge saw everything up to that sha after the first build's review.
- **What the build leaves goes in `<items_dir>/<ID>/ship-notes.md` under `## Not checked`** (agent's choice, the item's own first option): `factory pr` already reads that section into the pull request's Not checked (`internal/tools/pr.go:68-73`), so a finding the build leaves reaches the owner with no new file or code.
- **With no tests judge (`judges` not naming `tests`), the ship keeps running `/code-review` on the whole branch, as now** (agent's choice). AC-2 is about what the judge has not seen; with no judge, the ship's review and `sf-ac-reviewer` are the only independent reading, and a ship fix sends nothing back there. The build still reviews (AC-1 is unconditional), so such a repository pays two reviews; that is its existing cost plus one.

## Facts

- The build step has no review today: it goes from the tests (`steps/build.md:39-43`) to "Finish every stage" (`steps/build.md:45`), docs (`steps/build.md:50`) and "Done means" (`steps/build.md:56`). `/code-review` appears in no step but ship.
- The ship step runs `/code-review` on whatever it is pointed at, every time: "Either way, run `/code-review`." (`steps/ship.md:43`), after the `verified` / `built` / no-judge branches (`steps/ship.md:32-42`).
- A ship fix outside `items_dir` ends the session at `built` before `evidence` and `pr` (`steps/ship.md:44-50`); the step's `back: [built]` (`steps/ship.md:10`) lets the runner log it `sent back`.
- `verified` is a current `pass`: the verdict's sha names a commit and `OnlyItemsChangedSince(sha, ref)` holds (`internal/state/state.go:546`, `internal/state/state.go:573-581`), i.e. `git diff --name-only <sha> <ref> -- . ':(exclude)<items_dir>'` is empty (D-017 §1).
- So, today, a ship that reads `verified` after the gate has no change outside `items_dir` the judge did not see. Its `/code-review` reviews code the judge already passed, and any fix it makes is the send-back. T-029 (pending) would keep a verdict current across a clean base merge; then commits since the sha can include the base's own commits, which `--first-parent --no-merges` leaves out (see the build traps).
- The run log agrees with the item's count: `factory log --raw` ship entries show `sent back` for BUG-009 (1), BUG-010 (1), T-003 (1), T-018 (3), T-019 (1): 7, against 15 `advanced` or `sent back` ship entries (checked 2026-11-11).
- `factory pr` reads `ship-notes.md` at the head, puts its body above `## Evidence` and its `## Not checked` list items under the pull request's Not checked (`internal/tools/pr.go:68-73`, `splitNotChecked` at `internal/tools/pr.go:355`, the heading matched case-insensitively at `internal/tools/pr.go:351`). Only lines starting a list item are carried.
- Tests that pin today's ship wording: `internal/brief/brief_test.go:599` and `:610` ("Either way, run `/code-review`", in `TestTestsJudgeBrief` "T-009 AC-3…", `internal/brief/brief_test.go:575`, both in the brief and in `skills/sf-ship/SKILL.md`); `internal/brief/brief_test.go:123` (`/code-review`, `ship-notes.md`, `## Not checked` in the ship brief, "T-013 AC-4"); `steps/steps_test.go:190-221` (`TestTheShipStepSendsAnUnjudgedFixBack`, BUG-008 AC-3: "A fix outside `docs/work-items` sends the branch back to the tests\n   judge", "end the session before `factory evidence T-7` and `factory pr T-7`", line breaks included).
- Tests that pin the build wording: `cmd/factory/turn_test.go:19-58` (BUG-010 AC-1: "every stage the plan has left", "in the plan's order", "When a stage is named, build only that stage", "Finish every stage before you end the turn", "are the whole job", whitespace-flattened). The helpers `readFirstBrief` and `readFirstTiles` (`cmd/factory/readfirst_test.go:13-52`) run the real binary's `factory --json brief T-1 --step <step>` on a temp clone and split the brief into parts (`step`, `head`, `plan`, …).
- The docs that describe the ship's review: `docs/process.md:47` ("runs `/code-review`, fixes what they found"), `docs/architecture/scenarios.md:174` (scenario 6: "It runs `/code-review`, fixes what was found…"). Scenario 2 (`docs/architecture/scenarios.md:88-114`) and scenario 16 (`:381-410`) describe the build and the refuted round and say nothing of a review.
- The view this change lives in is the development view's step library: adding to a step uses the "A step" extension point (`docs/architecture/development-view.md:176`) and keeps the invariants "Steps are the only source; skills are generated" (`TestSkillsInSync`) and "Every state a step names is derived" (`TestStepsMatchTheGraph`) (`docs/architecture/development-view.md:162-170`). No `from`, `to` or `back` changes, so no state or graph change.
- D-021 §7 says "The step keeps the review (one numbered step, so the tests judge's verdict and the reviewer stay swappable there)"; that numbered step stays, with what it reviews narrowed. The new decision supersedes only the part that has ship review the whole branch when a judge runs.

## Stages

### Stage 1: the build reviews its branch before it ends (AC-1)

Change `steps/build.md`: a paragraph after the test-first paragraph and "Finish every stage" (`steps/build.md:39-48`), before "Update the docs" and "Done means", saying:

- once every stage this session builds is green (the named one, when one is named), run `/code-review` on the branch's diff against the base (`{{.Base}}`), before the done checks and before the session ends;
- on a refuted item, run it on the commits since the refuted verdict's `sha` instead, reading the sha before deleting the verdict;
- fix what it finds test-first like any other change (a failing test first where the finding is behaviour), committing as above;
- write what it leaves, each with the reason, as list items under `## Not checked` in `{{.Items}}/{{.ID}}/ship-notes.md`, and commit it; the ship keeps those lines.

Keep every phrase `TestBuildAsksForEveryStage` names. Then `go test ./steps -update`.

Test: `cmd/factory/turn_test.go` (or a new `cmd/factory/review_test.go`, helpers prefixed `review*` per the development view's naming rule), `t.Run("T-028 AC-1: …")` with the criterion's text. It renders the build brief through the real binary with `readFirstBrief` for a planned item (`stagedItem`, `stagedPlan`) and takes the `step` part with `readFirstTiles`. Asserts, on the whitespace-flattened step text: `/code-review` is present; it comes after "Finish every stage before you end the turn" and before "Done means"; it names "the branch's diff against the base" with `origin/main` (the rendered base); it names `docs/work-items/T-1/ship-notes.md` and `## Not checked`; it says fixes are test-first; and for a refuted round it names "the commits since" the verdict's `sha`. Also reads `skills/sf-build/SKILL.md` and checks it carries `/code-review` (so a stale skill fails here as well as in `TestSkillsInSync`).

Files: `steps/build.md`, `skills/sf-build/SKILL.md` (generated), the test file; `docs/architecture/scenarios.md` scenario 2 (a step and the new test name under Tests) and scenario 16 step 3 (the refuted round reviews its fix commits); `docs/process.md` §4 or §2 only if a sentence there describes the build's end (none does today; leave it). Leaves the ship step alone, so stage 1 merges on its own: the ship still reviews the whole branch, a review more than needed but nothing wrong.

### Stage 2: the ship reviews only what the judge has not seen (AC-2)

Change `steps/ship.md` step 2 (`steps/ship.md:32-43`). Replace "Either way, run `/code-review`." with:

- If it reads `verified`: list the branch's own commits outside `{{.Items}}` since the verdict's `sha`: `git log --first-parent --no-merges --oneline <sha>..HEAD -- . ':(exclude){{.Items}}'`. None (the usual case): the build's review and the judge cover the head; don't run `/code-review`, and say so in ship-notes.md's summary. Some: run `/code-review` on those commits only.
- Otherwise (no judge runs here): run `/code-review` on the branch, as now.

And in step 3 (`steps/ship.md:44-56`): a finding the ship leaves rather than fixes goes as a list item under `## Not checked` in ship-notes.md, with the reason, and does not send the branch back; only a fix outside `{{.Items}}` does. Keep the build's `## Not checked` lines when writing ship-notes.md (add to the section, don't replace the file). Keep every phrase `TestTheShipStepSendsAnUnjudgedFixBack` and `TestTestsJudgeBrief` "T-009 AC-3" name, except "Either way, run `/code-review`", which this stage replaces: update those two assertions (`internal/brief/brief_test.go:599`, `:610`) to the new wording, in the brief and in the skill. Then `go test ./steps -update`.

Test: `internal/brief/brief_test.go` `TestTestsJudgeBrief`, a new `t.Run("T-028 AC-2: …")`. It builds a real verified item with `testsFixture` and `judge(t, dir, "pass", …)` (as "T-009 AC-3" does, `internal/brief/brief_test.go:575-612`), runs `Build(e, "T-7", "")` and asserts the ship brief: names `/code-review` on "the commits since" the verdict's `sha`, with `--first-parent --no-merges` and the `':(exclude)docs/work-items'` pathspec; says not to run it when there are none; says a finding it leaves goes under `## Not checked` and "does not send the branch back"; and no longer says "Either way, run `/code-review`". Checks the same phrases (with `$0` and `<items_dir>`) in `skills/sf-ship/SKILL.md`.

Files: `steps/ship.md`, `skills/sf-ship/SKILL.md` (generated), `internal/brief/brief_test.go`; `docs/process.md:47` (§5: the ship reviews what the judge has not seen; with no judge, the branch); `docs/architecture/scenarios.md:174` (scenario 6's steps, and the new test under its Tests); the decision drafted below; the trap below into `docs/gotchas.md#steps-and-skills`. Leaves `internal/tools/pr.go`, the engine, the judge step and `agents/sf-ac-reviewer.md` alone.

## Decisions to record

### D-NNN — The build runs the code review before the tests judge; the ship reviews only the commits the judge has not seen

(Take the id with `factory next-id D` in stage 2, which makes it true; stage 1 can cite it as T-028's plan.)

**Date**: (the build's date)

**status**: proposed

**Accepted by**: (none yet). Origin: T-028's plan, under D-005 ("Decide, record, go on"); every point is the agent's choice.

**Context**: since T-019, 7 of 15 ship steps in the run log ended `sent back`, five of them because the ship's own `/code-review` found something and its fix, outside `items_dir`, made the tests verdict stale (D-017 §1), so the judge and the ship ran again; three of those five fixes were then refuted or broke the gate. D-021 §7 has the ship run the review on the whole branch, after the judge has passed it.

**Decision**:

1. The build step runs `/code-review` on the branch's diff against the base once every stage it builds is green, before its done checks and before it ends. A build answering a refuted verdict reviews only the commits since that verdict's `sha`. It fixes what it finds test-first, and writes what it leaves, with the reason, as list items under `## Not checked` in `<items_dir>/<ID>/ship-notes.md`, which `factory pr` already carries into the pull request.
2. The ship tells what the judge has seen by the tests verdict's `sha`, which the engine checks (D-017 §1), not by a sha the build records. Reading `verified`, it reviews only the branch's own commits outside `items_dir` since that sha (`git log --first-parent --no-merges <sha>..HEAD -- . ':(exclude)<items_dir>'`), and none when there are none. With no tests judge, it reviews the branch as before.
3. A finding the ship leaves goes under `## Not checked` and sends nothing back; a fix outside `items_dir` still sends the branch back to the judge (D-024).
4. Measure: the ship steps' `sent back` count and the judge reruns in `factory log` for the items after this one, against 7 of 15.

**Consequences**: every build pays one review (opus, the build's model) and every refuted round one review of its fixes; a verified ship usually pays none. A repository with no tests judge pays two reviews per item. The build session's turn is longer by one review. The review's fixes are made where a test-first step and the judge follow them.

**Supersedes**: the part of D-021 §7 that has the ship run `/code-review` on the whole branch when a tests judge runs; the rest of §7 stands.

## Verification

- Stage 1: `go test -count=1 ./cmd/factory -run 'TestBuildAsksForEveryStage|T-028'` (or the new test's name), `go test -count=1 ./steps`, then `make lint test`.
- Stage 2: `go test -count=1 ./internal/brief -run TestTestsJudgeBrief`, `go test -count=1 ./steps -run 'TestTheShipStepSendsAnUnjudgedFixBack|TestSkillsInSync'`, then `make lint test`; `make check` before ending (the architecture test checks the new test names quoted in scenarios.md).
- Manual: `bin/factory brief T-028 --step build` shows the review paragraph between the tests and "Done means"; `bin/factory brief T-028 --step ship` shows the `git log --first-parent --no-merges` line under `verified` and no "Either way". Run the `git log` line by hand in this worktree against a known sha to check its pathspec quoting renders and runs in zsh and sh.
- Afterwards (not in this item): `factory log --raw | grep '"step":"ship"'` for the next items' `sent back` count.

## For the build session

- **`/code-review` takes "the current diff, or a PR number/branch/path target"**, per its skill description; a commit range is not a listed target. The ship's "review those commits" passes the range as text (`/code-review <sha>..HEAD`, or names the commits): say it in words the session can act on, and in the build don't rely on the skill reading the base by itself: name `{{.Base}}`. With no level given the skill "reuses the level you typed last"; a headless session has none, as ship today.
- **`git log <sha>..HEAD` after the gate's merge lists the base's commits too.** Only `--first-parent` keeps it to the branch's own line, and `--no-merges` drops the gate's merge commit. Today a merge that brings code makes the verdict stale (the item reads `built` and the ship ends before step 2's review), so the list is empty in practice; T-029 would change that, and this line is what keeps the ship from re-reviewing the base's commits then. A conflict resolved by hand lives in the merge commit, which `--no-merges` hides: that case is stale today and T-029 covers only a clean merge.
- **The pathspec quoting renders inside a Go template and a Markdown code span**: `':(exclude){{.Items}}'` is fine (no literal `{{`), but check the generated `skills/sf-ship/SKILL.md` shows `<items_dir>` there.
- **The build must read the refuted verdict's sha before its fix commit deletes `judgments/tests.md`** (`steps/build.md:35-37`); say so in the step, or the refuted round has no boundary and falls back to the whole branch.
- **ship-notes.md is now written by two steps.** Step 3 of ship says "list with the reason in ship-notes.md under `## Not checked`; above it, a short summary…" (`steps/ship.md:53-56`); a ship that writes the file from scratch drops the build's lines. Make the ship step say to add to the file. `splitNotChecked` carries only list-item lines (`internal/tools/pr.go:355`), so the build writes `- ` items.
- **Changing ship step 2 breaks `internal/brief/brief_test.go:599` and `:610`** by design; update them in the same commit, don't loosen `TestTheShipStepSendsAnUnjudgedFixBack`, whose phrases (with their line breaks) must survive the edit to step 3.
- Gotcha to write in `docs/gotchas.md#steps-and-skills`: "The build reviews, the ship reviews only what the judge has not seen (T-028): a ship that reads `verified` with no commit outside `items_dir` since the verdict's sha runs no `/code-review`; a review left out of the build shows up as a finding nobody makes, not as a failing test."
- Stale docs to fix in the stage that makes them stale: `docs/process.md:47` and `docs/architecture/scenarios.md:174` (stage 2); scenario 2 and scenario 16 step 3 (stage 1).

## Read first

- `steps/build.md`
- `steps/ship.md`
- `docs/process.md#5-ship-and-merge`
- `docs/process.md#7-the-step-library-and-the-skills`
- `docs/architecture/scenarios.md#2-a-session-builds-an-item-by-hand-from-its-brief`
- `docs/architecture/scenarios.md#6-ship-merge-done`
- `docs/architecture/scenarios.md#16-a-built-item-is-judged-before-ship`
- `docs/architecture/development-view.md#for-the-next-milestones`
- `docs/gotchas.md#steps-and-skills`
- `docs/gotchas.md#writing-tests`
