# T-089 plan: factory status and the dashboard's person queue show how long each row has waited on a person, oldest first

## Owner questions

None.

## Answers taken

- **The target age for a try row (AC-4) is not an owner question for this plan.** It is a change to a success measure, which D-054 §2 gives to the owner judge, not to a person (D-054 supersedes D-005 §3 for everything but irreversible, outside-the-repository, safety, privacy and legal cases). The item already routes it: the build writes it as a `proposed` decision (draft B below, recommending 7 days) and, under `merge: self`, the owner judge judges it on the branch before ship (D-071 §3). AC-4's test reads whatever age the vision names, not the number 7.
- The engine shows the age and nothing more: no row is flagged, blocked or re-routed past the target (D-001, D-005 §5). The routing, `runner.pick` and `nextStep` are untouched.
- Ages come from git, not from a field written into an item or a verdict (D-001 §2: state is derived, never stored). Draft A records the details as agent's choices.
- The engine reads the base and branches, not the checkout (D-010): the try row's moment is read on `Adapter.Base`, the needs-person row's on the ref the verdict was read from.

## Facts

Checked against the code at `2188990`; the item's file:line citations still hold.

- `factory status` prints DETAIL as `; `-joined parts; a try row's part is `try: <criterion>` and carries no date: `cmd/factory/internal/cli/cli.go:1024-1026`, notes appended at `cli.go:1043`, the row printed at `cli.go:1044`. JSON is `json.Encoder` of `[]state.State`, or of `runner.StatusRow`, which embeds `state.State`, when estimates exist (`cli.go:988-1003`, `internal/runner/start.go:65-68`): a field on `state.State` reaches `--json` flat with no CLI change.
- `factory status` filters to rows with a branch, `next == owner`, or state in `Questioned, Proposed, Judged, NeedsPerson, NeedsOwner, Try` (`cli.go:482-489`), after `e.All(all)` (`cli.go:470`). It reads `time.Now()` only for estimates (`cli.go:981`); there is no injectable clock in the CLI.
- `state.State` has no date field (`internal/state/state.go:102-147`); `Criterion` and `Tried` are a try row's (`state.go:111-116`).
- `Engine.All` puts decision rows first (`state.go:1929`, `decisionRows`, `internal/state/decisions.go:213-234`), then items in the adapter's order (`state.go:1930-1938`), then `e.tryRows()` (`state.go:1940`).
- `tryRows` sorts ids with `sort.Strings` (`internal/state/tried.go:59`) and emits one row per open marked criterion in acceptance order (`tried.go:61-80`). An item is a candidate when `it.Status == "done"` on the base (`tried.go:55`).
- `doneStatusRe` already matches a `status: done` frontmatter line, and `frontOf` cuts the frontmatter (`state.go:2382`, `frontOf` below it, used by `SpecCurrent` at `state.go:2393-2414`, which walks `git rev-list --first-parent <ref> -- <path>` and `e.Show(c, path)` per commit). The try row's moment can reuse both.
- `needs-person` is reached at five places, each knowing the ref and file of the verdict it read:
  - an item's owner verdict: `Engine.owner` returns it at `state.go:2371`, verdict file `<items_dir>/<ID>/judgments/owner.md` read at `verdictRef` (`state.go:2356-2357`);
  - a loop's person verdict: `Engine.loopRoute` at `internal/state/rounds.go:223`, the same `owner.md` read at `ref` (`rounds.go:219`);
  - a branch decision's person verdict: `Engine.branchDecided` at `internal/state/branchdecisions.go:90`, file `<decisions>/judgments/D-NNN.md` at `ref` (`branchdecisions.go:87`);
  - a decision row: `decisionOf` at `decisions.go:185` (verdict at the base) and `decisions.go:193` (verdict at the judge branch `ref`).
