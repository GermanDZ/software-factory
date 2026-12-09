# T-132 plan: factory board writes one self-contained HTML page that shows the factory at a glance

## Owner questions

None.

## Answers taken

- **Where the renderer lives and what it reads** (D-191 §1–§2, drafted below, agent's choice, as the item's Notes drafted it): one renderer in `internal/dashboard`, over the same reading as the dashboard's `View`. `Server.view`'s server-free part is split out so both read through one function; the board's own data lives in a new `Board` type beside `View`, so `/api/state`'s JSON and the dashboard's page do not change (the item's "Not changed").
- **No route, no link from the dashboard** (D-191 §1; the spec verdict's resolved finding, `docs/work-items/T-132/judgments/spec.md`).
- **The board reads offline** whatever `--offline` says (D-191 §3; AC-4), as `make roadmap` does (`Makefile:83-84`). `--fetch` still fetches first when given (AC-5 uses it); without it no git command reaches a remote.
- **The usage command is not run** (D-191 §3, agent's choice): the board has no account burn, only the run log's spend, so `Server.burn` (`internal/dashboard/view.go:362-398`, which runs `runner.ReadUsage`) is not called. This is what lets AC-4 say no network.
- **Filed and done dates, latest merged, days, queue, marks, list sizes** (D-191 §4–§8, agent's choice): written out under Decisions to record. Each follows the item's Notes except where a fact below says the code differs.
- **Scope, safety, privacy**: none of D-005's or D-054 §2's cases. The command writes a local file or stdout and publishes nothing (item Scope, `docs/vision.md` Out of scope); nothing waits on the owner.

## Facts

- The code differs from the item's Notes in one place: **the run log has no merge events.** `runner.Entry` (`internal/runner/runner.go:178-208`) has no merge field; the dashboard's merges come from the base's first-parent `Merge pull request #N from <branch>` commits (`merges`, `internal/dashboard/view.go:248-269`, subject regexp at `view.go:137`), joined into the timeline at `view.go:178`. So "latest merged" is read from the base's log alone (D-191 §5).
- `View` (`internal/dashboard/view.go:23-36`) is what `/api/state` encodes as JSON (`internal/dashboard/dashboard.go:51-64`) and what `page.html` renders (`dashboard.go:65-78`). Adding fields to `View` changes `/api/state`; a separate `Board` type does not.
- `Server.view` (`view.go:140-224`) mixes server-free reading (items with estimates and cost `view.go:157-175`, timeline `view.go:176-178`, verdicts `view.go:179-180`, the person's queue `view.go:182-206`, paused `view.go:222`) with server work: the fetch (`view.go:142-146`), the burn with the usage command (`view.go:181`, `view.go:362-398`) and the `?since=` cut (`view.go:209-221`).
- `View.Items` holds every row of `e.All(true)` but try rows (`view.go:169-175`), decision rows included: `Engine.All` puts `decisionRows()` first (`internal/state/state.go:1951-1980`). Squares must skip decisions (`Engine.IsDecision`, `internal/state/decisions.go:254`).
- `state.State` carries no milestone (`type State`, `internal/state/state.go:103-130`, holds `Title`, `Branch`, `Priority`, no `Milestone`); it is in the item's frontmatter, `items.Item.Milestone` (`internal/items/items.go:30`), read through `e.Items[id]`. `items.MilestoneRank` (`items.go:224-234`) orders `M1, M2, …`, then `Later`, then none; `items.Sort` (`items.go:256-282`) takes the keys `milestone`, `priority`, `id`, ids compared numerically (`idKey`, `items.go:245-253`).
- The states (`internal/state/state.go:34-50`, `decisions.go:16-19`, `tried.go:18`; `state.Names()` at `state.go:87`) are 22; AC-1's six marks need a mapping (D-191 §7).
- `factory next` prints `e.NextReady()` (`cmd/factory/internal/cli/cli.go:602-620`). `NextReady` (`internal/state/state.go:1983-2021`) takes a proposed decision, or a judged one under `merge: self`, first; then, under `MergesSelf`, the first `shipped` item whose next is an `sf-` step; then the first `ready` item; candidates are the `pending` and `in-progress` items in `items.Sort(list, e.Adapter.Order)` order. Nothing lists the whole order today: the board's queue needs it (D-191 §6).
- `factory status --json` takes its estimates from `runner.StatusEstimates(entries, e, open, time.Now())` (`cli.go:1109-1115`, via `p.estimates`, called at `cli.go:536`); `status --all` passes the whole `All(true)` list as `open` (`cli.go:517, 533-536`). The dashboard passes the same list and its own clock (`view.go:157-161`). `Estimates` (`internal/runner/estimate.go:101-139`) places the queue from `now`, so `Due` differs between two runs by the seconds between them; `CostUSD` and `Steps` do not.
- `factory decisions` lists `state.OwnerCallsSince(e.OwnerCalls(), since)` (`cli.go:265-278`), newest first, undated last (`internal/state/judged.go:13-34`), and with none judged prints `no decision judged in the owner's place` and the proposed ones (`cli.go:1359-1377`, `Engine.ProposedDecisions`). The dashboard reads the same list (`view.go:179, 275-281`).
- The run log is `<git common dir>/factory/runs.jsonl` (`internal/runner/runner.go:1697-1713`), read by `Runner.ReadLogFile` (`runner.go:929`), never written by a reader. `runner.Spent` sums every entry's `CostUSD` in a window (`internal/runner/pace.go:107-115`); start lines carry no cost.
- The engine asks the forge only through `PRLookup` and `LookupThreads`, set in `proc.newEngine` only when not offline (`cli.go:1221-1240`). `--fetch` runs before the adapter is read (`cli.go:190-197`).
- A new command needs an entry in `Commands` (`cli.go:100`), `Usages` (`cli.go:644-667`) and `Summaries` (`cmd/factory/internal/cli/help.go:14-36`): `factoryHelp` prints one line per `Commands` entry from the other two (`help.go:41-50`), and `cmd/factory/help_test.go` (`TestHelpFlags` line 73, `TestHelpSays` line 254) reads them.
- The dashboard's page is `page.html`, embedded and parsed with `html/template` and its funcs (`dashboard.go:124-138`). It has no dark mode, refreshes itself (`page.html:2`) and holds forms: the board needs its own template.
- `internal/dashboard` tests build the real binary once (`factoryBinary`, `internal/dashboard/tried_test.go:30-53`) and make a bare origin and a clone (`dashRepo`, `internal/dashboard/dashboard_test.go:76-104`), with `dashEnv` putting a fixture `bin/` first on `PATH` (`dashboard_test.go:106-120`). This package is in `make test-fast`, unlike `cmd/factory`'s six command-test packages.
- A needs-person item comes from an item owner verdict `verdict: person` whose `sha` is current (`internal/state/state.go:2405-2421`); `internal/state/waiting_test.go` and `cmd/factory/statustest/waiting_test.go` build one.
- The development view's extension point for a CLI command (`docs/architecture/development-view.md`, "For the next milestones", Extension points, "A CLI command"): a case in `cli.run`, printing on `p.stdout`/`p.stderr`, children through `environ.Command(p.env, …)`, read-only commands free of side effects. Invariants kept: "the read-only commands have no side effect on the repository they read" and "dependencies point one way" (`dashboard` imports `state`, `runner`, `items`; only `cmd/factory` imports it, `development-view.md:63`).
- Next free decision id at planning: `D-191` (`make next-id P=D`, 2026-12-09).

## Stages

### Stage 1: `factory board` writes a self-contained page of milestones and squares (AC-1, AC-4)

Changes:
- `internal/dashboard/view.go`: split `Server.view` into `readView(e *state.Engine, entries []runner.Entry, now time.Time) (*View, error)` (items with estimates and cost, timeline, verdicts, person's queue, paused) and the server's own part (fetch, `burn`, `?since=` cut), which calls it. `/api/state` and the page read the same as before; the existing dashboard tests prove it.
- `internal/dashboard/board.go` (new): `type Board struct` (the `*View`, `Base`, the day it was read, `Groups []Group` of `Square{ID, Title, State, Mark}`, `Notes`), `ReadBoard(e, entries, now, loc) (*Board, error)` and `(*Board).Write(w io.Writer) error`; `markOf(state.State) string` per D-191 §7. Squares: every row of `View.Items` that is not a decision, grouped by `e.Items[id].Milestone` (a broken item, with none, in a last group named `no milestone`), groups in `MilestoneRank` order, squares in `items.Sort(…, []string{"id"})` order within a group.
- `internal/dashboard/board.html` (new, embedded): its own template. Inline `<style>` only; colours as custom properties defined under both `@media (prefers-color-scheme: light)` and `@media (prefers-color-scheme: dark)`; no `<script>`, `<link>`, `@import` or `url(`; no refresh. Each square is an element with `data-id` and `data-mark` and a visible id, inside an element with `data-milestone`; a legend names the marks.
- `cmd/factory/internal/cli/cli.go`: `"board"` in `Commands` and `Usages` (`usage: factory board [--out <file>]`), its sentence in `help.go`'s `Summaries`; before the engine is built, `board` sets `offline` (D-191 §3); its case parses `--out`, reads the run log (`r.ReadLogFile`, a read error a note on the page, not a failure, as the dashboard does), calls `dashboard.ReadBoard(e, entries, time.Now(), time.Local)` and writes to the file (created or truncated, `0o644`) or to `p.stdout`. It prints nothing else on stdout.
- Views, same commit (D-008): `development-view.md` (the `internal/dashboard` row names `Board`, `ReadBoard`, `board.html`; the commands table gets a `factory board [--out <file>]` row; the `cli` row needs nothing new), `process-view.md` ("The dashboard" gains a paragraph on the board: one read, offline, no usage command, no run log line), `physical-view.md` (the line "The one server is `factory dashboard`" gets that the board writes a file and serves nothing), and a new scenario `docs/architecture/scenarios/T-132.md` quoting the tests by name.
- `docs/decisions/D-191.md` (or the next free id at build) from the draft below, `proposed`.

Leaves alone: `page.html`, the dashboard's routes and steering, `/api/state`'s JSON, `factory status`, the run log, the state graph.

Test (`internal/dashboard/board_test.go`, new; the real binary from `factoryBinary` on a fixture, so it reaches the system as a person's shell does): `TestBoard` builds `boardRepo`: a bare origin and a clone, adapter `forge: github`, `merge: self`, `judges: [owner, questions, tests]`, `order: [milestone, priority, id]`; items in M1 and M2: one `done` merged by a `--no-ff` `Merge pull request #N from o/feat/T-x` commit, one claimed on a pushed `feat/T-x-…` branch with a work commit (reads `building` or `built` offline), one `pending` ready, one `blocked` (`depends_on` the ready one), one needs-person (an owner verdict `person` at the item file's current blob), one `parked`; commits dated with `GIT_AUTHOR_DATE`/`GIT_COMMITTER_DATE` on two days; a run log with sessions on two days. Subtests:
- `T-132 AC-1: factory board --out writes one HTML file where every item is one square in its milestone's group with its state's mark, and without --out writes the same page to stdout`: parses `data-milestone`/`data-id`/`data-mark` (a regexp over the page is enough), checks each id once, in its group, with its mark; runs again without `--out` and compares the bytes (see the trap on the day).
- `T-132 AC-4: the page loads nothing from outside itself and defines light and dark colours`: no `<script src`, no `<link` with `stylesheet` or a font, no `@import`, no `url(` followed by `http`, `https` or `//` (case-insensitive), and both `prefers-color-scheme: light` and `prefers-color-scheme: dark` present.
- `T-132 AC-4: factory board starts no server, writes no run log line and asks no forge`: the fixture's `bin/` holds a fake `gh` that appends to a marker file, and the environment sets `FACTORY_BLOCK_USD=1` and `FACTORY_USAGE_COMMAND` to a script that appends to the marker too; after `factory board` (no `--offline`, no `--fetch`) the marker does not exist, the run log's bytes are unchanged, and the command exited on its own (it returned, under a timeout).
- A table test `TestBoardMarks` (no git): `markOf` gives every name in `state.Names()` but `try` and the decision states a mark, and the six AC-1 states theirs.

### Stage 2: headline counts, spend, and the two charts by day (AC-2)

Changes:
- `internal/dashboard/board.go`: `Board.Counts` (squares per mark, in the legend's order), `Board.SpendUSD` (every run log entry's `cost_usd` summed), `Board.Days []Day{Date, Filed, Done, SpendUSD}` (`Filed` and `Done` running totals, `SpendUSD` that day's sum), and the dates read by `itemDates(e) (filed, done map[string]time.Time)`: one `git log --first-parent --diff-merges=first-parent --no-renames -p -U0 --format=… <base> -- ':(glob)<items_dir>/*.md'`, oldest first, taking for each item file the commit that added it (filed) and the last commit whose diff adds the line `status: done` (done), per D-191 §4. An item on the page with no filed date (on a filing branch only) or done with no done date is counted in a note, not placed.
- `internal/dashboard/board.html`: the counts and spend at the top; two inline `<svg>` charts drawn by the template from numbers `Board` precomputes (coordinates as plain numbers in SVG attributes, never in a `style` attribute): a line chart of the running totals of filed and done, and bars of spend per day. Each point and bar carries `data-day` and `data-filed`/`data-done` or `data-usd`, and a `<title>` with its numbers. Days run from the first day with a filing, a done or a session to the day read, in `loc` (D-191 §8).
- Views: the `internal/dashboard` row and the scenario name `itemDates`; the trap on pathspecs goes into `gotchas.md` ("Writing tests" or a new line under the engine section, the build's choice).

Leaves alone: `runner`'s readers, `View`.

Test (`board_test.go`, the binary on stage 1's fixture, `TZ=UTC` in the command's environment): `T-132 AC-2: the page holds the counts by state, the session spend summed from the run log, the running totals of items filed and done per day and the spend per day, each day's sum equal to the run log's cost_usd that day, as inline svg`: the counts match the fixture's marks; the spend equals the sum of the run log's `cost_usd` (formatted as the page formats it); each `data-usd` equals the fixture's per-day sum (computed in the test from the run log it wrote, by UTC day); `data-filed`/`data-done` on the fixture's two days equal the counts the fixture's dated commits give (an item added on day 1, merged done on day 2, and so on); both charts are `<svg` elements inside the page. A plan-only or nested file (`docs/work-items/T-x/plan.md`) added on a day must not count as a filing: the fixture adds one.

### Stage 3: the open queue, the latest merged items and the latest decisions (AC-3, AC-5)

Changes:
- `internal/state/state.go`: `(*Engine).Queue() ([]State, error)` lists, in order, what `NextReady` would take in turn (D-191 §6): the decision rows `NextReady` takes, then under `MergesSelf` the `shipped` items whose next is an `sf-` step, then the `ready` items, each group in `items.Sort(…, e.Adapter.Order)` order over `pending` and `in-progress` items. `NextReady` returns `Queue()`'s first row or nil, so the two cannot disagree. `development-view.md`'s `internal/state` row names `Queue`.
- `internal/dashboard/board.go`: `Board.Open` (the queue, each row with `View.Items`' estimate for it), `Board.Merged` (the 10 items whose done date is latest, newest first, each with its date and, when the commit that brought it is a `Merge pull request #N` merge, `#N`; from stage 2's `itemDates`, D-191 §5), `Board.Decisions` (the first 10 of `e.OwnerCalls()`; with none, the proposed ones under the same sentence `factory decisions` prints). The constant `listRows = 10` (D-191 §9).
- `internal/dashboard/board.html`: three tables, rows carrying `data-id`, the queue's estimate cells `data-cost` and the due day.

Leaves alone: `factory next`'s output, `factory status`, `factory decisions`.

Tests:
- `internal/state/queue_test.go` (new): `TestQueue` `T-132 AC-3: the queue lists proposed decisions, then under merge self the shipped items, then the ready items in the adapter's order, and NextReady is its first row`: an engine on a fixture with two proposed decisions, a shipped item (with a fake `PRLookup`, as `state` tests do) and three ready items in mixed priorities, checked with and without `merge: self`; after parking the first ready item on the base, `NextReady` names the queue's second.
- `board_test.go`, stage 1's fixture extended with 12 done items merged on distinct dates and 12 decisions judged by the owner judge on distinct dates (each verdict its own dated commit, per the gotcha on `factory decisions`' dates): `T-132 AC-3: the page lists the open queue in factory next's order with status --json's estimates, the 10 latest merged items newest first, and the 10 latest decisions in factory decisions' order`: the queue's first `data-id` equals `factory next`'s stdout, the queue's ids equal the fixture's expected order, and each row's `data-cost` equals `factory --json status --all`'s `estimate.cost_usd` for that id (cost, not due: see the trap); the merged list is the 10 newest of the 12 by merge date; the decisions list equals the first 10 ids of `factory decisions --json`.
- AC-5 is `[tried]`: no test names it; the build leaves it for a person after the merge (`factory evidence` reads it `waiting for a try`).

## Decisions to record

### D-191 — factory board renders one static page from the dashboard's reading, offline, with no route on the dashboard (agent's choice)

**Date**: (the build's day)

**status**: proposed

**Accepted by**: nobody yet. Origin: T-132; the owner asked for the board on 2026-12-09; every point below is the agent's choice.

**Context**: The factory board artifact was made by hand from `make roadmap`, the run log and the decisions, and goes stale when an item moves. `factory dashboard` (D-054 §4, D-064) is a live local server for steering; nothing writes a page a person can keep or send. The dashboard already reads every item with its estimate, the owner judge's calls and the run log (`internal/dashboard/view.go`).

**Decision**:

1. `factory board [--out <file>]` writes one HTML page, to the file or to stdout. Its renderer is in `internal/dashboard` (`Board`, `ReadBoard`, `board.html`), over the same reading as the dashboard (`readView`, split out of `Server.view`), so the two never disagree. The board's own data is a separate `Board` type: `/api/state` and the dashboard's page do not change. The dashboard gets no route and no link to it; one is a later item if wanted.
2. The page is static and self-contained: inline CSS, colours for `prefers-color-scheme` light and dark, charts as inline SVG drawn by the Go template from numbers the renderer computes, no script, no external resource, no refresh.
3. The board reads offline whatever `--offline` says: no pull request or thread lookup, as `make roadmap` reads; `--fetch` still fetches first when given. It does not run the usage command (no account burn), starts no server and writes no run log line. So it runs without credentials, and its states are `make roadmap`'s (a merged item reads `done`, an open pull request's branch reads by its work).
4. An item's **filed** day is the day of the first-parent commit on the base that added its file (`<items_dir>/<ID>.md`, a filing merge's day when filed by pull request); its **done** day is that of the last first-parent commit on the base whose diff adds the line `status: done` to it. Both come from one `git log --first-parent --diff-merges=first-parent` over `:(glob)<items_dir>/*.md`. An item with no such commit is left out of that curve and counted in a note on the page, never guessed.
5. **Latest merged** are the items with the latest done days, newest first, each named with its pull request number when the commit is a `Merge pull request #N` merge. The run log is not read for it: it has no merge events.
6. The **open queue** is what `factory next` would take in turn: proposed decisions (and judged ones under `merge: self`), then under `merge: self` the shipped items awaiting the ship step, then the ready items, in the adapter's order. `state.Engine.Queue` lists it and `NextReady` is its first row. Items in flight are on the squares, not in the queue; `factory run`'s pick, which takes branches first, is not what the queue shows.
7. A square's **mark** is one of: `done`; `parked`; `blocked`; `ready`; `person` (needs-person, or any row whose next is `owner`, a person's call where no owner judge runs); `unready` (its own mark: a revise is owed, and folding it into another would misstate it); `in flight` (every other item state: a branch whose next step is a session or a judge). Decisions are not squares; they are in the decisions list. Try rows are not squares; their item is a `done` square.
8. Days are the reading machine's local days (`time.Local`), for the charts and the spend; a test sets `TZ`. The charts run from the first day with a filing, a done or a session to the day the board is read.
9. Each list holds 10 rows, a constant in the renderer.

**Consequences**: one more command in `factory --help`. The board and the dashboard share one reading, so a fix to one is a fix to both, and `Server.view` is now `readView` plus the server's fetch, burn and `?since=` cut. The page shows estimates as cost and due day; due dates move with the clock, so two boards read a minute apart may differ only there. An item hand-edited to `status: done` on the base counts as merged that day. Publishing the file (the claude.ai artifact) stays a person's or a routine's job (D-019).

**Supersedes**: nothing.

## Verification

- `make test-fast` while working; `go test -count=1 ./internal/dashboard ./internal/state -run 'TestBoard|TestQueue'` for the board's tests; the existing `internal/dashboard` tests (`TestDashboardShowsWhatRuns`, `TestDashboardTimelineAndVerdicts`, `TestDashboardBurnAndQueue`, `TestDashboardWaiting`, `TestDashboardJudged`, `TestDashboardAsk`) prove `readView`'s split changed nothing; `cmd/factory`'s `TestHelpFlags` and `TestHelpSays` prove the new command's usage and sentence.
- `make check` before pushing (lint, every test, build; `tools/process/architecture_test.go` fails if the views stop naming the code).
- Manual, each stage: `make build && bin/factory board --out /tmp/board.html && open /tmp/board.html`, in light and dark (macOS appearance), on this repository: squares by milestone against `make roadmap`; after stage 2 the charts against `bin/factory log` totals; after stage 3 the queue's first row against `bin/factory next`, and the decisions against `bin/factory decisions | head`. `bin/factory board | head -c 200` prints the page's start on stdout.
- Self-containment by hand: `grep -Ei '<script|<link|@import|url\(' /tmp/board.html` prints nothing.
- AC-5 after the merge, by a person: `bin/factory --fetch board --out /tmp/board.html`, opened in a browser in light and dark, against `make roadmap`, with the dashboard not running; recorded as `docs/work-items/T-132/tried/AC-5.md`.

## For the build session

- **The run log has no merge events** (Facts): the item's Notes say "latest merged comes from the run log's merge events"; it comes from the base's log (D-191 §5). Say so in the scenario, not in the item.
- **A git pathspec's `*` matches `/`.** `docs/work-items/*.md` also matches `docs/work-items/T-1/plan.md` and every verdict; use `':(glob)docs/work-items/*.md'` (or filter paths after) so a plan or a verdict never counts as a filing. Worth a line in `gotchas.md`.
- **`git log --first-parent -p` shows no diff for a merge** unless `--diff-merges=first-parent` is given; without it, every item filed or finished by pull request has no date. `--no-renames` keeps a moved file an add.
- **`html/template` and inline SVG:** put coordinates in SVG attributes (`x`, `y`, `width`, `height`, `points`), never in a `style` attribute, which `html/template` sanitises to `ZgotmplZ` for dynamic values; colours go in classes in the inline `<style>`. AC-4's check fails only on a `url(` reaching `http`, `https` or `//`; keep no `url(` in the page at all, so the check never has to judge one.
- **Same page to stdout and to `--out`** (AC-1): print only the day the board was read and the base's tip, never a time of day, and the queue's due as a day, so two runs a second apart render the same bytes. They can still differ across midnight; the test may read the page twice and retry once when the day changed.
- **Estimates differ between two runs only in `Due`** (`runner.Estimates` places from `now`): AC-3's test compares `cost_usd` (and the steps if shown) with `factory --json status --all`, not the due time.
- **Force offline before the engine is built.** `proc.run` builds the engine once with `*offline` (`cli.go:256`); set it for `board` before that line (and before `r.Engine`'s closure is used), not inside the case. `--fetch` is handled earlier and stays as given.
- **Don't call `Server.burn`** from the board: with `FACTORY_BLOCK_USD` or `FACTORY_WEEKLY_USD` set it runs the usage command, which AC-4's test makes leave a marker.
- **Decision rows are in `View.Items`** (`Engine.All` puts them first): filter them out of the squares with `e.IsDecision`.
- **Fixture dates:** `dashboard_test.go`'s `sh` passes no environment; the board's fixture needs a helper that sets `GIT_AUTHOR_DATE` and `GIT_COMMITTER_DATE` per commit, and the binary runs with `TZ=UTC` in its environment so days match the test's arithmetic. The run log's path is `<clone>/.git/factory/runs.jsonl`.
- **Decisions in the fixture:** the owner-judged ones need each verdict in its own dated commit, or `factory decisions` gives them one date and orders ties by id (`docs/gotchas.md`, "factory decisions dates an owner verdict …"). With `judges` including `owner` and a `decisions` directory, a `proposed` decision is a row and becomes the queue's first (D-055), which AC-3's test should expect, or the fixture's decisions are all accepted.
- **The id D-191** was free at planning; run `make next-id P=D` at build and renumber the draft if another branch took it.
- **Every top-level test calls `t.Parallel()` first** (`docs/gotchas.md`, Writing tests); the board's tests change no process-wide state, so they can.

## Read first

- `docs/architecture/process-view.md#the-dashboard`
- `docs/architecture/development-view.md#package-map`
- `docs/architecture/development-view.md#for-the-next-milestones`
- `docs/architecture/scenarios/T-033.md`
- `docs/architecture/scenarios/T-105.md`
- `docs/gotchas.md#writing-tests`
