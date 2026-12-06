# T-091 plan: A row waiting on a person reads as a decision ticket, what the work was doing, the options, the pick and what stays blocked, and one try record can close the same try asked by two items

## Owner questions

None.

## Answers taken

- The four sections are headed sections of the verdict body, not frontmatter (the item's Notes, drafted as decision A below, agent's choice).
- The engine reports the sections and never requires them: a person verdict without them reads as today (D-001, D-005 §1; decision A).
- One record closes others through `also: [<ID>/<AC-n>, ...]`, read at the base only, with a bad entry a note on the record's item's done row (the item's Notes; decision B amends D-087 §2, agent's choice).
- Both parts stay in one item: four stages, each small, fit one build (the item's Notes allowed a split; not needed).
- No question reaches the owner: the change is inside the person's queue of D-054 §2 (`docs/vision.md:42`), touches no budget, nothing outside the repository and no exposure (D-005 §3, D-054 §2).
- AC-5 is `[tried]` (D-085): no stage's test proves it; it waits as a try row after the merge (D-087 §1).

## Facts

The item's own citations were checked; where the line moved, the line here is the one now on the branch.

- The owner judge's person cases are listed at `steps/judge-owner.md:28-35`; the decision's verdict template has only `## Reasons` and `## Read` (`steps/judge-owner.md:72-90`).
- The item case has no template block: it describes the verdict in prose (`steps/judge-owner.md:112-118`, `:173-177`, `:228-230`), so AC-1's "item's verdict template" needs a new fenced block under `## An item`. The branch-decision case (`steps/judge-owner.md:239-256`) says "decide each as for a decision above", so the decision template covers it.
- `Verdict` has no field for the sections (`internal/state/state.go:1118-1137`); `Verdict.Body` holds everything after the frontmatter (`:1136`).
- `Verdict.Findings` reads every `- ` or `* ` line of the whole body (`internal/state/state.go:1221-1234`), so a person verdict's `## Read` lines are already notes today, and `## Options` lines written as `- ` will be too.
- A needs-person row is set in five places, each with the verdict in hand:
  - a base decision: `internal/state/decisions.go:183-187` (`v` there is the verdict string; the `Verdict` is the first return of `judged`, `:152`, discarded at `:182`);
  - a decision on its judge branch: `internal/state/decisions.go:191-196` (same);
  - a decision an item's branch adds: `internal/state/branchdecisions.go:85-92` (`d.Verdict`);
  - an item's owner verdict after a questions or spec `owner`: `internal/state/state.go:2363-2389` (`v`);
  - an item a loop sent to the owner judge, then to a person: `internal/state/rounds.go:219-225` (`cur`).
- `State` carries `Criterion`, `Notes`, `WaitingSince` (`internal/state/state.go:98-158`); `factory status --json` encodes `State`, or `runner.StatusRow`, which embeds it so its fields flatten (`internal/runner/start.go:65-68`, `cmd/factory/internal/cli/cli.go:989-1004`).
- `factory status`'s DETAIL is built at `cmd/factory/internal/cli/cli.go:1023-1047`: `waiting:` first, then `try:`, …, then the notes, joined by `; `.
- The dashboard's `Queued` is at `internal/dashboard/view.go:91-106`; the queue is filled from `e.All(true)` at `:156-172`, a person entry's `Reasons` from the dashboard's own `parseVerdict` (`:281-299`, `section` at `:301-310`). The page's queue row is `internal/dashboard/page.html:34-38`.
- A try record is `TriedRecord` (`internal/state/tried.go:17-24`), read by `Engine.Tried(id, ac)` at its own path only (`:33-49`); `tryRows` asks it once per marked criterion of each item done on the base (`:53-86`).
- `Engine.Tried` has two other callers that would disagree with a row closed by `also`: `factory evidence`'s `triedResult` (`internal/tools/evidence.go:273-285`, "waiting for a try") and the dashboard's accept/reject guard (`internal/dashboard/steer.go:359`, which would let a person accept a criterion already closed).
- `Engine.All` builds rows with `Of` and appends `tryRows` (`internal/state/state.go:1927-1951`); a done row is listed only under `--all` (`:1944`).
- `items.TriedRe` is `^\s*(AC-\d+)\s+\[tried\]` (`internal/items/items.go:68`); `Item.Tried()` lists the marked ids (`:71-79`).
- Existing tests to model on: `cmd/factory/statustest/waiting_test.go` (`waitRepo`, a needs-person item T-3 from a spec `owner` and an owner `person`; `lineOf`; `factory(t, dir, ...)`), `cmd/factory/mergetest/tried_test.go` `TestTryQueue` (`tryRepo`, `tryRecord`), `internal/dashboard/waiting_test.go` `TestDashboardWaiting`, `steps/buildstop_test.go` (`stepTexts`, `requireIn`).
- The views that name these: `docs/architecture/logical-view.md:119-120` (`needs-person`, `try`), `:233-236` (decision rows), `docs/architecture/process-view.md:69` (`Engine.Tried`, `Engine.tryRows`), `docs/architecture/development-view.md:62` (dashboard), `:196` (marked criteria tests).

Invariants kept (logical view, "For the next milestones"): a verdict enters only as a file the engine reads; no new state (the four fields are details on `needs-person`, the `also` closure removes rows, never adds a state). Extension points used: "A verdict" (read through `Engine.Verdict`/`DecisionVerdict`, a new reader of its body) and "A step" (`steps/judge-owner.md`).

## Stages

### Stage 1: the owner judge writes the four sections (AC-1)

- `steps/judge-owner.md`: after the five cases (`:28-42`), a paragraph: a `person` verdict, a decision's or an item's, carries beside `## Reasons` four sections, `## Doing` (what the work was doing when it stopped, one or two lines), `## Options` (one `- ` line each), `## Recommendation` (the option you would pick and why, the pick on its first line) and `## Blocked` (what stays blocked until a person answers, on its first line). Put the four headings in the decision's template (`:72-90`, marked "person only"), and add a fenced template block for the item's `owner.md` under `## An item` with the same four, which the two later item sub-cases point to ("as above"). Add a `judgment:` bullet: a person verdict carries the four sections, the pick and the block each on its first line.
- `make skills` (or `go test ./steps -update`) regenerates `skills/sf-judge-owner/SKILL.md`.
- Test: `steps/ownerask_test.go` `TestOwnerPersonAsk`, `t.Run("T-091 AC-1: …")`: renders `sf-judge-owner` as `buildTexts` does with `stepTexts`, and also reads `skills/sf-judge-owner/SKILL.md`; splits each text at `\n## An item\n` and finds `## Doing`, `## Options`, `## Recommendation`, `## Blocked` and `## Reasons` inside a fenced block in each half. It reaches the system through the step renderer and the generated skill file.
- Leaves alone: the questions and spec judges, the five cases themselves.

### Stage 2: the needs-person row carries the four (AC-2)

- `internal/state/ask.go` (new): `type Ask struct { Doing string json:"doing,omitempty"; Options []string json:"options,omitempty"; Recommendation string json:"recommendation,omitempty"; Blocked string json:"blocked,omitempty" }`; `func (v Verdict) Ask() Ask` reads the four by heading (`\n## <Name>\n` up to the next `\n## `), trims each; `Options` is each non-blank line with a leading `- `, `* ` or `N. ` removed; `func (a Ask) First(s string) string`, or a helper `firstLine`, gives the first non-blank line with the same marker removed. `func (s *State) asked(v Verdict)` sets the embedded `Ask`.
- `internal/state/state.go`: embed `Ask` in `State` (anonymous field, so `--json` flattens `doing`, `options`, `recommendation`, `blocked` onto the row, and `runner.StatusRow` inherits them). Call `s.asked(...)` at the five needs-person sites listed in Facts; in `decisionOf` keep the `Verdict` `judged` returns instead of discarding it.
- `cmd/factory/internal/cli/cli.go`: after `try:` (`:1027-1029`), `pick: <first line of Recommendation>` and `blocks: <first line of Blocked>`, each only when non-empty.
- Test: `cmd/factory/statustest/ask_test.go` `TestPersonAsk`, `t.Run("T-091 AC-2: …")`, on a fixture repository (adapter `forge: none`, `judges: [spec, owner]`, a `docs/decisions` directory with `D-1.md` proposed and `judgments/D-1.md` `verdict: person` with its blob as `sha` and the four sections; an item T-3 as in `waitRepo` whose `owner.md` is `person` with the four; an item T-4 whose `owner.md` is `person` without them), runs the built binary: `factory status` has `pick: …` and `blocks: …` on D-1's and T-3's rows and neither on T-4's; `factory status --json` has `doing`, `options` (a list of the right length), `recommendation`, `blocked` on D-1's and T-3's rows and none of the four keys on T-4's. A unit test `internal/state/ask_test.go` `TestVerdictAsk` covers the parsing (markers, missing sections, a section at the end of the body).
- Docs in the same commit: `docs/architecture/logical-view.md:119` and `:233` (the row carries the four, read from the verdict, routing nothing), the new scenario `docs/architecture/scenarios/T-091.md` (path for AC-2, AC-3 and later AC-4), decision A.
- Leaves alone: routing (nothing reads the fields back), `needs-owner` rows, the notes the findings already add.

### Stage 3: the dashboard's queue shows them (AC-3)

- `internal/dashboard/view.go`: `Queued` embeds `state.Ask` (or carries the four with the same json names); the person entry copies `st.Ask` (`:165`). No second parser: the engine's reading is the one source.
- `internal/dashboard/page.html`: in the person row's cell (`:38`), under the reasons, `Doing`, the options as a list, `Pick` and `Blocks`, each only when present.
- Test: `internal/dashboard/ask_test.go` `TestDashboardAsk`, `t.Run("T-091 AC-3: …")`: a fixture as stage 2's (built with the dashboard tests' own helpers, see `waiting_test.go`), `GET /api/state` gives the person entries of `queue` the four fields, an entry from a verdict without them none, and `GET /` holds each section's text under that row. It reaches the system through the dashboard's HTTP handler.
- Docs: `docs/architecture/process-view.md` dashboard paragraph (`:181`) and the scenario's step for the dashboard.
- Leaves alone: the verdicts table, the try entries.

