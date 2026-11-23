# T-081 plan: An item names the study finding it was filed from, a report marks each finding taken or declined, and `factory log --outcomes` prints, per study, how many findings were taken and what became of their items

## Owner questions

None.

## Answers taken

- An optional work-item field, read for its form only and never routed on, as `issue` is: the item's Notes, under D-001 and D-005 ("decide, record, go on"). Draft decision below.
- The study starts observed and the owner takes a finding by filing its sentence: D-140 §6. M4's third condition is every finding marked taken or declined, with the share printed by `log --outcomes`: D-140 §9.
- Reworked means what `log --outcomes` already means by it, a `fix` commit naming the item after its merge: D-025, `outcome.Reworks`.
- A malformed field is an item file that does not parse, so it reads `unready` with the error as its note and every other item still lists: BUG-002's path, no new failure mode.
- This repository declares no `product:` until T-082 (D-141 §7), so on this repository the new section prints nothing yet. That is expected, not a gap.
- Each other call is the agent's choice, written under `## Decisions to record`: how the runner puts `finding:` in the item, how a report's findings and `declined:` lines are read, what counts as taken, what is printed when there is no report.

## Facts

- `items.Item` holds the frontmatter; `Issue int` is the one origin field today, optional, `omitempty` (`internal/items/items.go:24`, `:37-39`). `finding` goes beside it as `Finding string \`yaml:"finding,omitempty"\``.
- `items.Parse` only decodes the frontmatter (`internal/items/items.go:180-184`). It is the single parse path for the base (`add`, `:96-107`, used by `Load` and `LoadCat`) and for each branch's overlay (`internal/state/state.go:385-391`), so a form check added in `Parse` reaches both.
- A parse error becomes `Engine.Broken[id]`, and `Engine.Of` returns `unready` with the note `work item does not parse: <path>: <err>` (`internal/state/state.go:712-717`). The error's own text is what names the field and the form (AC-2). `TestWorkItemsAreWellFormed` reports a `Parse` error per file (`tools/process/conformance_test.go:20-27`), so it checks the new field with no change but the template's comment.
- BUG-002's tests already prove "status lists every other item and the unparsable one as unready", with the real binary (`cmd/factory/statustest/main_test.go:54`): AC-2's test sits beside them.
- `factory file` is `Runner.File` (`internal/runner/runner.go:961`): one `sf-item` session, its prompt `brief.Project(e, "item", text)` (`internal/runner/runner.go:1007`, `internal/brief/brief.go:556-573`), which renders `File a work item for: {{.Input}}` (`steps/item.md:22`). Nothing in Go reads the sentence. `issue:` reaches an item the same way: the inbox's input says "Write `issue: <N>` in the frontmatter" (`internal/runner/inbox.go:177`) and the step text repeats it (`steps/item.md:65-66`, judgment line `:19`).
- The runner's filing test drives `Runner.File` with a fake `claude` that reads its prompt and files `T-2` on a pushed `docs/T-2-file` (`internal/runner/file_test.go:18-52`, test at `:54`); the inbox test's fake writes `issue: $n` only when the prompt carries it (`cmd/factory/sessiontest/inbox_test.go:60-66`) and the test then reads the field with `git show origin/docs/T-2-file:docs/work-items/T-2.md` (`:140-143`). AC-1's test follows that pattern.
- The study step writes each finding as `### F-1: <one line>` under `## Findings` with "the sentence that would file it" (`steps/study.md` step 3 and the step-4 template), and files with `factory file "<sentence>"` under `product.filings` (step 5). Nothing in the sentence names the finding today.
- A study's report is `<product.dir>/studies/<date>/report.md`, `<date>` matching `^\d{4}-\d{2}-\d{2}$` (`internal/runner/study.go:33`, the path at `:261`); `lastStudy` lists `<dir>/studies` at a sha through `gitcat` and keeps only directories whose name matches (`internal/runner/study.go:369-390`). The adapter's `product.dir` is `adapter.Product.Dir`, `Product` being `nil` when `product:` is unset (`internal/adapter/adapter.go:116-131`).
- `product.ReportMissing` reads a report's table rows and nothing else (`internal/product/report.go:21-47`): the findings reader is a new function in the same file, the report parser's home.
- `log --outcomes` is `outcomesCmd` (`cmd/factory/internal/cli/cli.go:777-799`): text through `outcomesReport` (`:817-871`), which ends with the observed judges' lines; JSON through one anonymous struct with `rows`, `totals`, `note`, `merges`, `verified_totals`, `observed` (`:788-796`). `factory retro` renders its outcomes with the same `outcomesReport` (`:1049`), so the study section reaches the retrospective's prompt with no other change (the item's Out says the retro reads what `log --outcomes` prints).
- `outcome.Rows` is one row per item the base holds as `done`, with `Reworked` the fix commits naming it after its merge (`internal/outcome/outcome.go:99-120`, `:187-240`); the engine's `BaseItems` are the base's items before any branch (`internal/state/state.go:184-185`), `Items` the items with branches overlaid. Taken, done and parked are read from `BaseItems`, reworked from the rows.
- `outcome` imports `state`, `items` and `tools` today (development view mermaid, `docs/architecture/development-view.md:74-110`); importing `product` adds an `OUT --> PRODUCT` edge with no cycle (`product` imports only `gitcat` and `items`, `internal/product/product.go:6-15`).
- The vision's measure row already names this: "Study findings the owner takes … `factory log --outcomes` (T-081)" (`docs/vision.md:60`); M4's done line names it too (`docs/vision.md:73`). Neither needs rewording unless the build's words differ.
- The logical view's work-item table has the `issue` row (`docs/architecture/logical-view.md:87`) and its extension table says where a work-item field goes (`:252-262`): `items.Item`, the table, process.md §1, `_TEMPLATE.md`, `TestWorkItemsAreWellFormed`. The study report's paragraph is under `## Personas and journeys` (`:196-209`).

## Stages

### Stage 1: the `finding` field and the filing sentence (AC-1, AC-2)

Invariant kept: a state is a pure function of git (logical view, key invariant 1); the field is read, never routed on. Extension point: "A work-item field" (logical view, extension table).

Changes:
- `internal/items/items.go`: `Finding string \`yaml:"finding,omitempty"\`` after `Issue`, with a comment; `FindingRe = ^(\d{4}-\d{2}-\d{2})/F-(\d+)$`; `Parse` returns `finding "<value>" is not of the form <date>/F-n, as 2026-12-01/F-3` for a non-empty value that does not match. Unit test in `internal/items/items_test.go` (good, empty, and bad forms; the error names `finding` and `<date>/F-n`).
- `steps/item.md`: in step 4, beside the `issue:` sentence, "When the input ends `(finding <date>/F-n)`, write `finding: <date>/F-n` in the frontmatter, the study finding it was filed from, and leave the parenthesis out of the title"; a judgment line for it, as `:19` has for `issue`.
- `steps/study.md`: step 3 says the sentence ends `(finding <date>/F-n)`, `<date>` the study's and `F-n` the finding's heading; the `### F-1` template shows one; step 5 says the sentence is filed as written; a judgment line. Then `make skills` (`go test ./steps -update`).
- `docs/work-items/_TEMPLATE.md`'s comment: `finding: <date>/F-n (optional)`.
- Docs in the same commit: the logical view's work-item table (a `finding` row after `issue`), process.md §1's field table, `docs/architecture/scenarios/T-080.md` or the study paragraph of the logical view where the filing sentence is described (the build checks which names it).

Tests, and how each reaches the system:
- `T-081 AC-1` in `internal/runner/file_test.go`: `Runner.File("tea shops want a loyalty card (finding 2026-12-01/F-3)")` with a fake `claude` (a variant of `fakeFile`, or a `FAKE_MODE`) that writes `finding: <x>` into `T-2.md` only when its prompt holds the step's rule and its `File a work item for:` line ends `(finding <x>)`; the test reads `git show origin/docs/T-2-file:docs/work-items/T-2.md` and parses it with `items.Parse`, checking `Finding == "2026-12-01/F-3"`. A second check, `steps` level, that the sf-study prompt tells the analyst to end each sentence so (`internal/runner/study_test.go`'s prompt checks, a `T-081 AC-1` subtest). The criterion is a session's behaviour; the test proves the brief carries the rule and the field is read as filed, which is how T-034 AC-1 proved `issue:` (`cmd/factory/sessiontest/inbox_test.go:131-157`).
- `T-081 AC-2` in `cmd/factory/statustest/main_test.go`, beside BUG-002's: a fixture base with `T-1` (`finding: soon`) and `T-2` well-formed; `factory state T-1` prints `unready` and a note containing `finding` and `<date>/F-n`; `factory status --all` lists `T-2` and exits 0. Also a branch's copy with a bad `finding:` reads unready (the overlay path), one subtest.

