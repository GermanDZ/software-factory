# T-055 plan: A judge that fails an item or a branch again after a set number of fix rounds (three by default, an adapter field) sends it to needs-owner with the rounds' findings instead of starting another round

## Owner questions

None.

## Answers taken

- **The default of three rounds** (the item's one owner question): taken as three, the item's recommendation. It is not one of D-054 §2's cases (nothing irreversible, nothing outside the repository), the field lets a repository change it, and the owner judge sees every item it routes. Recorded in the new decision below (agent's choice); a retrospective revisits it once the run log holds a few.
- **The route is `needs-owner`, next `sf-judge-owner`**, no new state (the item's Notes; D-054 §1, D-055). With `judges` leaving out `owner`, `Engine.next` names `owner`, as for every `needs-owner`.
- **A round is a `fail` at a distinct subject; `pass` and an owner `answered` restart the count**, read from the verdict file's history on the ref the state is read from (the item's Notes, drafted below as the new decision, agent's choice).
- **The questions judge, the ship's review rounds and `factory run`'s `--max`/`--budget` are untouched** (the item's Scope).
- **The rounds route is only counted where the current verdict is already a current `fail`** (agent's choice). The extra git calls are paid only by items that would read `unready` from a spec `fail` or `refuted`, never by the other rows of `factory status`; that answers the item's cost risk without a measurement on every item (the build still times `factory status` on this repository before and after, see Verification).
- **An owner verdict sends a rounds-routed item on by its place in history, not by its `sha`** (agent's choice, refining the item's Note). An owner verdict `answered` committed after the last counted `fail` restarts the count, so the item reads its usual `unready`/`refuted`; this is AC-5's "even if that verdict later goes stale". A `person` committed after the last counted `fail` reads `needs-person` with its findings, as `Engine.owner` does elsewhere (D-054 §2). The judge still writes the `sha` the item's Note names (the item file's blob for the spec route, the last failed tests verdict's reviewed commit for the tests route), for the reader; the engine does not pin it. Reason: a pin on the reviewed commit is not something `Engine.current` (a blob prefix) can check, and the restart must hold after the verdict goes stale anyway.
- **`judge_rounds` below 0 is refused by `adapter.Parse`** with an error naming the field (agent's choice); `0` is no limit; unset is 3. The field is a `*int` so `0` and unset differ.
- **Two stages**, as the item's Size note allows, but split by what can merge on its own: the restart (AC-5) goes with the route (stage 1), since a route the owner judge could not leave would park every such item for good; the brief's per-round findings (AC-3) are stage 2.

## Facts

- The spec route: `Engine.spec` returns `Unready, "sf-revise-item"` for a current `fail`, its findings as notes, with no count (`internal/state/state.go:983-987`); `owner` goes through `Engine.owner` (`internal/state/state.go:988-992`). It is called at the base for an unclaimed item (`internal/state/state.go:585`) and on the branch for a claimed one (`internal/state/state.go:614`).
- The tests route: `Engine.tested` returns `Refuted` for a current `fail`, findings as notes (`internal/state/state.go:742-750`). It is reached for a built branch (`internal/state/state.go:608`) and through `Engine.openPR` for an open pull request (`internal/state/state.go:819`), so one change in `tested` covers both.
- A verdict is read only at one ref's tip, `Engine.Verdict` (`internal/state/state.go:673-687`), through `Engine.Show`, one `git show` per call (`internal/state/state.go:465-468`). Nothing reads a verdict's history today.
- Findings are the body's `- `/`* ` lines (`Verdict.Findings`, `internal/state/state.go:690-701`); notes cap them at ten plus a line naming the file (`findingNotes`, `internal/state/state.go:936-946`).
- `Engine.owner` reads `judgments/owner.md` and pins it with `Engine.current` (a blob prefix, `internal/state/state.go:1169-1176`) on a subject file; `answered` with questions still open is "did not finish" and stays `needs-owner` (`internal/state/state.go:1503-1527`). So today an `answered` on a spec- or tests-routed item has no route, as the item says.
- `Engine.next` names `sf-judge-owner` for `needs-owner` when the owner judge runs (`internal/state/state.go:1186-1188`); `sf-judge-owner` and `sf-revise-item` are in `routed` (`internal/state/state.go:77`), so no new skill name is needed.
- `State` has no field for rounds (`internal/state/state.go:97-113`); `--json` marshals `State`, so a new `Rounds` field with `json:"rounds,omitempty"` reaches `status --json` with no CLI change.
- The brief prints every note as `- Note: …` (`internal/brief/brief.go:144-146`), inside the `head` part.
- The adapter has no rounds field; `defaults()` (`internal/adapter/adapter.go:236-264`) fills unset fields, `Session.Retries` the closest precedent (`internal/adapter/adapter.go:261-263`), but an `int` cannot tell `0` from unset, hence `*int`.
- The runner counts a step done only on a state in its `to` with its own skill no longer next (`internal/runner/runner.go:424`), else `back` (`internal/runner/runner.go:438`). `judge-tests` has `to: [verified, refuted, shipped, commented]` (`steps/judge-tests.md:10`): a third `fail` reading `needs-owner` would count as stuck. `judge-spec` already has `needs-owner` (`steps/judge-spec.md:9`). `judge-owner` has `to: [judged, needs-person, planned, claimed, ready, built, verified, shipped]` (`steps/judge-owner.md:10`): an `answered` that leaves the item `unready` or `refuted` would count as stuck. `revise-item` (`steps/revise-item.md:8`) and `build` (`steps/build.md:9`) already start from `unready` and `refuted`.
- The owner judge's "An item" section speaks only of the questions judge's and the spec judge's `owner` (`steps/judge-owner.md`, section `## An item`); it needs a paragraph for a rounds-routed item.
- The estimate's pass path for `needs-owner` is `judge-owner`, then `build` on (`internal/runner/estimate.go:75`), which under-counts a spec-routed item (revise, judge-spec, plan first). D-062 calls the estimate a floor; left as is, noted as a known limit.
- D-017 §2 says "Nothing caps the rounds between `refuted` and `built`" (`docs/decisions/D-017.md`, Decision 2); D-036 §5 sends every `fail` to `sf-revise-item`. The process view's "Bounded" invariant lists `retries`, `--max`, `--budget`, `max_budget_usd` (`docs/architecture/process-view.md:201`).
- design.md's state table rows for `needs-owner`, `unready`, `refuted` (`docs/design.md:53`, `:56`, `:61`) and the logical view's (`docs/architecture/logical-view.md:113` and the `unready`/`refuted` rows near it) name only one verdict as the cause.
- git here is 2.56; the engine already needs 2.38 for `merge-tree --write-tree` (gotchas), so `git log --diff-merges=first-parent` (2.31) is available.
- The judge's commit is on the branch the engine reads: the tests judge does not push, the engine reads a local branch strictly ahead of its remote first (D-017 §6), so the history walk must use the same `ref` `tested`/`spec` were given, never `origin/<branch>`.
- Test harnesses: `internal/state/spec_test.go:8-60` (`specRepo`, `claimT7`, `onBranch`, `specVerdict`) builds an item with a branch and commits verdicts; `internal/state/state_test.go:510` (`TestTestsJudge`) the tests verdict; `internal/state/owner_test.go:27` the owner verdict on items; `cmd/factory/main_test.go:90` (`factory(t, dir, args...)`) runs the built CLI, used for `status --json` in `cmd/factory/cli_test.go`; `internal/brief/spec_test.go:29` and `internal/brief/brief_test.go:469` render judge briefs.

## Stages

### Stage 1: the count, the route, the field and the restart (AC-1, AC-2, AC-4, AC-5)

Invariants kept (logical view, "Invariants a change must not break"): a state is derived, never set, from files already in git (`Engine.Of`); a verdict enters the model only as a file the engine reads. Process view: stateless processes; judge after, by state; "Bounded" gains a bound. Extension points used: logical view "A verdict" (`Engine.Verdict`, `Verdict.Findings`) and "An adapter field"; process view "Judges" row (a judge is a step picked by the state its verdict produces).

Adds or changes:

- `internal/adapter/adapter.go`: `JudgeRounds *int \`yaml:"judge_rounds"\``; `defaults()` sets 3 when nil; `Parse` refuses a negative value; a helper `(a *Adapter) Rounds() int`.
- `internal/state/rounds.go` (new): `type Round struct { Judge, Subject, Commit string; Findings []string }` and `(e *Engine) rounds(ref, id, judge string) (rs []Round, person *Verdict)`. It runs one `git log --first-parent --diff-merges=first-parent --reverse --format=%H --name-only <ref> -- <judgments/judge.md> <judgments/owner.md>`, then one `git cat-file --batch` for every `<commit>:<path>` it named (a deleted file answers `missing` and is skipped), and walks oldest first: the judge's file reading `fail` adds its `sha` as a round unless it is a prefix of a round's sha already (or that one of it); the judge's file reading any other parsed verdict (`pass`, a spec `owner`) restarts; `owner.md` reading `answered` restarts; `owner.md` reading `person` after the last round is returned as `person`; a file that does not parse or a value that is none of these is skipped. Each round carries its verdict commit and `Findings()`.
- `internal/state/state.go`: `State.Rounds []Round \`json:"rounds,omitempty"\``. In `spec`'s `fail` case and `tested`'s `fail` case, after the current verdict is known to be a `fail`, call `rounds`; when `Rounds() > 0` and `len(rs) >= Rounds()`: set `s.Rounds`, add a note `the <judge> judge failed it in <n> rounds, at <subject7> (<commit7>), …: the owner judge decides`, keep the last round's findings as notes (as today), and return `NeedsPerson` with the person verdict's findings when `person` is set, else `NeedsOwner` (spec: `routedNext` "", so `e.next` names `sf-judge-owner`; tests: `NeedsOwner` from `tested`, and `openPR` passes it through since it is not `Verified`). Under the limit, today's code path, unchanged.
- `steps/judge-tests.md`: `to` gains `needs-owner`. `steps/judge-owner.md`: `to` gains `unready` and `refuted`; `## An item` gains a paragraph for an item a judge failed `judge_rounds` times: read the rounds in the notes (the brief's rounds part, stage 2), then either rewrite the item's criteria or scope (spec route) or write a proposed decision and plan note the build can follow (tests route), or keep it for a person for a D-054 §2 case only; write `verdict: answered` with `sha` the item file's blob (spec) or the last failed verdict's reviewed commit (tests); the item then reads `unready`, `refuted`, or `claimed`/`ready` if the item was rewritten. Then `go test ./steps -update` and `make skills`.
- Docs in the same commit: `docs/design.md` state table rows `needs-owner`, `unready`, `refuted` and the judges paragraph/graph lines (`docs/design.md:38-40`, `:98-99`); `docs/architecture/logical-view.md` rows for the three states, the adapter table (`judge_rounds`), the Tests and spec verdict paragraphs (rounds read from history); `docs/architecture/process-view.md` "Reading the state" diagram (an `opt` for a current `fail`: `git log` over the verdict and owner files, `cat-file --batch`), "Bounded" invariant (`judge_rounds`), the Judges plug-in row (`judge-tests` done on `needs-owner` too; owner judge done on `unready`, `refuted`), and a Known limit (the estimate under-counts a spec-routed `needs-owner`); a new `docs/architecture/scenarios/T-055.md`, linked from `docs/architecture/scenarios.md`; `examples/*.yml` a commented `# judge_rounds: 3` line; the new decision file; `docs/gotchas.md` the traps below.

Tests (each named `T-055 AC-n`):

- AC-1, AC-4 (spec): `internal/state/rounds_test.go`, on `specRepo`/`claimT7`: commit `fail` at blob 1, edit the item (revise), `fail` at blob 2, edit, `fail` at blob 3; assert `unready`/`sf-revise-item` after two and `needs-owner`/`sf-judge-owner` with a note naming three subjects after three; with `judge_rounds: 5` `unready` at three and `needs-owner` at five; with `0` `unready` at five. A rerun `fail` at the same blob is not a round. And one CLI test in `cmd/factory` that runs `factory status` and `factory status --json` on such a fixture (the system reached from outside, as AC-1 names both).
- AC-2, AC-4 (tests): same file, on a built branch: `fail` at reviewed commits c1, c2, c3 with a code commit between (deleting the verdict, as the build does); `refuted`/`sf-build` at two, `needs-owner`/`sf-judge-owner` at three; `fail, fail, pass, fail` reads `refuted`; `judge_rounds: 5` and `0` as for the spec.
- AC-5: after three spec fails, an `owner.md` `answered` commit reads `unready`, next `sf-revise-item`; two further fails still `unready`, a third `needs-owner`; editing the item after the answer (the owner verdict stale) keeps the restart. Same for the tests route (`refuted`, `sf-build`). A `person` after the third fail reads `needs-person`.
- Adapter: `internal/adapter/adapter_test.go`: unset is 3, `0` stays 0, `-1` is an error.
- Runner: a `TestTheStepsAllowTheRoundsRoute`-style check in `steps` or `runner` tests is not needed beyond the `to` lists; leave it to the existing `steps` drift test.

Leaves alone: the questions judge, `Engine.owner` (its pin stays for the questions and spec-`owner` routes), `factory run`, the estimate code, the brief.

### Stage 2: every round's findings in the brief (AC-3)

Extension point: logical view "A part of the brief" (a `reads` key and a block in `brief.Build` guarded by `wants`, closed with `mark`).

Adds or changes:

- `internal/brief/brief.go`: when `s.Rounds` is non-empty and the step `wants(st, "rounds")`, a `## The rounds` part: one `### Round <n>: the <judge> judge at <subject> (verdict commit <commit7>)` per round, its findings as bullets (all of them, not capped at ten), closed with `mark("rounds")`.
- `steps/judge-owner.md`: `reads` gains `rounds`; the stage-1 paragraph names the brief's "The rounds" part. Regenerate skills.
- No list validates `reads` keys: `wants` is a `slices.Contains` on the step's `reads` (`internal/brief/brief.go:569`), so `rounds` needs no registration.
- Docs: logical view's brief parts table (if it lists the `reads` keys), the scenario T-055 gains the brief step.

Tests: `internal/brief/rounds_test.go` (or in `spec_test.go`): an item routed by three spec fails, `brief.Build(e, "T-7", "judge-owner")` contains each round's heading with its subject and every finding of each; the same for three tests fails; a brief for `build` of a `refuted` item under the limit has no rounds part. One CLI check through `factory brief T-7` in `cmd/factory/brief_test.go` for AC-3 ("`factory brief <ID>`").

Leaves alone: the state derivation.

## Decisions to record

### D-NNN — A judge's fix loop ends with the owner judge after `judge_rounds` failed rounds (three by default), counted from the verdict file's history

(Take the id with `make next-id P=D` in the build; status `proposed`.)

**Context**: D-017 §2 leaves the rounds between `refuted` and `built` uncapped, bounded only by `factory run`'s `--max` and `--budget`; D-036 §5 sends every spec `fail` to `sf-revise-item`. On 2026-11-17 kaze's T-200 went spec fail and revise four times (about $0.73) and stopped only at the run's step cap. T-055.

**Decision**:

1. **A round is a failed verdict at a distinct subject** (agent's choice): for the spec judge a `fail` committed for a distinct item blob sha, for the tests judge a `fail` committed for a distinct reviewed commit. Two shas are one subject when one is a prefix of the other. The count reads the verdict file's history on the ref the state is read from (`git log --first-parent` over `judgments/<judge>.md` and `judgments/owner.md`), so it needs no new file and no counter. A rerun at the same sha is not a round; a commit that deletes the verdict (the build's fix, D-017 §6) is neither a round nor a restart.
2. **The count restarts** at any other verdict of that judge (`pass`, and the spec judge's `owner`), and at an owner verdict `answered` on the item, by its commit, current or not (agent's choice).
3. **`judge_rounds`** (agent's choice): one adapter number for both judges, default 3, `0` for no limit, a negative value refused when the adapter is parsed.
4. **Route** (agent's choice): with the current verdict a current `fail` and the count at `judge_rounds` or more, the item reads `needs-owner` (next `sf-judge-owner`, or `owner` without the owner judge), with a note naming each round's subject and commit and the last round's findings as notes; `State.Rounds` carries every round with its findings to `status --json` and the owner judge's brief. An owner verdict `person` committed after the last round reads `needs-person`. Only items whose verdict is a current `fail` pay for the history walk.
5. **The owner judge on such an item** writes `answered` (the item's `sha`: the item file's blob, or the reviewed commit) after rewriting the item or recording a decision the build follows, or `person` for D-054 §2's cases only. Its step's `to` gains `unready` and `refuted`; the tests judge's gains `needs-owner`.

**Consequences**: a loop costs at most `judge_rounds` judge sessions and as many fix sessions before the owner judge (opus, high effort) reads it. The estimate's pass path for `needs-owner` (D-062 §2) under-counts a spec-routed item; it stays a floor. The questions judge, the ship's review rounds and `factory run`'s bounds are unchanged.

**Supersedes**: D-017 §2's "Nothing caps the rounds between `refuted` and `built`"; extends D-036 §5 (a `fail` goes to `sf-revise-item` only under the limit). The rest of both stands.

## Verification

- `make check` green after each stage.
- Stage 1: `go test -count=1 ./internal/state ./internal/adapter ./cmd/factory -run 'T-055|Rounds|JudgeRounds'` shows every `T-055 AC-1`, `AC-2`, `AC-4`, `AC-5` subtest passing; reverting the `rounds` call in `spec` and `tested` makes the AC-1, AC-2, AC-5 tests fail (each test fails without the change).
- Stage 1, cost: `time bin/factory status --offline` on this repository before and after the change; both within noise, since no item on the base reads a current `fail` (only fail items walk history). If a kaze clone is at hand, the same there.
- Stage 1, manual: `bin/factory status --json --offline | jq '.[] | select(.rounds)'` on a scratch fixture shows the rounds.
- Stage 2: `go test -count=1 ./internal/brief ./cmd/factory -run 'T-055'` shows `T-055 AC-3` passing; `bin/factory brief <ID>` on the fixture shows "The rounds" with each round's findings.
- `go test ./steps` (drift) after `go test ./steps -update` and `make skills`.

## For the build session

- **`tested` is reached twice**, from a built branch and from `openPR` (`internal/state/state.go:608`, `:819`); `openPR` returns any non-`Verified` result as is, so `NeedsOwner` passes through, but `branchDecided` only rewrites `Built`, `Verified`, `Shipped` (`internal/state/branchdecisions.go:81`), so a rounds-routed `needs-owner` keeps its route there. Check both in a test with an open pull request only if cheap; the state code path is one.
- **Spec route's `routedNext`**: `spec` returns `(Name, string)`; for the rounds route return `NeedsOwner, ""` so `e.next` names `sf-judge-owner` (or `owner`), as the spec `owner` case does (`internal/state/state.go:992`).
- **The walk reads the ref the state was read from**, the local branch when it is strictly ahead of its remote (the tests judge does not push). Never `origin/<branch>`.
- **`git log --name-only` prints nothing for a merge commit without `--diff-merges`**; with `--first-parent` add `--diff-merges=first-parent`, or a verdict brought in by a base merge is missed.
- **The verdict file is shared history across stages**: a stage-1 `pass` merged to the base is in the branch's first-parent history and restarts the count, as intended; a test of a multi-stage item is not needed but do not filter to commits after the merge-base.
- **A judge's fixture commit must change the file**: `git log -- path` lists only commits that changed it, so a rerun that writes the same bytes is not a commit at all; a rerun with a new body at the same sha is a commit, and must not count twice (test it).
- **`owner.md` is shared** with the questions and spec-`owner` routes; an `answered` there for a plan question also restarts the rounds. That is harmless (it only restarts) and is in the decision.
- **The owner judge's `to` list**: without `unready` and `refuted` there, `factory run` would log the owner judge stuck after a good `answered`; without `needs-owner` in `judge-tests`'s `to`, the third tests `fail` would read stuck. Edit `steps/*.md`, then `go test ./steps -update`; never `skills/*/SKILL.md`.
- **`docs/design.md:98-99`** (the judges' one-line graph) and the state table must name the rounds route; `make check`'s architecture check fails if a view stops naming code, so name `Engine.rounds`/`State.Rounds` where the views name `Engine.spec`/`Engine.tested`.
- **Gotcha to add** (stage 1): "A spec or tests `fail` counts as a round only at a new sha; deleting the verdict to re-judge does not reset the count, a `pass` or an owner `answered` does. To clear a loop by hand, commit a `pass` or delete the verdict and commit an owner `answered`." Write it under "The engine reads git, not your checkout".
- **Stale doc**: D-029's consequence "`factory run`'s `--max` and `--budget` bound it, as they bound refuted rounds (D-017 §2)" is now only part of the bound; D-029 is superseded already, so leave it; the process view's "Bounded" is where to say it.

## Read first

- `docs/design.md#the-graph`
- `docs/design.md#judges-d-005`
- `docs/architecture/logical-view.md#states-and-the-graph`
- `docs/architecture/logical-view.md#the-adapter`
- `docs/architecture/logical-view.md#for-the-next-milestones`
- `docs/architecture/process-view.md#reading-the-state`
- `docs/architecture/process-view.md#for-the-next-milestones`
- `docs/architecture/scenarios/16.md`
- `docs/architecture/scenarios/21.md`
- `docs/architecture/scenarios/T-031.md`
- `docs/gotchas.md#the-engine-reads-git-not-your-checkout`
- `docs/decisions/D-017.md`
- `docs/decisions/D-036.md`
