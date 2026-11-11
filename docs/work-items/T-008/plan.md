# T-008 plan: A spec judge says whether an item's criteria are good enough to plan or build before a session spends a run on it

This plan starts from the archived one (tag `archive/T-008-plan`, 3bca75f), checked again against `origin/main` at 931ab7d. What changed since then, and what the code says differently from the item:

1. **T-009 has merged.** `Verdict.Findings`, `maxFindingNotes` and the states `verified` and `refuted` exist (Facts 4, 5). The fail-notes rule is written inline in `tested`, so this plan pulls it out into one helper that both judges call, instead of writing a second copy.
2. **A `docs/<ID>-spec` branch would claim the item** (Fact 3), so it would read `claimed`, not `ready`. The base is no better, because `merge: owner` would make every verdict wait on a pull request. So the judge claims the item's branch, as every step does, and commits the verdict there. The verdict is read at the ref the item is read from.
3. **"The item step" cannot be T-003's `sf-item`.** On its branch (PR #42, shipped, not merged) `steps/item.md` is `scope: project` and takes a sentence, not an id (Fact 12). A project step can be no item's next step (Fact 10). So this plan adds an item-scope `revise-item` step that rewrites an existing item from the findings. The judge never rewrites, as the item says.
4. **The runner would count a judge that did nothing as done.** The spec judge leaves a claimed item `claimed` whatever it decides, and `runner.Step` looks only at `to` (Fact 8). T-009 solved this at `built` with two new states. T-008 can't, because AC-3 keeps a pass at `ready` with the usual next step. So this plan adds one rule: a session has not advanced while the fresh engine still names its own skill as next.
5. **Two places in the docs and code say the item's sha is a commit pin; the item says it is the item file's blob.** `docs/architecture/logical-view.md:95` and the comment at `internal/state/state.go:577` say T-008 reuses `OnlyItemsChangedSince`, which pins a commit. AC-3 and the item's scope pin the blob of the item file instead, which is what `Engine.current` already checks for the questions judge (Fact 6). This plan follows the item, and the build fixes both sentences.
6. **`docs/design.md:88` says bugs and chores skip the spec judge.** AC-1 says the judge comes "before sf-plan or sf-build", and from `ready` only bugs and chores go to `sf-build` (Fact 7). This plan follows the criterion, and the build changes the sentence.

Invariants this plan keeps, from the views' "For the next milestones":

- **A state is a pure function of git and the forge** (logical view). The verdict is a file at the item's ref, read with `Engine.Verdict`. Nothing is stored.
- **A verdict enters the model only as a file on the item's branch** (logical view). The base also counts, as it does for a merged plan.
- **Steps and the graph agree** (`TestStepsMatchTheGraph`). `sf-judge-spec` and `sf-revise-item` are named by `state.Skills()`, and both have item-scope step files.
- **Judge after, by state** (process view). The new runner rule reads only the fresh engine's `State` and `Next`.
- **The engine never grades** (D-001, D-005). It reads `verdict:` and `sha:`. Whether the criteria are good is the judge's call.

Extension points it uses: "A verdict (D-005)" in the logical view (`judgments/spec.md`, `Engine.Verdict`, `spec` in `adapter.KnownJudges`); "A step or judge" (`steps/judge-spec.md`, `steps/revise-item.md`); "Judges (T-007 to T-009)" in the process view. Its route goes through `Engine.next`, as `skip_plan_kinds` already does. It adds no state, no `reads` key, no adapter field and no work-item field.

## Owner questions

None.

## Answers taken

- **The owner chose (a), 2026-11-11: build now on T-019's numbers, and measure the spec judge afterwards with two benchmark runs, one with `judges` as default and one without `spec`, on the first tagged release that includes it.** The owner's answer, in this session: "go with (a) for T-008". So stage 1 writes the third decision the section below names, superseding D-019 §5's benchmark condition for T-008 and quoting that answer. The question as it was asked:

  > 1. **D-019 §5 says T-008 waits for "T-019's numbers on the tests judge and a benchmark run with and without it". T-019's numbers exist; no benchmark run with and without the tests judge does.** Kept for the owner by the questions judge: case 5, "a question the brief or the owner has already said to ask", since the owner set this condition in D-019 §5 (accepted 2026-11-10, `docs/decisions/D-019.md:32`), and option (a) would supersede it; option (b) is also case 2, "money beyond the budgets the adapter sets": `max_budget_usd: 10` per session, against about $52 per benchmark run plus the judges (D-019's consequences). T-016's tool is merged, but this repository has no release tag and no benchmark report. `factory log --outcomes` on 2026-11-11 reads: merged as opened 10/12 for items the tests judge passed and 5/14 for the others; reworked 0/12 for passed items and 2/14 for the others. Those numbers favour the tests judge. They are confounded, though: every passed item came later than the unpassed ones, after the read lists and tools landed. Options:
  >    - (a) Build now on T-019's numbers. Measure the spec judge itself afterwards with two benchmark runs, one with `judges` as default and one without `spec`, on the first tagged release that includes it. That needs a decision superseding D-019 §5's benchmark condition for T-008.
  >    - (b) Run the two benchmark runs with and without the tests judge first (about $110 or more), then build.
  >    - (c) Park T-008.
  >
  >    **Recommendation: (a).** Planning costs nothing extra. A with/without run is a one-line `judges:` change, and it measures the judge being added rather than an earlier one. If the owner chooses (b) or (c), this plan stays valid as written.
