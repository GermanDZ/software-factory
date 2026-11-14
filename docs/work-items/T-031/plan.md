# T-031 plan: An owner judge accepts or supersedes each proposed decision and answers each needs-owner question, so the line no longer waits on the owner

## Owner questions

None.

## Answers taken

Every call below is already made by an accepted decision, or is the agent's choice drafted as D-055 under `## Decisions to record` (D-055 was the next free id on 2026-11-14; take it again with `make next-id P=D` right before writing the file, and renumber here if it is gone).

- The owner judge exists, judges each proposed decision and each needs-owner question, is given only what the question needs, runs on the strongest model at high effort, and passes only D-054 §2's list to a person: D-054 §1, §2 (accepted by the owner). Not an owner question, since the owner already answered it.
- The vision's out-of-scope line ("Stopping for a human by default") and the `needs-owner` measure change in the commit that ships the owner judge: D-054 Consequences. Not a scope question for the owner: the owner accepted it.
- Money beyond the adapter's budgets is the owner judge's, not a person's: D-054 §2 supersedes D-005 §3 for all but its list (the item's Notes). The person list is exactly: deploying, deleting data, sending anything, paying, safety, privacy or legal exposure.
- A judge's verdict is a file the engine reads, never a gate; `fail`-style routes, not stops: D-001, D-005 §1, §2, §5.
- `judges:` unset means every known judge, `owner` included once it is in `adapter.KnownJudges`; an adapter that lists judges without `owner` keeps today's route (AC-12): D-011 §5.
- The step declares its model and effort; `models: {judge-owner: …}` overrides them through `adapter.ModelFor`; a judge step names the step it judges with `judges:` and the order check applies: D-006, D-040 §1–§3.
- A plan branch commits only under the items directory: D-028, process.md §8.
- The new scenario is its own file named by the item, `docs/architecture/scenarios/T-031.md`: D-052 §2.
- A judge with no state of its own counts done only when its own skill is no longer next: D-037 (the spec judge's rule), reused for the owner judge's item route.
- Where a decision's verdict lives and what it pins (`<decisions>/judgments/D-NNN.md`, `sha` the base's blob of the decision): D-055 §1 (agent's choice, from the item's Notes).
- Decision rows and their states (`proposed`, `judged`, `needs-person`, `decided`), read on the base and on `docs/D-NNN-judge`: D-055 §2, §3 (agent's choice).
- Proposed decisions come first in `factory next` and `factory run`, lowest id first: D-055 §4 (agent's choice; the item's "first batch").
- What a decision's brief is given (the bounded `## Read first`): D-055 §5 (agent's choice).
- The item route's verdict, `<items_dir>/<ID>/judgments/owner.md`, `answered | person`, its `sha` the subject's blob as the judge **left** it (a change from the item's Notes, which said "as given": see D-055 §6 for why): D-055 §6, §7 (agent's choice).
- What an accepted or superseding decision reads (`**Accepted by**: owner judge, <date>, verdict <path>`), and the D-054 §2 list written once, in `steps/judge-owner.md`: D-055 §8, §9 (agent's choice).
- Two stages, the decisions first, as the item's Size note allows: D-055 §10 (agent's choice).

## Facts