- Git calls outside the cat-file batch go through `git(dir, args...)` (`state.go:2190`).
- The dashboard's `Queued` has id, title, reasons, kind, AC and criterion and no date (`internal/dashboard/view.go:91-100`); the queue is filled in `e.All(true)` order, try rows and needs-person rows as they come (`view.go:151-167`). `Server.now()` is the injectable clock (`internal/dashboard/dashboard.go:34-45`); the page is a package-level template with a `FuncMap` (`dashboard.go:110-112`), rendered from `View`. The queue's table has columns id, title, reasons and no age (`internal/dashboard/page.html:34-39`).
- The dashboard's fixture already holds a decision `D-1` whose owner verdict is `person` on the base (`internal/dashboard/dashboard_test.go:73-90`), and `tryRepo` adds a done `T-5` with a marked `AC-2` (`internal/dashboard/tried_test.go:14-25`): one view can carry both kinds.
- `runner.pick` takes only rows with a branch and an `sf-` next, then ready, proposed or judged rows (`internal/runner/runner.go:908-924`); `runner.Estimates` queues only rows with a branch and an `sf-` next or ready ones (`internal/runner/estimate.go:101-115`). Neither reads a needs-person or try row, so moving those rows within `All`'s list changes no pick and no estimate.
- The vision's measure row reads `| Criteria waiting for a person's try | reported per release; no target; …| `try` rows in `factory status` (T-037, D-088) |` (`docs/vision.md:58`). Other measure rows are read by tests in `tools/process` (`tools/process/bugbunny_test.go:21-36`, `tools/process/mergeself_test.go:37-48`).
- The git-start budget: `TestGitStartsHalved` caps `factory status` at half of 17 on `gcRepo` (`t086Baseline`, `cmd/factory/statustest/gitcalls_test.go:185-205`); `gcRepo` has no `[tried]` criterion and its only decision `D-001` is `proposed` with no verdict (`gitcalls_test.go:39-47`), so a git call made only for try and needs-person rows adds nothing there.
- No status golden file holds a try or needs-person row (`grep -rl 'try: \|needs-person' --include='*.golden'` finds none), so a DETAIL part on those rows breaks no golden.
- The existing try test checks `f[1] == "try"`, `f[2] == "person"` and `Contains(row, "try: "+line)` (`cmd/factory/mergetest/tried_test.go:136-152`); a `waiting:` part added to DETAIL keeps it passing.
- Views naming what changes: `docs/architecture/logical-view.md:119-120` (the `needs-person` and `try` rows), `logical-view.md:235` (`Engine.All`'s order), `docs/architecture/process-view.md:179` (the dashboard's queue), `docs/architecture/development-view.md:62` (`Queued`) and `:196` (the marked-criteria test row); scenario `docs/architecture/scenarios/T-037.md` step 4-5 (try rows in status and on the dashboard).

## Stages

### Stage 1: the engine dates person rows; `factory status` prints and sorts them (AC-1, AC-2)

Keeps the logical view's invariants: a state is derived, never set; verdicts enter only as files read at a ref (`logical-view.md` "Invariants a change must not break"). Extension point: none new; it adds an informational field to `state.State`, like `GateBehind` and `Verdicts`, which nothing routes on.

Changes:

- `internal/state/state.go`: `State.WaitingSince *time.Time \`json:"waiting_since,omitempty"\`` (a pointer so rows that wait on no person omit it), documented as informational, routing nothing. A helper `func (e *Engine) lastWrite(ref, path string) *time.Time`: `git log -1 --format=%cI <ref> -- <path>` parsed with `time.RFC3339`; nil on any error or empty output. A helper `func Age(since, now time.Time) string`: whole days `floor(now-since)/24h` as `<N>d`, `<1d` under one day and for a moment after now.
- `Engine.All`: after building the list, move every `NeedsPerson` and `Try` row to the end, keeping the others in today's order, and sort the moved rows by `WaitingSince` ascending with `sort.SliceStable`; rows with a nil moment go after the dated ones in their prior order. Ties keep the prior order (decision id, item order, try id then criterion).
- `internal/state/tried.go`: `tryRows` sets `WaitingSince` from `e.doneSince(id)`: walk `git log --first-parent --format=%H%x00%cI <base> -- <items_dir>/<ID>.md` newest first, reading each version with `e.Show(c, path)` and `doneStatusRe.Match(frontOf(b))`; the moment is the committer date of the oldest commit in the newest unbroken run of done versions (the commit that made it done, the merge commit on a GitHub base). One `git log` per done item with an open try, the rest through cat-file; compute once per item, not per criterion.
- The five `needs-person` sites set `s.WaitingSince = e.lastWrite(ref, verdictPath)` with the ref and path each already uses: `Engine.owner` (`verdictRef`, `owner.md`), `Engine.loopRoute` (`ref`, `owner.md`), `Engine.branchDecided` (`ref`, `<decisions>/judgments/D-NNN.md`), `decisionOf` (the base or the judge branch, the decision's verdict path). Make `decisionOf`'s `judged` closure return the ref it read so the two sites pass it.
- `cmd/factory/internal/cli/cli.go` `print`: when `s.WaitingSince != nil`, put `waiting: ` + `state.Age(*s.WaitingSince, time.Now())` first in DETAIL.
- Tests, new file `cmd/factory/statustest/waiting_test.go`, through `factorytest`'s in-process `factory status` and `status --json` on a temp origin and clone:
  - `T-089 AC-1`: a base with done `T-2` (made done by a commit dated now-10d-1h) and done `T-1` (made done later, now-3d-1h), each with an open `AC-2 [tried] …`, committed with `GIT_COMMITTER_DATE`; the done commit is a `--no-ff` merge on `main`'s first-parent line and an earlier `status: pending` version exists, so the walk is exercised. Assert `T-2`'s row carries `waiting: 10d`, `T-1`'s `waiting: 3d`, and `T-2`'s line comes before `T-1`'s although its id sorts after.
  - `T-089 AC-2`: an item on a pushed branch with a plan whose owner questions a questions `owner` verdict kept, and `judgments/owner.md` `verdict: person` pinned to the plan, committed at now-5d-1h. Assert the row reads `needs-person` with `waiting: 5d`; `--json` carries `waiting_since` equal to that commit's committer date (parsed, compared as time) on the needs-person row and on a try row, and no `waiting_since` key on a row that waits on no person (decode into `map[string]any`). Use `judges:` set so the owner judge runs (see the gotchas on `judges:`).
- `internal/state` unit test for `Age` (`<1d`, `1d`, `10d`, a future moment) may sit in `internal/state/waiting_test.go`; it names no criterion.
- Docs in the same commit: `logical-view.md` rows for `needs-person` and `try` (their `waiting_since`) and the `Engine.All` order paragraph (`:235`); scenario `docs/architecture/scenarios/T-089.md` (new file); `docs/architecture/scenarios/T-037.md` step 4 (rows dated, oldest first); `development-view.md` test-layers table gains a row for `waiting_test.go`.
- Draft A written as a `proposed` decision file (`make next-id P=D`).

Leaves alone: `nextStep`, `runner.pick`, `runner.Estimates`, the `needs-owner` rows (draft A §4), the dashboard.

### Stage 2: the dashboard's queue carries the moment and lists oldest first (AC-3)

Keeps the process view's invariant "Stateless processes" and the dashboard's rule that it reads only what the engine reads (D-054 §4). Extension point: `Server.view` and `page.html`, as T-037 did.

Changes:

- `internal/dashboard/view.go`: `Queued.WaitingSince *time.Time \`json:"waiting_since,omitempty"\`` copied from the row, and `Queued.Age string \`json:"-"\`` from `state.Age(*since, s.now())`; after filling `v.Queue`, `sort.SliceStable` by `WaitingSince` (nil last). The queue already arrives in that order from `All` after stage 1; the dashboard sorts anyway because the order is its contract and `All`'s may change (agent's choice).
- `internal/dashboard/page.html`: a `waiting` column in the queue's table printing `{{.Age}}` (or `-` when empty).
- Test, new file `internal/dashboard/waiting_test.go` (or a `t.Run` in `tried_test.go`), on `tryRepo` (D-1 a person decision, T-5 a try), with the commits that write `docs/decisions/judgments/D-1.md` and that make T-5 done given distinct `GIT_COMMITTER_DATE`s so the try is the older; `Server.Now` fixed. `T-089 AC-3`: `GET /api/state` decodes `queue`, each entry has `waiting_since`, T-5's try entry comes before D-1's person entry, and `GET /` shows each entry's age in days (`<N>d`).
- Docs in the same commit: `process-view.md:179` (the queue carries `waiting_since`, oldest first, and an age column), `development-view.md:62` if `Queued`'s description changes, scenario `T-089.md` (the dashboard step).

