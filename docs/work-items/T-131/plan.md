# T-131 plan: factory log --outcomes says where the shipped items came from: an issue, a study finding, or a sentence

## Owner questions

None.

## Answers taken

- The set counted is the outcomes' rows (`outcome.Rows`), every item the base holds done that has a first-parent commit reading `status: done`; one total, not per release. Item Notes, (agent's choice), passed by the spec judge (`docs/work-items/T-131/judgments/spec.md`).
- An item naming both `issue:` and `finding:` counts once, as a finding. Item Notes, (agent's choice).
- The JSON key is `origins` with `issue`, `finding`, `neither`. AC-2 and item Notes, (agent's choice).
- `issue:` and `finding:` are read, never routed on (T-034, T-081, D-146); counting them in a report keeps that: the engine adds no gate (D-001).
- A study finding is `finding:` as `items.Parse` accepts it (D-146): the count does not check that a base report holds the finding. A stray finding still counts as a finding origin (agent's choice, see Decisions to record).
- Where the fields are read: the base's copy of the item (`e.BaseItems[id]`), the same copy `Rows` already selects done items from, not the copy at the item's merge commit (agent's choice, see Decisions to record).

## Facts

- `outcome.Rows` builds a row per item in `e.BaseItems` with `status: done` and a done commit; an item with none is skipped: `internal/outcome/outcome.go:187`, `:196-207`.
- `Row` carries only the id, merge, PR, hours, after, rework and tests: no origin field: `internal/outcome/outcome.go:98-118`.
- `Sum` and `Totals` are the existing per-rows totals; `Totals` is serialised as `totals` in `--json`: `internal/outcome/outcome.go:151-171`, `cmd/factory/internal/cli/cli.go:961-971`.
- `items.Item.Issue` is an `int`, 0 for none; `items.Item.Finding` is a string, `""` for none, its form checked by `Parse`: `internal/items/items.go:39-45`, `:345-346`.
- `Engine.BaseItems` is `map[string]items.Item`, the base's copies: `internal/state/state.go:236-237`.
- `outcomesCmd` encodes `--json` as an anonymous struct; `studies` and `stray_findings` are `omitempty`: `cmd/factory/internal/cli/cli.go:944-973`, `:969-970`.
- `outcomesReport` prints the item table, totals, note, the MERGE table, the per-value lines, observed lines, and ends with `return studiesReport(...)`, which prints nothing when no study report is on the base: `cmd/factory/internal/cli/cli.go:992`, `:1060`, `:1066-1072`. So the new line goes after `studiesReport`, or it is not the last line when a study section exists.
- `retroReports` renders the outcomes with the same `outcomesReport`, so the retro's prompt gets the line too: `cmd/factory/internal/cli/cli.go:1324-1352`. No retro test asserts the outcomes' last line (`cmd/factory/mergetest/retro_test.go`, `internal/runner/retro_test.go`).
- The outcomes fixture: `outRepo` (`cmd/factory/mergetest/outcomes_test.go:36`) leaves T-1 and T-15 done, no `issue:` or `finding:`; `studyRepo` (`cmd/factory/mergetest/studies_test.go:30`) adds `product:`, a report, T-15 done naming `2026-12-01/F-1`, T-20 parked and T-21 pending naming findings; `withFindingItem` (`:23`) inserts a `finding:` line after `priority: high`; `outcomesOf` (`:53`) runs `--offline log --outcomes` with and without `--json` and decodes the JSON.
- `factorytest.ClaimItem` writes `priority: high\n` in every fixture item, the anchor `withFindingItem` replaces: `cmd/factory/internal/factorytest/claim.go:12-14`.
- The docs that describe the outcomes' output: `docs/architecture/development-view.md:68` (package `internal/outcome`, its exported names), `:147` (`factory log --outcomes` flow, its JSON keys), `:204` (the outcomes report's tests); `docs/architecture/process-view.md:20` (what the command reads: already the base and items, nothing new). `docs/landscape.md:250` lists "Where each item came from" as not yet done.

## Stages

### Stage 1: the origins line (AC-1)

- Add `internal/outcome/origins.go`: `type Origins struct { Issue, Finding, Neither int }` with JSON tags `issue`, `finding`, `neither`, and `func CountOrigins(rows []Row, its map[string]items.Item) Origins`: for each row, its item's `Finding != ""` counts as finding, else `Issue != 0` as issue, else neither. A row whose id is missing from `its` counts as neither (cannot happen: `Rows` reads ids from `BaseItems`).
- In `outcomesReport` (`cmd/factory/internal/cli/cli.go:992`), replace `return studiesReport(...)` with a call that keeps its error, then print one line last: `origins: <i> issue, <f> finding, <n> neither` (agent's choice of wording; the three numbers sum to the rows). `outcomesReport` gains an `outcome.Origins` parameter, passed from `outcomesCmd` and `retroReports` as `outcome.CountOrigins(rows, e.BaseItems)`; printed even with no rows (`origins: 0 issue, 0 finding, 0 neither`).
- Tests: `internal/outcome/origins_test.go`, `TestCountOrigins` on hand-built rows and items (issue only, finding only, both, neither, a pending item in `its` not in the rows not counted). `cmd/factory/mergetest/origins_test.go`, `TestOutcomesOrigins`, subtest named `T-131 AC-1 …`: the real binary over `outRepo` plus a commit on main that gives T-1 `issue: 7`, T-15 `issue: 8` and `finding: 2026-12-01/F-1` (both: counts as finding), adds T-16 done with neither field and T-21 pending with `issue: 9` (not done: not counted); asserts the output's last non-empty line is exactly `origins: 1 issue, 1 finding, 1 neither`. A second case over `studyRepo` asserts the line is still last after the STUDY section (`origins: 0 issue, 1 finding, 1 neither`). Reached through `shipRun` like every outcomes test: the built binary, a temp clone, `--offline`.
- Docs in the same commit: `development-view.md:68` (add `Origins`, `CountOrigins` and the sentence), `:147` (the last line), `:204` (the new tests); `docs/landscape.md:250` (the line is now done in total, per release not).
- Leaves alone: `Row`, `Totals`, `Sum`, the order of every earlier section.

### Stage 2: `origins` in `--json` (AC-2)

- Add `Origins outcome.Origins \`json:"origins"\`` (no `omitempty`) to the anonymous struct in `outcomesCmd` (`cmd/factory/internal/cli/cli.go:961-971`).
- Test: in `cmd/factory/mergetest/origins_test.go`, subtest `T-131 AC-2 …` over the same fixture decodes `--json` (`outcomesOf`) and asserts `origins` is an object with exactly the keys `issue`, `finding`, `neither`, values `1, 1, 1`; and, for a base with no done item, `{0,0,0}` present (not dropped). Same check under the global `--json`.
- Docs: `development-view.md:147`, the `--json` key list.
- Leaves alone: every other JSON key.

Both stages are small enough for one build session; each is mergeable alone (stage 2 needs stage 1's type).

## Decisions to record

Draft, the build writes it as the next free D id:

> # D-NNN — `factory log --outcomes` ends with a count of where its items came from: an issue, a study finding, or neither
>
> **Date**: (build date) · **status**: proposed · **Accepted by**: —
>
> **Context**: Every measure the outcomes give is about output; none says whether the work was asked for by anything outside the factory (`docs/vision.md:78`, `docs/landscape.md:250`). Items already record `issue:` (T-034) and `finding:` (T-081, D-146).
>
> **Decision**: 1. The outcomes end with one line, `origins: <i> issue, <f> finding, <n> neither`, over the outcomes' rows (every item the base holds done with a done commit), one total, not per release (agent's choice). 2. An item naming both counts once, as a finding (agent's choice). 3. The fields are read from the base's copy of the item, the copy `Rows` already reads `status` from, not the copy at the merge: an origin added after the merge counts (agent's choice). 4. A finding counts by the field alone; whether a base report holds it is the study section's business (stray lines), not this count's (agent's choice). 5. `--json` carries `origins: {issue, finding, neither}`, always present. 6. The retrospective's prompt gets the line too, since it renders the same report.
>
> **Consequences**: A sentence filed by hand or by the factory's own retro reads `neither`; the line cannot tell the owner's own requests from the factory's. A per-release split, and a production signal as an origin, are later items.
>
> **Supersedes**: none.

## Verification

- `go test ./internal/outcome -run TestCountOrigins -count=1`
- `go test ./cmd/factory/mergetest -run 'TestOutcomesOrigins|TestOutcomes$|TestOutcomesStudies' -count=1` (the existing outcomes tests keep passing with the extra last line).
- `make test-fast`, then `make check`.
- By hand: `make build && bin/factory --offline log --outcomes | tail -1` on this repository prints the origins line, and `bin/factory --offline --json log --outcomes | jq .origins` prints three integers summing to `jq '.rows | length'`.

## For the build session

- The line must come after `studiesReport`, which prints the STUDY table and stray lines only when a report is on the base; `outcomesReport` currently returns its result directly (`cli.go:1060`).
- `outcomesReport` has two callers, `outcomesCmd` and `retroReports`; change both.
- `withFindingItem` and any issue helper anchor on `priority: high\n` from `factorytest.ClaimItem`; an `issue:` helper can insert there the same way.
- A fixture item with a `finding:` in this repository's own `docs/work-items` would have to be well formed (`TestWorkItemsAreWellFormed`); keep fixture items in the temp repository (gotcha under T-081).
- Name the tests with `T-131 AC-1` and `T-131 AC-2` in their subtest names so the criteria read as named.

## Read first

- `docs/architecture/development-view.md#for-the-next-milestones`
- `docs/gotchas.md#the-engine-reads-git-not-your-checkout`