- **No new state. `ready` and `claimed` name `sf-judge-spec` as next while no current verdict lets the item on** (agent's choice, D-NNN-1 §1). AC-1 says "a ready item … is next-stepped", and AC-3 says a pass "makes the item ready with its usual next step". A new state would also need changes to `pick` and `NextReady`, which take only `ready` items or items with a branch (Fact 9).
- **The judge claims the item and commits the verdict on its branch. The verdict is read at the item's ref, the branch or else the base** (agent's choice, D-NNN-1 §2). See point 2 above and Fact 3. AC-1 and AC-3's "ready" cases are the base cases (a verdict merged to the base), and their "claimed" cases are the branch cases.
- **`sha` is the item file's blob at that ref, taken after the claim's status edit** (the item's scope; D-NNN-1 §3). The check is `Engine.current`, the same one the questions judge uses (Fact 6). There is no new currency code, and `OnlyItemsChangedSince` is not used.
- **Every kind is judged, bugs and chores included** (agent's choice, D-NNN-1 §4). AC-1 names `sf-build`. A repository that wants fewer sessions turns it off with `judges:`.
- **`pass`, `fail` and `owner` are all read** (agent's choice, D-NNN-1 §5):
  - `pass`: the usual next step.
  - `fail`: `unready`, the findings as notes, next `sf-revise-item`. Until stage 2 lands, next is `owner`.
  - `owner`: `needs-owner`. A scope that contradicts the vision is D-005 §3's first case.
  - Anything else, a bad sha, or a file that does not parse counts as no verdict, with a note, as the other two judges do.
- **The fail route goes to a new item-scope step, `revise-item`** (agent's choice, D-NNN-1 §6). See point 3 above. Its owner questions and draft decisions go in the item's Notes, the convention T-003's D-035 §4 sets for filing (Fact 12). Nothing goes into `docs/decisions/` from it.
- **A session has not advanced while its own skill is still next** (agent's choice, D-NNN-2). See point 4 above. No existing step's `to` leaves its own skill as next, so no current outcome changes (Fact 11). The rule applies to `to` only, not to `back`.
- **One helper for finding notes** (agent's choice). `findingNotes(v Verdict, path string) []string` returns at most `maxFindingNotes` findings, then one line naming the rest and the file. It is moved out of `tested` unchanged and called by both the tests judge and the spec judge. `TestTestsJudge` must stay green without edits.
- **The contact policy is cited, not copied** (D-011 §6). `steps/judge-questions.md` stays the one place D-005 §3's list is written. `judge-spec.md` points to D-005 §3 for an `owner` verdict.
- **Models** (D-006): `judge-spec` runs on opus at medium effort, as a judge. `revise-item` runs on sonnet at medium effort, as authoring. The judge is no weaker than the step it judges. T-010 (`judges_step`) is not merged; if it merges first, `judge-spec.md` gets `judges_step: plan` in stage 1 and `revise-item` in stage 2.
- **`judges:` keeps its one meaning** (D-011 §5). `spec` joins `KnownJudges`, so an unset `judges` runs it, and `judges: []` skips it.

## Facts

1. `nextStep` maps `Ready` and `Claimed` to `sf-plan` and `Unready` to `owner`: `internal/state/state.go:46-60`. `Engine.next` changes `Ready`/`Claimed` to `sf-build` for `skip_plan_kinds`, and `Built` to `sf-ship` with no tests judge: `internal/state/state.go:615-624`. `Of` sets `Next` in a `defer` from `e.next(it, s.State)`: `internal/state/state.go:343`.
2. With no branch, `Of` decides blocked, then unready (no criteria, not a chore), then a plan on the base, else `Ready`: `internal/state/state.go:391-406`. With a branch it decides filing, shipped, tested (built, verified or refuted), building, planned, else `Claimed`: `internal/state/state.go:416-430`. A broken item file reads `Unready` with `nextStep[Unready]`, before everything else: `internal/state/state.go:331-337`.
3. `claim` takes as the item's branch any unmerged branch whose short name matches `(^|/)<ID>(-|$)`, other than main, master and the base: `internal/state/state.go:220-247`. A `docs/T-8-spec` branch therefore claims T-8.
4. `Engine.Verdict(ref, id, judge)` reads `<items_dir>/<ID>/judgments/<judge>.md` at ref. A missing file is false, and a file that does not parse is false with a `Note`: `internal/state/state.go:483-496`. `Verdict.Findings` gives the body's `- `/`* ` lines: `internal/state/state.go:500-511`.
5. `maxFindingNotes = 10`, and the cap with its "N more findings in <file>" line is written inline in `tested`'s `fail` case: `internal/state/state.go:515`, `:552-567`.
6. `current(sha, ref, path)` is true when sha (7 to 64 hex digits, lower-cased) is a prefix of `git rev-parse ref:path`: `internal/state/state.go:606-613`. `planned` uses it for the questions verdict against the plan's blob: `internal/state/state.go:457`. The comment at `internal/state/state.go:573-580` says the spec judge would use `OnlyItemsChangedSince`, and so does `docs/architecture/logical-view.md:95`.
7. `skip_plan_kinds` is `[bug, chore]` here (`.claude/factory.yml:6`) and by default (`internal/adapter/adapter.go:143-145`).
8. `runner.Step` reports `Advanced` when the fresh state is in `st.To` (`internal/runner/runner.go:219-224`), or is in `st.Back` and differs from the start (`:226-231`). It never looks at `Next`. The retry prompt names the state and every note: `internal/runner/runner.go:256-279`.
9. `pick` takes first an item with a branch whose next starts with `sf-`, then any `Ready` item: `internal/runner/runner.go:323-339`. `NextReady` returns the first `Ready` item: `internal/state/state.go:653-671`. An `unready` item with a branch and next `sf-revise-item` is therefore picked; one with no branch is not.
10. `TestStepsMatchTheGraph` skips project steps, and requires every skill in `state.Skills()` to have an item-scope step file and every `from`/`to`/`back` to be a state: `steps/steps_test.go:47-69`. `state.Skills()` reads only the values of `nextStep`: `internal/state/state.go:68-77`. A skill that only `Engine.next` returns escapes the check unless `Skills()` lists it.
11. No current step's `to` leaves its own skill as next: plan `[planned, needs-owner, questioned]`, build `[built]`, ship `[shipped, done]`, judge-questions `[planned, needs-owner]`, judge-tests `[verified, refuted]` (`steps/*.md` frontmatter). Their nexts are `sf-build`, `owner`, `sf-judge-questions`, `sf-judge-tests` or `sf-ship`, `merge`, `sf-ship` and `sf-build`. Ship's `back: [built]` reads `sf-ship` with no tests judge, which is why D-NNN-2 is checked on `to` only.
12. T-003's branch (`origin/feat/T-003-a-session-can-file-a-work-item-through-t`, PR #42 open) adds `steps/item.md` with `scope: project` and `reads: [input]` (lines 1-10 of that file). Its D-035 §4 puts owner questions (`Owner question:` with a recommendation) and draft decisions in the item's Notes.
13. `adapter.KnownJudges = []string{"questions", "tests"}`: `internal/adapter/adapter.go:69`. `defaults()` sets `Judges` to a clone of it when nil: `internal/adapter/adapter.go:146-148`. `internal/adapter/adapter_test.go:27` expects exactly `["questions", "tests"]`.
14. Tests whose adapter runs every judge and that start from a ready or claimed item, which a default `spec` would reroute to `sf-judge-spec`:
    - `internal/runner/runner_test.go:69-70`, `:152-153`, `:206`, `:245`, and `internal/runner/cost_test.go:25`: `Defaults()` with a ready `BUG-1`, expecting `sf-build`/`built`;
    - `cmd/factory/plugin_test.go:56`, `cmd/factory/main_test.go:50`, `cmd/factory/brief_test.go:43,121`, `cmd/factory/readfirst_test.go:20`, `cmd/factory/cli_test.go:46`: `factory.yml` files with no `judges`.
    - `internal/state/state_test.go:63` (`engine`) builds `adapter.Adapter{}` with nil `Judges`, so it runs no judge and `TestStates` is unaffected. `parsed` (`:344-355`) runs every judge. `TestQuestionsJudge` and `TestTestsJudge` use it only on planned and built items, which the spec route does not touch.
15. `brief.Build` with no step named takes `s.Next` and refuses a next that is not `sf-*` (`internal/brief/brief.go:65`). When the state is not in the step's `from`, it says so in the brief (`:117-118`). Every note goes into "Where the item stands", so findings carried as notes reach the next session.
16. `hasWork` counts any tree difference from the merge-base outside `items_dir`, except files added under `decisions` (`internal/state/state.go:685-699`, D-028). A claim, a verdict and an item rewrite are all under `docs/work-items/`, so none of them is work.
17. Docs that name the routes this plan changes:
    - `docs/architecture/logical-view.md`: the model paragraph `:7` ("Planned: the spec judge"), the tests-verdict paragraph `:95`, the states table `:108` (unready), `:112` (ready), `:113` (claimed), the steps list `:127` and skills `:131`, the `judges` row `:165`, the milestones line `:189`, the verdict extension point `:202`.
    - `docs/architecture/process-view.md:144`: the judges row.
    - `docs/architecture/scenarios.md`: the item's-life diagram `:12-28`, the planned row `:518`.
    - `docs/design.md`: the graph table `:45`, the judges sketch `:83` (`fail ──▶ sf-item`), and `:88` ("bugs and chores skip the spec judge").
18. Next free decision id at planning time is D-036 (`bin/factory next-id D`). T-003's branch holds D-035.

## Stages

Each stage is one session and merges on its own. Every AC-n lands in exactly one stage.

### Stage 1: the spec judge is owed before an item starts, and a pass lets it on (AC-1, AC-3)

After this stage, a ready or claimed item with no current spec verdict goes to `sf-judge-spec`. A current `pass` gives the usual next step. A current `fail` reads `unready`, next `owner`, with the findings as notes, until stage 2 sends it to `sf-revise-item`. A current `owner` reads `needs-owner`.

- `steps/judge-spec.md`, then `go test ./steps -update` for `skills/sf-judge-spec/SKILL.md`:
  - frontmatter: `step: judge-spec`, `skill: sf-judge-spec`, `argument_hint: <ID>`, `model: opus`, `effort: medium`, `from: [ready, claimed]`, `to: [claimed, unready, needs-owner]`, `reads: [item, decisions, items, read_first]`. `source:` is OpenUP's task-spec rubric (open-up-for-ai-agents `.claude/rubrics/task-spec-rubric.md`) and D-005 §1, §3.
  - body:
    1. Claim the item if no branch claims it, worded as `plan.md` words it. Commit and push the claim **before** judging.
    2. The rubric, five points:
       - each AC-n is testable from outside and stated from the user's side;
       - the item is one session's worth, or a plan can split it into stages that each fit one;
       - the scope says what is in and what is out;
       - no call a later session would reopen is left unrecorded;
       - nothing in the item contradicts `docs/vision.md`'s scope.
    3. The verdict:
       - `pass` when all five hold;
       - `fail` with one `- ` line per finding, each naming the rubric point and the AC-n or line it is about;
       - `owner` only for one of D-005 §3's cases, named. The list lives in `judge-questions.md`; cite it, don't copy it.
    4. Write `{{.Items}}/{{.ID}}/judgments/spec.md` with frontmatter `judge: spec`, `verdict`, and `sha` from `git hash-object {{.Items}}/{{.ID}}.md`, run after the claim commit, followed by `## Findings`. Rubric results go in a table, not bullets: every `- ` line is a finding (gotchas.md, "a tests verdict…").
    5. Commit only that file as `docs({{.ID}}): spec judged` and push. Don't edit the item: rewriting is the next session's job.
  - judgment, 3 to 8 bullets:
    - every finding names a rubric point and the AC-n or line;
    - no pass for criteria a test cannot reach from outside;
    - `owner` only for a named D-005 §3 case;
    - the sha is the item's blob after the claim;
    - only the claim and the verdict change.
- `internal/adapter/adapter.go:69`: `KnownJudges = []string{"questions", "tests", "spec"}`, with the comment naming T-008. Update `adapter_test.go:27`.
- `internal/state/state.go`:
  - `func (e *Engine) spec(s *State, it items.Item, ref, id string) (Name, string)`, called where `Of` would otherwise set `Ready` (`:400`, ref the base) or `Claimed` (`:429`, ref the branch). It returns the state and a next step, where `""` means `Engine.next` decides.
  - Unless `e.Adapter.Runs("spec")`, it returns `(Ready|Claimed, "")`. Otherwise it reads `e.Verdict(ref, id, "spec")` and checks `e.current(v.SHA, ref, itemsDir+"/"+id+".md")`:
    - missing, unparseable (its `Note` added), bad sha, or stale: the same state, next `sf-judge-spec`, with the note "no spec verdict at the item's sha" or "the spec verdict is stale";
    - `pass`: the same state, `""`, with the note "the spec judge passed the item";
    - `fail`: `Unready`, next `owner` (stage 2 changes this), notes "the spec judge failed the item; its findings:" and then `findingNotes`;
    - `owner`: `NeedsOwner`, next `owner`, with the findings as notes;
    - any other value: counts as none, with a note quoting it, next `sf-judge-spec`.
  - The `defer` at `:343` prefers a non-empty next that `spec` returned. Keep that in one local variable the `defer` reads, not in `s.Next` set in the body, which the `defer` would overwrite.
  - Extract `findingNotes(v Verdict, path string) []string` from `tested`'s `fail` case (`:553-566`), unchanged, and call it from both.
  - `Skills()` also lists the skills only `Engine.next` returns: a `var routed = []string{"sf-judge-spec"}` next to `nextStep`, so `TestStepsMatchTheGraph` checks it.
  - Fix the comment at `:573-580`: the spec verdict pins the item file's blob through `current`, not a commit.
- `internal/runner/runner.go:219`: advanced only when `slices.Contains(st.To, string(now.State)) && now.Next != st.Skill` (D-NNN-2). `back` is unchanged.
- Tests:
  - `internal/state/state_test.go` `TestSpecJudge`, in a real temp repository with `parsed`, the way `TestQuestionsJudge` does it:
    - `t.Run("T-008 AC-1: a ready item with no spec verdict at its file's sha goes to the spec judge before sf-plan or sf-build", …)`:
      - On the base, feature `T-7` and bug `BUG-7` read `Ready`, next `sf-judge-spec`, with the note.
      - A verdict on the base at an older blob of `T-7.md` (`hash-object` before an edit) is stale: still `sf-judge-spec`, with "stale".
      - A 6-digit sha, `verdict: maybe`, and a file that does not parse all count as none.
      - With `judges: [questions, tests]` and with `judges: []`, the nexts are `sf-plan` and `sf-build`.
      - A claimed branch with no verdict reads `Claimed`, next `sf-judge-spec`.
    - `t.Run("T-008 AC-3: a pass at the item's sha gives the usual next step, and an edit to the item makes it stale", …)`:
      - A pass on the base at `T-7.md`'s blob reads `Ready`, next `sf-plan`; at `BUG-7.md`'s blob it reads `Ready`, next `sf-build`.
      - On a branch `feat/T-7-x`, after the claim (a status edit), a pass at the branch's blob reads `Claimed`, next `sf-plan`.
      - Commit an edit to `T-7.md`'s acceptance on the branch: next `sf-judge-spec`, note "stale".
      - An `owner` verdict at the current blob reads `NeedsOwner`, next `owner`.
    - A subtest with no AC in its name: a `fail` at the current blob reads `Unready`, next `owner`, with each finding as a note. Stage 2 moves it into the AC-2 test.
    - `TestTestsJudge` passes unchanged after `findingNotes` is extracted.
  - `internal/runner/runner_test.go`, a subtest with no AC in its name: a fake `claude` that only claims leaves the item `claimed`, next `sf-judge-spec`. `r.Step(id, "")` must not report `Advanced`, and the log reads `retry`, then `stuck`. A fake that also writes a current pass advances.
  - Fix the tests in Fact 14. Set `a.Judges = []string{"questions", "tests"}` after `Defaults()`, or `judges: [questions, tests]` in the `factory.yml`, where a test is not about judges. Read each one before changing it, and run the whole suite.
  - `internal/brief/brief_test.go`, with no AC: with no step named, a ready item is briefed for `sf-judge-spec`, and the brief says it must reach `claimed, unready or needs-owner`.
- Docs, in the same commit:
  - logical view:
    - `ready` and `claimed`: next `sf-judge-spec` while the adapter runs `spec` and no current verdict lets the item on;
    - `unready`: also "a current spec `fail`";
    - `needs-owner`: also "a current spec `owner`";
    - the steps and skills lists gain `judge-spec` and `sf-judge-spec`;
    - `judges` defaults to `questions`, `tests`, `spec`;
    - a "Spec verdict" paragraph beside the tests verdict's: blob-pinned through `current`;
    - fix `:7`, `:95`, `:189` and `:202` (Fact 17).
  - process view `:144`: "picked by `nextStep` or `Engine.next` from what its verdict file says; the runner counts a step done only when it reaches its `to` and its own skill is no longer next (D-NNN-2)". "Judge after, by state" mentions `Next`.
  - scenarios: a new scenario, "An item's criteria are judged before a plan is spent on it", quoting the stage 1 test names (take the next number at build time). The item's-life diagram gains the judge between `RD` and `sf-plan`/`sf-build`. Remove the planned row at `:518`.
  - design.md: `:45` (ready's next), `:83` (`fail ──▶ sf-revise-item`), and `:88` ("bugs and chores skip the plan but not the spec judge"). The Judges paragraph says the spec judge pins `sha` to the item file's blob.
  - gotchas.md: the traps marked *(gotcha)* under "For the build session".
  - `.claude/factory.yml`: `read_first` gains `judge-spec: [docs/process.md#1-work-items, docs/process.md#6-decisions]` (agent's choice). It takes effect once merged.
  - `docs/decisions/D-NNN.md` for D-NNN-1 and D-NNN-2, both `proposed`.
- **Reaches the system:** a real bare origin and clone, real commits and pushes, real `git hash-object`, and a fresh `state.Engine` built with `adapter.Parse`, as a repository gets it. The runner subtest runs a real fake `claude` process in the item's worktree.
- **Leaves alone:** `planned` and the questions judge, `tested`'s behaviour, `pick`, `NextReady`, the brief's text, and T-003's `item` step.

### Stage 2: a failed spec goes to the item step with the findings (AC-2)

After this stage, a current spec `fail` reads `unready`, next `sf-revise-item`. That session rewrites the item from the findings in its brief. The rewrite makes the verdict stale, so the judge runs again.

- `steps/revise-item.md`, then `go test ./steps -update`:
  - frontmatter: `step: revise-item`, `skill: sf-revise-item`, `argument_hint: <ID>`, `model: sonnet`, `effort: medium`, `from: [unready]`, `to: [ready, claimed]`, `reads: [item, decisions, items, read_first]`. `source:` is kaze-webapp's `.claude/skills/sf-item` (its criteria section), D-005 §5, and T-003's `steps/item.md` if that has merged.
  - body:
    1. Read `{{.Items}}/{{.ID}}/judgments/spec.md` and the notes above.
    2. Rewrite only `{{.Items}}/{{.ID}}.md`: its criteria, scope and notes. Keep the id, kind and milestone. Answer each finding, or say in the item's Notes why it stands.
    3. A call a later session would reopen goes in the item's Notes as draft decision text marked "(agent's choice)". An owner question goes there as `Owner question:` with a recommendation (D-035 §4's convention). Never write into the decisions directory.
    4. Commit `docs({{.ID}}): criteria revised` on the item's branch (claim it first if none does) and push. Don't touch the verdict: the edit makes it stale, and the judge runs again.
  - judgment, 3 to 8 bullets:
    - every finding is answered;
    - criteria are reachable from outside;
    - nothing outside the item file changes;
    - the scope is not widened beyond the item's Why;
    - no new owner question unless it is a D-005 §3 case.
- `internal/state/state.go`: the `fail` case returns next `sf-revise-item`, and `routed` gains it.
- If T-010 has merged: `judge-spec.md`'s `judges_step` becomes `revise-item` (opus ranks at least sonnet).
- `.claude/factory.yml`: `read_first` gains `revise-item: [docs/process.md#1-work-items]` (agent's choice).
- Tests:
  - `internal/state/state_test.go` `TestSpecJudge`: the stage 1 fail subtest becomes `t.Run("T-008 AC-2: a fail at the item's sha leaves it unready with the findings in its notes and the item step next", …)`:
    - on a claimed branch, a current `fail` with two findings reads `Unready`, next `sf-revise-item`, `Branch` set, and both findings are notes;
    - on the base, with no branch, the same;
    - with eleven findings, ten notes and "1 more finding in docs/work-items/T-7/judgments/spec.md";
    - then commit an edit to the item on the branch: `Claimed`, next `sf-judge-spec`, "stale".
  - `internal/brief/brief_test.go`, no AC: `brief.Build(e, id, "")` for that item renders `sf-revise-item`, and both findings appear as notes.
  - `steps/steps_test.go`: `TestStepsMatchTheGraph` covers `sf-revise-item` through `routed`. Nothing to add.
- Docs:
  - logical view: `unready`'s next is `sf-revise-item` for a spec `fail`, and the steps list gains `revise-item`;
  - the scenario from stage 1 gains the fail path and the AC-2 test;
  - the item's-life diagram gains `unready -->|sf-revise-item| ready/claimed`.
- **Reaches the system:** the same real repository and engine, and the real embedded step rendered by `brief.Build`.
- **Leaves alone:** an `unready` item with no criteria or a broken file, which still goes to `owner`; the judge; the runner.

## Decisions to record

Write both in stage 1 as `docs/decisions/D-NNN.md`, status `proposed`. Take the ids right before writing, with `bin/factory next-id D` (D-036 was free at planning; T-003 holds D-035). If the owner answers the question above with (a), write a third decision in stage 1 that supersedes D-019 §5's benchmark condition for T-008, quoting the owner's answer.

> **D-NNN-1 — The spec judge: owed from `ready` and `claimed` through the next step, a verdict pinned to the item file's blob, `fail` to `sf-revise-item`**
>
> **Date**: (build date) · **status**: proposed · **Accepted by**: nobody yet. Every point is the agent's choice, from T-008's plan under D-005.
>
> **Context**: D-005 adds a spec judge before an item is planned or built. T-008 leaves open where its verdict lives before a branch exists (a `docs/<ID>-spec` branch or the base), how the route reads, and what "the item step" is on a fail. A branch named after the id claims the item (`state.claim`). Under `merge: owner`, a verdict on the base waits for a pull request. T-003's `item` step is project scope and files only new items.
>
> **Decision**:
> 1. No new state. An item that would be `ready` or `claimed` has next `sf-judge-spec` while the adapter runs `spec` and no current verdict lets it on. `Engine.next` picks it, as it picks `sf-build` for `skip_plan_kinds`. `pick` and `NextReady` are unchanged.
> 2. The judge claims the item, as every step does, and commits `<items_dir>/<ID>/judgments/spec.md` on its branch. The verdict is read at the ref the item's state is read from: the branch, else the base. A verdict merged to the base counts too.
> 3. The verdict is current when its `sha` is a prefix of the item file's blob at that ref (`Engine.current`, as for the questions verdict and the plan). The judge runs `git hash-object` after the claim's status edit. Any later edit to the item makes the verdict stale. A verdict taken at the base's blob is stale once a claim edits the status, which costs one more judge session.
> 4. Every kind is judged, bugs and chores included: they skip the plan, not the spec judge. AC-1 asks for the judge before `sf-build` as well as `sf-plan`. A repository that wants less sets `judges:`.
> 5. `pass` gives the usual next step. `fail` gives `unready`, with one note per finding (`Verdict.Findings`, at most ten and then a line naming the file, through the same `findingNotes` the tests judge uses), next `sf-revise-item`. `owner` gives `needs-owner`, for a D-005 §3 case such as scope against the vision. Any other value, a bad sha, or a file that does not parse counts as none, with a note, and never fails the engine.
> 6. "The item step" for an existing item is `revise-item` (item scope, sonnet). It rewrites the item from the findings in its brief, and keeps its owner questions and draft decisions in the item's Notes (D-035 §4). T-003's `item` stays the step that files new items. The judge never edits the item.
> 7. The judge runs on opus at medium effort.
>
> **Consequences**:
> - Every unplanned item costs one opus session before it starts, and one more after each rewrite.
> - Items that are `ready` or `claimed` without a plan when this merges are judged first.
> - An `unready` item with no branch (a `fail` merged to the base) is not picked by `factory run`, which takes only `ready` items and items with a branch.
> - design.md's "bugs and chores skip the spec judge" is replaced.
>
> **Supersedes**: nothing. It refines D-005 §2 for the spec judge.

> **D-NNN-2 — A session has not advanced while the engine still names the step it ran as next**
>
> **Date**: (build date) · **status**: proposed · **Accepted by**: nobody yet. Agent's choice, from T-008's plan.
>
> **Context**: `runner.Step` counts a session done when the fresh state is in the step's `to` (D-003). A judge routed through the next step leaves the state as it found it: the spec judge leaves `claimed` with or without a verdict, so a judge that wrote nothing would read as advanced. T-009 met this at `built` and gave each verdict its own state (D-017). T-008's criteria keep `ready` and `claimed` (AC-1, AC-3), so the state alone cannot tell the two cases apart.
>
> **Decision**: a session advanced to a `to` state only when the fresh `Next` is not the step's own skill. Otherwise the runner resumes it, as for any other shortfall. `back` states are unchanged: ship sent back to `built` with no tests judge reads `sf-ship` and is still `sent back`. No current step's `to` leaves its own skill as next, so no current outcome changes.
>
> **Consequences**:
> - A judge that writes no verdict, or a stale one, is resumed up to `retries` and then logged `stuck`.
> - A future step whose success is meant to leave itself next (a loop) has to be written another way.
>
> **Supersedes**: nothing. It refines D-003's "judged by the state it reads afterwards".

## Verification

- Stage 1:
  - `go test -count=1 ./...`, then `make check`.
  - `go test -count=1 -run 'TestSpecJudge|TestTestsJudge|TestStepsMatchTheGraph' ./internal/state ./steps -v`: the AC-1 and AC-3 subtests pass, and `TestTestsJudge` passes unchanged.
  - Manual, offline: in a scratch clone with the branch merged into a scratch `main`, `bin/factory --offline state T-010` reads `ready`, next `sf-judge-spec`, and `bin/factory --offline brief T-010` is the judge's brief, ending in "must read claimed, unready or needs-owner".
  - Manual, optional, costs one session: `bin/factory step <a ready item>` writes `judgments/spec.md` on its branch, and `factory state` then reads `claimed → sf-plan` or `unready`.
- Stage 2:
  - The same test commands, then `make check`.
  - Manual: in the scratch clone, commit a `fail` verdict at the item's blob on its branch. `bin/factory --offline state <id>` reads `unready`, next `sf-revise-item`, with the findings in the notes, and `bin/factory --offline brief <id>` shows them.
- Both: `bin/factory --offline state T-008` reads `building` after the first code commit, and `built` once AC-1 to AC-3 are named.

## For the build session

- **The owner question above gates the build, not the plan.** Build only once it is answered. If the answer is (a), stage 1 also writes the decision that supersedes D-019 §5's benchmark condition for T-008.
- **This plan branch holds only the claim and the plan**, so it reads `planned` (or `questioned`). The first code commit makes it `building`, as intended.
- *(gotcha)* **Making `spec` a default judge reroutes every parsed or `Defaults()` adapter that starts a ready or claimed item** (Fact 14). Set `judges` explicitly where a test is not about judges, and run the whole suite, not one package.
- *(gotcha)* **The spec judge must run `git hash-object` on the item after its claim commit.** The claim changes `status:`, which changes the blob, so a sha taken before it is stale the moment it is pushed. Put this in `judge-spec.md`'s body as well as in gotchas.md.
- *(gotcha)* **A spec verdict pins a blob, the tests verdict a commit.** Use `current` for spec, not `OnlyItemsChangedSince`. The comment at `internal/state/state.go:573-580` and `docs/architecture/logical-view.md:95` say otherwise and are stale; fix both.
- **`Next` is set in a `defer` (`state.go:343`).** Feed the spec route through one local variable, not by setting `s.Next` in the body, or the `defer` overwrites it.
- **`state.Skills()` reads only `nextStep`** (Fact 10). Without `routed`, `sf-judge-spec` and `sf-revise-item` escape `TestStepsMatchTheGraph`.
- **The architecture test needs `judge-spec` and `sf-judge-spec` (and in stage 2 `revise-item` and `sf-revise-item`) in `docs/architecture/logical-view.md`**, in the same commit as the step. It also checks every test name a scenario quotes.
- **Steps are Go templates with `missingkey=error`.** The judgment needs 3 to 8 bullets. Never edit `skills/*/SKILL.md`; run `go test ./steps -update`.
- **A verdict body's `- ` lines are findings** (gotchas.md, "a tests verdict stays current…"). `judge-spec.md` must put the rubric results in a table, as `judge-tests.md` does.
- **zsh eats `$VAR:s…`.** In a shell command, `git show $C:steps/x.md` runs zsh's `:s` modifier. Write `${C}:steps/x.md`. Found while planning.
- **Parallel items:**
  - **T-003** (PR #42, shipped, not merged) adds the project-scope `item` step, `factory file`, and D-035. `revise-item` is a separate file and does not conflict. If T-003 merges first, cite its `item.md` in `revise-item.md`'s `source`, and take decision ids after D-035. Both add rows to the logical view's steps list and a scenario, so take the numbers last.
  - **T-010** (ready) adds `judges_step`. If it merges first, `judge-spec.md` carries `judges_step: plan` in stage 1 and `revise-item` in stage 2. If it merges later, its build adds the field.
  - **T-014** (ready) adds tools the runner runs around a session. It does not touch the advance rule, but if it lands first, check its runner changes against D-NNN-2.

## Read first

- `docs/architecture/logical-view.md#work-items`
- `docs/architecture/logical-view.md#states-and-the-graph`
- `docs/architecture/logical-view.md#steps-skills-and-briefs`
- `docs/architecture/logical-view.md#the-adapter`
- `docs/architecture/logical-view.md#for-the-next-milestones`
- `docs/architecture/process-view.md#one-step`
- `docs/architecture/process-view.md#for-the-next-milestones`
- `docs/architecture/scenarios.md#the-items-life`
- `docs/architecture/scenarios.md#16-a-built-item-is-judged-before-ship`
- `docs/architecture/scenarios.md#planned-scenarios-not-built-yet`
- `docs/design.md#judges-d-005`
- `docs/decisions/D-017.md`
- `docs/gotchas.md#writing-tests`
- `docs/gotchas.md#steps-and-skills`