Leaves alone: the items table, the steering routes, the accept and reject forms.

### Stage 3: the vision names a target age and where it is read (AC-4)

Changes:

- `docs/vision.md:58`: the row's middle cell names the age a try row stays under (draft B: `each under 7 days from its merge`, keeping the per-release report and the `[tried]` share beside it), the last cell names `the waiting age of try rows in factory status (T-089)` beside the existing source.
- Draft B written as a `proposed` decision file citing D-054 §2 (a success measure is the owner judge's).
- Test, new file `tools/process/waiting_test.go`, `T-089 AC-4`: read `docs/vision.md`, find exactly one table row starting `| Criteria waiting for a person's try |`, require its second cell to match `under \d+ days?` (any number, so a superseding decision changes the number without the test) and its third cell to name `factory status` and `waiting`. Read only the vision, never another item's live file (BUG-016, D-108).

Leaves alone: every other measure row.

Stages 1 and 3 can merge in either order; stage 2 needs stage 1's field and `state.Age`.

## Decisions to record

### Draft A — A person's queue row shows how long it has waited, read from git; status sorts those rows oldest first after the rest

1. A `try` row waits from the committer date of the first-parent commit on the base that made its item `status: done`: the oldest commit of the newest unbroken run of done versions in `git log --first-parent <base> -- <item>`. A `needs-person` row waits from the committer date of the last commit that wrote the verdict file it was read from, at the ref it was read from (the item's or decision's `judgments/` file). No field is written into an item or a verdict; a date in a file could disagree with the history (agent's choice).
2. `state.State` carries the moment as `waiting_since` (RFC 3339, omitted on rows that wait on no person). It is informational: nothing routes on it, and the engine flags, blocks or re-routes nothing past any age (D-001).
3. `factory status` prints it first in DETAIL as `waiting: <N>d`, whole days rounded down, `<1d` under a day, rather than as a column: a column would change every status output for rows that wait on no one (agent's choice).
4. `Engine.All` lists the `needs-person` and `try` rows last, oldest first, rows with no readable moment after them; every other row keeps its order, and neither `runner.pick` nor the estimates read those rows. The dashboard's queue is one list in the same order (agent's choice).
5. `needs-owner` rows are not aged: the owner judge answers them without a person (D-054). The landscape's read (`docs/landscape.md`, "Work that waits with no reason") also names `needs-owner` and entries with no question attached; those wait for a study that shows them waiting (agent's choice).

Consequences: a needs-person decision row moves from the top of `factory status` to the person rows at the end. Each done item with an open try and each needs-person row costs one `git log` per `factory status`; a repository with none pays nothing.

Supersedes: nothing; it refines D-088 (where try rows sit) and D-055 §4 for `needs-person` decision rows only.

### Draft B — A try row should wait under 7 days

Context: the vision's measure "Criteria waiting for a person's try" read "reported per release; no target". On 2026-12-06 four try rows (BUG-023, T-082, T-085, T-086) had waited 6 to 13 days; the three past 7 days were the ones nobody had looked at.

Decision: the measure's target is each try row under 7 days from its merge, read as the `waiting:` age of `try` rows in `factory status` (T-089); the per-release report and the share of `[tried]` criteria stay beside it. A row past it is read, not acted on: the engine flags nothing (D-001). (Agent's choice, recommended by the item; a change to a success measure is the owner judge's under D-054 §2.)

Supersedes: nothing.

## Verification

- `make test-fast` while working; `go test -count=1 ./cmd/factory/statustest -run 'TestWaiting|TestGitStarts|TestGitCalls|TestCLI'` for stage 1 (the command-test package is outside `test-fast`); `go test -count=1 ./cmd/factory/mergetest -run TestTryQueue` to keep T-037's try test green.
- Stage 2: `go test -count=1 ./internal/dashboard`.
- Stage 3: `go test -count=1 ./tools/process`.
- `make check` before each push (lint, every test, the build; `tools/process` checks the views still name the code).
- Manual, stage 1: `make build && bin/factory status` on this repository after `git fetch`: the try rows (BUG-023, T-082, T-085, T-086 if still open) print `waiting: <N>d` with plausible days, oldest first; `bin/factory --json status | jq '.[] | {id,state,waiting_since}'` shows the field only on try and needs-person rows.
- Manual, stage 2: `bin/factory dashboard --port 0`, open the printed URL: the person's queue has a waiting column, oldest at the top; `curl -s http://127.0.0.1:<port>/api/state | jq .queue`.

## For the build session

- **Set the needs-person moment at the five sites, not by re-deriving the ref later.** The item's branch ref is local when strictly ahead of its remote, else `origin/<branch>`; each site already holds the ref it read the verdict at. `decisionOf`'s `judged` closure does not return its ref today.
- **`git log --first-parent -- <path>` lists a merge commit only when it differs from its first parent**, which is what a PR merge that flips `status: done` does; a fixture that commits straight to `main` without a merge still works (the commit itself is first-parent). Date the commit that makes the item done, and an earlier non-done version, so the walk stops at the right commit.
- **Fixture dates must be relative to the real clock**, since the CLI has no injectable clock (`cli.go:981` uses `time.Now()`): commit at `now - N*24h - 1h` with `GIT_COMMITTER_DATE` (and `GIT_AUTHOR_DATE`) so `floor` gives N with no midnight flake. The gitfixture base commits all share one date (`internal/gitfixture`); only the commits the test adds carry the dates that matter.
- **Git starts are budgeted** (`TestGitStartsHalved`, `TestGitCalls`): call `git log` only for try and needs-person rows, once per item, never per row of `All`. Run both tests after stage 1.
- **A needs-person fixture needs the owner judge running**: `judges:` unset runs every judge including owner; an `adapter.Adapter{}` literal runs none (gotchas, "Writing tests"). A plan-question route also needs the questions judge's `owner` verdict pinned to the plan's blob, and `owner.md` pinned to the plan after the judge's last edit (gotchas, "needs-owner now names sf-judge-owner").
- **One row prints as a JSON object, not a list** (`cli.go:996-1002`): AC-2's `--json` test wraps a lone object, as `TestTryQueue` does (`mergetest/tried_test.go:158-160`).
- **`time.Time` marshals as RFC 3339 with the commit's offset**; compare parsed times, not strings, in tests.
- **Moving `needs-person` decision rows to the end changes `logical-view.md:235`'s sentence** ("lists the proposed, judged and needs-person decisions first"); fix it in stage 1's commit. `NextReady` is unchanged: it never returned a needs-person row.
- **Write decisions before `factory gate`**: one added after makes the gate record stale (gotchas, "The pull request's Decisions section…"). Take ids with `make next-id P=D` at write time (D-161 was free when planning; another branch may take it).
- **AC-4's test must not pin 7**: the owner judge may supersede draft B with another age; match `under \d+ days?`.
- Stale doc found: none beyond the view lines above, which the build updates with the code.

## Read first

- `docs/architecture/logical-view.md#states-and-the-graph`
- `docs/architecture/logical-view.md#decisions`
- `docs/architecture/logical-view.md#for-the-next-milestones`
- `docs/architecture/process-view.md#the-dashboard`
- `docs/architecture/development-view.md#test-layers`
- `docs/architecture/scenarios/T-037.md`
- `docs/gotchas.md#writing-tests`
- `docs/gotchas.md#the-engine-reads-git-not-your-checkout`
- `docs/decisions/D-088.md`
- `docs/decisions/D-054.md`
