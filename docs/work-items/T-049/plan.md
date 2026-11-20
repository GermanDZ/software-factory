# T-049 plan: factory log --outcomes names how each change merged into the base was verified, none included, and reports rework apart for each way of verifying

## Owner questions

None.

## Answers taken

- The report stays read-only and derived. It stamps nothing and gates nothing (D-001, D-025; the item's Out).
- `tests` counts whether or not the verdict is current, as D-025 §5 does. `gate` is current by D-021 §4's rule, the one `gateRead` applies for `factory/gate` (D-021 §4, D-022 §8).
- `verify` reads the last `## Verify` section of the ship-notes, first line `result: pass` (D-123 §4, §5).
- Rework is D-025 §4's rule: a `fix` commit in `<merge>..<base>` naming the id as a whole segment (`outcome.Reworks`).
- Calls the item left open are answered below as defaults marked "(agent's choice)" and drafted under `## Decisions to record`:
  - what ties a merge to an item;
  - which adapter's gate command counts;
  - where the new table goes in the text;
  - the order of the summary lines;
  - `smoke` and `verify` carrying over from a stale record;
  - the retrospective's prompt.
  None changes scope, safety or privacy, so none goes to the owner (D-005).

## Facts

- `internal/outcome/outcome.go:187` `Rows` builds the item rows. `:228-229` reads the tests verdict at the merge with `e.Verdict(m, id, "tests")` and lowercases and trims it. The new `tests` column uses the same read.
- `internal/outcome/outcome.go:292` `reworked(root, base, m, id)` lists the `fix` commits in `m..base` that name the id. This is AC-3's rework rule, and the merge table can call it per merge.
- `internal/outcome/outcome.go:173-182` `Reworks` matches the id with `(^|[^A-Za-z0-9])ID([^A-Za-z0-9]|$)`. `internal/state/state.go:343` `branchIDRe` finds ids as `[A-Z]+-\d+` in a branch name.
- `cmd/factory/internal/cli/cli.go:692-707` `outcomesCmd` prints `{rows, totals, note}` for `--json` and otherwise calls `outcomesReport`. `:725-763` `outcomesReport` prints the item table, the `merged as opened` and `reworked` lines, and `outcome.Note` last.
- `cmd/factory/internal/cli/cli.go:908-926` `retroReports` renders the retrospective's prompt with the same `outcomeRows` and `outcomesReport`. Whatever `outcomesReport` prints, `factory retro`'s prompt holds too. `internal/runner/retro.go:25,188`: whether the outcomes read as empty comes from `OutcomeRows`, the count of item rows.
- `internal/tools/pr.go:191-243` `gateRead` defines the gate pass. It needs `tool: gate`, `command` equal to the adapter's `commands.gate` (trimmed), `result: pass`, and `env.Engine.OnlyItemsChangedSince(rec.SHA, head)`. It reads the record with `git show` in the worktree, so `outcome` cannot call it as it stands.
- `internal/state/state.go:1376-1387` `OnlyItemsChangedSince(sha, ref)` diffs `sha` against `ref`, leaving out `items_dir`. It does not leave out `bookkeeping` paths. `pr` uses the same function, so the report agrees with `pr`.
- `internal/tools/gate.go:68-86` `GateRecord` has the flat `smoke_result` field, and `items.Frontmatter` parses it (`pr.go:200`).
- `internal/tools/pr.go:79-85` `pr` reads `<items_dir>/<ID>/ship-notes.md` at head and calls `splitSection(shipNotes, verifyRe)`. `:498-512` `splitSection` keeps the last matching section. `:491-492` holds `verifyRe` and `verifyResultRe`. `:522-538` `verifySection` decides on the section's first line, but it first returns ok for `declared == ""` ("none declared"). That ok does not mean `verify` holds, so the report must use the section rule without the `declared` branch.
- `go list` shows `internal/tools` imports `adapter`, `environ`, `items` and `state`, and no package of this module imports `internal/outcome` except `cmd/factory/internal/cli`. So `outcome` can import `tools` without a cycle.
- History on `origin/main`: 191 first-parent commits. Every one but the root `5a51e48` is a GitHub `Merge pull request #N from GermanDZ/<type>/<ID>-<slug>` commit (or `docs/landscape-sixth-read`, which names no id).
  - Checked by script on the 40 newest: every merge with a `gate.md` has `git diff --name-only <sha> <merge>^2 -- . ':(exclude)docs/work-items'` empty, so `gate` holds there by D-021 §4. Filing merges (`docs/T-0NN-file`) have no `<ID>/` directory.
  - `git log --first-parent --format=%P` prints both parents (git 2.56), so the merged head is the second field.
- Only two merges carry a passing `tests.md` unchanged from their first parent: `a45124c` (`docs/T-060-done`) and `0f43860` (`docs/T-018-done`). Both are done-only pull requests.
- The gate command in `.claude/factory.yml` has been `make check` since the first commit (`git log -p -- .claude/factory.yml`), so using the base tip's adapter loses no history here.
- `cmd/factory/mergetest/outcomes_test.go:35-89` `outRepo` builds the fixture: a filing merge, T-1 and T-15 merged `--no-ff` with tests verdicts, then fixes on main. `:114-138` `outRows` requires the floor note as the last line and the two totals lines just above it, and reads every line between the header and the totals as an item row. A table added between the rows and the totals would break it.
- `tools/process/batchedreads_test.go:28` requires every literal `t.Run` name declared before T-062 to stay declared, so the existing `TestOutcomes` subtests keep their names.
- `docs/architecture/scenarios/18.md` is the `log --outcomes` scenario. `docs/architecture/development-view.md:60` is `internal/outcome`'s row with its key names. `docs/architecture/process-view.md:17,213` covers the command and its offline row. `docs/architecture/logical-view.md:254` gives the merge rule under Known limits.

## Stages

### Stage 1: the merge table with its VERIFIED column (AC-1, AC-2)

- **`internal/tools`**: export two pure readers that `pr` and the report share, so the two cannot disagree:
  - `tools.GatePass(e *state.Engine, record []byte, head string) (GateRecord, bool)`: parses the record and returns the pass `gateRead` computes (ours, current, `result: pass`). `gateRead` calls it instead of its own `ours && current && pass`.
  - `tools.VerifyPassed(notes string) bool`: `splitSection(notes, verifyRe)` then the first line against `verifyResultRe`, `pass` only. `verifySection`'s `pass` case keeps its text and uses the same match.
  - No behaviour of `pr` changes, and `TestPR*` stays green unchanged.
- **`internal/outcome`**: add `Merge` (`SHA`, `Subject`, `Item *string`, `Head`, `Verified []string`, `Reworked bool`) and `Merges(e *state.Engine) ([]Merge, error)`.
  - It runs one `git log --first-parent --reverse --format=%H%x00%P%x00%s <base>`. The head is the second parent, or the commit itself when it has one parent.
  - The item is the first `[A-Z][A-Z0-9]*-[0-9]+` whole-segment token of the subject for which `<items_dir>/<ID>.md` exists at the commit (`e.Show`).
  - It reads `gate.md`, `judgments/tests.md` and `ship-notes.md` under `<items_dir>/<ID>/` at the commit through `e.Show` (the batched reader, so no git process per file). `Verified` is built in the order `gate`, `tests`, `smoke`, `verify`, and is `[]string{}` for none.
  - `Value(m)` joins `Verified` with `+`, or gives `none`.
- **`cmd/factory/internal/cli`**: `outcomesReport` keeps its block exactly as it is: rows, the two totals lines, the floor note. Then it prints a blank line and a `MERGE  ITEM  VERIFIED` table: sha7, item or `-`, value; oldest first.
- **Tests**:
  - `internal/outcome/outcome_test.go`: `Value` and the item-id pick (unit).
  - `cmd/factory/mergetest/outcomes_test.go` gets new subtests named `T-049 AC-1 …` and `T-049 AC-2 …`. They run `factory log --outcomes` in-process (`Factory`, the same path as the binary) on an `outRepo` extended with these commits, all pushed to the bare origin:
    - a T-1 branch carrying a `gate.md` written as `factory gate` writes it (`sha` = the head before the record, `smoke_result: pass`) and a ship-notes with two `## Verify` sections, the last `result: pass`;
    - a branch whose gate record is stale (a code commit after it) and whose verify reads `result: fail`;
    - a direct push to main with no id;
    - a `docs/D-1-judge` merge;
    - a fast-forwarded single-parent commit naming T-1.
  - `outRows` learns to stop at the first blank line, and a new `outMerges` helper parses the table below it.
- **Leaves alone**: the item rows, `Sum`, `Totals`, the JSON shape (stage 2) and `retro.go`'s empty test.
- **Docs in the same commit**:
  - `docs/architecture/scenarios/18.md`: new steps and the new tests.
  - `development-view.md:60`: the new names `Merge`, `Merges`, `Value`.
  - `process-view.md:17`: the command reads `gate.md`, `tests.md` and the ship-notes at each first-parent commit.
  - Write the decision file (below) with `make next-id P=D` for its id, since D-125 was counted offline here.

### Stage 2: the summary lines and the JSON (AC-3, AC-4)

- **`internal/outcome`**: add `VerifiedTotal` (`Value`, `Merges`, `Reworked`) and `SumVerified([]Merge) []VerifiedTotal`.
  - A merge with an item is `Reworked` when `reworked(root, base, sha, id)` is non-empty. That is computed in `Merges`, once per merge that has an item; a no-item merge never is.
  - The order is merges descending, then value.
- **Text**: one line per value under the table, `<value>: <n> merges, <k> reworked`. The `none` line adds ` (no-item merges are never counted as reworked)`, and it is written whenever a `none` line is.
- **JSON**: `outcomesCmd`'s struct gains `merges` (`[{sha, item, verified}]`, where `item` is `null` when there is no item and `verified` is `[]` for none, never `null`) and `verified_totals` (`[{value, merges, reworked}]`), beside `rows`, `totals` and `note`. They are built from the same `[]Merge` and `SumVerified` the text uses.
- **Tests**:
  - unit: `SumVerified` on hand-built merges, including a `none` merge with an item that is reworked and a no-item one that is not;
  - `mergetest`: `T-049 AC-3 …` reads the lines from the stage 1 fixture plus a `fix(...)` commit on main naming T-1 after its gated merge;
  - `T-049 AC-4 …` decodes `--json` and the global `--json`, checks `merges` against the text table and `verified_totals` against the lines, and checks that `rows`, `totals` and `note` are still present.
- **Leaves alone**: plain `log`, `--raw`, D-025's totals.
- **Docs**:
  - `scenarios/18.md`: the lines and the JSON keys;
  - `development-view.md:60`: `VerifiedTotal`, `SumVerified`;
  - `logical-view.md` Known limits: a no-item merge is never reworked, and `smoke`, `tests` and `verify` carry over from earlier records.

## Decisions to record

### D-NNN: `factory log --outcomes` adds a table of every first-parent commit of the base with how it was verified, and counts rework for each way

**Context**: T-049. D-025 reports done items only. Merges by hand, outage fixes and judged decisions' branches are not seen, and rework of verified work cannot be set against unverified work.

**Decision**:

1. Under D-025's item rows, totals and note, unchanged, `log --outcomes` prints a blank line, then a `MERGE ITEM VERIFIED` table with one row per first-parent commit of the base, oldest first, then one summary line per distinct value. It amends D-025 §2 for this table only (agent's choice of placement: D-025's block and its parsers stay as they are).
2. A row's merged head is the commit's second parent, or the commit itself when it has one parent. Its item is the first whole-segment `[A-Z][A-Z0-9]*-[0-9]+` in its subject that names an item file (`<items_dir>/<ID>.md`) at the commit. With none, the row has no item (agent's choice).
   - So a decision's judge branch and a `UTF-8` in a subject name no item.
   - A filing merge names its item and reads `none`, because the filing merge has no `<ID>/` directory.
3. The four ways are read at the commit's tree from `<items_dir>/<ID>/`:
   - `gate` is `factory pr`'s current pass, with the base tip's `commands.gate` (`tools.GatePass`). The base tip's adapter is used because the report reads one adapter (agent's choice).
   - `tests` is D-025 §5's rule.
   - `smoke` is `smoke_result: pass` in that `gate.md`, current or not.
   - `verify` is `tools.VerifyPassed`: the last `## Verify` section, first line `result: pass`, whether or not the adapter declares `verify:` now (agent's choice).
   They are joined by `+` in that order, or `none`.
4. A merge with an item is reworked when D-025 §4's rule finds a `fix` naming the item in `<merge>..<base>`. A merge with no item never is. Lines are `<value>: <n> merges, <k> reworked`, ordered by merges descending, then value (agent's choice), and the `none` line says `(no-item merges are never counted as reworked)`.
5. `--json` adds `merges` (`sha`, `item` or `null`, `verified` or `[]`) and `verified_totals` (`value`, `merges`, `reworked`) beside `{rows, totals, note}`.
6. `factory retro`'s prompt carries the same text, since it renders with the same function. Whether the outcomes read as empty still counts item rows (agent's choice).

