# T-133 plan: factory board reads for a product manager - each milestone by name with what is ready, in progress, coming and blocked, every item by its title

## Owner questions

None.

## Answers taken

- **What the board reads stays D-191 §3's**: offline, the base and the run log, the same `readView` as the dashboard; the command line is unchanged (item's Scope, "Not changed").
- **Milestone names come from the adapter, not from a repository's prose** (item's Notes, draft decision, agent's choice): written as D-203 §1 below. Every call below is the agent's choice; none changes scope, safety or privacy, so none is D-005's owner case. The plan adds no owner question.
- **Every board-page call of D-191 that T-133 does not name stays**: §2 (static, self-contained, no script), §4 (filed and done days), §5 (latest merged), §6 (the queue), §8 (local days), §9 (10 rows a list). T-133 supersedes §7 (the squares' marks as what the main view shows) and the parts of §1–§2 about what the page shows; D-203 says so.
- **The verified and shipped states read offline as by their work** (D-191 §3; the spec judge's AC-2 finding): no item reads shipped, commented or conflicted on the board, so AC-2's fixture holds none; the words table still lists them, so no state is left without words.
- **The views and the adapter's field are updated in the build's commit** (D-008), and `.claude/factory.yml` is one of this repository's `checks:`, so the decision that adds the field names that path (D-117, gotchas "checks: is read from the base").

## Facts

- The board's milestone heading is the item's `milestone` field as written: `internal/dashboard/board.html:52-53` (`data-milestone="{{.Milestone}}"`, `<h3>{{.Milestone}}</h3>`), from `Group{Milestone: ms}` at `internal/dashboard/board.go:214`; an item with none is grouped as `"no milestone"` (`board.go:180-182`).
- Groups are ordered by `items.MilestoneRank` then by name (`board.go:196-202`); `MilestoneRank` ranks `M<n>` by number, then `Later`, then everything else equal (`internal/items/items.go:246-257`), so bugbunny-sim's `F0`…`V6` sort by name after its `M` milestones. Kept.
- A square's mark is `markOf` (`board.go:118-139`): done, parked, blocked, ready, unready, `person` for needs-person or a row whose next is `owner`/`person`, `flight` for every other item state; `""` for try and decision rows. `Marks` and `markNames` (`board.go:25-30`) are the legend and the headline counts (`board.html:45-48`, `data-count`).
- The main view today holds the spend (`Board.SpendUSD`, `board.go:41`, `board.html:47` `data-spend`), the spend chart (`Bars`, `board.html:71-77`, `data-chart="spend"`), the open queue with state, estimate and due day (`OpenRow`, `board.go:97-103`; `board.html:81-85`, `data-list="open"`), the latest merged with ids and `#PR` (`board.html:88-92`) and the latest decisions by id (`board.html:95-100`), and the engine's notes at the top (`board.html:43`), which can name anything (`"item dates not read: "+err`, `board.go:156`; `"run log not read"`, `cmd/factory/internal/cli/cli.go:1424`; `readView`'s notes).
- The filed/done curve is `data-chart="totals"` (`board.html:60-69`); its legend reuses `.m-flight`/`.m-done` (`board.html:69`).
- Each item's done day is in `done` from `itemDates` (`board.go:154`, `board.go:336-382`), already filtered to items done now (`board.go:159-165`): the recents per milestone come from it with no new git read.
- `ReadBoard(e, entries, now, loc)` (`board.go:144`) has the engine, so `e.Adapter` and `e.Items[id].DependsOn` (`internal/items/items.go:32`) and `e.Items[id].Title` are in reach; the CLI's `proc.board` passes nothing else (`cmd/factory/internal/cli/cli.go:1409-1434`) and needs no change.
- The item states are `internal/state/state.go:34-50` (done … conflicted), `state.Try` (`internal/state/tried.go:18`) and the decision states (`internal/state/decisions.go:16-19`; needs-person is shared).
- The adapter has no milestone field: `adapter.Adapter` (`internal/adapter/adapter.go:26-153`); its optional struct fields are pointers or slices next to `Inbox *Inbox` (`:107`) and `Product *Product` (`:139`). `Parse` (`:574-627`) runs `defaults()` (`:753`) and then one `check<Field>` per field, each refusal naming the file and field (e.g. `checkProduct`, `:309-330`).
- `unknownKeys`' walk (`adapter.go:654-694`) recurses into mappings and structs only, never a sequence: keys inside a `milestones:` entry are not reported as unknown. Left so (below).
- `tools/process/architecture_test.go:84-94,98-123` fails when a top-level `yaml` tag of `adapter.Adapter` is missing from `docs/architecture/logical-view.md`; the adapter table is there (`logical-view.md:176-198`), and the extension point for an adapter field lists `adapter.Adapter`, `defaults()`, that table, `examples/*.yml` and the inception step (`logical-view.md:268`).
- This repository's adapter is `.claude/factory.yml`, listed in its own `checks:` (`.claude/factory.yml:10`); its items carry `M1`–`M4` only (`grep '^milestone:' docs/work-items/*.md`: 49, 70, 32, 26), named in `docs/vision.md:70-73` (M1 the factory proves itself, M2 adoption, M3 verification, M4 product feedback).
- T-132's tests read the page by markup: `squareRe` (`<li class="sq m-…" data-id=… data-mark=…`), `groupRe` (`data-milestone=`), `countRe` (`data-count`), `spendRe`, `svgRe` (`data-chart`), `tableRe` (`<table data-list=`), `rowCostRe` (`internal/dashboard/board_test.go:197-208`), and `TestBoardMarks` reads `markOf` and `Marks` (`board_test.go:467-490`). `docs/architecture/scenarios/T-132.md` quotes each of them by name.
- `factory --help`'s sentence for `board` names "items by milestone, totals and spend by day, the queue, merges, decisions" (`cmd/factory/internal/cli/help.go:30`).
- The next free decision id at planning time is D-203 (`make next-id P=D`, 2026-12-10).

Invariants kept (logical and process views, "For the next milestones"): the engine stores nothing and adds no check, gate or grade (D-001): the milestone names are text the renderer prints, no state or route reads them; the board reads offline through `readView` and never disagrees with the dashboard (D-191 §1, §3); the adapter is read from the base (D-010). Extension point used: "An adapter field" (`logical-view.md:268`), and the board's renderer (`internal/dashboard/board.go`, `board.html`).

## Stages

### Stage 1: the adapter names milestones, and the board's headings use the names (AC-1)

Adds or changes:

- `internal/adapter/adapter.go`: `Milestones []Milestone \`yaml:"milestones"\`` with `type Milestone struct { ID string \`yaml:"id"\`; Name string \`yaml:"name"\`; Delivers string \`yaml:"delivers"\` }`; `checkMilestones` in `Parse` refuses an entry with an empty `id` or `name` and an `id` given twice, naming the entry's index and the field (agent's choice, D-203 §1); `delivers` may be empty. `Adapter.Milestone(id) (Milestone, bool)` looks one up.
- `internal/adapter/adapter_test.go` (or a new `milestones_test.go` in that package): `T-133 AC-1` parse cases: a list read into the adapter in order; absent reads nil; the three refusals.
- `internal/dashboard/board.go`: `Group` gets `Name`, `Delivers`, `Named bool`; `ReadBoard` fills them from `e.Adapter.Milestone(ms)`.
- `internal/dashboard/board.html`: the group heading is the name with the id small beside it and the sentence under it; an unnamed group keeps its id and says, in that group, "the adapter gives this milestone no name" (`data-unnamed`). `data-milestone="<id>"` stays, so T-132's AC-1 test keeps reading groups.
- `internal/dashboard/board_product_test.go` (new): a fixture builder `productRepo(t)` (reusing `write`, `factoryBinary`, `dashEnv` and `boardRun` from `board_test.go`), whose adapter names `M1` (id, name, sentence) and not `M2`; `TestBoardProduct` "T-133 AC-1: …" runs the real binary `factory board --out <file>` on it and reads the file: `M1`'s heading holds its name, the sentence under it, the id at most beside it; `M2`'s group holds `M2` and the unnamed sentence.
- `.claude/factory.yml`: `milestones:` naming M1–M4 from `docs/vision.md:70-73` (D-203 §5).
- `docs/architecture/logical-view.md`: a `milestones` row in the adapter table; `docs/architecture/development-view.md` (`internal/adapter`, `internal/dashboard` rows); `docs/decisions/D-203.md` (proposed, all sections below).