Checked against the code at `52be229` (this branch, = `origin/main` plus the item's spec commits).

- The states are constants and `Names()` lists them; `nextStep` maps each to its next, `needs-owner` to `"owner"`: `internal/state/state.go:29-47`, `:51-67`, `:75-77`. `routed` holds the skills only `Engine.next`/`spec` return: `:72`.
- `Of` errors for any id that is not an item: `internal/state/state.go:377-380`. So `factory state D-NNN`, `brief D-NNN` and `step D-NNN` fail today; decisions are never rows.
- Open owner questions with no questions judge, and a current questions `owner` verdict, both return `NeedsOwner`: `internal/state/state.go:507-509`, `:523-525`. The spec judge's `owner` returns `NeedsOwner, "owner"`: `:861-864`.
- `Engine.Verdict` reads only `<items_dir>/<ID>/judgments/<judge>.md` and parses it with `items.Frontmatter`; a file that does not parse counts as none with a note: `internal/state/state.go:546-559`. It cannot read a decision's verdict: the path is fixed to items_dir.
- `Engine.current(sha, ref, path)` is "sha, 7–64 hex, is a prefix of path's blob at ref": `internal/state/state.go:1041-1048`. It is the rule for both the plan's and the item's verdicts, and fits the decision's blob too.
- `Engine.next` turns a state into a next step (skip-plan kinds, no tests judge): `internal/state/state.go:1050-1060`; it takes an `items.Item`, so a decision row needs its own path.
- `All` lists items only, sorted by the adapter's order, `Done` dropped unless `all`: `internal/state/state.go:1063-1085`. `NextReady` returns the first `Ready` item: `:1088-1108`.
- `hasWork` sets aside only files a branch **adds** under the decisions directory (D-028 §3): `internal/state/state.go:1120-1137`. A `docs/D-NNN-judge` branch names no item, so its edits never count as an item's work; an item branch whose build edits a decision does count (unchanged).
- `claim(id)` takes any branch whose short name has the id as a whole segment, skipping merged ones and preferring a local branch strictly ahead of its remote: `internal/state/state.go:259-286`. `docs/D-031-judge` is D-031's under that rule; nothing restricts it to the `-judge` name.
- `factory status` without `--all` keeps rows with a branch, `Next == "owner"` or `questioned`: `cmd/factory/main.go:223-230`. A proposed decision has no branch and its next is `sf-judge-owner`, so it would be dropped unless the filter grows. `factory next` prints `NextReady`'s id, or "no item is ready": `cmd/factory/main.go:259-271`.
- `runner.pick` takes the first row with a branch and an `sf-` next, then the first `Ready`: `internal/runner/runner.go:626-645`. A `needs-person` row with next `person` is skipped by that rule as it stands; a proposed decision (no branch, not `Ready`) is never picked.
- `runner.Step` builds the brief with `brief.Build(e, id, "")` and the worktree with `tools.Worktree(r.Root, a, id, branch)`: `internal/runner/runner.go:243-260`, `:954-957`. `tools.Worktree` accepts any `^[A-Z]+-\d+$` id: `internal/tools/worktree.go:25`, `internal/tools/tools.go:32`; so `D-031` gets `<worktrees>/D-031`, detached at the base when no branch claims it.
- `brief.Build` refuses an item whose next is not `sf-*` (`it waits on <next>, not on a session`): `internal/brief/brief.go:62-73`; resolves model and effort with `a.ModelFor`: `:83`; reads `<items_dir>/<id>.md` and the plan: `:88-93`; and builds `## Read first` from `readList`, which always starts with the adapter's `read_first` for the step, `all` included: `:146-163`, `:273-287`. AC-6 forbids those entries in a decision's brief, so a decision needs its own read list.
- `brief.decision` already reads a decision from a ref, directory or one-file form: `internal/brief/brief.go:557-580`; `citedIDs` finds ids by pattern: `:544-554`; `Heading` resolves `path#heading`: `:348`.
- `adapter.KnownJudges` is `questions, tests, spec`, and an unset `judges:` defaults to all of them: `internal/adapter/adapter.go:94`, `:171-173`. `Decisions` has no default (unset means none): `:41-43`, defaults `:160-185`. This repository sets `decisions: docs/decisions` and no `judges:` (`.claude/factory.yml`), so once `owner` is known it runs here.
- `steps.Ctx` has no decisions directory: `steps/steps.go:126-145`; `SkillCtx` renders skills with placeholders: `steps/steps.go:170-184`.
- `TestStepsMatchTheGraph` fails when a step's `from`/`to`/`back` is not in `state.Names()` or a skill the engine names has no step: `steps/steps_test.go:160-180`. `TestLogicalViewNamesTheModel` fails when a state, step, skill or field is missing from the logical view: `tools/process/architecture_test.go:95-115`.
- `steps/judge-questions.md` holds D-005 §3's five cases (`:28-38`), and `internal/brief/brief_test.go:365-370` pins them in its brief; `internal/brief/spec_test.go:47` pins the spec judge's "D-005 §3".
- The decision `**status**:` line regex lives in `internal/tools/pr.go:435` (`statusLine`), and `decisionsSection` lists every added or changed `.md` under the decisions directory: `internal/tools/pr.go:443-470`; a `judgments/D-NNN.md` would be listed there as a decision with "Status not read".
- `TestDecisionsAreWellFormed` skips directories in `docs/decisions`: `tools/process/conformance_test.go:147-149`, so `docs/decisions/judgments/` does not break it. `next-id` lists the decisions directory non-recursively: `internal/tools/nextid.go:75-79`.
- On `origin/main` today 23 decision files read `**status**: proposed` (`grep -l '\*\*status\*\*: proposed' docs/decisions/*.md`), D-055 is the next free id.
- The test helpers for a stub session are `plugBuild`, `plugFake`, `plugEnv`, `plugRun` (`cmd/factory/plugin_test.go:67-80`), used by `TestModelOverrides` with `--config` and `--offline`: `cmd/factory/models_test.go:15-60`; its base adapter lists `judges: [questions, tests]`, so the owner judge does not run there (keep it so; `owner` would change nothing in a repository with no decisions directory anyway).

## Stages

Every criterion is proven by a test that runs the built `bin/factory` (or `state.New` on a real git repository with a bare origin) on a fixture repository; none calls an unexported function as its proof.

### Stage 1: decisions owe the owner judge (AC-1, AC-2, AC-3, AC-14, AC-4, AC-15, AC-13, AC-12, AC-5, AC-6, AC-7)

What it adds:

- **Engine** (`internal/state`, a new file `decisions.go` beside `state.go`):
  - `Decision{ID, Title, Status, Path}` loaded once in `New` from `git ls-tree --name-only <base> -- <decisions>/` (names `D-\d+\.md` only, not recursive) and `cat-file --batch`; nothing when `Decisions` is empty or ends in `.md` (AC-15). Move the `**status**:` regex from `internal/tools/pr.go:435` to `state` (exported, e.g. `state.DecisionStatus`) and have `pr.go` use it, so the two read the line the same way. The title is the heading after `# D-NNN — `.
  - States `Proposed` (`proposed`, next `sf-judge-owner`), `Judged` (`judged`, next `merge`), `NeedsPerson` (`needs-person`, next `person`), `Decided` (`decided`, no next). Add them to `Names()` and `nextStep`.
  - `Engine.DecisionVerdict(ref, id)` reads `<decisions>/judgments/<id>.md` with `items.Frontmatter` (verdict `accept | supersede | person`, `sha`, `judge`), a file that does not parse counting as none with a note, as `Verdict` does. Currency is `e.current(sha, base, <decisions>/<id>.md)`: always the **base's** blob, the one the judge was given, wherever the verdict is read.
  - `Engine.decisionOf(id)`, called by `Of` when the id names a loaded decision (before the item lookup). Precedence: base status not `proposed` → `Decided`; else a current verdict on the base → `Decided` for `accept`/`supersede`, `NeedsPerson` for `person`; else the judge branch (below) with a current verdict → `Judged` for `accept`/`supersede`, `NeedsPerson` for `person`; else `Proposed`. A stale verdict, or an unknown verdict value, is a note and counts as none (AC-3). With `!Runs("owner")`, `factory state` still reads a proposed decision as `proposed`, with next `""` and the note "the adapter runs no owner judge", and `All` and `NextReady` list no decision at all (AC-12).
  - In every state, when a verdict file exists (base first, then the judge branch), its verdict and findings are notes through `findingNotes` (AC-4's "reasons show in `factory state D-NNN`", which holds after a merge, when the decision's blob has moved past the verdict's `sha`).
  - The judge branch is `e.claim(id)`'s pick only when its short name is exactly `docs/<id>-judge`. With a forge lookup that answers, a CLOSED pull request on it releases it (as for items, `state.go:408-414`); an OPEN one puts its URL in `PR`.
  - `All` puts the decision rows first, by numeric id, then the items; it lists only `proposed`, `judged` and `needs-person` rows, with or without `all` (AC-4, AC-14: a decided decision is never a row; `factory state` still reads it). `NextReady` returns the first `Proposed` decision before any `Ready` item (D-055 §4).
  - `adapter.KnownJudges` gains `owner`; the comment above it says what it judges.
- **CLI** (`cmd/factory/main.go`): the status filter also keeps `proposed`, `judged`, `needs-person` and `needs-owner` rows. `factory next`'s error says "no item or decision is ready".
- **Runner** (`internal/runner/runner.go`): `pick`'s second loop takes `Proposed` or `Ready` in `All`'s order (decisions come first). Nothing else: `Step` already works per id once `brief.Build` does (AC-7).
- **Brief** (`internal/brief/brief.go`): when the id is a decision, `Build` writes the decision's brief: the same head, step and commands parts; a `## The decision` part with the decision as the base holds it (part name `decision`); and `## Read first` from `decisionReads` instead of `readList` (AC-6):
  1. `<decisions>/<id>.md`;
  2. the item it came from: the first id with a file in `items_dir` on the base, in the decision's text up to the end of its `**Context**` paragraph (heading, Date, status, Accepted by, Context), as `<items_dir>/<ID>.md`, and `<items_dir>/<ID>/plan.md` when the base has one;
  3. each decision it cites, `D-NNN` other than itself, as `<decisions>/D-NNN.md`, at most `MaxDecisions`;
  4. each path it cites, in backticks or as a markdown link target (`[x](../landscape.md#heading)` resolved against the decisions directory with `path.Clean`), kept only when the base holds it as a file; a `path#heading` is inlined as a section when the heading resolves, else listed as its path.
  Entries that do not resolve on the base are dropped, each once, in that order. No adapter `read_first` entry and no item `reads` enters a decision's brief. `steps.Ctx` gains `Decisions` (`<decisions>` in `SkillCtx`), filled from the adapter in `brief.Ctx`.
- **Step** `steps/judge-owner.md` (then `make skills`): `step: judge-owner`, `skill: sf-judge-owner`, `model: opus`, `effort: high`, `judges: plan`, `from: [proposed]`, `to: [judged, needs-person]`, `reads: [read_first]`, a rubric of 3–8 bullets (draft below). Body: for a decision, branch `docs/{{.ID}}-judge` from the base in the worktree (`git switch -c`), take `sha` with `git hash-object <decisions>/<id>.md` **before** any edit, decide; on `accept` set its `**status**: accepted` and `**Accepted by**: owner judge, <date>, verdict <path>`; on `supersede` write a new decision (`factory new decision <next-id>`) `**status**: accepted`, the same Accepted-by line, `**Supersedes**: <id>` naming what it changes, and set the old one's status to `superseded`; on `person` edit nothing; write `<decisions>/judgments/<id>.md`; commit `docs(<id>): owner judged`, push, and with `forge: github` open its pull request (`gh pr create`), as `steps/item.md:60` does. The D-054 §2 list is written here and only here.
- **Docs** in the same stage: `docs/design.md` (the graph's decision rows and the Judges section: the owner judge, its verdict, the decision states), `docs/architecture/logical-view.md` (the four states, the step, decisions as rows, the extension-point row for "a verdict" naming the decision's path), `process-view.md` (Reading the state: the decision load and the judge branch; the judges row of "Where new runtime pieces plug in"), `development-view.md` if the package map names files, the new scenario `docs/architecture/scenarios/T-031.md`, `docs/vision.md` (the out-of-scope line and the `needs-owner` measure, per D-054 Consequences), `docs/process.md` §6 (who accepts a proposed decision now), `docs/gotchas.md` (the traps under `## For the build session`), and D-055.

Tests (each named `T-031 AC-n`):

- `internal/state/decisions_test.go`, a bare origin and a clone, as `internal/state/spec_test.go` builds them, run through `state.New`, `All`, `NextReady`, `Of`: AC-1 (a proposed decision, no verdict: row `proposed`, next `sf-judge-owner`; also with the verdict branch absent), AC-2 (an `accept` verdict at the blob on the base: no row), AC-3 (the decision edited after it, still proposed: row again), AC-14 (status accepted, verdict at the earlier blob: no row), AC-4 (supersede on the base: the old one superseded, the new one accepted: neither a row, `Of(old).Notes` carries the findings), AC-15 (`decisions` unset; `decisions: docs/decisions.md`), AC-13 (verdict on a pushed `docs/D-NNN-judge`, none on the base: `NextReady` skips it, `All` has it `judged`, next `merge`; and `runner.pick` does not take it), AC-12 (`judges: [questions, spec, tests]`: no decision row, and an item with a questions `owner` verdict reads `needs-owner`, next `owner`).
  The AC-1, AC-2 and AC-13 tests also run the built binary's `status --offline` and `next --offline` once each (`cmd/factory`, the `clone`/`factory` helpers of `main_test.go`), since the criteria name the commands.
- `cmd/factory/ownerjudge_test.go`: AC-5 (`brief D-NNN` text and `--json`: step `sf-judge-owner`, `opus`, `high`; with `--config` naming `models: {judge-owner: {model: sonnet, effort: low}}`, those), AC-6 (`brief --json`'s `read_first` paths are exactly the expected set for a fixture decision that cites a decision, an item, a file, a `path#heading`, a missing path and a markdown link; the adapter's `read_first.all` names a file that must not appear), AC-7 (`step D-NNN` with `plugFake`: the run log line has `step: judge-owner`, the model and effort).

Deliberately left alone: the item route (`needs-owner` still next `owner`; stage 2), `factory claim` (it edits an item file; a decision branch is made by the session), the dashboard, the pacing runner, `merge: self`, `sf-retro`'s sampling.

### Stage 2: needs-owner goes to the owner judge, and a person's case waits without stopping the line (AC-8, AC-9, AC-10, AC-11)

What it adds:

- **Engine**: `Engine.owner(s, verdictRef, subjectRef, id, subject)` reads `Verdict(verdictRef, id, "owner")` (`<items_dir>/<ID>/judgments/owner.md`, `answered | person`), current by `e.current(sha, subjectRef, subject)`. A current `person` is `NeedsPerson` with the findings as notes (AC-10); anything else is `NeedsOwner` (a current `answered` with the questions still open gets the note "the owner judge did not finish", as D-011 §4 does for a `pass`). Call it where `planned` returns `NeedsOwner` (`state.go:507-509` and `:523-525`, subject the plan) and where `spec` returns `NeedsOwner` (`:861-864`, subject the item file), only when `Runs("owner")`. `Engine.next` returns `sf-judge-owner` for `NeedsOwner` when `Runs("owner")`; `spec`'s routed next becomes `sf-judge-owner` too (AC-8, AC-9). Without `owner`, all of this is as today (AC-12, proven in stage 1, must stay green).
- **Step**: `steps/judge-owner.md` `from: [proposed, needs-owner]`, `to: [judged, needs-person, planned, claimed, ready]` (the spec route ends at `claimed` or `ready` with next `sf-judge-spec`, the questions route at `planned`; the runner counts it done once its own skill is no longer next, D-037), and the item half of the body: answers into the plan (`## Answers taken`, `## Owner questions` left `None.`) or the item; the verdict `sha` is `git hash-object` of the subject **after** its last edit. `reads` gains `item, plan, decisions, items` for the item route; `brief.Build` uses them only for an item (a decision keeps stage 1's parts). Then `make skills`.
- `steps/judge-questions.md` and `steps/judge-spec.md`: one sentence each that with the owner judge running a kept question goes to `sf-judge-owner`, which passes only D-054 §2's cases to a person; D-005 §3's list stays where it is (the brief tests at `internal/brief/brief_test.go:365-370` keep passing).
- **Runner**: no change expected; `pick` skips `needs-person` because its next is `person`. AC-11 proves it.
- **Docs**: design.md's graph and table (`needs-owner` next `sf-judge-owner`, `needs-person`), logical and process views, scenario T-031 (its item route), gotchas.

Tests:

- `internal/state/owner_test.go` (same fixture style): AC-8 (questions `owner` → next `sf-judge-owner`; the plan's questions answered → `planned`), AC-9 (spec `owner` → next `sf-judge-owner`; the item file edited → next `sf-judge-spec`), AC-10 (a current `person` owner verdict on an item, and a current `person` decision verdict on `docs/D-NNN-judge`: `needs-person`, the findings as notes; through the built binary's `status --offline` once).
- `cmd/factory/ownerjudge_test.go` or `internal/runner/runner_test.go`: AC-11 (`factory run --max 2` with `plugFake`, a `needs-person` item with a branch and a ready item: the log has one session, for the ready item; exit 0).

Deliberately left alone: the `unready` route to the owner (no criteria, a broken file); the dashboard's queue (D-054 §4).

## Decisions to record

### D-055 — The owner judge's verdicts, decision rows and the needs-person state

Draft, `**status**: proposed`, every point the agent's choice under D-005 within D-054 §1 and §2. Write it in stage 1 (points 6 and 7 apply from stage 2; say so in the file).

**Context**: D-054 §1 makes an owner judge decide each proposed decision and each needs-owner question; T-031 builds it. 23 decisions on `origin/main` read `proposed`. Decisions are not items: they have no `<items_dir>/<ID>/` directory, no branch, no state.

**Decision**:

1. **A decision's verdict** is `<decisions>/judgments/D-NNN.md`, frontmatter `judge: owner`, `verdict: accept | supersede | person`, `sha` the decision file's blob on the base as the judge was given it (`git hash-object` before any edit), the reasons and the files it read in the body. One file per decision, so two judges in flight never conflict (T-030). A field in the decision was rejected: the judge's own edit would move the sha it judged. With `decisions` unset or one file, no decision is listed (D-028 §3 sets nothing aside there either).
2. **Decision rows.** The engine lists a decision as a row with its own id, so `next`, `brief`, `step` and `run` take it as they take an item. States: `proposed` (status proposed, no current verdict: next `sf-judge-owner`), `judged` (a current `accept` or `supersede` on `docs/D-NNN-judge` the base lacks: next `merge`, the owner's under `merge: owner` until D-054 §6), `needs-person` (a current `person` verdict: next `person`), and `decided` (status no longer proposed, or a current `accept`/`supersede` on the base), which `factory state` reads and no list shows. Currency is always the base's blob: the judge's `accept` edit moves the blob, so it is the status, not the sha, that drops a merged decision, and an edit to a still-proposed decision lists it again.
3. **Where the verdict is read**: on the base, then on the pushed branch named exactly `docs/D-NNN-judge` (the local branch when strictly ahead), as an item is read from its branch; a closed, unmerged pull request releases that branch. The session makes the branch itself; `factory claim` stays an item's tool.
4. **Order**: proposed decisions come before ready items in `factory next` and in `factory run`'s pick, lowest id first. They are D-054's first batch, and a decision left proposed leaves every later session unsure whether the call stands.
5. **What a decision's brief gives** (D-054 §1, "never the whole repository"): the decision; the item it came from, the first item id in its text up to its Context, with that item's plan; the decisions it cites, as files only, not their own citations; the paths it cites (backticked or link targets, relative links resolved from the decisions directory), each only if the base holds it. No adapter `read_first` entry. Unresolvable citations are dropped.
6. **An item's owner verdict** (from stage 2) is `<items_dir>/<ID>/judgments/owner.md`, `verdict: answered | person`, `sha` the blob of the file whose question it answered (the plan for a questions `owner`, the item file for a spec `owner`) **as the judge left it**, after its last edit, as D-011 §2 has the questions judge do. The item's Notes said "as given"; that fails for a `person` verdict after the judge answered the other questions in the same plan: the edit would make its own verdict stale and the item would loop back to the judge. `answered` needs no state: the edits move the item on (to `planned`, or to the spec judge again).
7. **`needs-person`** is its own state, next `person`, which `factory run` and `pick` skip and `factory status` lists with the verdict's findings. `needs-owner` keeps meaning "the owner side is owed", which is the owner judge when `judges:` names `owner` (or is unset), and the owner otherwise. A person edits or deletes the verdict to put the item back in play. With the owner judge running and no questions judge, open questions go to the owner judge too.
8. **How an accepted decision reads**: `**Accepted by**: owner judge, <date>, verdict <path>`, so a reader tells the owner's acceptance from the judge's; a superseding decision is written `accepted` with the same line and the old one becomes `superseded`, so a supersede never spawns another owner-judge session. The owner overrules either with a later decision.
9. **One place for D-054 §2's list**: `steps/judge-owner.md`'s body and rubric. `judge-questions` and `judge-spec` keep D-005 §3's list, which now decides what goes to the owner side, and say in one sentence that the owner judge passes on only D-054 §2's cases. The step declares `opus` at `high` and `judges: plan` (the order check holds at opus ≥ opus); "most capable" is the step's declaration, not an engine ranking (D-006).
10. **Two stages**: the decisions (AC-1 to AC-7, AC-12 to AC-15), then the needs-owner route and `needs-person` (AC-8 to AC-11), each mergeable alone. The decision half of `needs-person` ships in stage 1, since the step writes `person` verdicts from the start; AC-10 proves both halves in stage 2.

**Consequences**: four new states (`proposed`, `judged`, `needs-person`, `decided`); `factory next` on this repository names D-028 before any item once stage 1 merges, and `factory run` spends one opus session per proposed decision first. An adopting repository with `judges:` unset gets the owner judge too; one that lists its judges keeps today's route. The decision status regex moves from `internal/tools` to `internal/state`.

**Supersedes**: nothing; it refines D-005 §2 and D-011 for the owner judge.

### Draft rubric for `steps/judge-owner.md`

- Every verdict gives its reasons, citing the decision's or plan's lines and the files read, and lists every file it read.
- `person` exactly when the call is one of D-054 §2's cases, named: deploying, deleting data, sending anything, paying, or safety, privacy or legal exposure; never for scope, measures or money, which are the judge's.
- `supersede` names what the new decision changes and why the old call does not stand; the new one reads `accepted` with the owner-judge line, the old one `superseded`.
- An `accept` changes only the decision's status and Accepted-by lines; no decision is edited otherwise, and nothing outside the decisions directory (or, for an item, outside its plan, item file and verdict) changes.
- The `sha` is the decision's blob before any edit, or for an item the subject's blob after the last edit.
- The judge reads only what its brief names, opening another file only when a citation calls for it, and says so in the verdict.

## Verification

- Stage 1: `go test -count=1 ./internal/state ./internal/brief ./internal/runner ./cmd/factory ./steps ./tools/process -run 'T-031|Decision|Owner|StepsMatch|LogicalView|Scenarios'`, then `make check`.
- Stage 1, by hand after `make build`: `bin/factory --offline status | head` lists D-028 … as `proposed`, next `sf-judge-owner`; `bin/factory --offline next` prints `D-028`; `bin/factory --offline brief D-028 --json | jq '.model, .effort, .read_first[].path'` shows `opus`, `high`, and only decision/item/cited paths; `bin/factory --offline state D-019` reads `decided`. Do not run `factory step D-028` on this repository for real: it spends an opus session.
- Stage 2: `go test -count=1 ./internal/state ./cmd/factory ./internal/runner -run 'T-031'`, then `make check`; by hand, an item with a questions `owner` verdict in a scratch clone reads next `sf-judge-owner`.
- `make skills` leaves no diff after each stage (`go test ./steps` fails on drift).

## For the build session

- **Write the D-055 file and the docs in stage 1's commit**, not before: the plan branch carried none (D-028).
- **Existing fixtures with `decisions:` set and `judges:` unset will now list decision rows** and `factory next` may print a decision: check `cmd/factory` and `internal/runner` tests whose fixture has a decisions directory with a `proposed` file; set `judges:` explicitly there or expect the rows. `TestModelOverrides`' adapter lists `judges: [questions, tests]` and is unaffected.
- **The benchmark** (`make bench`): inception writes decisions, likely `proposed`; with `judges:` unset the benchmark's `factory run` would spend its first sessions on the owner judge. Check the benchmark adapter and say in the bench report or the adapter which you chose.
- **`factory pr`'s Decisions section** (`internal/tools/pr.go:443-470`) lists every `.md` under the decisions directory, so a `judgments/D-NNN.md` an item branch adds would show as a decision with no status line. Skip `<decisions>/judgments/` there, and say so in gotchas.
- **`hasWork` sets aside only added decision files** (`state.go:1120-1137`): a supersede on `docs/D-NNN-judge` edits an existing decision, which is fine there (no item), but an item branch that runs the owner judge on its own decisions would read as work. The item route edits only `items_dir`, so this should not arise; if it does, it is a gotcha, not a code change.
- **`claim(id)` matches any branch with the id as a segment**: `feat/D-031-x` would also be D-031's. Filter on the exact `docs/D-NNN-judge` name.
- **`factory log`, `--outcomes` and `retro`** key rows by item id; a run-log line for `D-028` and a merged `docs/D-028-judge` pull request may surprise them (`internal/outcome`, `internal/runner/report.go`). Check they neither fail nor count a decision as a shipped item; if one does, the smallest fix is to skip ids with no item file, noted in gotchas.
- **`docs/architecture/logical-view.md` must name every new state and the new step and skill**, or `TestLogicalViewNamesTheModel` fails; `steps_test.go` fails if `judge-owner.md`'s `from`/`to` name a state not in `Names()` (stage 2's `to` adds `planned`, `claimed`, `ready`, which exist).
- **Stale docs** to fix in stage 1: `docs/design.md`'s Judges section ("`owner` parks it", "The owner is contacted up front only for the cases D-005 lists"), the vision's out-of-scope line and the `needs-owner` measure (D-054 Consequences), `docs/process.md` §6 ("the owner's to overrule in review" stays true; add that the owner judge accepts or supersedes first), and the logical view's "Decisions" section.

## Read first

- `docs/decisions/D-054.md`
- `docs/decisions/D-011.md`
- `docs/design.md#the-graph`
- `docs/design.md#judges-d-005`
- `docs/architecture/logical-view.md#states-and-the-graph`
- `docs/architecture/logical-view.md#decisions`
- `docs/architecture/logical-view.md#for-the-next-milestones`
- `docs/architecture/process-view.md#reading-the-state`
- `docs/architecture/process-view.md#for-the-next-milestones`
- `docs/architecture/scenarios.md#adding-or-changing-a-scenario`
- `docs/vision.md#out-of-scope`
- `docs/vision.md#success-measures`
- `docs/gotchas.md#steps-and-skills`
- `steps/judge-questions.md`