### Stage 4: one record closes the same try on another item (AC-4)

- `internal/state/tried.go`: `TriedRecord` gains `Also []string yaml:"also"`. A new `Engine.tryIndex()` (built once per engine, a field set lazily) walks every marked criterion of each item done on the base, reads its own record with `Tried`, and returns: for each `<ID>/<AC-n>` the record that closes it (its own first; else the first, in id then criterion order, of the closing records whose `also` names it), and for each record's item the notes for bad `also` entries. An entry is good when it matches `^(\S+)/(AC-\d+)$`, its item is done on the base, the criterion is marked `[tried]` there, it is not the record's own criterion, and that criterion has no closing record of its own; anything else is a note `<record path> also names <entry>, which is not an open [tried] criterion, so it closes nothing there`. A record that closes nothing itself (bad parse or verdict) closes no `also` either. A new `Engine.TriedFor(id, ac) (TriedRecord, path string, ok bool)` answers from the index.
- `tryRows` skips a criterion `TriedFor` closes; `Engine.All` appends the index's notes for an id to that id's `done` row (only listed under `--all`, so `--json` carries them in that row's `notes`).
- `internal/tools/evidence.go:274` and `internal/dashboard/steer.go:359` call `TriedFor`, so `factory evidence` of T-2 reads `accepted by a person` and the dashboard refuses a second accept of a criterion `also` closed (agent's choice, decision B).
- Test: `cmd/factory/mergetest/tried_test.go` `TestTryAlso`, `t.Run("T-091 AC-4: …")`: a fixture whose base holds T-1 (AC-2 `[tried]`) and T-2 (AC-3 `[tried]`), both done; with `T-1/tried/AC-2.md` `verdict: accepted` and `also: [T-2/AC-3]`, `factory status --all` prints no `try` row for either; without the `also` line T-2's row is printed; with `also: [T-2/AC-1]` (not marked) T-2 AC-3's row is printed and T-1's `done` row's detail and its `--json` `notes` hold the note naming `docs/work-items/T-1/tried/AC-2.md` and `T-2/AC-1`. A unit test `internal/state/tried_test.go` `TestTryAlso` covers the index (self, unknown item, not done, already closed, a bad record's `also`).
- Docs: decision B (amends D-087 §2), `docs/architecture/process-view.md:69` (`Engine.tryIndex`), `docs/architecture/logical-view.md:120` (the try row), `docs/architecture/development-view.md:196`, the scenario's AC-4 step, and `steps/` or the dashboard nothing (the dashboard writes no `also`).
- Leaves alone: writing `also` from the dashboard (a person edits the record), the shared T-085/T-086 try (the item's last Notes line).

AC-5 is in no stage: it is `[tried]`, a try row once T-091 merges.

## Decisions to record

Take the ids with `make next-id P=D` in the build.

**A — A person verdict carries Doing, Options, Recommendation and Blocked as headed sections; the engine reports them on the needs-person row and never requires them** (agent's choice)

- Context: a needs-person row says which D-054 §2 case holds and nothing of what to answer (`steps/judge-owner.md:28-35`); the questions judge and the item step already ask a recommendation of every owner question. T-091.
- Decision: 1. The owner judge's `person` verdict, a decision's or an item's, writes `## Doing`, `## Options` (one `- ` line each), `## Recommendation` (the pick on its first line) and `## Blocked` (its first line the main thing blocked) beside `## Reasons`. 2. The engine reads them from the current person verdict it already read (`Verdict.Ask`) onto the row: `factory status` prints `pick:` and `blocks:` (the first lines), `--json` and the dashboard carry all four. 3. A missing section is absent from the row; the engine never fails, routes or refuses on it (D-001); the step's rule and its test are the only requirement. Rejected: frontmatter fields (options are a list and prose fits a section); one free `## Ask` section (the pick and the block could not be laid out).
- Consequences: verdicts already on the base read as before. The options' `- ` lines are also findings, so they appear among the row's notes.

**B — A try record may close the same try of other items with `also: [<ID>/<AC-n>, ...]`** (agent's choice; amends D-087 §2)

- Context: T-085 AC-2 and T-086 AC-3 ask one try; a record closes one criterion of one item (D-087 §2), so one try is written up twice. T-091.
- Decision: 1. A record `<items_dir>/<ID>/tried/<AC-n>.md` may carry `also`, a list of `<ID>/<AC-n>`. Read at the base only, like the record. 2. When the record closes its own criterion (it parses, verdict accepted or rejected), it closes each entry that names a `[tried]` criterion of an item done on the base with no record of its own, with the same verdict. 3. Any other entry closes nothing and is a note on the record's item's `done` row. 4. `factory evidence` and the dashboard read a criterion closed by `also` as closed by that record. Rejected: a criterion pointing at another (it changes a done item's criteria after the merge); a record outside any item (D-087 placed records under the item whose try was done); copying the record.
- Consequences: a rejection with `also` closes the others as rejected under its one bug. The dashboard still writes records without `also`; a person adds it by hand.
- Supersedes: D-087 §2 in part (a record closes one criterion), the rest of D-087 stands.

## Verification

- `make test-fast` while working; `go test ./steps -run TestOwnerPersonAsk`, `go test ./internal/state -run 'TestVerdictAsk|TestTryAlso'`, `go test ./internal/dashboard -run TestDashboardAsk`, `go test ./cmd/factory/statustest -run TestPersonAsk`, `go test ./cmd/factory/mergetest -run TestTryAlso`.
- `make skills` leaves no diff after stage 1; `make check` green before pushing (it fails on skill drift and on a view that stops naming the code).
- Manual, after stage 2: `make build && bin/factory status --all` on this repository: rows read as before (no current person verdict carries the sections yet).
- Manual, after stage 3: `bin/factory dashboard --port 0`, open the page, the queue renders with no person row broken.
- AC-5 after the merge, by a person: the next `needs-person` row the owner judge writes, in `factory status --all` and the dashboard.

## For the build session

- **`Findings()` reads every `- ` line of the body.** A person verdict's `## Options` and `## Read` lines all become notes on the row (`internal/state/state.go:1221`); that is today's behaviour for `## Read` and is left alone. Don't filter it in this item; write it into `gotchas.md` next to the existing line on verdict bullets.
- **`decisionOf`'s `judged` returns the `Verdict` and the caller discards it** (`internal/state/decisions.go:182`, `:191`): keep it to call `s.asked`.
- **An embedded struct's fields flatten in JSON only when the embedded field has no json tag.** `State` and `runner.StatusRow` already rely on it.
- **The dashboard has its own `parseVerdict`/`section`** (`internal/dashboard/view.go:281-310`). Copy the four from `state.State`, not by parsing again, so status and dashboard cannot disagree.
- **A done row is listed only under `--all`**, so AC-4's note is not seen in plain `factory status`; that is what AC-4 asks.
- **`Engine.Tried` stays** (one record at its own path) for the dashboard's "replace a record that closes nothing" rule (`steer.go:356-361` comment); the guard's "already closed" check moves to `TriedFor`.
- **A statustest fixture with a decisions directory and `judges` unset lists the decision as a row** (gotchas, "A decision is a row only where…"): set `judges: [spec, owner]` as `waitRepo` does.
- **`cmd/factory`'s command-test packages take about a minute each** (D-105): run them by `-run` while working.
- Add a gotcha: a `person` verdict's `## Recommendation` and `## Blocked` are shown by their first line only, so the step puts the pick and the main block first.

## Read first

- `docs/architecture/logical-view.md#for-the-next-milestones`
- `docs/architecture/scenarios/T-089.md`
- `docs/architecture/scenarios/T-037.md`
- `docs/architecture/process-view.md`
- `docs/decisions/D-087.md`
- `docs/decisions/D-054.md`
- `docs/gotchas.md#the-engine-reads-git-not-your-checkout`
- `docs/gotchas.md#planning`