How the test reaches the system: the parse cases call `adapter.Parse` on bytes; the board case runs the built binary on a bare origin and clone with the adapter committed on `origin/main`, as T-132's tests do.

Leaves alone: the page's layout (stage 2), the internals (stage 3), `MilestoneRank`, `unknownKeys`, `examples/*.yml` and the inception and adopt steps (D-203 §6).

### Stage 2: each milestone's items by title under four product headings (AC-2)

Adds or changes:

- `internal/dashboard/board.go`: one words table, the only place a state becomes words (D-203 §2): `func phaseOf(st state.State) (section, words string)` with sections `ready`, `progress`, `coming`, `held` (empty for try and decision rows), words as D-203 §2 lists. Blocked reason: each `depends_on` id whose row is not `done`, by its title (`e.Items[dep].Title`), else by its id when the base holds no such item: `waits on <title>`, joined with `and`. `Group` gets `Sections []Section` (`Section{Key, Heading string; Items []Entry}`, `Entry{ID, Title, Words string}`), items in id order within a section (agent's choice), an empty section left out.
- `internal/dashboard/board.html`: each group lists its sections under the headings "Ready", "In progress", "Coming next", "Blocked or on hold", each entry its title first, its words after (`in progress` and `held` only), its id small at the end (`data-id`, `data-section`).
- The squares go: `Squares` and the `.sq` list are removed from the main view. `markOf`, `Marks` and the counts by mark stay, for the details section (stage 3) and for `TestBoardMarks`.
- `internal/dashboard/board_product_test.go`: the fixture gets, in one milestone (`M1`), one item each done, building (a pushed branch with code and no test naming its criterion), verified (a pushed branch whose test names its criterion and a `judgments/tests.md` `pass` at the branch's head), ready, blocked on a titled ready item, needs-person (spec `owner` and owner `person` verdicts, as `boardRepo`'s T-5) and parked; titles in words free of the AC-3 terms. `TestBoardProduct` "T-133 AC-2: …" checks each item's title sits under its heading in M1's group, the in-progress words read `being built` and `being checked`, the blocked one `waits on <the dependency's title>`, the person one `waiting on the owner's call`, the parked one `on hold`; and that no entry's words hold a state name (`state.Names()`) or `sf-`. `TestBoardPhases` "T-133 AC-2: every item state has a section and words, and no words name a state or a step": over `state.Names()`, a unit test of `phaseOf`.
- T-132's tests: its AC-1 subtest, superseded by D-203 §3, reads each item's entry (`data-id`, once) in its milestone's group instead of a square; its name stays (the scenario quotes it), its regex changes; `squareRe` goes.

How the test reaches the system: the real binary on the fixture repository, read from the file; `phaseOf` directly for the whole state list.

Leaves alone: the summary and the internals' place (stage 3).

### Stage 3: a summary per milestone, the internals behind one closed `<details>` (AC-3, AC-4, AC-5)

Adds or changes:

- `internal/dashboard/board.go`: `Group.Summary` (the four counts) and `Group.Recent` (up to `recentRows = 3`, agent's choice, titles of the group's done items with the latest done days, newest first, ties in id order). The filed/done curve's labels become "planned" and "ready" (D-203 §4).
- `internal/dashboard/board.html`: opens with one summary line per milestone (name, `N ready · N in progress · N coming next · N blocked or on hold`, `Ready lately: <titles>`), then the groups, then the curve; then, last, one `<details>` with no `open` attribute (`<summary>For the factory's owner</summary>`, agent's choice) holding the notes, the counts by mark (`data-count`), the spend (`data-spend`), the spend chart, the open queue, the latest merged (with ids and `#PR`) and the latest decisions. CSS and every attribute outside the details hold none of AC-3's terms (no `spend`, `cost`, `session`, `sf-`, `D-<n>`, `$`, `due`, `est`).
- `internal/dashboard/board_product_test.go`: the fixture's run log gets two sessions with `cost_usd`; `TestBoardProduct` "T-133 AC-3: …" reads the summary (name, the four counts equal to the fixture's, the recents' titles newest first) and cuts the page at the one `<details`: before and after it, no `\$\d`, no `D-\d+`, no `sf-`, no `(?i)\b(session|spend|cost|estimate|est\.|due)\b`; inside it the spend and a decision id (prove the split is real). "T-133 AC-4: …": exactly one `<details>`, with no `open` attribute, no `<script` anywhere, the spend chart, `data-spend`, the open queue and the decisions table all inside it, and T-132 AC-4's two checks on this page (no outside load, light and dark colours: call the same regex list, factored into a helper both tests use).
- T-132's tests: AC-2 and AC-3 keep their names and read the same markup, now inside the details; they pass unchanged if the attributes are kept.
- `cmd/factory/internal/cli/help.go:30`: the sentence names milestones by name and the owner's details.
- Docs: `docs/architecture/process-view.md` (the board paragraph), `docs/architecture/development-view.md` (`internal/dashboard` row's exports), `docs/architecture/scenarios/T-132.md` (steps 3 and 6 now point at T-133), new `docs/architecture/scenarios/T-133.md` (a product manager reads the board), `docs/gotchas.md` (the build's traps below).
- AC-5 is `[tried]`: no test; after the merge a person runs it on bugbunny-sim once its adapter names its milestones (bugbunny-sim's own change, D-019). `factory status` lists its try row after `done`.

How the test reaches the system: the real binary on the fixture, the page read as bytes.

Leaves alone: what the board reads, its flags, `factory dashboard` and its page, `make roadmap`, the state graph.

## Decisions to record

### D-203 — the board is written for a product manager: milestones named by the adapter, items by title under four headings in words, the engine's internals behind one closed details section

**Date**: (the build's day)

**status**: proposed

**Accepted by**: (the owner judge). Origin: T-133; the owner's try of T-132 AC-5 on bugbunny-sim, 2026-12-09. Every point is the agent's choice.

**Context**: T-132's board (D-191) shows milestone codes with no names, squares marked by engine state led by the id, and the spend, the queue with estimates and the decisions by id in its main view; a product manager reads none of these. The engine reads no milestone's name: each repository writes them in its own prose (this repository as `- **M1, name.**` lines in `docs/vision.md`, bugbunny-sim as table rows), so parsing them would be a guess per repository.

**Decision**:

1. The adapter takes an optional `milestones:` list, each entry `id` (as items write it), `name`, and `delivers`, one sentence of what the milestone delivers in product words (`adapter.Milestone`). `Parse` refuses an entry with no `id` or no `name` and an `id` given twice, naming the entry; `delivers` may be empty. It is read from the base like every field (D-010) and only the board reads it: no state, row or route does (D-001). Absent, or a milestone it does not name, the board shows the id and says in that group that the adapter gives it no name. Names are never parsed from a repository's docs.
2. One table in the board's renderer (`phaseOf`) is the only place a state becomes words. Ready: done. In progress: claimed, questioned, planned, filing ("being planned"); building, refuted ("being built"); built, verified ("being checked"); shipped, commented, conflicted ("waiting to be merged", which the board, read offline, never shows). Coming next: ready; unready ("being specified"). Blocked or on hold: blocked ("waits on <title>", each dependency not done by its title, by its id when the base holds no such item); needs-owner, needs-person and any row whose next is `owner` or `person` ("waiting on the owner's call"); parked ("on hold"). Try rows are not listed (their item is ready); decisions are not items.
3. The main view, per milestone in `items.MilestoneRank` order then by name: its name (the id small beside it) and sentence, then its items under those four headings in id order, each by its title, then its words, then its id, small. An empty heading is left out. This supersedes D-191 §7 as what the page shows; `markOf` and its marks stay as the counts inside the details section.
4. The page opens with one summary per milestone: its name, its four counts, and the titles of up to 3 of its items ready most recently (by D-191 §4's done day). The curve of items filed and done per day stays in the main view, labelled planned and ready.
5. Everything else the page showed (the engine's notes, the counts by mark, the session spend and its chart, the open queue with estimates and due days, the latest merged with ids and pull request numbers, the latest decisions by id) is inside one closed `<details>` at the page's end, no script. Outside it the page holds no dollar amount, estimate, due day, decision id, step or skill name, or run-log term in its markup; an item's own title is printed as written. This repository's adapter names M1–M4 from `docs/vision.md`; `.claude/factory.yml` is changed by this decision, and it is one of the repository's `checks:`.
6. Not done here: `examples/*.yml`, `sf-inception` and `sf-adopt` do not yet write `milestones:` (a later item if wanted); `unknownKeys` does not report keys inside a list entry, so a misspelt `deliver:` reads as an empty sentence.

**Consequences**: a repository with no `milestones:` sees its ids with the unnamed note until it adds one; bugbunny-sim's is its own change (D-019). T-132's tests read the spend, the queue and the decisions inside the details. An item title holding an engine term shows it in the main view: the titles are the repository's words.

**Supersedes**: D-191 §7, and D-191 §1–§2 in what the page's main view shows; the rest of D-191 stands.

## Verification

- `go test -count=1 ./internal/adapter ./internal/dashboard ./tools/process` after each stage: the stage's `T-133 AC-n` subtests and T-132's `TestBoard`/`TestBoardMarks` pass; `TestLogicalViewNamesTheModel` sees `milestones`; the scenarios test finds every quoted test.
- `make check TEST_P=8 TEST_PARALLEL=8` before the ship.
- Manual: `make build && bin/factory board --out /tmp/board.html` in this repository after stage 3 with `--config .claude/factory.yml` (the branch's adapter is not read from the base until it merges): M1–M4 headed by name, the summary first, the details closed, in a browser in light and dark mode; `grep -c '<details' /tmp/board.html` is 1, `grep -n 'sf-\|\$[0-9]' ` finds lines only after it.
- `factory state T-133` reads `built` once every AC-1..AC-4 is named by a test; AC-5 stays `[tried]`.

## For the build session

- **T-132's tests and its scenario quote markup and names.** Keep every `T-132 AC-n` subtest name (`docs/architecture/scenarios/T-132.md` quotes them; `tools/process/scenarios_test.go` fails on a missing name). Change the regexes, not the names; keep `data-count`, `data-spend`, `data-chart`, `data-list` and `data-cost` as they are, inside the details, and T-132's AC-2 and AC-3 subtests pass unchanged.
- **The AC-3 check is on markup, so the CSS counts.** `board.html`'s `<style>` sits outside the details: no class or variable named `spend`, `cost`, `session`, `due` or `est`; the chart colour `--bar` is fine. The engine's notes (`board.html:43`) move into the details: they can name a decision or say "run log".
- **Fixture titles are the page's words.** `boardItem` titles every item `item <ID>`; the AC-2/AC-3 fixture needs its own titles (a sentence each), free of `session`, `cost`, `D-<n>` and `sf-`, or the AC-3 check fails on the fixture's own words. A real repository's titles may hold them; D-203 §5 says so.
- **A verified branch offline.** With `forge: github` and the board offline, a branch whose head a tests `pass` covers reads `verified` (no pull request looked up); the verdict's `sha` must be the branch's head commit and the test file must name the item's `AC-n` on that branch (`test_globs: ["*_test.go"]`). A building branch has code and no such test. Check each with `bin/factory --repo <fixture> --offline state <ID>` while writing the fixture.
- **`.claude/factory.yml` is a check.** Changing it on the branch shows under `## Checks changed`; D-203 names the path, which is what explains it (a whole-path match). A branch's adapter is not read by `bin/factory` on this repository until it merges: use `--config .claude/factory.yml` to see the names before then.
- **Next id.** D-203 was free on 2026-12-10; run `make next-id P=D` before writing the file, and rename it and every reference (this plan's text, the views) if another branch took it.
- **`help.go:30` and the views name the board's sections.** `factory --help`'s board sentence, `process-view.md`'s board paragraph (line 199) and `development-view.md`'s `internal/dashboard` row (line 63) list spend, queue and decisions as the page's content; rewrite them with the details section in the same commit as stage 3.

## Read first

- `docs/decisions/D-191.md`
- `docs/architecture/scenarios/T-132.md`
- `docs/architecture/process-view.md#the-dashboard`
- `docs/architecture/logical-view.md#the-adapter`
- `docs/architecture/logical-view.md#extension-points-in-the-model`
- `docs/gotchas.md#the-engine-reads-git-not-your-checkout`
