# T-092 plan: The owner reads the decisions the owner judge made in their place since a date they give, one line each, newest first, from a command and from the dashboard

## Owner questions

None.

## Answers taken

- The owner decides afterwards, by superseding; the owner judge decides in their place (D-005 §4, D-054 §1). This item only lists what was decided. It adds no check, gate or route (D-001).
- The dashboard stays stateless, so "since my last look" is a date the owner gives (D-064 §1). Neither the command nor the page stores one.
- Where the owner verdicts are read from: every `judge: owner` file on the base, and on the branches the engine reads. A file on both is listed once, from the branch (D-064 §5, `internal/dashboard/view.go:234-283`).
- New code goes where the architecture views say it goes: a new CLI command is a case in `cli.run` (development view, "Extension points"); reading git stays in `internal/state` (development view, package map). Every call the item left open is listed under "Decisions to record" as the agent's choice. Nothing here falls under D-005 §3 or D-054 §2: no scope change, nothing irreversible, nothing outside the repository, no privacy exposure. So no question goes to the owner.

## Facts

- The dashboard's `Verdict` holds `ID`, `Verdict`, `Reasons`, `Read`, `Path` and `Ref`. It has no title and no date (`internal/dashboard/view.go:59-67`).
- `verdicts(e, list)` (`internal/dashboard/view.go:234-283`) lists files in this order:
  1. each row's branch (a decision row reads `<decisions>/judgments/<ID>.md`, an item row reads `<items_dir>/<ID>/judgments/owner.md`, lines 251-260);
  2. the base's `<decisions>/judgments` (line 262);
  3. the base's items directory (line 263).
  A path already seen is skipped (lines 266-268), so a branch's file wins. Nothing sorts the list.
- `parseVerdict` (`internal/dashboard/view.go:286-303`) keeps only `judge: owner` files and reads the `Reasons` and `Read` sections with `section` (line 305).
- The view builds the list once (`v.Verdicts = verdicts(e, list)`, `internal/dashboard/view.go:158`). The person queue then reads that same list to swap a `person` row's reasons for its verdict's reasons (lines 170-174). **If `?since=` filtered `v.Verdicts` before the queue read it, a person decision judged before the date would lose its reasons in the queue.**
- Both handlers call `s.view(r.Context())`, which takes no request parameters (`internal/dashboard/dashboard.go:51-52` and `:63`). The page draws the verdicts as one table: judged, verdict, reasons, read (`internal/dashboard/page.html:40-42`).
- `TestDashboardTimelineAndVerdicts` checks `v.Verdicts` by id. It looks at D-1's and D-2's verdict, reasons and read files and expects exactly 2 entries (`internal/dashboard/dashboard_test.go:319-326`). It does not check order. Its fixture writes both verdicts in one commit, `init` (`internal/dashboard/dashboard_test.go:87-93`).
- `internal/state` already has most of the reader:
  - `Engine.Decisions` is the base's decisions with their titles (`internal/state/state.go:216`, filled by `loadDecisions` at `internal/state/decisions.go:80-83` using `decisionTitleRe`, `:28`, which takes the text after `# D-NNN —`);
  - `Engine.judgeBranch` (`internal/state/decisions.go:90`), `Engine.DecisionVerdict` (`:109`, which does not check `judge:`), `Engine.Show` (`internal/state/state.go:883`), `Engine.Ref` (`:867`);
  - `Engine.lastWrite` (`internal/state/waiting.go:18`): `git log -1 --format=%cI <ref> -- <path>`, one process per path, the moment T-089 dates a row from.
- Measured on this repository's `origin/main` on 2026-12-06:
  - There are 126 owner verdicts under `docs/decisions/judgments`: 122 `accept`, 4 `supersede`, 0 `person`.
  - D-064 (3 commits), D-071 (2) and D-159 (2) were written more than once, minutes apart.
  - One `git log -1` per file took 2.5 s for the 126 files.
  - One `git log --format=@%cI --name-only origin/main -- docs/decisions/judgments/`, keeping the first date seen per path, took 0.14 s and gave the same date for all 126 files.
