# T-008 plan: the spec judge

The item's wording mostly matches the code. Four things the code says differently change the design; each is a fact below and a call in the draft decision:

1. **A `docs/<ID>-spec` branch would claim the item.** `branchFor` takes any branch whose name holds the id as a whole segment (Fact 3), so the item would read `claimed`, not `ready`. The base is no option either: `merge: owner` makes every verdict a pull request the owner merges. So the judge does what every other step does: it claims the item's branch and commits the verdict there. The verdict is read at the ref the item is read from, the branch or else the base, so a verdict merged to the base also counts.
2. **"The item step" cannot be T-003's `sf-item`.** T-003 makes `item` a project-scope step that files a new item from a sentence (T-003's plan, stage 1). A project step can be no item's next step (`TestStepsMatchTheGraph`, Fact 11), and it takes no id. This plan adds an item-scope step that rewrites an existing item from the judge's findings, `revise-item` (`sf-revise-item`). It is the item step for an item that already exists. The judge never rewrites, as the item says.
3. **The runner would count a judge that did nothing as done.** The spec judge leaves the item `claimed` whatever its verdict, and `claimed` is also the state with no verdict. `runner.Step` decides only by `to` (Fact 9). T-009 met the same problem at `built` and chose two new states, `verified` and `refuted`. T-008 cannot do that without breaking its own criteria, which say a pass leaves the item `ready` (AC-3). So this plan adds one generic rule: a session has not advanced while the engine still names the step it ran as next.
4. **design.md says bugs and chores skip the spec judge** (`docs/design.md:84`). AC-1 says the judge comes "before sf-plan or sf-build", and only bugs and chores go to `sf-build` from `ready` (Fact 5). This plan follows the criterion: every kind is judged once before it starts, and design.md's sentence changes.

Invariants this plan keeps, from the views' "For the next milestones":

- **A state is a pure function of git and the forge** (logical view, invariant 1). The verdict is a file at the item's ref, read with `Engine.Verdict`. Nothing is stored.
- **A verdict enters the model only as a file on the item's branch** (logical view, "Invariants a change must not break").
- **Steps and the graph agree** (invariant 4). `sf-judge-spec` and `sf-revise-item` are named by `state.Skills()`, and both have item-scope step files.
- **Judge after, by state** (process view). The new runner rule reads only the fresh engine's `State` and `Next`.
- **The engine never grades** (D-001, D-005). It reads `verdict:` and `sha:`; whether the criteria are good is the judge's call.

Extension points it uses:

- "A verdict (D-005)": `judgments/spec.md`, `Engine.Verdict`, and `spec` added to `adapter.KnownJudges` (logical view).
- "A step or judge": `steps/judge-spec.md` and `steps/revise-item.md`.
- "Judges (T-007 to T-009)" in the process view: a step like any other. This plan routes it through `Engine.next`, as `skip_plan_kinds` already does, and adds no new state. The row's text changes to say so.

It adds no state, no `reads` key, no adapter field and no work-item field.

## Owner questions

None.

## Answers taken

