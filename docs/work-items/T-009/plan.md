# T-009 plan: the tests judge records its verdict, and a built item ships only past a verdict at its sha

Checked against `origin/main` at `1c3018f`.

**First, where the item's wording and the code part ways.**

- "A verdict at an older sha is stale" cannot be read literally, as D-011's context already found for the questions judge: the commit that adds `judgments/tests.md` moves the branch past the sha it names. The questions judge pins its sha to the plan's blob (D-011 §2). The tests judge's subject is the branch's work, not one file. So this plan pins the sha to the commit the judge reviewed. The verdict is current while the tree outside `items_dir` at the branch's head is the same as at that commit. That is the same pathspec `hasWork` uses to decide what counts as work (`internal/state/state.go:499-503`). AC-1's "at the branch's sha" and AC-3's "the verdict's sha is the branch's head" are read that way.
- The item says `fail` routes to `sf-build` and `pass` to `sf-ship`. Both would leave the state at `built`, and the runner counts a step done only when the state it reaches is in the step's `to` (`internal/runner/runner.go:135`). A judge with `from: [built]` and `to: [built]` would read as done before it ran. A build sent back from `built` would also read as done before it fixed anything. D-011 §1 made the same call for `questioned`. So the verdict's two routes are two new states: `verified` (a current `pass`, next `sf-ship`) and `refuted` (a current `fail`, next `sf-build`). `built` keeps its derivation. Its next step becomes `sf-judge-tests` when the adapter runs the tests judge, and stays `sf-ship` when it does not.
- The item's Scope says the judge step "wraps `agents/sf-ac-reviewer.md`'s rubric". The agent lives in the plugin, not in an adopting repository, and a step body cannot include another file (`steps/steps.go` embeds only `steps/*.md`). This plan therefore copies the rubric into `steps/judge-tests.md` and keeps the agent for the ship step's stale path. A repository test fails when the two copies drift (see Answers taken).
- The build step tells the session not to push (`steps/build.md:43`). The engine reads a local branch strictly ahead of its remote first (`docs/design.md:54`, `state.branchFor`), so a judge's verdict on an unpushed build is still read. The judge does not push either.

Invariants kept (logical view, "For the next milestones"; process view; development view):

- A state is a pure function of git and the forge. The verdict enters only as a file on the item's branch, read with `Engine.Verdict` (D-005 §2). Nothing is stored.
- A new state is derived, never set: `verified` and `refuted` come from a rule in `Engine.Of` over the branch and its verdict file.
- The engine never grades and runs no repository command. It reads `verdict:` and `sha:`, compares two trees with `git diff`, and copies the findings into notes (D-001).
- A judge never stops the line. `fail` routes back to the build, a broken or stale verdict counts as none, and the owner can edit or delete the file (D-005 §5).
- Steps and the graph agree (`TestStepsMatchTheGraph`), and skills are generated (`TestSkillsInSync`).
- Judge after, by state: no special runner path. The judge is a step picked by `nextStep` (process view, "Judges").

Extension points used: "A verdict" and "A state" (`docs/architecture/logical-view.md`, "Extension points in the model"), "A step or judge", and the process view's "Judges (T-007 to T-009)" row (`docs/architecture/process-view.md:135`).

Parallel items:

- **T-008** (spec judge, not pushed yet) reuses the same pieces. These are `Engine.Verdict`, `adapter.KnownJudges` and `Adapter.Runs`, and they stay as T-007 left them. This plan adds `Verdict.Findings()`, the body's `- ` lines, for T-008's "findings in its notes" to reuse. The verdict's `sha` stays judge-specific: the plan's blob for questions, the item file's blob for spec, and the reviewed commit for tests.
- **T-013** (`origin/feat/T-013-shipping-tools`, claimed, no plan yet) rewrites `steps/ship.md` around `gate`, `evidence` and `pr`. Stage 2 below changes only ship's frontmatter `from` and the review instruction, so whichever lands second carries that paragraph into the other's text. `factory gate` merges the base. If the base moved by anything outside `items_dir`, the verdict goes stale and the ship session starts the reviewer, as AC-3 says. If T-013 has merged before stage 1 is built, the judge step reads `{{tool "evidence"}}` first (T-013's Scope leaves that to T-009).
- **T-010** (`origin/feat/T-010-model-overrides`) adds `judges_step:` to judge steps. `judge-tests` judges `build`, so it gets `judges_step: build` and stays on opus (D-006 §2: build runs opus, `steps/build.md:6`).

## Owner questions

None.

## Answers taken

- Every judge runs by default, so adding `tests` to `adapter.KnownJudges` turns the tests judge on for every repository whose adapter does not set `judges:`. `judges: []`, or a list without `tests`, keeps today's `built` → `sf-ship`. D-005 §5, D-011 §5.
- The judge is a fresh session that reviews and writes only the verdict file. It never edits code or tests. Item Scope; D-005 §1.
- `/code-review` stays in the ship step. Item Scope.
- A verdict's `sha` is the commit the judge reviewed (`git rev-parse HEAD` before it commits the verdict). The verdict is current when that sha (7 to 64 hex digits, `shaRe`) names a commit and `git diff --name-only <sha> <ref> -- . ':(exclude)<items_dir>'` prints nothing. A commit that changes only `items_dir` keeps the verdict current: a plan edit, a gate record, `status: done`, another item filed on the base. A merge of the base that brings code makes it stale. The rule compares trees, not history, so a revert back to the reviewed tree is current again. (agent's choice; D-NNN §1)
- The verdict routes through two new states. `verified` is a current `pass`, next `sf-ship`. `refuted` is a current `fail`, next `sf-build`. With no verdict, or a stale or broken one, the state is `built`, next `sf-judge-tests`. With the tests judge off, the state is `built`, next `sf-ship`, and any verdict file is ignored. (agent's choice; D-NNN §2)
- The tests judge writes only `pass` or `fail`. `owner`, any other value, a sha that is too short or not hex, and a file that does not parse all count as none, with a note, and never fail the engine. A criterion that would need the owner is a `fail` finding the build answers with a proposed decision. D-011 §3 sets the same rule for questions. (agent's choice; D-NNN §3)
- The findings reach the next session as the state's notes: one note per `- ` line of the verdict's body, at most 10, then a note naming the file for the rest. The brief already prints every note (`internal/brief/brief.go:95-97`), and `factory status` prints them too (`cmd/factory/main.go:395`). This is how T-008 AC-2 carries its findings, so it needs no new `reads` key or `State` field. (agent's choice; D-NNN §4)
- The judge step carries the reviewer's rubric in its own body. `agents/sf-ac-reviewer.md` keeps its copy for the ship step and for runs by hand. `TestTheTestsJudgeCarriesTheReviewersRubric` in `steps/steps_test.go` fails when a refutation question in the agent is missing from the step. Starting the agent from inside the judge session would cost two opus contexts for one review. (agent's choice; D-NNN §5)
- The ship step decides between the verdict and the reviewer after it merges the base. When `factory state <ID>` reads `verified`, the session reads `judgments/tests.md` and does not start `sf-ac-reviewer`. Otherwise it starts the reviewer as today. The ship session does not write a tests verdict: the verdict is the judge's file. (agent's choice; D-NNN §6)
- The judge commits the verdict as `docs(<ID>): tests judged` and does not push, like the build (`steps/build.md:43`). (agent's choice; D-NNN §6)
- Nothing caps judge rounds. `built` → `refuted` → `built` repeats until a `pass`, bounded by `factory run`'s `--max` and `--budget`. A judge never stops the line (D-005 §5), and the rounds show in `factory log`. (agent's choice; D-NNN §2)

## Facts

- `internal/state/state.go:44-56`: `nextStep` maps `Built` to `sf-ship` (`:49`). `:59-61`: `Names()` lists thirteen states. `:64-73`: `Skills()` is built from `nextStep`'s values, so `sf-judge-tests` must be a value there for `TestStepsMatchTheGraph` to require its step file.
- `internal/state/state.go:349-350`: `Built` is set when there is work and every criterion is named. No verdict is read there today. `:341`: `hasWork(ref)` is computed in the same block.
- `internal/state/state.go:367-396`: `planned` is the questions judge's pattern: `Runs`, then `Verdict`, then `current`, then the verdict's value, with a note on every path.
- `internal/state/state.go:398-422`: `Verdict` and `Engine.Verdict(ref, id, judge)` read `<items_dir>/<ID>/judgments/<judge>.md` with `items.Frontmatter`. A file that does not parse returns false with `Note` set. `Body` holds the findings.
- `internal/state/state.go:425-435`: `shaRe` (`^[0-9a-f]{7,64}$`) and `current(sha, ref, path)` check a blob prefix. A tests verdict needs a second check, over a commit and a tree.
- `internal/state/state.go:437-443`: `next` already varies a state's step by adapter (`SkipPlanKinds` for `Ready`/`Claimed`). The `Built` → `sf-ship` case without the tests judge goes here.
- `internal/state/state.go:499-503`: `hasWork` counts commits beyond the base with pathspec `. :(exclude)<items_dir>`.
- `internal/adapter/adapter.go:63-66`: `KnownJudges = []string{"questions"}`. `:69`: `Runs`. `:143-145`: `Defaults` sets `Judges` to `KnownJudges` when nil.
- `internal/runner/runner.go:135`: a step is `advanced` only when the state it reaches is in `st.To`. `:226`: `pick` takes items with a branch and an `sf-` next, so `verified` and `refuted` items are picked by `factory run`.
- `internal/runner/runner_test.go:61-62`: the runner test calls `a.Defaults()`, so it gets every known judge. Its BUG-1 build ends at `state.Built` (`:69`), which is still `built` with no verdict.
- `internal/brief/brief.go:77-79`: a step run from a state outside its `from` is briefed with a warning. `:95-97`: every note goes into "Where the item stands".
- `steps/ship.md:8`: `from: [built]`. `:24-25`: step 2 always starts `sf-ac-reviewer` and runs `/code-review`. `steps/build.md:8-9`: `from: [ready, claimed, planned, building]`, `to: [built]`. `:43`: "Don't push".
- `steps/judge-questions.md:1-16`: the frontmatter shape a judge step copies: opus, medium, 3 to 8 judgment bullets.
- `agents/sf-ac-reviewer.md:15-24`: the four refutation questions. `:26-35`: the diff checks and the document rubric. `:37-38`: "one line per finding: file:line, what fails, the smallest fix".
- `steps/steps_test.go:47-69`: `TestStepsMatchTheGraph`. `tools/process/architecture_test.go:86-95`: every state and step must be named in backticks in `docs/architecture/logical-view.md`.
- Docs that go stale: `docs/architecture/README.md:32` and `docs/architecture/logical-view.md:96` say "thirteen states". `logical-view.md:110` (`built` → `sf-ship`), `:124` (the skills list) and the `judges` row of the adapter table. `docs/architecture/scenarios.md:23` (the life diagram), `:138` (scenario 6's trigger) and `:323` (the T-009 planned row). `docs/design.md:27-52` (the graph and table) and `:74-86` (Judges). `docs/architecture/process-view.md:135`. `examples/studiolo.factory.yml:20` (`judges: [questions]` comment).

## Stages

### Stage 1: the tests judge's verdict routes a built item (AC-1, AC-2)

Changes:

- `internal/adapter/adapter.go`: `KnownJudges = []string{"questions", "tests"}`, with the comment naming T-009.
- `internal/state/state.go`:
  - Add the constants `Verified Name = "verified"` (a current tests pass) and `Refuted Name = "refuted"` (a current tests fail), and add them to `Names()` after `Built`.
  - `nextStep`: `Built: "sf-judge-tests"`, `Verified: "sf-ship"`, `Refuted: "sf-build"`.
  - `next`: `Built` returns `sf-ship` when `!e.Adapter.Runs("tests")`.
  - `Of`, at `:349-350`: `s.State = e.tested(&s, ref, id)`.
  - Add `tested`, written like `planned`:
    - tests judge off: `Built`;
    - no verdict, or a broken one: `Built`, with the note "no tests verdict at the branch's head" (and the parse note, if any);
    - stale: `Built`, with the note "the tests verdict is stale: the branch changed since <sha7>";
    - `pass`: `Verified`, with the note "the tests judge passed the branch at <sha7>";
    - `fail`: `Refuted`, with the note "the tests judge refuted the branch at <sha7>" and then the findings;
    - anything else: `Built`, with the note "the tests verdict is "x", not pass or fail: it counts as none".
  - Add `currentWork(sha, ref)`: check `shaRe` first, so nothing reaches git as an option. Then `git rev-parse --verify --quiet <sha>^{commit}`, then `git diff --name-only <full> <ref> -- . :(exclude)<items_dir>`. It is current only when both succeed and the diff prints nothing.
  - Add `func (v Verdict) Findings() []string`: the body's lines that start with `- ` or `* `, trimmed.
- `steps/judge-tests.md` (new): `step: judge-tests`, `skill: sf-judge-tests`, opus, medium, `from: [built]`, `to: [verified, refuted]`, `reads: [item, plan, decisions, read_first]`, `source:` agents/sf-ac-reviewer.md, D-005 §1. Add `judges_step: build` only if T-010 has merged.
  - The body: review from the item's worktree, read-only. Take `git rev-parse HEAD` first. For each AC-n, the four refutation questions, copied verbatim from the agent. Then the diff checks. Then write `{{.Items}}/{{.ID}}/judgments/tests.md` with `judge: tests`, `verdict: pass|fail` and `sha: <that HEAD>`, and one `- file:line: what fails; the smallest fix` line per finding (`- no findings` on a pass). `fail` exactly when there is a finding. Commit only that file as `docs({{.ID}}): tests judged`, and don't push.
  - Judgment, 3 to 8 bullets: every AC-n tried, with the test's result line; each finding has file:line and the smallest fix; the verdict is fail exactly when a finding stands; sha is the head reviewed; only the verdict file changes.
- `steps/build.md`: `from` adds `refuted`. Add one paragraph: "If the item is refuted, the tests judge's findings, in the notes above, are the stage: fix each one, or answer it with a proposed decision, and commit. The new head makes the verdict stale and the judge runs again."
- `steps/ship.md`: `from: [built, verified]`, frontmatter only. The body is stage 2.
- `go test ./steps -update`, which generates `skills/sf-judge-tests/SKILL.md` and refreshes `sf-build` and `sf-ship`.
- `steps/steps_test.go`: add `TestTheTestsJudgeCarriesTheReviewersRubric`. It reads `../agents/sf-ac-reviewer.md`, takes its numbered refutation lines, and fails when any is missing from `judge-tests`' body.
- Docs, in the same commit:
  - `docs/architecture/logical-view.md`: "fifteen states". The states table gains `verified` and `refuted`, and `built`'s next becomes `sf-judge-tests`, or `sf-ship` without the judge. Add a "Tests verdict" paragraph beside "Questions verdict". The `Verdict` class gets a `Branch → Verdict : tests judge` association. Add `sf-judge-tests` to the skills list, and add `tests` to the `judges` default.
  - `docs/architecture/README.md:32`: "fifteen states".
  - `docs/architecture/scenarios.md`: the life diagram (`BT -->|sf-judge-tests| VE[verified]`, `BT --> RF[refuted] -->|sf-build| BT`, `VE -->|sf-ship| SH`). Add a new scenario 16, "A built item is judged before ship", with its tests, and a summary row. Scenario 6's trigger becomes "`sf-ship` on a `verified` item, or a `built` one with no tests judge". Remove the T-009 planned row.
  - `docs/architecture/process-view.md:135`: the tests judge, named like the questions judge.
  - `docs/design.md`: the graph and its table, and the Judges paragraph (the tests sha rule).
  - `examples/studiolo.factory.yml:20`: `# judges: [questions, tests]`.
  - `docs/gotchas.md`: the traps under "For the build session" marked for it.
  - The decision file, from the draft below.

Tests, reaching the system:

- `internal/state/state_test.go` `TestTestsJudge`, with a real temp git repository whose origin is a bare clone (`newRepo`) and an adapter from `adapter.Parse` (`r.parsed`):
  - `t.Run("T-009 AC-1: a built item with no tests verdict at the branch's head is next-stepped to the tests judge")`: a feature branch with work and every criterion named reads `Built`, next `sf-judge-tests`. A verdict whose sha is an older commit with different code is stale: `Built`, with the note. A sha 6 characters long, `verdict: owner`, a file that does not parse, and one with no frontmatter all read `Built` without failing. `judges: []` and `judges: [questions]` read `Built`, next `sf-ship`.
  - `t.Run("T-009 AC-2: a fail verdict at the head is refuted, next sf-build, with its findings in the notes; a pass is verified, next sf-ship")`:
    - A `fail` verdict at `rev-parse HEAD`, committed on the branch, reads `Refuted`, next `sf-build`, and each finding line is a note.
    - A commit touching only `docs/work-items/T-7/plan.md` keeps it `Refuted`. A commit to `x.go` makes it `Built`.
    - A `pass` at the new head, by a 7-character prefix, reads `Verified`, next `sf-ship`.
    - Eleven findings give 10 notes and one naming the file.
    - `Engine.Verdict` reads back `Judge == "tests"`.
- `internal/brief/brief_test.go` `TestTestsJudgeBrief`:
  - `t.Run("T-009 AC-1: the judge's brief tells the session to write judgments/tests.md with verdict, sha and one line per finding")`: `brief.Build(e, "T-7", "")` on that built item names `sf-judge-tests` and contains `judgments/tests.md`, `verdict: pass`, `verdict: fail`, `git rev-parse HEAD` and "one line per finding". The generated `skills/sf-judge-tests/SKILL.md` carries the same text with `$0`.
  - `t.Run("T-009 AC-2: a refuted item is briefed for sf-build with the judge's findings")`: on the refuted fixture, `brief.Build(e, "T-7", "")` is `sf-build`, its text contains a finding verbatim, and it has no "this step starts from" warning. On the verified fixture, the brief is `sf-ship`.
- `steps/steps_test.go` `TestTheTestsJudgeCarriesTheReviewersRubric` (no AC), and the existing `TestStepsMatchTheGraph` and `TestSkillsInSync`.
- `tools/process/architecture_test.go`, which already exists, checks that `verified`, `refuted`, `judge-tests` and `sf-judge-tests` are named in the logical view, and that scenario 16's test names exist.

Leaves alone: `internal/runner` (no special path), `cmd/factory`, the questions judge's rule, the ship step's body, and `agents/sf-ac-reviewer.md`.

### Stage 2: the ship step reads a current verdict instead of starting the reviewer (AC-3)

Changes:

- `steps/ship.md` step 2 becomes: "After the merge, run `factory state {{.ID}}`. If it reads `verified`, the tests judge's verdict holds for this head: read `{{.Items}}/{{.ID}}/judgments/tests.md`, carry its findings into the pull request, and don't start the sf-ac-reviewer agent. Otherwise (the merge brought changes, or no judge ran), start the sf-ac-reviewer agent with the item id. Either way, run `/code-review`. Fix what they find, or list what you left and why." If T-013 has rewritten the step around `{{tool "gate"}}`, the sentence goes after the gate tool's line instead.
- One judgment bullet: "The reviewer ran only when no current tests verdict covered the head; a current verdict's findings are in the pull request."
- `go test ./steps -update`.
- Docs: scenario 6's steps and scenario 16's last step in `docs/architecture/scenarios.md`, and `docs/process.md:46` (§5, "runs the acceptance reviewer" becomes "reads the tests verdict, or runs the reviewer when none holds for the head").

Tests, reaching the system:

- `internal/brief/brief_test.go` `TestTestsJudgeBrief`, `t.Run("T-009 AC-3: the ship brief reads a current tests verdict instead of starting the reviewer")`. On stage 1's verified fixture, `brief.Build(e, "T-7", "")` is `sf-ship`, and its text contains `factory state T-7`, `verified`, `judgments/tests.md` and "don't start the sf-ac-reviewer agent". It also still names the reviewer for the other case. The generated `skills/sf-ship/SKILL.md` carries the same text with `$0`.

Leaves alone: the state, the judge step, the gate and PR steps' text (T-013's), and `/code-review`.

## Decisions to record

### D-NNN — The tests judge: a verdict pinned to the reviewed commit, current while the work outside items_dir is unchanged, routed through `verified` and `refuted`

**Date**: (the build's date)

**status**: proposed

**Accepted by**: nobody yet. All of it is the agent's choice, drafted in T-009's plan under D-005 ("Decide, record, go on"). The owner accepts, amends or rejects it in review.

**Context**: D-005 makes the tests judge `sf-ac-reviewer` with its verdict recorded. It says a verdict at an older sha than the branch is stale. D-011 §2 left the tests judge's subject to T-009. The verdict commit moves the branch past the sha it names. The runner counts a step done only when it reaches a state in the step's `to`, so a judge and a fix-up build that both start and end at `built` would read as done before they ran.

**Decision**:

1. The tests verdict, `<items_dir>/<ID>/judgments/tests.md`, has `judge: tests`, `verdict: pass | fail` and `sha`: the commit the judge reviewed, `git rev-parse HEAD` before it commits the verdict. It is current when that sha (7 to 64 hex digits) names a commit and the tree outside `items_dir` at the branch's head equals the tree at that commit (`git diff --name-only <sha> <ref> -- . ':(exclude)<items_dir>'` is empty). This is `hasWork`'s pathspec. A plan edit, a gate record, `status: done`, or an item filed on the base keeps it current. Any change to code or tests, a base merge that brings one included, makes it stale. The rule compares trees, not history.
2. `built` keeps its derivation. With the tests judge running (the default, D-005 §5), its next is `sf-judge-tests`. A current `pass` is a new state, `verified`, next `sf-ship`. A current `fail` is a new state, `refuted`, next `sf-build`. With `judges` not naming `tests`, `built` goes to `sf-ship` as before and no verdict is read. Nothing caps the rounds between `refuted` and `built`; `factory run`'s bounds and `factory log` show them.
3. The tests judge writes only `pass` or `fail`. `owner`, any other value, a bad sha and a file that does not parse count as none, with a note, and never fail the engine.
4. The findings are the verdict body's `- ` lines (`Verdict.Findings`). A `refuted` item carries them as notes, at most 10 and then a pointer to the file, so the build's brief and `factory status` show them. T-008 reuses `Findings` for the spec judge's notes.
5. `steps/judge-tests.md` carries the reviewer's rubric in its body: a step cannot include a plugin file, and starting the agent from the judge would pay for two opus contexts. `agents/sf-ac-reviewer.md` keeps its copy for the ship step and for runs by hand. `TestTheTestsJudgeCarriesTheReviewersRubric` fails when the two drift. The judge runs on opus, the build's model (D-006 §2).
6. The judge changes only the verdict file, commits it, and does not push, like the build. The ship step, after merging the base, reads a current verdict (`factory state` reads `verified`) instead of starting `sf-ac-reviewer`, and starts the reviewer when none holds for the head. The ship session never writes a tests verdict.

**Consequences**: the graph gains two states, fifteen in all. The build step's `from` gains `refuted`, the ship step's gains `verified`. Every repository whose adapter leaves `judges` unset gains a judge session between build and ship. A base that moves by anything outside `items_dir` between the judge and the ship costs one reviewer run inside the ship session, not a new judge session. An edit to an item's criteria alone does not make the verdict stale (known limit; delete the verdict to re-judge).

**Supersedes**: nothing; it refines D-005 §2 for the tests judge, as D-011 does for the questions judge.

## Verification

- Stage 1: `go test -count=1 ./internal/state ./internal/brief ./steps ./tools/process`, then `make check`. By hand, in this repository after merge: `bin/factory --offline state T-009` on a built branch reads `built`, next `sf-judge-tests`. `bin/factory --offline brief T-009` renders the judge step. Commit a hand-written `fail` verdict at `git rev-parse HEAD`; `state` reads `refuted`, with the finding in its notes. Edit a `.go` file and commit; `state` reads `built` again. Delete the verdict to clean up.
- Stage 2: `go test -count=1 ./internal/brief ./steps`, then `make check`. By hand: `bin/factory --offline brief <ID> --step ship` on a verified item shows the new step 2. `grep -n "sf-ac-reviewer" skills/sf-ship/SKILL.md` shows both branches.

## For the build session

- **Take the decision id last.** Main has up to D-015. Before writing, run `for b in $(git branch -a --format='%(refname:short)'); do git ls-tree --name-only "$b" docs/decisions/; done | sort -u` and take the next number above all of them (gotchas.md). T-008, T-010, T-011 and T-013 may each be drafting one.
- **`adapter.Adapter{}` in a test has nil `Judges`, so no judge runs.** `r.engine` in `state_test.go` builds one that way and still reads `built` → `sf-ship`. Use `r.parsed("")` for the judge cases. `runner_test.go:61-62` calls `Defaults()`, so it now runs the tests judge too. Its BUG-1 build still ends at `built`, but check `res.To` and any `Next` it asserts.
- **Check `shaRe` before `git rev-parse`.** A sha that starts with `-` must never reach git. `rev-parse --verify` on an ambiguous short sha fails, which counts as stale: that is fine.
- **`git diff --name-only <sha> <ref> -- . ':(exclude)<items_dir>'` compares trees, not history.** Don't use `rev-list --count sha..ref` with a pathspec. History simplification can count base commits that only touched `items_dir`, through a merge.
- **The fixture's verdict commit must touch only the judgments file**, or the test proves the stale path while meaning the current one.
- **If T-010 has merged**, add `judges_step: build` to `steps/judge-tests.md`. Its check then requires judge-tests' model to be at least build's (opus). If T-010 merges after this, its build adds the field. Say so in T-010's PR or a note.
- **If T-013 has merged**, the ship body is T-013's. Stage 2's sentence goes after `{{tool "gate"}}`, since `gate` is what merges the base. Stage 1's judge step should then run `{{tool "evidence"}}` first and reason about what the table cannot show (design.md, Harness). If T-013 has not merged, leave the evidence call out: `{{tool}}` renders without checking that the tool exists, so the call would fail at run time (gotchas.md).
- **Gotchas to add in stage 1** (gotchas.md, "The engine reads git"): "A tests verdict stays current across commits that touch only `items_dir`, and goes stale on any other change, a base merge included (D-NNN §1). To re-judge without a code change, delete `judgments/tests.md`."
- **T-008 shares `Verdict.Findings`.** If T-008 lands first with its own helper, use that one instead of adding a second.