**Consequences**:

- `tests`, `smoke` and `verify` carry over. A later commit that names an already judged item, such as a direct-pushed fix or a second pull request, reads that item's old `tests` (and `smoke` and `verify` if the old records hold them), while `gate`, checked for currentness, does not hold. A rule of "brought by this merge" is a later item.
- The `none` line understates rework of unverified work (no-item merges) and overstates it by filing merges, which share their item's later fixes.
- Under fast-forward merges (`forge: none`) every branch commit is a row of its own.
- The base tip's `commands.gate` is the one compared, so a repository that changed its gate command reads older merges as not gated.

**Supersedes**: nothing; it amends D-025 §2 and §6 for `--outcomes`.

## Verification

- `make test-fast` while working; `go test -count=1 ./internal/outcome ./internal/tools ./cmd/factory/mergetest` per stage.
- `go test -count=1 ./tools/process` (views name the code, scenarios quote real tests, no lost `t.Run` names).
- `make check` before the stage's last commit.
- By hand on this repository:
  - Run `bin/factory --offline log --outcomes`. `bbde514` (T-047) should read `gate+tests+smoke`, `a25a5ab` (`docs/landscape-sixth-read`) should read `-` and `none`, and `5a51e48` should read `none`.
  - Run `bin/factory --offline --json log --outcomes | jq '.verified_totals'` and check that it equals the text lines.
  - Time the command. About 190 rows should take seconds; if it is slower, see the trap below.