- **No new state; `ready` and `claimed` name `sf-judge-spec` as next** (agent's choice, D-NNN-1 §1). AC-1 says "a ready item … is next-stepped", and AC-3 says a pass "makes the item ready with its usual next step". A new state would also need `pick` and `NextReady` changes, because both take only `ready` items without a branch (Facts 9, 10).
- **The judge claims the item and commits the verdict on its branch; the verdict is read at the item's ref** (agent's choice, D-NNN-1 §2). See point 1 above and Fact 3.
- **`sha` is the item file's blob at that ref, written after the claim's status edit** (D-011 §2 says T-008 does the same with the item file's blob; D-NNN-1 §3).
- **Every kind is judged, bugs and chores included** (agent's choice, D-NNN-1 §4). See point 4 above.
- **`pass`, `fail` and `owner` are all read** (agent's choice, D-NNN-1 §5). `pass` gives the usual next. `fail` makes the item `unready` with the findings as notes, next `sf-revise-item`. `owner` makes it `needs-owner`, because a scope that contradicts the vision is D-005 §3 case 1. Anything else, or a file that does not parse, counts as none, with a note (as D-011 §3).
- **The fail route goes to a new item-scope step, `revise-item`** (agent's choice, D-NNN-1 §6). See point 2 above.
- **A session has not advanced while its own skill is still next** (agent's choice, D-NNN-2). See point 3 above. T-009 does not need the rule, since its states differ before and after the judge, and the rule changes none of T-009's routes (Fact 17).
- **The findings are `Verdict.Findings()`, as T-009 defines it** (T-009's plan, D-NNN §4 there). They are the verdict body's `- ` lines, carried as notes, at most 10, then one note naming the file. T-008 writes no helper of its own (agent's choice, D-NNN-1 §5).
- **No new state, and the judge's name is `spec`** (agent's choice). T-009 adds the states `verified` and `refuted` and the judge `tests`. T-008 adds no state and the judge `spec`, so nothing collides; both append to `KnownJudges`.
- **The contact policy is cited, not copied.** `steps/judge-questions.md` is the one place D-005 §3's list is written (D-011 §6). `judge-spec.md` points to D-005 §3 for the `owner` verdict.
- **Models** (D-006 §1, §2): `judge-spec` runs on opus, medium (judging). `revise-item` runs on sonnet, medium (authoring, the tier D-006 gives "item"). The judge is stronger than the work it judges.
- **`judges:` keeps its one meaning** (D-011 §8). `spec` joins `KnownJudges`, so an unset `judges` runs it.

## Facts

1. `nextStep` maps `Ready` and `Claimed` to `sf-plan` and `Unready` to `owner`: `internal/state/state.go:44-56`. `Engine.next` already varies the next step by kind (`skip_plan_kinds` → `sf-build`) for `Ready` and `Claimed` only: `internal/state/state.go:437-443`. `Of` sets `Next` in a `defer` from `next(it, s.State)`: `internal/state/state.go:273`.
2. With no branch, `Of` decides blocked, then unready (no criteria, not a chore), then planned (a plan on the base), else ready: `internal/state/state.go:318-332`. With a branch it decides filing, shipped, built, building, planned, else `claimed`: `internal/state/state.go:340-357`.
3. `branchFor` takes as the item's branch any branch whose short name matches `(^|/)<ID>(-|$)`, other than main, master and the base: `internal/state/state.go:189-205`. A `docs/T-8-spec` branch therefore claims T-8.
4. `Engine.Verdict(ref, id, judge)` reads `<items_dir>/<ID>/judgments/<judge>.md` at ref with `items.Frontmatter`. A missing file is false. A file that does not parse is false, with `Note`: `internal/state/state.go:400-423`. `current(sha, ref, path)` is true when sha (7 to 64 hex digits) is a prefix of `git rev-parse ref:path`: `internal/state/state.go:426-435`. `planned` shows how T-007 maps verdicts to states and notes: `internal/state/state.go:367-398`.
5. `skip_plan_kinds` is `[bug, chore]` here (`.claude/factory.yml:6`). From `ready` or `claimed`, those kinds go to `sf-build`: `internal/state/state.go:439`.
6. `adapter.KnownJudges` is `[]string{"questions"}`, and `Runs(judge)` checks the list: `internal/adapter/adapter.go:63-69`. `defaults()` sets `Judges` to every known judge when it is nil: `internal/adapter/adapter.go:143-145`.
7. `hasWork` counts any commit beyond the base that touches a path outside `items_dir`: `internal/state/state.go:499-502`. A claim, a verdict and an item rewrite are all under `docs/work-items/`, so none of them is work.
8. `brief.Build` with no step named takes `s.Next` and refuses one that is not `sf-*`: `internal/brief/brief.go:40-50`. Every note of the state goes into "Where the item stands": `internal/brief/brief.go:95-97`. So findings written as notes reach the next session's brief.
9. `runner.Step` counts a session advanced when the fresh state is in the step's `to`: `internal/runner/runner.go:135`. It does not look at `Next`.
10. `pick` takes, first, an item with a branch whose next is `sf-*`, then any `ready` item: `internal/runner/runner.go:220-235`. `NextReady` returns the first `ready` item: `internal/state/state.go:472-494`.
11. `TestStepsMatchTheGraph` requires every skill in `state.Skills()` to have an item-scope step, and every `from`/`to` to be a state: `steps/steps_test.go:47-68`. `state.Skills()` reads only the values of `nextStep`: `internal/state/state.go:64-73`. A skill that only `Engine.next` returns would escape the check unless `Skills()` lists it too.
12. The existing steps' `to` never leave their own skill as next. Plan's `to` is `[planned, needs-owner, questioned]`, build's is `[built]`, ship's is `[shipped, done]`, and judge-questions' is `[planned, needs-owner]`: `steps/*.md:8-9`. Their next steps are `sf-build`, `owner`, `sf-judge-questions`, `sf-ship` and `merge`, never the step just run, so the rule in D-NNN-2 changes no outcome today.
13. Tests that would change once `spec` is a default judge:
    - `internal/runner/runner_test.go:61-62`: `a.Defaults()` with a ready `BUG-1`, which expects `sf-build` and `built`.
    - `cmd/factory/plugin_test.go:56`: a `factory.yml` with no `judges`, then `factory step T-1` (`:163` and on).
    - `cmd/factory/main_test.go:41`: the same adapter for `status` and `next`.
    - `internal/state/state_test.go:63` (`engine`) builds `adapter.Adapter{}` with a nil `Judges`, so it runs no judge (gotchas.md, "Writing tests"); `TestStates` is unaffected.
    - `parsed` (`internal/state/state_test.go:231-242`) runs every judge. `TestQuestionsJudge` uses it only on items that already have a plan, which the spec judge does not touch. `judges: [spec]` at `:309` still reads `needs-owner`.
14. T-003's `item` step has `scope: project`, takes a sentence as input, and renders `<ID>` as literal text (T-003's plan on `origin/feat/T-003-file-item`, stage 1 and "For the build session").
15. T-010's plan (`origin/feat/T-010-model-overrides`, stage 2) adds `judges_step: <step>` to a judge step's frontmatter. `steps.All` will refuse a name that is not another step in the library. `CheckJudges` will check that the judge's model ranks at least the judged step's.
16. The views to change: logical view, state table `docs/architecture/logical-view.md:103-108`, the steps list at `:120`, the `judges` row at `:157`, and the extension points at `:193-195`. Process view, the judges row at `docs/architecture/process-view.md:135`. Scenarios: the item's-life diagram at `docs/architecture/scenarios.md:11-25`, the planned row at `:322`. design.md, the judges sketch at `docs/design.md:79` and the bugs-and-chores sentence at `:84`.
17. T-009's plan (`origin/feat/T-009-tests-judge`) adds the states `verified` (next `sf-ship`) and `refuted` (next `sf-build`), and makes `built`'s next `sf-judge-tests`. Its judge's `to` is `[verified, refuted]` and its build's `from` gains `refuted`. None of these leaves a step's own skill as next, so D-NNN-2 changes no T-009 outcome. It adds `Verdict.Findings()` (the body's `- `/`* ` lines) and caps the notes at 10, then a pointer to the file. T-013's plan (`origin/feat/T-013-shipping-tools`, "Shared") adds `Engine.OnlyItemSince(sha, ref, id)` for commit-pinned records.

## Stages

Each stage is one session and merges on its own. Every AC-n lands in exactly one stage.

### Stage 1: the spec judge is owed before an item starts, and its pass lets it on (AC-1, AC-3)

After this stage, a ready or claimed item with no current spec verdict goes to `sf-judge-spec`. A current `pass` gives the usual next step. A `fail` reads `unready`, next `owner`, with the findings as notes, until stage 2 routes it to `sf-revise-item`.

- `steps/judge-spec.md`, then `go test ./steps -update` for `skills/sf-judge-spec/SKILL.md`:
  - frontmatter: `step: judge-spec`, `skill: sf-judge-spec`, `model: opus`, `effort: medium`, `from: [ready, claimed]`, `to: [claimed, unready, needs-owner]`, `reads: [item, decisions, items, read_first]`, `source:` the OpenUP task-spec rubric (open-up-for-ai-agents `.claude/rubrics/task-spec-rubric.md`) and D-005. If T-010 has merged, also `judges_step: plan` (stage 1) and then `judges_step: revise-item` (stage 2). The judge judges whether the item is good enough to plan. The plan step is what it gates in stage 1, and the rewriting step is what it judges from stage 2 on. Both are weaker than or equal to opus.
  - body:
    1. Claim the item if no branch claims it, worded as `plan.md` and `judge-questions.md` word it. Commit and push the claim **before** judging.
    2. The rubric, five points:
       - each AC-n is testable from outside and stated from the user's side;
       - the item is one session's worth, or a plan can split it into stages that each fit one;
       - the scope says what is in and what is out;
       - no call a later session would reopen is left unrecorded;
       - nothing in the item contradicts `docs/vision.md`'s scope.
    3. The verdict:
       - `pass` when all five hold;
       - `fail` with one `- ` finding per problem, each naming the rubric point and the AC-n or line it is about;
       - `owner` only when the problem is one of D-005 §3's cases (cite it; the list lives in `judge-questions.md`).
    4. Write `{{.Items}}/{{.ID}}/judgments/spec.md` with frontmatter `judge: spec`, `verdict`, and `sha` from `git hash-object {{.Items}}/{{.ID}}.md`, run after the claim, followed by `## Findings`.
    5. Commit only that file as `docs({{.ID}}): spec judged` and push. Don't edit the item: rewriting is the next session's.
  - judgment, 3 to 8 bullets:
    - every finding names a rubric point and the AC-n or line;
    - a pass is not given to criteria a test cannot reach from outside;
    - `owner` only for a D-005 §3 case, named;
    - the sha is the item's blob after the claim;
    - only the claim and the verdict change.
- `internal/adapter/adapter.go:66`: `KnownJudges = []string{"questions", "spec"}`, and the comment names T-008.
- `internal/state/state.go`:
  - `func (e *Engine) spec(s *State, it items.Item, ref, id string) (Name, string)`. It returns the state and the next step for an item that would otherwise be `ready` (with `ref` the base) or `claimed` (with `ref` its branch). Unless `e.Adapter.Runs("spec")`, it returns `(Ready|Claimed, "")`, and `""` means `Engine.next` decides. Otherwise it reads `e.Verdict(ref, id, "spec")` and checks `e.current(v.SHA, ref, itemsDir+"/"+id+".md")`:
    - missing, unparseable (its `Note` added), or stale: the same state, next `sf-judge-spec`, with a note "no spec verdict at the item's sha" or "the spec verdict is stale";
    - `pass`: the same state, `""`;
    - `fail`: `Unready`, next `owner` (stage 2 changes it to `sf-revise-item`), one note per finding;
    - `owner`: `NeedsOwner`, next `owner`, with the findings as notes;
    - any other value: counts as none, with a note quoting it, next `sf-judge-spec`.
  - Call it at `:327` (the no-branch `default`, after blocked, unready and planned) and at `:355` (the branch `default`, `claimed`). The `defer` at `:273` uses the next step `spec` returned when it is not empty. Keep that override in one place (a local `next string` that the `defer` prefers), not two.
  - Findings: reuse `Verdict.Findings()` and T-009's note rule (at most 10 notes, then one naming `judgments/spec.md`). If T-009 has not merged, add both exactly as T-009's plan specifies, as one helper both judges call (for example `findingNotes(v Verdict, path string) []string`). T-009 then reuses them. Don't write a second variant.
  - `Skills()` also lists the skills `Engine.next` can return that `nextStep` does not hold: `sf-judge-spec`, and `sf-revise-item` from stage 2. Use a small `var routed = []string{…}` next to `nextStep`, so `TestStepsMatchTheGraph` checks them.
- `internal/runner/runner.go:135`: advanced only when `slices.Contains(st.To, string(now.State)) && now.Next != st.Skill` (D-NNN-2). The retry prompt already names the state and the notes.
- Tests:
  - `internal/state/state_test.go` `TestSpecJudge`, a real temp repository with `parsed`, the way `TestQuestionsJudge` does it:
    - `t.Run("T-008 AC-1: a ready item with no spec verdict at its file's sha goes to the spec judge before sf-plan or sf-build", …)`. On the base, feature `T-7` and bug `BUG-7` are `Ready`, next `sf-judge-spec`, with the note. A verdict on the base at an older blob of `T-7.md` (`hash-object` before an edit) is stale: still `sf-judge-spec`, with the "stale" note. A sha of 6 digits, `verdict: maybe`, and a file that does not parse all count as none. With `judges: [questions]`, the next steps are `sf-plan` and `sf-build`; with `judges: []`, the same. A claimed branch with no verdict is `Claimed`, next `sf-judge-spec`.
    - `t.Run("T-008 AC-3: a pass at the item's sha gives the usual next step, and an edit to the item makes it stale", …)`. A pass on the base at `T-7.md`'s blob is `Ready`, next `sf-plan`, and at `BUG-7.md`'s blob it is `Ready`, next `sf-build`. On a branch `feat/T-7-x`, claim (status edit), then a pass at the branch's blob is `Claimed`, next `sf-plan`. Commit an edit to `T-7.md`'s acceptance on the branch: next `sf-judge-spec`, note "stale". An `owner` verdict at the current blob is `NeedsOwner`, next `owner`.
    - No AC: a `fail` at the current blob is `Unready`, next `owner`, with each finding as a note. Stage 2 moves this case into the AC-2 test.
  - `internal/runner/runner_test.go`: a no-AC subtest with a fake `claude` that only claims, so the item reads `claimed`, next `sf-judge-spec`. `r.Step(id, "")` must not report `Advanced`, and the log line must read `retry` then `stuck`. A fake that also writes a current pass advances.
  - Fix the tests in Fact 13. In `runner_test.go:61` set `a.Judges = []string{"questions"}` after `Defaults()`; the test is about resuming a build, not about judges. In `plugin_test.go:56` and `main_test.go:41`, add `judges: [questions]` to the adapter, or assert on what they check now; read each before changing it.
  - `internal/brief/brief_test.go`: a no-AC subtest. With no step named, a ready item is briefed for `sf-judge-spec`, and the brief says it must reach `claimed, unready or needs-owner`.
- Docs, in the same commit:
  - logical view:
    - the `ready` and `claimed` rows: next `sf-judge-spec` while the adapter runs `spec` and no current `pass` is there;
    - `unready`: also "a current spec `fail`";
    - `needs-owner`: also "a current spec `owner`";
    - the steps list gains `judge-spec`, and `judges` defaults to `questions`, `spec`;
    - the order-of-`Of` paragraph: the spec check comes after planned and before ready or claimed.
  - process view:
    - the judges row: "picked by `Engine.next`, or by `nextStep`, from what its verdict file says; the runner counts a step done only when its own skill is no longer next (D-NNN-2)";
    - "Judge after, by state" mentions `Next`.
  - scenarios:
    - a new scenario, "An item's criteria are judged before a plan is spent on it", with the stage 1 tests (take the next free number at build time);
    - the item's-life diagram gains `RD -->|sf-judge-spec| RD`, or a box for the judge;
    - remove the planned row at `:322`.
  - design.md:
    - `:79`: `fail ──▶ sf-revise-item`;
    - `:84`: "bugs and chores skip the plan but not the spec judge";
    - the Judges paragraph: the spec judge pins `sha` to the item file's blob.
  - gotchas.md: the two traps under "For the build session" marked *(gotcha)*.
  - `docs/decisions/D-NNN.md` for D-NNN-1 and D-NNN-2.
- **Reaches the system:** a real bare origin and clone, real commits and pushes, real `git hash-object`, and a fresh `state.Engine` built with `adapter.Parse`, as a repository gets it. The runner subtest runs a real fake `claude` process in the item's worktree.
- **Leaves alone:** `planned` and the questions judge, `pick`, `NextReady`, `brief.Build`'s text, and T-003's `item` step.

### Stage 2: a failed spec goes to the item step with the findings (AC-2)

After this stage, a current spec `fail` reads `unready`, next `sf-revise-item`. That session rewrites the item from the findings in its brief, and its edit makes the verdict stale, so the judge runs again.

- `steps/revise-item.md`, then `go test ./steps -update`:
  - frontmatter: `step: revise-item`, `skill: sf-revise-item`, `model: sonnet`, `effort: medium`, `from: [unready]`, `to: [ready, claimed]`, `reads: [item, decisions, items, read_first]`, `source:` kaze-webapp `.claude/skills/sf-item` (its criteria section) and D-005 §5.
  - body:
    1. Read `{{.Items}}/{{.ID}}/judgments/spec.md` and the notes above.
    2. Rewrite only `{{.Items}}/{{.ID}}.md`: its criteria, scope and notes, keeping the id, kind and milestone. Answer each finding or say in the item's Notes why it stands.
    3. A call a later session would reopen goes in the item's Notes as draft decision text marked "(agent's choice)". Never put it in the decisions directory: that is work (Fact 7).
    4. Commit `docs({{.ID}}): criteria revised` on the item's branch (claim it first if none does) and push. Don't touch the verdict: the edit makes it stale, and the judge runs again.
  - judgment, 3 to 8 bullets:
    - every finding is answered;
    - criteria are reachable from outside;
    - nothing outside the item file changes;
    - the scope is not widened beyond the item's Why;
    - no new owner question unless it is a D-005 §3 case.
- `internal/state/state.go`: the `fail` case returns next `sf-revise-item`, and `routed` gains it.
- If T-010 has merged: `judge-spec.md`'s `judges_step` becomes `revise-item` (opus ≥ sonnet).
- Tests:
  - `internal/state/state_test.go` `TestSpecJudge`: the stage 1 no-AC fail subtest becomes `t.Run("T-008 AC-2: a fail at the item's sha leaves it unready with the findings in its notes and the item step next", …)`.
    - On a claimed branch, a current `fail` with two findings is `Unready`, next `sf-revise-item`, `Branch` set, and both findings are notes.
    - On the base, with no branch, the same.
    - Then commit an edit to the item on the branch: `Claimed`, next `sf-judge-spec`, "stale".
  - `internal/brief/brief_test.go`: no AC. `brief.Build(e, id, "")` for that item renders `sf-revise-item`, and both findings appear as `- Note:` lines.
  - `steps/steps_test.go`: `TestStepsMatchTheGraph` now covers `sf-revise-item` through `routed`; nothing to add.
- Docs:
  - logical view: `unready`'s next is `sf-revise-item` for a spec `fail`, and the steps list gains `revise-item`;
  - the scenario from stage 1 gains the fail path and the AC-2 test;
  - the item's-life diagram gains `UN -->|sf-revise-item| R`.
- **Reaches the system:** the same real repository and engine, and the real embedded step rendered by `brief.Build`.
- **Leaves alone:** an `unready` item with no criteria, which still goes to `owner`; the judge; the runner.

## Decisions to record

Write both in stage 1 as `docs/decisions/D-NNN.md`, status `proposed`. Take the ids right before writing: run `make next-id P=D`, and also list every origin branch's `docs/decisions/` (gotchas.md, "Working in this checkout"). `main` holds up to D-015, and T-009, T-010, T-012 and T-013 may take the next ones.

> **D-NNN-1 — The spec judge: owed from `ready` and `claimed` through the next step, a verdict pinned to the item file's blob, `fail` to `sf-revise-item`**
>
> **Date**: (build date) · **status**: proposed · **Accepted by**: nobody yet. All of it is the agent's choice, from T-008's plan under D-005.
>
> **Context**: D-005 adds a spec judge before an item is planned or built. T-008 leaves open where its verdict lives before a branch exists (a `docs/<ID>-spec` branch or the base). It also leaves open how the route reads, and what "the item step" is on a fail. A branch named after the id claims the item (`state.branchFor`). The base takes a pull request under `merge: owner`. T-003's `item` step is project scope and files only new items.
>
> **Decision**:
> 1. No new state. An item that would be `ready` or `claimed` has next `sf-judge-spec` while the adapter runs `spec` and no current verdict lets it on. `Engine.next` picks it, as it picks `sf-build` for `skip_plan_kinds`. `pick` and `NextReady` are unchanged.
> 2. The judge claims the item, as every step does, and commits `<items_dir>/<ID>/judgments/spec.md` on its branch. The verdict is read at the ref the item's state is read from: the branch, else the base. A verdict merged to the base counts too.
> 3. The verdict is current when its `sha` is a prefix of the item file's blob at that ref (as D-011 §2 does with the plan). The judge runs `git hash-object` after the claim's status edit. Any later edit to the item makes the verdict stale. A verdict made at the base's blob is stale once a claim edits the status; that costs one more judge session.
> 4. Every kind is judged, bugs and chores included. They skip the plan, not the spec judge. AC-1 asks for the judge before `sf-build` as well as `sf-plan`. A repository that wants less sets `judges:`.
> 5. `pass` gives the usual next step. `fail` gives `unready`, with one note per finding (`Verdict.Findings`, at most 10, then a pointer to the file, as for the tests judge), next `sf-revise-item`. `owner` gives `needs-owner`, for a D-005 §3 case such as scope against the vision. Any other value, a short sha, or a file that does not parse counts as none, with a note, and never fails the engine.
> 6. "The item step" for an existing item is `revise-item` (item scope, sonnet). It rewrites the item from the findings in its brief. T-003's `item` stays the step that files new ones. The judge never edits the item.
> 7. The judge runs on opus. Under T-010 its `judges_step` is `revise-item`.
>
> **Consequences**:
> - Every unplanned item costs one opus session before it starts, and one more after each rewrite.
> - Items already `ready` or `claimed` without a plan when this merges are judged first. Here, at the time of planning, that is T-001, T-002, T-006, T-009, T-013, BUG-003, T-012 and BUG-004.
> - An `unready` item with no branch (a `fail` merged to the base) is not picked by `factory run`, which takes only `ready` items and items with a branch.
> - design.md's "bugs and chores skip the spec judge" is replaced.
>
> **Supersedes**: nothing; it refines D-005 §2 for the spec judge.

> **D-NNN-2 — A session has not advanced while the engine still names the step it ran as next**
>
> **Date**: (build date) · **status**: proposed · **Accepted by**: nobody yet. Agent's choice, from T-008's plan.
>
> **Context**: `runner.Step` counts a session done when the fresh state is in the step's `to` (D-003). A judge routed through the next step leaves the state as it found it: the spec judge leaves `claimed` with or without a verdict. So a judge that wrote nothing would read as advanced. T-009 met this at `built` and gave each verdict its own state. T-008's criteria keep `ready` and `claimed` (AC-1, AC-3), so the state alone cannot tell the two cases apart.
>
> **Decision**: a session advanced when the fresh state is in the step's `to` **and** the fresh `Next` is not the step's own skill. Otherwise the runner resumes it as for any other shortfall. No existing step leaves its own skill as next, so no outcome changes for them.
>
> **Consequences**:
> - A judge that writes no verdict, or a stale one, is resumed up to `retries` and then logged `stuck`.
> - A future step whose success is meant to leave itself next (a loop) has to be written another way.
>
> **Supersedes**: nothing; it refines D-003's "judged by the state it reads afterwards".

## Verification

- Stage 1:
  - `go test -count=1 ./internal/state ./internal/runner ./internal/brief ./steps ./cmd/factory ./tools/process`, then `make check`.
  - `bin/factory --fetch --offline state T-001` (or any unplanned item on `main`, after a local merge of the branch into a scratch ref) reads `ready`, next `sf-judge-spec`. `bin/factory --offline brief <that id>` is the judge's brief, ending in "must read claimed, unready or needs-owner".
  - Manual, optional, costs one session: `bin/factory step <a ready item>` writes `judgments/spec.md` on its branch, and `factory state` then reads `claimed`/`sf-plan`, or `unready`.
- Stage 2:
  - The same test command, then `make check`.
  - Manual: commit a `fail` verdict at the item's blob on a scratch branch. `bin/factory --offline state <id>` reads `unready`, next `sf-revise-item`, with the findings in `DETAIL`/notes. `bin/factory --offline brief <id>` shows them as `- Note:` lines.
- Both: `bin/factory --fetch --offline state T-008` reads `building` after the first code commit, and `built` once AC-1 to AC-3 are named.

## For the build session

- **Plan-only commits stay inside `docs/work-items/`.** This branch has only the claim and this plan, so it reads `planned`. The first code commit makes it `building`, as intended.
- **Push the first time with `git push -u origin feat/T-008-spec-judge`.** The worktree's branch was made from `origin/main` and tracks it.
- *(gotcha)* **Making `spec` a default judge changes what every parsed adapter routes.** Every test that builds its adapter with `adapter.Parse` or `Defaults()` and starts a ready item now gets `sf-judge-spec` (Fact 13). Set `judges` explicitly where a test is not about judges. Run the whole suite, not one package.
- *(gotcha)* **The spec judge must run `git hash-object` on the item after its claim commit.** The claim changes `status:`, which changes the blob. A sha taken before it is stale the moment it is pushed. Put this in `judge-spec.md`'s body as well as in gotchas.md.
- **`Next` is set in a `defer` (`state.go:273`).** The spec route must feed it through one local variable, not by setting `s.Next` in the body, or the `defer` overwrites it.
- **`state.Skills()` reads only `nextStep`** (Fact 11). Without `routed`, `sf-judge-spec` and `sf-revise-item` escape `TestStepsMatchTheGraph`.
- **The architecture test needs `judge-spec`, `sf-judge-spec` (and `revise-item`, `sf-revise-item` in stage 2) in `docs/architecture/logical-view.md`** in the same commit as the step. It also checks every test name a scenario quotes.
- **Steps are Go templates with `missingkey=error`.** The judgment needs 3 to 8 bullets. Never edit `skills/*/SKILL.md`; run `go test ./steps -update`.
- **Parallel items:**
  - **T-009** (`origin/feat/T-009-tests-judge`, planned) adds `Verdict.Findings()` and the cap of 10 notes. Whichever of T-008 and T-009 merges first adds that helper, and the other reuses it; check `origin/main` first. T-009 adds no runner rule. D-NNN-2 is T-008's own, and it must keep T-009's routes as they are (Fact 17). Rerun T-009's state and runner tests if it merged first. Both add a name to `KnownJudges` (`tests`, `spec`) and rows to the same view tables, and both take a new scenario number: a trivial merge, but take the numbers last.
  - **One currency helper for all three.**
    - The questions and spec verdicts pin a blob and use `Engine.current(sha, ref, path)` as it is. T-008 adds no currency code.
    - T-009's tests verdict pins a commit (a tree diff outside `items_dir`).
    - T-013's gate record pins a commit (`Engine.OnlyItemSince(sha, ref, id)`).

    Those two commit checks should be one helper next to `current`, not two. If T-008's build is the one touching `state.go` when either has landed, don't add a third. Leave a note in gotchas.md if the two still differ.
  - **T-010** adds `judges_step`. If it merged first, `judge-spec.md` carries `judges_step: plan` in stage 1 and `revise-item` in stage 2. If it merges later, its build adds the field.
  - **T-003** adds the project-scope `item` step. `revise-item` is a separate file and does not conflict. If T-003 merged first, cite its `item.md` in `revise-item.md`'s `source`.
  - **T-012** may turn the claim prose into `{{tool "claim"}}`. Word the judge's claim exactly as `plan.md` does today, so that change touches every step alike.