- The verdict file has no date of its own: `docs/decisions/judgments/D-160.md:1-9` holds judge, verdict, sha, step_hash, release, model and effort. Its last write is `523a163`, dated 2026-12-02T11:02:37+01:00.
- `steps/judge-owner.md:89` allows exactly `verdict: accept | supersede | person`.
- The CLI:
  - `Commands` (`cmd/factory/internal/cli/cli.go:98`) and `Usages` (`:560-580`) list every command.
  - `help_test.go` fails when a command in `Commands` has no usage line (`cmd/factory/help_test.go:140-146`), and it runs `-h`, `-help` and `--help` on every command (`:93-100`).
  - `journeys` reads its own `--json` and also honours the global one (`*asJSON || *j`, `cmd/factory/internal/cli/cli.go:216-226`).
  - The engine is built at `:228`, after the adapter.
  - A bad date for `study --analyze` returns `fmt.Errorf("--analyze takes a date YYYY-MM-DD\n%s", Usages["study"])` (`:320`): exit 1, with the usage on stderr.
- `cmd/factory/statustest/waiting_test.go` builds dated fixture repositories by setting `GIT_COMMITTER_DATE`/`GIT_AUTHOR_DATE` per git call and runs `factory(t, dir, "status")` in-process. `internal/dashboard/waiting_test.go:13-23` has `dated(t, dir, when, args...)` for the dashboard's fixture.
- Development view:
  - The package map lists each package's exported names (`docs/architecture/development-view.md:49` cli, `:58` state, `:62` dashboard).
  - The commands table has one row per command (`:121-156`, dashboard at `:153`).
  - The extension point for "A CLI command" is a case in `cli.run` that prints on `p.stdout`, with read-only commands kept free of side effects (`:241-253`).
- The logical view's "Owner verdict" paragraph describes the verdict file (`docs/architecture/logical-view.md:227`). The process view's dashboard section is `docs/architecture/process-view.md:179`.

## Stages

### Stage 1: the shared reader and `factory decisions` (AC-1, AC-2, AC-3)

**Adds `internal/state/judged.go`**, the one reader the command and the dashboard share. It sits in `state` because that package already reads the decisions, their titles, the judge branches and git dates, and `cmd/factory` must not import `dashboard`. It holds:

- `type OwnerCall struct { ID, Title, Verdict, Date string; When *time.Time; Path, Ref string; Body string }`.
  - JSON tags `id`, `title`, `verdict`, `date`. `When`, `Path`, `Ref` and `Body` are left out of the command's JSON, or the command marshals its own four-field struct.
- `func (e *Engine) OwnerCalls() []OwnerCall`. It finds the files like this:
  1. For each id in `e.Decisions`, read `<decisions>/judgments/<ID>.md` on `e.judgeBranch(id)` when that branch is set.
  2. Then read every `D-*.md` under the base's `<decisions>/judgments/`, listed with `ls-tree -r --name-only`.
  3. A path seen on a branch is skipped on the base.
  4. Keep only files whose front matter reads `judge: owner`. The verdict is the file's value, trimmed and not lowercased, so the line shows it as the file holds it.
- **Title.** The `# D-NNN — …` heading of the decision file at the same ref (`decisionTitleRe`), else `e.Decisions[id].Title`, else "".
- **Date and When.** One `git log --format=@%cI --name-only <base> -- <decisions>/judgments/`, keeping the first date seen for each path. Take `lastWrite(ref, path)` for a file read from a judge branch. Fallback: the decision's `**Accepted by**: owner judge, YYYY-MM-DD` at that ref. When none of these gives a date, `Date` is "" and the line is still listed.
  - `Date` is `When.Format("2006-01-02")` in the commit's own offset (no `.Local()`, no `.UTC()`).
- **Order.** Newest first by `When`. Undated lines go last. A tie sorts by id, the higher number first.
- `func OwnerCallsSince(list []OwnerCall, since string) []OwnerCall`. It keeps the lines whose `Date > since`, compared as strings, and keeps undated lines too (decision B).
- `func ParseSince(s string) error`: `time.Parse("2006-01-02", s)`. Both callers check the date with it.

**Changes `cmd/factory/internal/cli/cli.go`:**

