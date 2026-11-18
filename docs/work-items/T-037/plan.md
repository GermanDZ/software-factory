# T-037 plan: A criterion can be marked as tried by a person, so work no test or judge can accept (feel, visuals, hardware) ships, waits in the person's queue, and is closed by a person accepting it or reopened as a bug by a person rejecting it

## Owner questions

None.

## Answers taken

- A merged item may carry a criterion no test names, bounded: visible in the evidence, the pull request and the person's queue until a person accepts or rejects it, and the tests judge fails a mark on a criterion a test could reach from outside (owner judge, 2026-11-18, `judgments/owner.md`, under D-054 §2). The build records it as decision A below.
- `try` rows are the person's queue's second kind, apart from `needs-person`, not counted in the vision's 1-in-5 bound, reported as their own number; docs/vision.md:40 and :54 change as the item's Notes say (owner judge, 2026-11-18, same verdict). The build records it as decision B.
- None of D-054 §2's five cases holds for anything in this plan: a try deploys, deletes, sends, pays and exposes nothing (the owner verdict's reasons, second bullet). Every other call below is the agent's choice.
- Keep AC-6 and AC-7 in this item rather than splitting them into a second item, as the item's Size note offers (agent's choice): T-033, which the split waited on, is done (`docs/work-items/T-033.md` reads `status: done` on the base), so the dashboard stages can be planned and built here, each stage merging on its own.

## Facts

- The mark parses where the id already does: `items.ACRe` is `^\s*(AC-\d+)\b` (`internal/items/items.go:43`), and `Item.Criteria` returns the ids only (`internal/items/items.go:49-57`). `"AC-2 [tried] …"` already yields `AC-2`, so `TestWorkItemsAreWellFormed`'s `len(it.Criteria()) != len(it.Acceptance)` check (`tools/process/conformance_test.go:56`) keeps passing for a marked line.
- `built` is decided from `s.Missing`: `Engine.missing` greps `CriterionPattern(id, ac)` for every criterion (`internal/state/state.go:1317-1329`), called at `internal/state/state.go:600`; `work && len(s.Missing) == 0` is `tested` (`:612`), `open` passes `len(s.Missing) == 0` to `openPR` (`:606`). Excluding marked criteria from what `missing` checks is the whole state change for AC-1 and AC-4's shipped/done half.
- `State` has `Missing` and no field for marked criteria (`internal/state/state.go:97-117`).
- The conformance rule is `TestDoneItemsCriteriaAreNamedByTests` (`tools/process/conformance_test.go:67-100`); it loops `it.Criteria()` and reads `testDeclarations` from the real repository root, so a fixture test needs the check factored over a directory and a list of declarations.
- `factory evidence` builds one row per acceptance line (`internal/tools/evidence.go:168-200`): `none` when no test names it, else the test command's `pass`/`fail`. `NotPassing` counts every row whose result is not `pass` (`:72-80`), and `Run` exits 1 on it (`:43-45`). `fillBase` keeps a row's own word in `On base` only for `none` and `not run …` (`internal/tools/onbase.go:52-60`); any other result is treated as runnable.
- `factory pr` drafts on `ev.NotPassing() > 0` (`internal/tools/pr.go:109`) and lists every non-`pass` row under Not checked (`internal/tools/pr.go:80-84`).
- `factory evidence` needs a claiming branch and its worktree (`itemWorktree`, `internal/tools/done.go:50-58`); the branch comes from `Engine.Ref` (`internal/tools/registry.go:243-245`), which reads `branchFor` (`internal/state/state.go:454-466`). After a merge the base holds the branch's head and has moved past it, so the branch claims nothing (logical view, "The branch that claims an item") and `evidence <ID>` fails today with "no branch claims". AC-6 and AC-7 need it to work for a merged item.
- The brief prints "Criteria no test names yet" under `wants(st, "missing")` (`internal/brief/brief.go:135-137`); parts are chosen by a step's `reads` (`internal/brief/brief.go:590`), and `steps/judge-tests.md:11` reads `[item, plan, decisions, read_first, earlier]`. Nothing in the brief lists criteria to refute today: the step tells the judge to refute each criterion of the item.
- `steps/judge-tests.md` has 8 `judgment` bullets (`:13-21`), and `steps.parse` refuses more than 8 (gotchas, "Steps and skills"); `steps/item.md` has 8 too. Its rubric is copied word for word from `agents/sf-ac-reviewer.md` and `steps/steps_test.go:231-265` checks the copy.
- The spec judge's point 1 refuses a criterion a test cannot reach from outside (`steps/judge-spec.md:14`, `:33`), and `sf-item` files only such criteria (`steps/item.md:13`, `:51`): both would fail or never write a `[tried]` criterion.
- `steps/adopt.md:86-89` writes a person-accepted criterion under "Accepted by a person:" in Notes with an owner question, per D-082 §3.
- `factory status` without `--all` keeps rows with a branch, next `owner`, or state in `{questioned, proposed, judged, needs-person, needs-owner}` (`cmd/factory/main.go:345`); the table's DETAIL is built at `cmd/factory/main.go:780-806`. `Engine.All` puts decision rows first, then items, dropping `done` unless `all` (`internal/state/state.go:1218-1239`): a done item is not listed, so a try row must be a row of its own, as decision rows are (`internal/state/decisions.go:233-255`).
- `factory run` picks through `runner.pick` (`internal/runner/runner.go:803-819`): a row with a branch and an `sf-` next, then `ready`, `proposed` or a self-merged `judged`. A row with no branch and next `person` is never picked.
- `runner.StatusEstimates` is fed every open row (`cmd/factory/main.go:337`, `internal/runner/estimate.go:39` lists the states no step moves on) and keyed by id (`est[s.ID]`, `cmd/factory/main.go:786`).
- The dashboard's queue is `needs-person` rows only (`internal/dashboard/view.go:143-155`), `Queued` has id, title and reasons (`internal/dashboard/view.go:91-95`). Its write routes are registered in `Server.steer` (`internal/dashboard/steer.go:23-34`); each commits on the base's tip, pushes its own branch and opens a pull request through `Server.publish` (`internal/dashboard/steer.go:160-173`); `/request` runs `Runner.File` when the inbox is off (`internal/dashboard/steer.go:314-334`), which returns the new id (`internal/runner/runner.go:904-916`).
- A branch claims an item when the id is a whole segment, `(^|/)<ID>(-|$)` (`internal/state/state.go:416`); `chore/dashboard-park-T-10-<stamp>` does not (gotchas, "A steering branch must not carry the item's id as a whole segment").
- docs/vision.md:40 ("Stopping for a human") and :54 ("Items and decisions waiting on a person") are the two lines the owner judge's answer rewrites; docs/process.md:26-34 is §2.