## For the build session

- **`outRows` (`cmd/factory/mergetest/outcomes_test.go:114`) assumes the floor note is the last line.** Make it cut at the first blank line. `retro_test.go` compares the prompt with `log --outcomes`' own output, so it follows without changes.
- **`verifySection` returns ok for "none declared".** Do not reuse its `ok` for `verify`. Share the section match through `tools.VerifyPassed` instead.
- **`gateRead` reads the record in the worktree with `git show`.** Split out the pure check and keep `gateRead`'s texts and statuses byte for byte; `prtest` asserts them.
- **Rework per merge costs one `git log <m>..<base>` each.** That is about 150 here, on top of the item rows' own. If the command gets slow, read `git log --format=%H%x00%s <base>` once, keep the `fix` commits by id, and test membership with `git rev-list <m>..<base>` only for ids that have one. Keep file reads on `e.Show` (the batched `cat-file`, T-062), never a `git show` per file.
- **`git log --first-parent --format=%P` prints both parents**, but parent rewriting with path limits would not. Run it without a pathspec.
- **A gotcha for `gotchas.md`**, under "The engine reads git, not your checkout", next to D-025's: `log --outcomes`' VERIFIED carries `tests`, `smoke` and `verify` from an item's earlier records onto any later commit naming it. Only `gate` is checked for currentness.
- **Follow-up item**, filed by the build with `factory file`: "a merge's VERIFIED counts only evidence the merge brought".
- **D-125 was counted from this clone offline.** Take the decision's id with `make next-id P=D` when writing it.
- **Stale docs to fix with the code:**
  - `scenarios/18.md` steps 8 and the Tests list;
  - `development-view.md:60`;
  - `process-view.md:17`, which says it reads `git log` on the base: it now also reads the evidence files at each commit;
  - `cli.go:12`'s usage comment ("each done item's pull request …") should name the merge table.

## Read first

- `docs/decisions/D-025.md`
- `docs/decisions/D-021.md`
- `docs/decisions/D-123.md`
- `docs/architecture/scenarios/18.md`
- `docs/architecture/development-view.md#package-map`
- `docs/architecture/development-view.md#for-the-next-milestones`
- `docs/architecture/logical-view.md#known-limits`
- `docs/architecture/process-view.md#runtime-model`
- `docs/gotchas.md#writing-tests`
- `docs/gotchas.md#the-engine-reads-git-not-your-checkout`