- adds `"decisions"` to `Commands`;
- adds `Usages["decisions"] = "usage: factory decisions [--since YYYY-MM-DD] [--json]"`, and the command to `Usages["factory"]` and to the package comment;
- adds a `case "decisions":` after the engine is built. It parses its own `--since` and `--json` (and honours the global `--json`), and refuses extra arguments with the usage.
  - A bad `--since` returns `fmt.Errorf("--since takes a date YYYY-MM-DD\n%s", Usages["decisions"])`: exit 1, with the usage on stderr.
  - Text output is one line per call, through `tabwriter`: `<id>  <date or ->  <verdict>  <title>`.
  - `--json` prints an array of `{id, title, verdict, date}` objects, `[]` when there are none.
  - With no `decisions` directory, the command prints nothing and exits 0.

**Tests.** `cmd/factory/statustest/decisions_test.go` reaches the system as the owner does: it runs the `factory decisions` command in-process (`factory(t, dir, …)`) on a cloned fixture with a bare origin.

- The base holds D-1, D-2 and D-3, each with its `# D-n — <title>` heading. Each owner verdict (`accept`, `supersede`, `person`) is committed on its own day (`GIT_COMMITTER_DATE` 2026-11-10, 2026-11-19, 2026-11-25), pushed. D-4 is accepted by the owner with no verdict and must not show.
- `T-092 AC-1`: three lines, D-3 then D-2 then D-1, each with its id, title, verdict and date.
- `T-092 AC-2`:
  - `--since 2026-11-20` lists only D-3;
  - `--since 2026-11-30` prints nothing and exits 0;
  - `--since 20-11-2026` and `--since yesterday` exit non-zero with the usage line on stderr.
- `T-092 AC-3`: `--json` decodes to three objects with exactly `id`, `title`, `verdict`, `date`, in the same order.

A unit test in `internal/state/judged_test.go` covers the branch-over-base rule, the `Accepted by` fallback and same-day ties. It names no AC.

**Docs, same commit:**

- development view: package map (`cli`: `Commands` row unchanged, `state`: `OwnerCall`, `Engine.OwnerCalls`, `OwnerCallsSince`, `ParseSince`) and a commands table row for `factory decisions [--since YYYY-MM-DD] [--json]`;
- logical view: one sentence in the "Owner verdict" paragraph saying `Engine.OwnerCalls` lists them dated by their last write;
- a new scenario, `docs/architecture/scenarios/T-092.md`, quoting the test;
- `CLAUDE.md`'s Commands line gains `bin/factory decisions [--since YYYY-MM-DD]`;
- decisions A to D, written as files.

**Leaves alone.** The dashboard (`internal/dashboard` is untouched in this stage); the owner judge, its step and its verdict format; every route.

### Stage 2: the dashboard lists them dated, titled, newest first, with `?since=` (AC-4)

**Changes `internal/dashboard/view.go`:**

- `Verdict` gains `Title string \`json:"title,omitempty"\`` and `Date string \`json:"date,omitempty"\``.
- `verdicts` builds the decision part from `e.OwnerCalls()`. Reasons and Read are parsed from `OwnerCall.Body` with the existing `section`. It keeps its own item part exactly as today: each item row's branch `owner.md`, then the base's items directory, seen-skip by path. It returns the decisions first, newest first, then the items in today's order.
- `view(ctx)` becomes `view(ctx, since string)`. The person queue keeps reading the **unfiltered** list (see Facts). After the queue is built, `v.Verdicts` is cut to the decision calls `OwnerCallsSince` keeps, followed by every item verdict, which `?since=` does not filter.

**Changes `internal/dashboard/dashboard.go`.** Both `GET /api/state` and `GET /` read `r.URL.Query().Get("since")`. When it is set and fails `state.ParseSince`, the response is a 400 with `since takes a date YYYY-MM-DD` (decision D).

**Changes `internal/dashboard/page.html`.** "The owner judge's verdicts" becomes two tables:

- decisions, with columns date, decision, title, verdict, reasons, read; when `since` is set, a line "judged after <date>" (the `View` gains `Since string \`json:"since,omitempty"\``);
- the items' owner verdicts below it, with today's columns: judged, verdict, reasons, read.

The meta refresh keeps the query, since the page refreshes its own URL.

**Tests.** `internal/dashboard/judged_test.go` drives `Server.Handler()` over HTTP with `httptest`, as `waiting_test.go` does, on `dashRepo` plus these dated commits:

- D-1's verdict rewritten on 2026-11-10;
- D-2's on 2026-11-25;
- a third decision D-3 with a `supersede` verdict on 2026-11-19;
- T-1's `judgments/owner.md` (an item verdict) committed in between.