Leaves alone: `log --outcomes`, the inbox, the brief code. No Go reads the sentence.

### Stage 2: the study section of `log --outcomes` (AC-3, AC-4, AC-5)

Invariant kept: the engine stores nothing and grades nothing (D-001, D-140 §7); a report is read for its headings and `declined:` lines, never for what they say. Extension point: `internal/outcome` beside `ObservedRows`, and `outcomesReport`/the JSON struct in `cmd/factory/internal/cli/cli.go`.

Changes:
- `internal/product/report.go`: `Findings(report []byte) []Finding`, `Finding{ID string; Declined bool}`: each `### F-n` heading (trimmed of code marks and emphasis, by its whole number) inside `## Findings`, up to the next `## `; a finding is declined when a line in its block, trimmed of spaces and a leading `- `, starts `declined:`. Unit tests in `report_test.go`.
- `internal/outcome/studies.go` (new): `Studies(e *state.Engine, rows []Row) ([]Study, []Stray, error)`. With `e.Adapter.Product == nil`, or no `<dir>/studies/<date>/report.md` at `e.Adapter.Base`, it returns none and no strays. Otherwise, per report, by date: `Study{Date, Report, Findings, Taken, Declined, Neither, Items, Done, Parked, Reworked}`. A finding is taken when an item in `e.BaseItems` names it (`<date>/F-n`, F-n by whole number); declined when not taken and marked; neither otherwise (`Taken + Declined + Neither == Findings`). Items, Done, Parked count the base items naming one of the study's findings, Reworked those of them whose row has a fix. `Stray{Item, Finding, Reason}` for (a) an item in `e.Items` whose finding the base's copy does not hold (`not on the base`), and (b) a base item whose finding names a date or an F-n no base report holds (`names no finding of the base's reports`); a stray counts for no study.
- `cmd/factory/internal/cli/cli.go`: `outcomesReport` takes the studies and strays and, after the observed lines, prints a blank line, a tabwriter table `STUDY  FINDINGS  TAKEN  DECLINED  NEITHER  ITEMS  DONE  PARKED  REWORKED`, one row per study, then one line per stray, `finding <date>/F-n: <ID> <reason>`; nothing at all when there are no studies. The JSON struct gains `Studies []outcome.Study \`json:"studies,omitempty"\`` and `StrayFindings []outcome.Stray \`json:"stray_findings,omitempty"\``, so a repository with no report prints the JSON it printed before. `retroReports` passes them too.
- Docs in the same commit: the development view's `internal/outcome` row (`:61`), the `log --outcomes` command row (`:133`), the outcomes test-layer row (`:183`), the mermaid's `OUT --> PRODUCT`; the process view's `log --outcomes` row (`:20`); scenario `docs/architecture/scenarios/18.md` (a step for the studies); the logical view's study report paragraph (`### F-n` and `declined:`); `docs/vision.md:60` only if the printed words differ; the decision file.