## Stages

Invariants kept (logical view, "For the next milestones"; process view, same): a state is a pure function of git and the forge (records are files on the base); built means named, for every criterion that is not marked; the engine runs no repository command and grades nothing (a `try` row says a person has not answered, never whether the work is right); stateless processes; the dashboard writes only to git or the forge. Extension points used: "A part of the brief" (a `tried` reads key), "A work-item field" is deliberately not used (the mark is inside `acceptance`), "A state" for `try` (a constant, `Names()`, `nextStep`, the view's table), and the dashboard's write routes (process view, "The dashboard").

### Stage 1: the mark (AC-1)

- `internal/items/items.go`: `TriedRe` (`^\s*(AC-\d+)\s+\[tried\]`) and `Item.Tried() []string`, the marked ids; `Criteria` unchanged.
- `internal/state/state.go`: `Engine.missing` skips the item's `Tried()` ids; `State.Tried []string` (`json:"tried,omitempty"`), filled in `Of` for any item with marks.
- `tools/process/conformance_test.go`: factor the done-item check into a function over items and declarations; it skips `Tried()` ids. Test `T-037 AC-1` on a fixture under `tools/process/testdata/` (a done item with `AC-1` named and `AC-2 [tried] …` unnamed passes; the same item without the mark fails), plus a `cmd/factory` test running the built binary's `status` on a temp git repository with a pushed branch whose tests name only the unmarked criterion: it reads `built`.
- Docs in the same commit: docs/process.md §2 (and §9's row) as decision A says; logical view, Work items (`acceptance` row: the `[tried]` mark, `Item.Tried`) and "Criterion named by a test"; key invariant 3 ("every criterion not marked `[tried]`"); decision A and decision C written as files (`make next-id P=D`).
- Leaves alone: evidence, pr, the brief, the queue.

### Stage 2: evidence and the pull request (AC-2, AC-3)

- `internal/tools/evidence.go`: a marked row's result is `waiting for a try` (constant), tests not looked for or run; `NotPassing` counts neither it nor (stage 5) a recorded person's word; `fillBase` keeps the row's own word in `On base` (`internal/tools/onbase.go`). The exit message counts the rows it counted.
- `internal/tools/pr.go`: nothing beyond what `NotPassing` gives: the row is in the table, still listed under Not checked as `- AC-n …: waiting for a try` (true: nobody checked it), and the pull request is ready.
- Tests `T-037 AC-2` (the built binary's `evidence` in a temp repository with a worktree: the row reads `waiting for a try`, exit 0 with every other row passing; and exit 1 still when another row fails) and `T-037 AC-3` (`pr` with the fake `gh` from `cmd/factory/ship_test.go`: the body holds the row, `gh pr create` gets no `--draft`), beside the T-017 and T-023 tests in `cmd/factory/ship_test.go` or a new `cmd/factory/tried_test.go`.
- Docs: process view and development view where they describe evidence's results and the draft rule; gotchas' evidence bullets if they list the result words.
- Leaves alone: the records (stage 5), the queue.

### Stage 3: the judges, the filing step and adopt (AC-4)

- `internal/brief/brief.go`: a `tried` part: `- Left to a person's try, not to refute: AC-2` under "Where the item stands", guarded by `wants(st, "tried")` and closed with `mark("tried")`.
- `steps/judge-tests.md`: `reads` gains `tried`; the body (outside the copied rubric, or the agent file in step) says a marked criterion is a person's and leaves no finding for its missing test, and that a mark on a criterion a test could reach from outside is an `Important` finding. Reword an existing judgment bullet; there are already 8.
- `steps/judge-owner.md`: a `[tried]` criterion is not one of D-054 §2's cases and never makes `person`.
- `steps/judge-spec.md`: point 1 passes a `[tried]` criterion that only a person can accept (feel, visuals, hardware) and whose text says how to try it, and fails a mark on a criterion a test could reach.
- `steps/item.md`: a criterion only a person can accept is filed `AC-n [tried] <how to try it>` (edit a bullet, already 8).
- `steps/adopt.md:86-89`: mark such criteria `[tried]` instead of Notes plus an owner question; decision D written as a file, superseding D-082 §3 (D-082 gets `**Superseded in part by**`).
- `make skills`.
- Tests `T-037 AC-4`: the built binary's `brief <ID> --step judge-tests` on a temp repository lists the marked id as left to a person and not in Missing; and a state test (`internal/state`, fake `PRLookup`) where the unmarked criteria are named and a current tests `pass` covers the head reads `shipped` with an open pull request and `done` once the base says `done` and the pull request is merged.
- Docs: logical view (the brief's parts, if listed), the scenario of stage 4 names this brief line.

### Stage 4: the person's queue in `factory status` (AC-5)

- `internal/state`: `Try Name = "try"`, in `Names()` and `nextStep` (`person`); `Engine.tryRows()` over items `done` on the base (`e.BaseItems`), one row per `Tried()` id with no closing record at the base: `ID` the item, `Title`, `State: try`, `Next: person`, `Criterion` (new field, `json:"criterion,omitempty"`, the whole acceptance line: the criterion and how to try it). `Engine.TriedRecord(id, ac)` reads `<items_dir>/<ID>/tried/<AC-n>.md` at the base: frontmatter `verdict: accepted|rejected`, `by`, `date`, `bug` (rejected); one that does not parse or names another verdict closes nothing and adds a note to the row. `All` appends try rows after the items (decision B's order, agent's choice).
- `cmd/factory/main.go`: status's filter keeps `state.Try`; DETAIL prints the criterion line; `--json` carries `criterion`.
- `internal/runner/estimate.go`: `try` among the states no step moves on (no estimate, no due date).
- Tests `T-037 AC-5`: built binary, temp repository, an item `done` on the base with one marked criterion: `status` and `status --json` list a `try` row with the id, the criterion's text; with a closing record on the base it is gone; `run --max 2` with the fake `claude` (as `T-031 AC-11` does, `cmd/factory/ownerjudge_test.go:253`) logs sessions only for the ready item.
- Docs in the same commit: docs/vision.md:40 and :54 exactly as the item's Notes give them; decision B as a file; logical view (states table: `try`, "twenty-two states"; the record under Work items); process view, "Reading the state"; new scenario `docs/architecture/scenarios/T-037.md` (the try loop: mark, ship, queue), quoting the tests by name.
- Leaves alone: the dashboard.

### Stage 5: accepting on the dashboard, and evidence after the merge (AC-6)

- `internal/dashboard/view.go`: `Queued` gains `Kind` (`person` or `try`), `AC` and `Criterion`; the queue adds the `try` rows of `e.All(true)`. `page.html`: accept and reject controls on a try row (reject with a sentence box).
- `internal/dashboard/steer.go`: `POST /items/{id}/tried/{ac}/accept` (form `sentence`, optional): 409 when the item is not `done` on the base, the criterion is not marked, or a record exists at the base; otherwise `publish` of `<items_dir>/<ID>/tried/<AC-n>.md` (`verdict: accepted`, `by` from `git config user.name` in the root, else `a person`; `date` from `s.now()`, UTC, `YYYY-MM-DD`; the sentence as body) on `chore/dashboard-try-<ID>-<AC-n>-<stamp>`.
- `internal/tools/evidence.go`: a marked row whose record at the base says accepted reads `accepted by a person`, rejected `rejected (<bug>)` (both outside `NotPassing`); for an item no branch claims and the base says `done`, evidence runs in a detached scratch worktree of the base's tip (as `fillBase`'s `factory-base-*` does), removed after, and its `On base` column reads `not run (merged)` (decision E).
- Tests `T-037 AC-6` in `internal/dashboard/steer_test.go`'s style: POST accept, the pushed branch holds the record, the fake forge got a pull request; `status` still lists the row; merge the branch into the fixture's base; `status` no longer lists it; the built binary's `evidence <ID>` prints `accepted by a person`.
- Docs: process view, The dashboard (the route, the branch name); scenario T-037 extended; physical view only if it lists the dashboard's writes.

### Stage 6: rejecting on the dashboard (AC-7)

- `internal/dashboard/steer.go`: `POST /items/{id}/tried/{ac}/reject` (form `sentence`, 400 when empty; the 409s of accept): `Runner.File` with a sentence naming the item, the criterion's line and the person's sentence, asking for a bug (always `Runner.File`, inbox or not: the record needs the id now; agent's choice); then `publish` of the record (`verdict: rejected`, `bug: <id>`, `by`, `date`, the sentence) on its own `chore/dashboard-try-…` branch. A failed filing writes no record (502, as `/request`).
- Tests `T-037 AC-7` with the fake `claude` that files from its input (as `T-033 AC-5`'s request test, `internal/dashboard/pause_test.go:69`): the new `BUG-n` is on its own filing branch and its Why carries the item, the criterion and the sentence; a second pull request adds the record with `bug: BUG-n`; queue listed until it merges, gone after; `evidence` reads `rejected (BUG-n)`.
- Docs: process view, The dashboard; scenario T-037 (the reject path); gotchas (below).

## Decisions to record

- **A — A criterion a person accepts by trying the work may be marked `[tried]`** (stage 1; the owner judge's answer). "A criterion a person accepts by trying the work may be marked `[tried]`; it needs no test name, ships open, and stays in the evidence, the pull request and the person's queue until a recorded try closes it; every criterion a test can reach from outside is still named by a test." Context: process.md §2, T-037's Why. Consequences: `Engine.missing` and the conformance test skip marked ids; the tests and spec judges fail a mark a test could reach. Accepted by: the owner judge, 2026-11-18, `docs/work-items/T-037/judgments/owner.md`. Supersedes: nothing (it narrows process.md §2's rule, which is not a decision).
- **B — `try` rows are the person's queue's second kind** (stage 4; the owner judge's answer). "`try` rows are the person's queue's second kind: they do not stop the line, are not counted in the 1-in-5 bound for `needs-person`, and are reported as their own number." Plus (agent's choice): a try row is a row of its own beside the done item, like a decision row, not a state `Of` returns: `factory state <ID>` keeps reading `done`; rows come after the items in `All`; id is the item's, the criterion in `criterion`. Accepted by: the owner judge, same verdict.
- **C — The mark is a prefix in the criterion's text, `AC-n [tried] <how to try it>`, not a frontmatter field** (stage 1, agent's choice, from the item's Notes). Reason: one list in one order; the id and the mark parse from the string `items.ACRe` reads (D-001).
- **D — A try is recorded as `<items_dir>/<ID>/tried/AC-n.md`, read at the base; the item merges with its marks open and stays `done`** (stage 4, agent's choice, from the item's Notes). Frontmatter `verdict: accepted | rejected`, `by`, `date`, `bug` for a rejection; the person's sentence as the body. Written by the dashboard through a pull request on `chore/dashboard-try-<ID>-<AC-n>-<stamp>` (no whole-segment id, so it claims nothing); a record that does not parse closes nothing and is a note. A rejection files a new bug through `Runner.File`, inbox or not; a done item is never reopened. Supersedes D-082 §3: a criterion a repository accepts by a person trying the work is marked `[tried]` in the acceptance list, not written in Notes with an owner question that holds the item at ship (stage 3 records this part and marks D-082 superseded in part).
- **E — `factory evidence` of a merged item runs at the base's tip** (stage 5, agent's choice). With no branch claiming the item and the base saying `done`, evidence collects in a detached scratch worktree of the base's tip, removed after, with `On base` reading `not run (merged)`; a recorded try's word (`accepted by a person`, `rejected (<id>)`) is read at the base and, like `waiting for a try`, never counts toward the exit code or the draft rule. Reason: a try happens after the merge, so its evidence has to be readable then; a person's word is not a test result.

The build writes each as `docs/decisions/D-NNN.md` (`make next-id P=D`), in the commit of the stage named, `proposed` for C, D and E, `accepted` by the owner judge for A and B.

## Verification

- Each stage: `go test -count=1 ./internal/items ./internal/state ./internal/tools ./internal/brief ./internal/dashboard ./cmd/factory ./tools/process ./steps` for the packages it touched, then `make check`.
- `bin/factory status` on this repository reads `T-037` `building` until the last stage's test names AC-7, then `built`; `grep -rn "T-037 AC-" --include='*_test.go' .` lists each AC once at least.
- Stage 1: add `[tried]` to no real item; the fixture proves it. Stage 3: `make skills` and `go test ./steps` clean; `bin/factory brief T-037 --step judge-tests` renders.
- Stage 4: by hand on a scratch clone, mark one criterion of a done fixture item and run `bin/factory status` and `status --json`: one `try` row; `bin/factory next` does not name it.
- Stage 5 and 6: `bin/factory dashboard --port 0` on a scratch fixture repository with a fake `gh` on `PATH`: the queue shows the try row with both controls; accept pushes the branch and prints the pull request link.

## For the build session

- `steps/judge-tests.md` and `steps/item.md` already have 8 `judgment` bullets, the most `steps.parse` takes: reword one, don't add one, or every command fails with `steps/<name>.md: …`.
- `steps/judge-tests.md` carries `agents/sf-ac-reviewer.md`'s rubric word for word (`steps/steps_test.go:231-265`): put the `[tried]` rule outside the copied block, or change both files in one commit.
- The spec judge's point 1 and `sf-item` would refuse a `[tried]` criterion as written today; stage 3 changes both, else a filed `[tried]` item reads `unready` on its spec verdict.
- A `try` row shares its id with a done item: anything keyed by id (`est[s.ID]` in `cmd/factory/main.go`, `cost[st.ID]` and `v.Items` in `internal/dashboard/view.go`, `skip[s.ID]` in `runner.pick`) sees two rows for one id. Check each; `status --all` will list the item's `done` row and its `try` rows.
- `fillBase` treats any result other than `none`/`not run …` as runnable (`internal/tools/onbase.go:52-60`); a `waiting for a try` row must keep its own word or the base column runs a test file that does not exist for it.
- After a GitHub merge the item's branch claims nothing, so `factory evidence <ID>` fails with "no branch claims" today; stage 5's base path is what AC-6 and AC-7 need.
- AC-6's "until that pull request merges `factory status` still lists the criterion" holds only because the record is read at the base, never on the dashboard's branch; don't overlay `chore/dashboard-try-*` branches.
- Gotchas the build adds: the `[tried]` mark and the record path; a try row is not an item's state (`factory state` reads `done`); a reject always runs `factory file` and spends a session, inbox or not; a second accept while the first pull request is open is not refused (only a merged record is seen), so two pull requests can race for one record.
- docs/process.md §9's first row ("done items' criteria are named by tests") needs "unless marked `[tried]`" in stage 1.

## Read first

- `docs/process.md#2-criteria-are-named-by-tests`
- `docs/architecture/logical-view.md#work-items`
- `docs/architecture/logical-view.md#states-and-the-graph`
- `docs/architecture/logical-view.md#for-the-next-milestones`
- `docs/architecture/process-view.md#the-dashboard`
- `docs/architecture/process-view.md#for-the-next-milestones`
- `docs/architecture/development-view.md#test-layers`
- `docs/architecture/scenarios/T-031.md`
- `docs/architecture/scenarios/T-033.md`
- `docs/decisions/D-082.md`
- `docs/gotchas.md#writing-tests`
- `docs/gotchas.md#steps-and-skills`
