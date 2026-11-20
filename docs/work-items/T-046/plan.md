# T-046 plan: When a judge's rounds run out, the owner judge can re-plan, split or park the item as well as build again

## Owner questions

None.

## Answers taken

- Four options, what each edits and the state each reads through come from the item's Scope and its two draft decisions; they are written as decisions D-A and D-B below (agent's choice under D-005, D-054 §2: none of the five person cases holds).
- No new state, field or engine check (item's Out, D-001). Park reads through the existing `parked` (`internal/state/state.go:786`), a split through the existing `built` (`internal/state/state.go:1026-1031`). The only runner change is stage 2's push of filing branches, a tool the runner already runs after `factory file` (T-041, D-096); it routes nothing and checks nothing.
- The rounds rule, `judge_rounds` and the brief's `## The rounds` part are T-055's and stay as they are (D-078); `## Earlier rounds` is T-054's (D-079 §5).
- Under the runner the owner judge files the later slices in its own session, following `sf-item`'s steps, rather than through a nested `factory file`, and the runner pushes them (D-C below, agent's choice). Reason in Facts: a nested `factory file` inside a locked session cannot push. The step text still names `factory file` as the way a slice is filed by hand.
- Park is for an item whose Why no longer holds (or that another item now covers), not for D-054 §2's cases: those are `person`, as the step already says (`steps/judge-owner.md:31-41`). This narrows the item's first draft ("Park only for D-054 §2's cases or when the item's Why no longer holds") so the two routes do not overlap (agent's choice, in D-A).
- A re-plan keeps `tests.md`: the code did not change, so the old `fail` stays current, the item reads `refuted`, next `sf-build`, and the build answers the findings against the rewritten plan and deletes the verdict in its fix (D-017 §6). Deleting it would send unchanged code to a judge for a fourth identical round (agent's choice, in D-A).

## Facts

- The owner judge's text for a judge's loop is `steps/judge-owner.md:122-153` ("### An item a judge failed `judge_rounds` times"): for the tests loop it allows only "draft the call the build should follow" (`:134-140`). That is the item's claim, and it matches the code.
- The step's `to:` is `[judged, needs-person, planned, claimed, ready, built, verified, shipped, unready, refuted]` (`steps/judge-owner.md:11`): **`parked` is not in it.** A park would read `parked`, the runner would count the step not advanced and resume the session up to `retries` times, then mark it stuck. Stage 1 adds `parked`. `built` (a split) is already there.
- The rubric's line "for an item nothing outside its plan, item file and verdict" (`steps/judge-owner.md:18`) does not cover deleting `tests.md` or filing items on other branches; stage 1 rewords it.
- `brief.Build` renders every step with `Runner: true` (`internal/brief/brief.go:611`), and the step body has no condition around the rounds section, so `factory brief <ID> --step judge-owner` (`cmd/factory/internal/cli/cli.go:401-410`) prints the whole section for any item; AC-1's test reads it there.
- A branch's own `status: parked` reads `parked` before anything else on the branch: `case it.Status == "parked"` (`internal/state/state.go:786-788`) returns before the plan, work, verdict and rounds reads (`:827-848`). So AC-2 holds in the engine today; stage 1 adds the test.
- `NextReady` lists only items whose status is `pending` or `in-progress` (`internal/state/state.go:1583`), so `factory next` (`cmd/factory/internal/cli/cli.go:437-451`) never offers a parked item; `runner.pick` takes only a `Next` starting `sf-` or a `ready` item (`internal/runner/runner.go:846-862`). BUG-015's test already checks `NextReady` for a base park on a stale branch (`internal/state/stale_test.go:53-63`), not for a park on the claiming branch.
- With `tests.md` deleted and work and every criterion named, `Engine.tested` returns `built` with the note "no tests verdict at the branch's head" (`internal/state/state.go:1026-1031`); `roundsRoute` is called only on a current `fail` (`:1053`). So a split reads `built`, next `sf-judge-tests`, today; AC-3 holds in the engine once the narrowed criteria are still named by tests (`s.Missing`, `:822`).
- A spec verdict is read only on `ready` and `claimed` (`Engine.spec`, `internal/state/state.go:811`, `:847`), so the split's edit to the item file, which makes `judgments/spec.md` stale, does not route a branch with work.
- An owner `answered` restarts the count (`internal/state/rounds.go:105-106`), so after any of the four the item gets `judge_rounds` rounds again (T-055).
- **A nested `factory file` cannot push from a runner session.** Every session but adopt's runs in `lockedEnv` (`internal/runner/runner.go:1139-1141`, `:1274-1314`): credential variables dropped and `remote.origin.pushurl` set, through `GIT_CONFIG_*`, to a path that does not exist (`:1287`). A `factory` process the session starts inherits that environment; its `pushFiled` runs the `push` tool (`internal/runner/runner.go:1027-1048`), whose `git push … origin` (`internal/tools/push.go:54`) goes to that path. The filing session's branch stays local, `File` returns "filing did not leave a new item" (`internal/runner/runner.go:958-961`), and a local `docs/<ID>-file` then claims the new id and makes `factory run` abort on it (gotchas, "A filing branch left local claims its item"). This was read from the code, not run. `factory retro`'s nested filings have the same failure (`steps/retro.md:46-52`); that is pre-existing (below).
- The runner already pushes and opens the pull request for every new item a session left on a local branch, after `factory file`'s session: `pushFiled(entry, known)` (`internal/runner/runner.go:1019`, `:1027-1048`), `known` being the ids the engine read before the session (`:997-1003`). `open-pr` opens a pull request only for `docs/<ID>-file` and `docs/<ID>-judge` (`internal/tools/openpr.go:21-27`). `runner.Step` runs the step's `after` tools at `internal/runner/runner.go:423`, then rereads the state; it calls no `pushFiled`.
- The owner judge's item route is listed in `docs/architecture/process-view.md:238` ("done on `planned`, `needs-person`, `unready` or `refuted`"), without `built` or `parked`; `docs/design.md:109` says the judge "rewrites the item or records a decision the build follows"; `docs/architecture/scenarios/T-055.md` step 6 says the same. All three go stale with this item.
- Test homes: `cmd/factory/statustest/rounds_test.go` (`roundsClone`, a spec loop on the base, `:13-28`; the real binary through `factory(t, dir, …)`) and `internal/brief/rounds_test.go` (`testsRoundsFixture`, a tests loop on a branch, `:55-73`). Runner sessions are faked with a shell script as `Runner.Claude` (`internal/runner/file_test.go:18-44`, `:47-60`).

## Stages

### Stage 1: the four options in the owner judge's step (AC-1, AC-2)

Changes:

- `steps/judge-owner.md`: rewrite "### An item a judge failed `judge_rounds` times", the tests-loop bullet, into four named options, each with what it edits and the state it reads:
  1. **Build again with notes**: draft the call under the plan's `## For the build session` (today's text); reads `refuted`, next `sf-build`.
  2. **Re-plan**: rewrite the plan's stages or its reading of the failed criterion; keep `tests.md`; reads `refuted`, next `sf-build`, which builds the revised plan.
  3. **Split**: narrow the item's `acceptance` to a first slice its built code already meets, delete `judgments/tests.md` in the same commit, file each later slice as a new item (as `factory file` does; under the runner, by `sf-item`'s steps in this session, on its own `docs/<NEW>-file` branch from a worktree outside the item's, removed after the commit), and name the new ids in the original's Notes; reads `built`, next `sf-judge-tests`.
  4. **Park**: set `status: parked` in the item file on its branch; the branch and its verdicts stay as the record; reads `parked`, which nothing offers.
  With the rule for choosing (D-A) and the person route unchanged. The spec-loop bullet is unchanged.
- Same file: add `parked` to `to:` (`:11`); reword the rubric line `:18` so a split's `tests.md` deletion and filing branches are allowed; extend the closing "Then `factory state` reads" sentence (`:150-153`) with `built` (next `sf-judge-tests`) and `parked`.
- `skills/sf-judge-owner/SKILL.md`: regenerated with `go test ./steps -update`, never edited.
- Tests:
  - `cmd/factory/statustest/rounds_test.go`: a `testsRoundsClone(t, n)` helper (a claimed, built T-7 on a pushed branch with n tests fails, as `internal/brief/rounds_test.go:55-73` builds it), and `TestOwnerJudgeOptions` with
    - "T-046 AC-1: factory brief <ID> --step judge-owner for an item the tests judge failed in 3 rounds names build again, re-plan, split with factory file, and park": runs the binary's `brief T-7 --step judge-owner`, checks the state's note "the tests judge failed it in 3 rounds" (`factory state`/`status --json`) and that the brief's rounds section names the four options, `factory file` and `status: parked`.
    - "T-046 AC-2: after an owner answered and status parked on the branch, factory state reads parked and factory next does not offer it": commits `owner.md` (`answered`, sha the last fail's commit) and the item with `status: parked`, pushes, runs `factory state T-7` (reads `parked`) and `factory next` (does not print T-7; with nothing else ready it exits with "no item or decision is ready").
  How the tests reach the system: the real `factory` binary on a cloned fixture with a pushed branch, as `TestJudgeRoundsInBrief` does.
- Docs in the same commit: `docs/architecture/process-view.md:238` (the owner judge on an item is also done on `built` and `parked`); `docs/design.md:109` (the four options); `docs/architecture/scenarios/T-046.md`, a new scenario (trigger: a tests fail at `judge_rounds`; path: the four options and the state each reads; tests: the T-046 test names), and `docs/architecture/scenarios/T-055.md` step 6 pointing to it; decisions D-A and D-B written as files (`proposed`).

Leaves alone: `internal/state` (no derivation changes), the rounds count, the spec-loop text, the questions and decision paths of the step, `steps/judge-tests.md`.

### Stage 2: a split's filing branches reach origin under the runner (AC-3)

Changes:

- `internal/runner/runner.go` `Step`: take `known` (the ids in `e.Items` and `e.Broken` before the first attempt's session), and after each attempt's `after` tools (`:423`) call `r.pushFiled(&entry, known)`, so a new item a session left on a local branch is pushed (`push`) and gets its pull request (`open-pr`) before the state is read, exactly as after `factory file`'s session. Its tool runs join the entry's `Tools`; a failure joins `Error` and the state still decides (D-047 §3). For every item step (agent's choice, D-C): it costs one engine read per attempt and pushes nothing when no session filed.
- Test, `internal/runner/` (a new `split_test.go`, or beside `file_test.go`), "T-046 AC-3: after an owner answered, a commit narrowing the criteria and deleting tests.md, and a later slice filed on its own docs/<ID>-file branch, factory state reads built, next sf-judge-tests, not needs-owner": a fixture with T-7 at three tests fails on its branch (needs-owner, next `sf-judge-owner`); a fake `claude` script that, in the item's worktree, commits `owner.md` (`answered`) and the item narrowed from AC-1, AC-2 to AC-1 with `tests.md` removed, and, from a worktree outside, commits `docs/work-items/T-8.md` on a local `docs/T-8-file` branch it does not push; `Runner.Step("T-7", "")`. Then a fresh engine reads T-7 `built`, next `sf-judge-tests`, the step's outcome is advanced, `origin/docs/T-8-file` exists, and T-8 reads `claimed` (or `filing` with a forge) in `All`. The test also checks the state read without the runner (the same commits made by hand, branch pushed) reads `built`, so the criterion holds by hand too.
  How it reaches the system: `runner.Step` with a fake session, as `TestFileReadsANewItem` does, then a fresh `state.Engine` on the clone.
- Docs in the same commit: `docs/architecture/process-view.md` (runtime: `runner.Step` pushes filing branches a session left, after its `after` tools; the "Tools the runner runs" row at `:237`), `docs/gotchas.md` (the nested-`factory file` trap, below), decision D-C as a file.

Leaves alone: `runner.File` and `pushFiled` themselves, `factory retro`'s nested filings (filed as their own bug, below), `steps/item.md`.

The two stages merge on their own: stage 1 changes text, frontmatter and tests whose fixture commits by hand; stage 2 changes the runner and its test fakes the session. AC-3's state holds without stage 2 (Facts); stage 2 makes the split the step offers work under `factory run`.

## Decisions to record

### D-A — When a judge's rounds run out on a tests loop, the owner judge builds again, re-plans, splits or parks the item (agent's choice)

**Context**: T-055 sends an item the tests judge failed `judge_rounds` times to the owner judge; `steps/judge-owner.md` let it only draft a call for a fourth build. A wrong plan or an item too big for the rounds had no other way out (T-046).

**Decision**:

1. The owner judge reads every round (`## The rounds`) and chooses one of four:
   - **build again with notes**, when the findings are about the code and the plan's reading of the criteria stands: a draft decision under the plan's `## For the build session`; the item reads `refuted`, next `sf-build`.
   - **re-plan**, when the same criterion failed in every round: the plan's reading of it is wrong. It rewrites the plan's stages and facts for that criterion, keeps `tests.md` (the code did not change, so the build answers the findings against the new plan and deletes the verdict in its fix, D-017 §6); `refuted`, next `sf-build`.
   - **split**, when the rounds failed different criteria each time, or the findings name criteria of different outcomes that no one plan stage holds: see D-B; `built`, next `sf-judge-tests`.
   - **park**, when the item's Why no longer holds or another item now covers it: `status: parked` on the item's branch, the branch and verdicts kept as the record; `parked`, which `factory next` and `factory run` never offer. D-054 §2's cases stay `person`, not park.
2. Every option commits `owner.md` with `verdict: answered` and `sha` the commit the last failed tests verdict names; the count restarts there (D-078).
3. The step's `to` gains `parked`; the engine gains no state, field or check (D-001).

**Consequences**: a loop that a fourth build would not end leaves the line through a plan edit, smaller items or a park. Risk: the judge parks or splits to escape a hard criterion; each option is in the verdict's reasons and on the dashboard, and the retrospective (D-050) can count splits and parks against what later merged.

**Supersedes**: nothing; it extends T-055's owner route (D-078).

### D-B — A split narrows the original on its branch, deletes its tests verdict in the same commit, and files the later slices on their own filing branches (agent's choice)

**Context**: the old `fail`'s findings may be about criteria the split moves out; work outside `items_dir` is unchanged by a split, so the verdict would stay current and the item would read `refuted` (D-017 §1, D-041), and the build would answer findings against criteria the item no longer has.

**Decision**:

1. The original stays on its branch with `status: in-progress`, its `acceptance` narrowed to a first slice its built code meets and its tests already name, and `judgments/tests.md` deleted in the same commit, as D-017 §6 has a fix do. It reads `built`, next `sf-judge-tests`, which judges the narrowed criteria afresh. The owner judge, not only the build, may delete the tests verdict for a split; D-017 §6 and D-079 §4 ("the verdict, which only the tests judge writes") stand: it deletes, it never writes one.
2. Each later slice is a new item on its own `docs/<NEW>-file` branch (D-035 §3), so the engine lists it before the original merges; the original's Notes name the new ids and what moved.
3. The narrowed item keeps its criteria's numbers where they stay; a moved criterion's tests stay in the code, naming the old id, until the new item's build renames them.

**Consequences**: the split's first slice ships through the usual judge and ship; the later slices start at `filing`/`claimed`, owed the spec judge. The old spec verdict goes stale with the item file, which routes nothing on a branch with work.

**Supersedes**: nothing.

### D-C — The runner pushes the filing branches an item step's session leaves, as it does after `factory file` (agent's choice)

**Context**: a runner session holds no credentials and its environment points `origin`'s push at a path that does not exist (T-041, D-096); a `factory file` the session starts inherits it, so its filing branch stays local, claims the new id and stops `factory run`. T-046's split files items from inside the owner judge's session.

**Decision**:

1. After each attempt's `after` tools, `runner.Step` runs `pushFiled` for every item the engine reads that it did not read before the session, as `runner.File` does: `push`, then `open-pr`, their runs in the attempt's run-log line. For every item step, not only the owner judge's: nothing is pushed when no session filed, and a build or a tests judge that files a `Pre-existing` finding gets the same.
2. Under the runner, a session files an item by `sf-item`'s steps in its own session (`factory next-id`, a worktree outside the item's, `factory new item`, a commit on `docs/<NEW>-file`, the worktree removed), not through a nested `factory file`; by hand, `factory file` as before.

**Consequences**: a split under `factory run` lists its new items at once; a filing a session made by mistake is pushed too, and reads `filing` for the owner judge or a person to close. `factory retro`'s nested filings are not covered (its own bug).

**Supersedes**: nothing; it applies D-096's "the runner pushes" to filings an item step makes.

## Verification

- Stage 1: `go test ./steps -update` then `git diff skills/` shows only `sf-judge-owner`; `go test -count=1 ./steps ./internal/brief ./internal/state`; `go test -count=1 -run 'TestOwnerJudgeOptions|TestJudgeRounds' ./cmd/factory/statustest`; `make check`. By hand: `bin/factory brief T-046 --step judge-owner | sed -n '/An item a judge failed/,/## A decision on/p'` names the four options.
- Stage 2: `go test -count=1 -run 'T-046|TestFileReadsANewItem|TestASessionHoldsNoCredentials' ./internal/runner`; `make check`. By hand: the run-log line of the faked step lists `push` and `open-pr` runs for T-8.
- Both: `bin/factory evidence T-046` (or the ship's table) shows each AC-n named by exactly one test; `factory state T-046` after each stage's build reads `built`.

## For the build session

- **`parked` is missing from `judge-owner`'s `to:`** (`steps/judge-owner.md:11`); without it a park reads as a stuck owner judge. Add it in stage 1 and say so in process-view.md:238.
- **A nested `factory file` in a runner session cannot push** (Facts). Write it into `docs/gotchas.md` under the `factory file` entries (`docs/gotchas.md:165-168`): a session under the runner files by `sf-item`'s steps and the runner pushes (stage 2); a nested `factory file`'s branch stays local and claims its id.
- **Pre-existing, to file with `factory file`**: `factory retro` runs nested `factory file` from a locked session (`steps/retro.md:46-52`, `internal/runner/runner.go:1139-1141`), so its filings cannot push either; `runner.Retro` pushes only `docs/retro-<date>` (`internal/runner/retro.go:84-96`). Not this item's to fix.
- **Stale docs this item makes stale**: `docs/design.md:109` ("rewrites the item or records a decision the build follows"), `docs/architecture/process-view.md:238` (the owner judge's done states), `docs/architecture/scenarios/T-055.md` step 6. Fix them in stage 1's commit.
- **AC-2's fixture**: every claim edits the item file, so the park is an edit of the branch's copy (gotchas, "An edit to an item's frontmatter on the base is not read while a branch claims the item"); a park on the base would not be read.
- **AC-3's fixture**: the narrowed item must keep a criterion a test names (`T-7 AC-1`), or it reads `building` (`s.Missing`), not `built`. The deletion of `tests.md` and the narrowing go in one commit, both inside `items_dir`, so `hasWork` and the rounds are unchanged by them; the owner verdict may be its own commit.
- **The verdicts' findings are `- ` lines** (gotchas): the step's four options, when written in the step body, are not in a verdict and are safe as a list, but the owner verdict the step's example shows must keep reasons as `- ` lines only under `## Reasons`.
- Stage 2's `known` must be taken once, before the first attempt, not per attempt, or a filing made in attempt 1 and pushed would be pushed again (harmless: `push` says "nothing pushed") but a filing made in attempt 1 and left after a failed push would not be retried in attempt 2. Taking it once retries it.

## Read first

- `steps/judge-owner.md`
- `docs/architecture/process-view.md#for-the-next-milestones`
- `docs/architecture/logical-view.md#steps-skills-and-briefs`
- `docs/architecture/scenarios/T-055.md`
- `docs/design.md#judges-d-005`
- `docs/gotchas.md#the-engine-reads-git-not-your-checkout`
- `docs/gotchas.md#planning`