Tests, all with the real binary in `cmd/factory/mergetest/outcomes_test.go` on `outRepo(t, "product: {dir: docs/product}\n")` plus commits to main:
- `T-081 AC-3`: a base with `docs/product/studies/2026-12-01/report.md` holding F-1 to F-4, F-2 with `declined: not ours`; items on the base naming F-1 (done, then a `fix(x): … (T-n)` after its merge), F-3 (parked), and a second item naming F-1 (pending). Text: the row `2026-12-01  4  2  1  1  3  1  1  1`; `--json`: `studies[0]` with the same counts.
- `T-081 AC-4`: the same base plus a pushed `docs/T-9-file` whose T-9 names `2026-12-01/F-4`, and a base item naming `2026-12-09/F-1` and one naming `2026-12-01/F-7`: each prints its own stray line, and the study's counts are AC-3's (F-4 still neither); `--json` carries them in `stray_findings`.
- `T-081 AC-5`: `outRepo` with `product:` and no `studies/`, and `outRepo` with no `product:` at all: the text output equals the output with no study code (compare against a golden run of the same fixture's existing expected lines: no `STUDY` header, ends with the observed or verified lines as before), and the JSON has no `studies` or `stray_findings` key.

Leaves alone: the rows, totals, merges and observed counts; the study command and its check; `factory retro`'s step text.

## Decisions to record

### D-NNN — An item names the study finding it was filed from (`finding: <date>/F-n`), a report marks a finding `declined:`, and `log --outcomes` counts, per study on the base, the findings taken, declined and neither and what became of the items

(The next free id at build time, `make next-id P=D`.)

**Date**: the build's. **status**: proposed. **Origin**: T-081's item and plan, under D-005; every point is the agent's choice.

**Context**: A study starts observed (D-140 §6), and the owner decides when it may file. M4's third condition is every finding of an observed study marked taken or declined, with the share taken printed by `factory log --outcomes` (D-140 §9). An observed judge is measured the same way before it routes (D-126 §6).

**Decision**:

1. A work item gains an optional `finding: <date>/F-n` (`items.FindingRe`, `^\d{4}-\d{2}-\d{2}/F-\d+$`), the study and the finding it was filed from. It is read as `issue` is: written by the filing session, checked for its form only, never routed on. A value of another form makes the file not parse, so the item reads `unready` with the error as its note (BUG-002); no other item is affected.
2. A finding's filing sentence ends `(finding <date>/F-n)`; the study step writes it so and the item step turns it into the field, keeping it out of the title. A study filing under `product.filings` carries the field too. Go never reads the sentence: the rule is the steps' (D-007's split: the session writes, the engine reads the file).
3. A report's findings are its `### F-n` headings under `## Findings`, compared by whole number (`F-03` is `F-3`, as E-n is, D-145 §5). A finding is declined when a line in its block starts `declined:`, edited into the report on the study's branch or on the base. The engine does not read the reason.
4. A finding is taken when an item on the base names it. An item only on a branch, or one whose `finding:` names a date or an F-n that no report on the base holds, is printed on a line of its own and counted for no study. Taken wins over declined: a finding both filed and marked declined is taken.
5. Of the items taken, done and parked are their status on the base, and reworked is `log --outcomes`' own meaning, a `fix` commit naming the item after its merge (D-025). An item counts once in its study; a finding taken by two items is one finding taken and two items.
6. Reports are `<product.dir>/studies/<date>/report.md` at the base, `product.dir` from the base's adapter. With no `product:` or no report, `log --outcomes` prints nothing new, its stray lines included, and its JSON has no `studies` or `stray_findings` key, so its output is what it was.
7. Nothing in this decision is required: a finding neither taken nor declined reads as not yet read; leaving observe stays the owner's edit to the adapter (D-126).

**Consequences**: `internal/outcome` reads `internal/product`; `factory retro`'s prompt carries the study section because it prints with the same function. A report rewritten so a finding's heading changes number moves its counts; nothing guards that. This repository prints no study section until T-082 declares `product:`.

**Supersedes**: nothing. It refines D-140 §9's "marked taken or declined".

## Verification

- Stage 1: `go test -count=1 ./internal/items ./internal/runner -run 'Test.*(Parse|File|Study)'`, `go test -count=1 ./cmd/factory/statustest`, `go test ./steps` (fails on drift until `make skills`), `go test -count=1 ./tools/process`; `make check` before pushing.
- Stage 1, by hand: `bin/factory new item T-999` in a scratch clone with `finding: soon` added, committed to main: `bin/factory state T-999` reads `unready`, its note naming `finding` and `<date>/F-n`, and `bin/factory status --all` still lists the rest. Read the regenerated `skills/sf-item/SKILL.md` and `skills/sf-study/SKILL.md` for the new sentences.
- Stage 2: `go test -count=1 ./internal/product ./internal/outcome`, `go test -count=1 ./cmd/factory/mergetest -run TestOutcomes`; `make check`.
- Stage 2, by hand: `bin/factory --offline log --outcomes` on this repository prints exactly what it printed before (no `product:` here), and `bin/factory --offline --json log --outcomes | jq 'has("studies")'` is `false`.

## For the build session

- **The `declined:` line and the stray lines are words the analyst and the owner write; the parser must not grade them** (D-001). Read headings and line prefixes only; never the reason, the severity or the sentence.
- **`### F-n` appears in the study step's template inside a fence** (`steps/study.md` step 4) and in `## Seen once` notes; read only the report's `## Findings` section, or a report quoting the template counts a phantom finding. Test it.
- **AC-5 is literal: no report, no new output at all**, stray lines included, and no new JSON keys (`omitempty` on both). An item naming a finding while no report is on the base is not printed; record that in the decision (§6) so a judge does not read it as a gap.
- **`outcomesReport` has two callers** (`outcomesCmd` and `retroReports`, `cmd/factory/internal/cli/cli.go:798`, `:1049`); change both, and the retro test's expected outcomes text if it pins it (`internal/runner/retro_test.go`, `cmd/factory/mergetest/retro_test.go`).
- **Read reports at `e.Adapter.Base`** (the full `refs/remotes/origin/<branch>`, gotchas "The adapter is read from origin's default branch first"), through the engine's `Show` or a `git ls-tree` at that ref, never the checkout. A report only on `docs/study-<date>` is not on the base and counts nothing, by design.
- **A branch overlay of a base item is in `e.Items` too**: an item claimed on its branch whose base copy already names the finding is not a stray. Compare `e.Items[id].Finding` with `e.BaseItems[id].Finding`, not presence in `BaseItems` alone.
- **A test fixture's item with a bad `finding:` also fails `tools/process`'s conformance test if it lands in this repository's `docs/work-items`**; keep it in the fixture repository.
- **`go test ./steps -update` after editing `steps/*.md`; never edit `skills/*/SKILL.md`** (CLAUDE.md). The steps' judgment lines are copied into briefs; a judgment line with a bare `- ` inside it is fine, the step's frontmatter is a YAML list.
- **`cmd/factory/statustest` and `mergetest` take about a minute each** (D-105): run them by name, not in the `make test-fast` loop.
- Stale doc found: none; the vision's measure row (`docs/vision.md:60`) already anticipates this item.

## Read first

- `docs/architecture/logical-view.md#work-items`
- `docs/architecture/logical-view.md#personas-and-journeys`
- `docs/architecture/logical-view.md#for-the-next-milestones`
- `docs/architecture/development-view.md#package-dependencies`
- `docs/architecture/development-view.md#test-layers`
- `docs/architecture/process-view.md#runtime-model`
- `docs/architecture/scenarios/18.md`
- `docs/architecture/scenarios/T-080.md`
- `docs/gotchas.md#the-engine-reads-git-not-your-checkout`
- `docs/decisions/D-140.md`
- `docs/decisions/D-126.md`