`T-092 AC-4` checks:

- `/api/state` lists D-2, D-3, D-1 in that order, each with its title and date, then T-1's verdict with no title or date;
- `/api/state?since=2026-11-18` lists D-2 and D-3, then T-1's verdict;
- D-1's person row in the queue still carries its verdict's reasons under `?since=`;
- the page `/` and `/?since=2026-11-18` show the titles and dates in the same order, with the item table after the decision table;
- `?since=bad` is a 400.

`TestDashboardTimelineAndVerdicts` keeps passing: it checks by id and count.

**Docs, same commit:**

- development view: `internal/dashboard`'s row now reads its decision verdicts through `state.Engine.OwnerCalls`;
- process view, "The dashboard": `?since=` on `/` and `/api/state`;
- the scenario `T-092.md` gains the dashboard test.

**Leaves alone.** The steering routes, the guard, the item verdicts' reading and order, and the queue's order.

## Decisions to record

Ids come from `make next-id P=D` in the build. Stage 1 writes A to C; stage 2 writes D. All are `proposed`.

**A. An owner verdict is dated by the last commit that wrote its file on the ref it was read from (agent's choice)**

- Context: the verdict file holds no date (`docs/decisions/judgments/D-160.md:1-9`). The item's note said "the commit that added the verdict file". On the base, D-064, D-071 and D-159 were written two or three times, minutes apart. A re-judge at a new sha is a later judgment, and its date is the one the owner needs.
- Decision:
  1. The date judged is the committer date of the last commit that wrote `<decisions>/judgments/<ID>.md` on the ref the verdict was read from. On the base, one `git log --name-only` over the judgments directory gives every file's date in one process; it gives the same dates as one `git log -1` per file, 0.14 s against 2.5 s for 126 files. On a judge branch, `Engine.lastWrite` gives it.
  2. With no commit found, the date is the decision's `**Accepted by**: owner judge, YYYY-MM-DD`. Otherwise the line has an empty date, sorts last, and is never dropped.
  3. The date prints as YYYY-MM-DD in the commit's own offset, with no time zone conversion.
- Consequences:
  - A squash merge of a judge branch dates the verdict at the merge.
  - A history rewrite moves the dates.
  - Nothing routes on the date.
- Supersedes: nothing. It refines the item's draft "added" to "last written".

**B. `--since` and `?since=` take a YYYY-MM-DD date and keep the calls judged strictly after it (agent's choice)**

- Decision:
  1. "After 2026-11-20" lists 2026-11-21 onward, so the owner passes the day of their last look.
  2. The comparison is on the printed date, so a time zone never moves a call across the line.
  3. An undated call is always kept.
  4. A value that is not a date is refused: the command exits 1 with its usage, and the dashboard answers 400.
- Consequences: the owner's last look is theirs to carry. Nothing is stored (D-064).

**C. `factory decisions` is a read-only command over one shared reader, `state.Engine.OwnerCalls` (agent's choice)**

- Decision:
  1. It lists every decision with a `judge: owner` verdict: `accept`, `supersede` and `person`, the verdict printed as the file holds it.
  2. It reads the base and each base decision's `docs/D-NNN-judge` branch, and lists a file on both once, from the branch, as the dashboard does.
  3. The text line is `<id>  <date>  <verdict>  <title>`, newest first, ties by the higher id. `--json` gives `id`, `title`, `verdict` and `date`.
  4. With no decisions directory, it prints nothing and exits 0.
  5. The reader lives in `internal/state`, which already reads the decisions, their titles, the judge branches and git dates, so `cmd/factory` does not import `internal/dashboard`.
- Consequences:
  - A decision an item's branch adds (D-071 §3) is not listed until it merges, as on the dashboard today.
  - Decisions the owner accepted themselves have no verdict and are not listed.
- Supersedes: nothing.

**D. The dashboard lists the decisions' verdicts first, dated, titled, newest first and filtered by `?since=`; the item verdicts follow, unchanged (agent's choice)**

- Decision:
  1. `/` and `/api/state` take `?since=YYYY-MM-DD`, filtering the decision verdicts as B says. A bad value is 400.
  2. The item owner verdicts stay below, in today's order, unfiltered, with no title or date.
  3. The person queue reads the unfiltered list, so a person decision judged before the date keeps its reasons there.
  4. The `View` carries `since`. The page refresh keeps it.
- Consequences: one reader for decisions (C), so the page and the command cannot disagree.
- Supersedes: nothing.

## Verification

- Stage 1:
  - `go test -count=1 -run 'TestOwnerCalls' ./internal/state`;
  - `go test -count=1 -run 'TestDecisions' ./cmd/factory/statustest`;
  - `go test -count=1 ./cmd/factory` (help test: a usage for `decisions`, `-h` prints it and exits 0).
- Stage 2:
  - `go test -count=1 ./internal/dashboard`.
- Both stages: `make check` before pushing (the architecture test fails if a view does not name the new exported names or the scenario quotes a test that does not exist).
- Manual check, stage 1:
  1. Run `make build && bin/factory --offline decisions --since 2026-11-30` here. It should print the calls judged in December, newest first, D-160 among them dated 2026-12-02.
  2. Run `bin/factory --offline decisions | wc -l`. It should print 126 or more.
  3. Run `bin/factory decisions --since nope; echo $?`. It should print the usage and `1`.
- Manual check, stage 2: run `bin/factory dashboard --port 0`, then open `/?since=2026-11-30` and `/api/state?since=2026-11-30`. The decision table is newest first with dates and titles, and the item verdicts follow.

## For the build session

- **Filter after the queue.** `view` reads `v.Verdicts` to fill a person row's reasons (`internal/dashboard/view.go:170-174`). Apply `?since=` only after the queue is built, or a person decision judged before the date shows the engine's notes instead of its verdict's reasons.
- **Don't date with one `git log` per file on the base.** For 126 verdicts that is 2.5 s on every dashboard request (every 30 s) and every command. Use one `git log --format=@%cI --name-only <base> -- <dir>/judgments/` and take the first date per path; checked equal to per-file `lastWrite` for all 126 files on 2026-12-06. Merge commits print no names without `-m`, so the first entry per path is the last non-merge commit that wrote it.
- **Keep the commit's offset.** `%cI` parsed with `time.RFC3339` keeps its offset. Calling `.Local()` or `.UTC()` before `Format("2006-01-02")` moves a late-evening verdict to the next day, and a test dated near midnight would flake by machine.
- **Read the verdict as the file holds it.** `state.DecisionVerdict` does not check `judge:`, and `State.judged` lowercases the verdict. The reader checks `judge: owner` itself, as `dashboard.parseVerdict` does, and prints the verdict trimmed but not lowercased.
- **Fixture dates.** A fixture that commits all its verdicts in one `init` commit, as `dashRepo` does, gives them one date. Rewrite each verdict in its own dated commit (`dated(...)` in `internal/dashboard/waiting_test.go`). Use fixed past dates (2026-11-10, etc.) for `--since` and give every git call the date, as `statustest/waiting_test.go`'s `run` does.
- **The decision's title needs a heading.** `decisionTitleRe` wants `# D-n — <title>` (an em dash or hyphens). `dashDecision` (`internal/dashboard/dashboard_test.go:70`) has one, `# D-1 — a call`, and D-2 copies it with `D-1` replaced, so both are titled "a call". Give D-3 a different title, or AC-4's test cannot tell the titles apart.
- **Every command needs a usage.** Adding `"decisions"` to `Commands` without `Usages["decisions"]` fails `cmd/factory/help_test.go:140-146`, and `-h` must print the usage without building an engine. That is already handled before dispatch (`cli.go:121-129`), as long as the usage exists.
- **The architecture test reads the package map's names column.** Each new exported name (`OwnerCall`, `Engine.OwnerCalls`, `OwnerCallsSince`, `ParseSince`) goes there in the same commit, or `make check` fails.
- **Moved to gotchas.md by the build.** The line on undated verdicts sorting last, and on squash merges dating at the merge, belongs under "The engine reads git, not your checkout" once built.

## Read first

- `docs/architecture/development-view.md#package-map`
- `docs/architecture/development-view.md#commands-and-the-code-behind-them`
- `docs/architecture/development-view.md#extension-points`
- `docs/architecture/logical-view.md#decisions`
- `docs/architecture/process-view.md#the-dashboard`
- `docs/architecture/scenarios/T-089.md`
- `docs/architecture/scenarios.md#adding-or-changing-a-scenario`
- `docs/gotchas.md#the-engine-reads-git-not-your-checkout`
