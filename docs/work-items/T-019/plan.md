# T-019 plan: The owner sees what happened to each pull request after it opened (time to merge, commits after opening, fixes after the merge), split by whether the tests judge had passed it

## Owner questions

None.

## Answers taken

- **What is measured and its targets**: merged as opened, reworked (with the split for items the tests judge passed) and owner time, derived and never stored, no target enforced (D-019 §3; vision.md:50-51 already names `factory log --outcomes`). No gate on the numbers (D-001, D-019 §4).
- **The command is `factory log --outcomes`**, as the item's criteria and the vision name it. It reads the adapter, the base and the forge, which plain `log` does not (D-013 §3). The plain `log` is unchanged; `--outcomes` is a second report under the same command. Recorded as a new decision that amends D-013 §3 for this flag only (draft below; agent's choice, the item leaves the place to the plan).
- **Rework relies on the commit convention**: `type(scope): description` naming the item (process.md:36), and the id is a whole segment as for branches (process.md:36). The count is a floor, said in the output (item's Notes).
- **The verdict is the tests judge's file** read with `Engine.Verdict` (D-005 §2, D-017), not its currency: see the decision draft for why.
- Everything else below marked "(agent's choice)" is a default this plan takes; none changes scope, safety or privacy (D-005).

## Facts

- `factory log` is dispatched before the adapter is loaded and before the forge lookup is chosen: `cmd/factory/main.go:82-84` (`logCmd`), adapter at `:85`, `--offline` → `lookup` at `:109-112`. `--outcomes` therefore needs its own branch after `loadAdapter` (or `logCmd` gains the adapter and offline flag).
- `logCmd` parses `--raw` and `--json` and refuses both together: `cmd/factory/main.go:285-297`; the global `--json` is the same flag (`:289`). The table writer is `logReport`, `:330-344`.
- The run log report is `runner.Report`/`Totals`/`Row` (`internal/runner/report.go:14-31`, `:58-115`); outcomes needs none of it and reads no run log.
- The forge's read side today is one call per branch, `state.GitHubPR` (`internal/state/state.go:726-744`): `gh pr list --state all --head <branch> --json number,state,url --limit 1`. It carries no dates and no commits. `state.PR` (`:93-98`) has `Number`, `State`, `URL`. `forge.go:23-30` says "the read side stays `state.PRLookup`".
- `gh pr list --state merged --json number,url,createdAt,mergedAt,mergeCommit,headRefName,headRefOid,commits` works against this repository's GitHub (checked 2026-11-10): `mergeCommit.oid` is the base's merge commit, `commits[].committedDate` dates each commit. `gh pr list`'s default `--limit` is 30.
- The adapter's forge is `github` (default) or `none`: `internal/adapter/adapter.go:49-53`, default at `:150-151`; `noForge` is `internal/tools/forge.go:33-50`.
- Items at the base: `items.LoadRef(root, ref, dir)` (`internal/items/items.go:97`). `Engine.Show(ref, path)` reads a file at any ref (`internal/state/state.go:308`); `Engine.Verdict(ref, id, "tests")` reads and parses `judgments/tests.md` there (`:467-481`), a broken file counting as none.
- The tests verdict's currency is `OnlyItemsChangedSince(sha, ref)` (`internal/state/state.go:529-531`), which goes stale on a base merge (gotchas.md, "A tests verdict stays current ..."). `factory gate` merges the base into the branch at ship (gotchas.md, `factory gate`), so a passing verdict is routinely stale at the merged head.
- Every merge to this repository's main is a GitHub merge commit (`git log origin/main`: "Merge pull request #N from ..."), so `git log --first-parent origin/main -- docs/work-items/<ID>.md` lists the merge that brought each change to the item's file.
- Checked by script on 2026-11-10 against `origin/main`: the first first-parent commit at which `T-001.md` reads `status: done` is `82ddbe5` (PR 13), and `4713978 fix(adapter): ... (T-001)` is in `82ddbe5..origin/main`; for T-015 it is `b65beb9` (PR 1) and `a72f944 fix(process): ... (T-015)`. No other done item checked (T-009, T-012, T-013, T-017, BUG-006) has a fix naming it after that commit; their own fix commits (`f86aab4` for BUG-006, `3711755` for T-013, ...) are ancestors of their merge. This reproduces the item's "two fixes followed merged items (pull requests 17 and 18)".
- A filing pull request (`docs/<ID>-file`, e.g. PR 26 `docs/BUG-008-file`) adds the item as `pending`, and a rework pull request is named after the item it fixes (`fix/T-001-judges-default`, PR 17; `fix/T-015-skip-nested-modules`, PR 18). So "the item's pull request" cannot be found by branch name: both would match.
- `state.Engine.claim` matches an id as a whole segment of a branch name (`internal/state/state.go:220`); there is no subject matcher yet.
- `cmd/factory` tests run the binary `TestMain` built (`cmd/factory/log_test.go:22-25`), in clones of a bare origin (`logClone`, `:40-53`); a fake `gh` goes first on `PATH` from an absolute directory via `toolsPathDir` (`cmd/factory/ship_test.go:694-700`). Helpers are named per file (development-view.md, Known limits).
- The development view lists every package and `tools/process/architecture_test.go:37` (`TestDevelopmentViewNamesEveryPackage`) fails on one it does not name; scenarios quote real test names (`:132`).
- The vision's measures table already points at this command: `docs/vision.md:50-51`. scenarios.md:435 lists T-019 as planned ("A report derived from the forge and the base's log").

## Stages

### Stage 1: the rows (AC-1, AC-2)

Adds:

- `internal/outcome/outcome.go` (new package; agent's choice, beside neither `runner`, whose report is the run log's, nor `state`, which derives states): `Row`, `Rows(e *state.Engine, merged []PR) ([]Row, error)`, `PR` (number, url, created, merged, merge commit oid, head oid, commit dates), `Forge func() ([]PR, error)` and `GitHub(root string) Forge`.
  - **Which items and which merge.** A row per item that the base holds as `status: done`. Its merge `M` is the first commit of `git log --first-parent --reverse <base> -- <items_dir>/<ID>.md` at which the file reads `status: done` (parsed with `items`, not a grep). A filing pull request never sets done, so it is never an item's merge; a later rework pull request named after the item comes after `M`.
  - **Its pull request.** From one `gh pr list --state merged --limit 1000 --json number,url,createdAt,mergedAt,mergeCommit,headRefOid,commits` call: the pull request whose `mergeCommit.oid` is `M`, or else the first first-parent commit after `M` that is a merged pull request's merge commit (a rebase merge, where the done commit precedes the last rebased commit). None found: hours and commits are dashes, the row stays.
  - **Hours** = `mergedAt − createdAt` in hours, one decimal. **Commits after opening** = the pull request's commits whose `committedDate` is after `createdAt` (a gate's base merge after opening counts: it is a change the owner reviews again).
  - **Reworked**: the commits of `git log --format=%H%x00%s M..<base>` whose subject's type is `fix` (`^fix(\([^)]*\))?!?:`) and which name the id as a whole segment (`(^|[^A-Za-z0-9])<ID>([^A-Za-z0-9]|$)`, so `T-1` never matches `T-15` or `ST-1`). The row names the oldest such commit (short sha and subject) and counts the others; `--json` lists all shas.
  - Offline (`--offline`) or `forge: none`: `Forge` is nil, no `gh` runs, hours and commits are dashes, rework is still read from git; exit 0. A `gh` that fails is a note on stderr (`factory: pull requests not read: <err>`) and the same dashes, never exit 1 (agent's choice: the git half is still worth printing).
- `cmd/factory/main.go`: `log --outcomes` loads the adapter and builds the engine (with `--fetch` honoured like other commands), chooses `outcome.GitHub(*repo)` when online and the forge is `github`, and prints `ITEM  PR  HOURS  AFTER  REWORKED` with one row per item ordered by `M`'s committer date then id, and below it the line `reworked counts only fix commits that name the item: a floor.` `--outcomes` with `--raw` is a usage error. Plain `log`, `--raw` and `--json` without `--outcomes` are untouched.
- Tests:
  - `internal/outcome/outcome_test.go`: the subject matcher on `fix(state): x (T-1)`, `fix: T-1`, `fix(T-1)!: x` (match), `fix(state): x (T-15)`, `feat(state): x (T-1)`, `Merge pull request #3 from x/fix/T-1-y`, `fixup! fix: T-1` (no match). Name "T-019 AC-2: ... T-1 is not reworked by a fix naming T-15".
  - `cmd/factory/outcomes_test.go` (helpers `out*`): a clone of a bare origin where T-1 and T-15 are filed (a filing merge), built on branches and merged with `git merge --no-ff` setting `status: done`, then a `fix(x): y (T-15)` commit on main and one `fix(x): z (T-1)` on T-1's branch before its merge. A fake `gh` first on `PATH` answers `pr list --state merged` with pull requests whose `mergeCommit.oid` are the fixture's merge commits, one with a commit dated after `createdAt`. The real binary's `log --outcomes`: T-1 and T-15 rows with hours and after-opening counts; T-15 reworked naming the fix, T-1 not (its own pre-merge fix and T-15's both excluded); the filing pull request in the fake's answer is no row. `--offline log --outcomes` and an adapter with `forge: none`: dashes, rework unchanged, exit 0, and the fake `gh`'s log empty. Names "T-019 AC-1: ..." and "T-019 AC-2: ...".
- Docs (same commit): development-view.md (package map, `cmd/factory` table, test table), process-view.md (`log --outcomes` row: reads the adapter, git and one `gh` call; failure table: offline, `gh` fails), physical-view.md (offline invariant), logical-view.md extension point "A forge" gains `outcome.Forge` for the merged list, scenarios.md (a scenario for the report, move T-019 out of planned), gotchas.md (below), and the decision.

Leaves alone: `runner.Report`, the run log, `state.PRLookup`, `Engine.Of`, every state and step. No totals, verdict column or JSON yet (stage 2); `--json` with `--outcomes` is a usage error in this stage (agent's choice, so stage 1 never prints a shape stage 2 changes).

### Stage 2: the verdict, the totals and JSON (AC-3, AC-4)

Adds:

- `internal/outcome`: `Row.TestsPassed bool` = `Engine.Verdict(M, id, "tests")` reads `verdict: pass` (case and space folded as `tested` does); fail, no file, or a file that does not parse is not passed. Read at `M`, whose tree is the merged branch's (for a merge commit, the same file as at its second parent; for squash or fast-forward, the only commit there is), so it works offline. `Totals(rows)`: `merged_as_opened` (rows with a pull request and 0 commits after opening) over rows with a pull request, `reworked` over all rows, each as `{n, of}` for all, for `tests_passed` and for `not_passed`.
- `cmd/factory/main.go`: a `TESTS` column (`pass` or `-`), and under the rows: `merged as opened  n/m  (tests passed n/m, not passed n/m)`, `reworked  n/m  (...)`, then the floor line. Offline, merged as opened is `-` (no pull request read), reworked still counts. `--outcomes --json` (or the global `--json`) prints `{"rows": [...], "totals": {...}, "note": "..."}`, indented, `rows` `[]` never `null`.
- Tests: `cmd/factory/outcomes_test.go` extends stage 1's fixture with a `judgments/tests.md` `verdict: pass` on T-1's branch and none on T-15's: the totals line reads `merged as opened 1/2 (tests passed 1/1, not passed 0/1)` and `reworked 1/2 (tests passed 0/1, not passed 1/1)` (or whatever the fixture yields, asserted exactly), and offline merged as opened is `-`. "T-019 AC-3: ...". `--json`: decode into the rows and totals and compare with the table's numbers; no pull requests and no done items print `"rows": []`. "T-019 AC-4: ...". `internal/outcome/outcome_test.go`: `Totals` on hand-built rows with the split.
- Docs: the scenario, the development view's `cmd/factory` row and the decision's §4 if the shape moved.

Leaves alone: the stage 1 columns and what they mean; the run log report.

## Decisions to record

Take the id with `make next-id P=D` right before writing (stage 1). Status `proposed`.

> **D-0NN — `factory log --outcomes` reports each merged item's pull request and the fixes after it, from git and the forge**
>
> **Context**: D-019 §3 adds merged as opened, reworked (split by the tests verdict) and owner time, each derived, none stored. D-013 §3 says `log` reads no work items and no adapter. The item's criteria name `log --outcomes`.
>
> **Decision**:
> 1. `factory log --outcomes` is a second report under `log`. It loads the adapter and reads the base and the forge; plain `log` keeps D-013 as written. It never reads the run log. `--raw` with `--outcomes` is a usage error. (agent's choice)
> 2. A row is an item the base holds as done. Its merge is the first first-parent commit of the base at which its file reads `status: done`. A filing pull request is never that commit, and a rework pull request named after the item comes later, which is why the pull request is matched by merge commit, never by branch name. (agent's choice)
> 3. The pull request is the merged one whose merge commit is that commit, or the first first-parent commit after it that is a pull request's merge commit (rebase merges), from one `gh pr list --state merged` call. Hours run from `createdAt` to `mergedAt`; commits after opening are its commits committed after `createdAt`, a gate's base merge included. Offline, with `forge: none`, or when `gh` fails, those columns are dashes and the command exits 0. (agent's choice)
> 4. Reworked: a commit in `<merge>..<base>` whose subject has type `fix` and names the id as a whole segment. The row names the oldest; the output says the count is a floor. Reverts and fixes that do not name the item are not counted. (agent's choice)
> 5. Passed by the tests judge: the merge commit's `judgments/tests.md` reads `verdict: pass`, whether or not it is current at the merged head. The gate merges the base after the judge, which makes most passes stale by D-017's rule, and what this measures is whether the judge passed the work, not whether the head is the one it judged. (agent's choice)
> 6. `--json` prints `{rows, totals, note}`, unlike `log --json`'s bare array (D-013 §5), because the split totals are what the measure is and a script should not re-derive the split. (agent's choice)
>
> **Consequences**: one `gh` call per report (up to 1000 merged pull requests; a repository with more reads dashes for the oldest). Items done before the tests judge existed (T-009) count as not passed, which dilutes the not-passed group until history grows. No state, step, adapter field or gate is added.
>
> **Supersedes**: nothing; it amends D-013 §3 for `--outcomes` only.

## Verification

- Stage 1: `go test -count=1 ./internal/outcome ./cmd/factory -run 'Outcome'`, then `make check`. By hand on this repository: `make build && bin/factory --fetch log --outcomes` lists the done items; T-001 reads reworked by `4713978` and T-015 by `a72f944`, no other row is reworked; PR numbers and hours match `gh pr list --state merged`. `bin/factory --offline log --outcomes`: same rows, dashes in PR, HOURS and AFTER, exit 0.
- Stage 2: the same test commands; `make check`. By hand: `bin/factory log --outcomes` totals; items shipped after T-009 (e.g. T-013, T-017, T-022) read `pass` in TESTS; `bin/factory log --outcomes --json | jq '.totals'` matches the table; `bin/factory --json log --outcomes` is the same output.

## For the build session

- **Don't find an item's pull request by branch name.** Rework branches carry the reworked item's id (`fix/T-001-judges-default`, PR 17), and so do filing branches (`docs/BUG-008-file`). Match on the merge commit. Gotcha for gotchas.md.
- **`gh pr list` returns 30 by default**: pass `--limit`. Its `commits` field is per pull request and GitHub may cap it at 100; a pull request with more under-counts. Gotcha.
- **A tests verdict is stale at most merged heads** because `factory gate` merges the base after the judge: don't reuse `tested`'s currency rule for the split (decision §5).
- **`git log --first-parent -- <path>` on a merge commit diffs against the first parent**, which is what makes the merge, not the branch commit, the first done commit here. Under fast-forward merges (`forge: none`) the first-parent chain runs through the branch, so the done commit is the branch's own `docs(<ID>): done`, and a `fix` on the branch after it counts as rework. Write it as a known limit in the logical view.
- **The fake `gh`** in `ship_test.go` answers anything it does not know with nothing and exit 0 (gotchas.md); outcomes' fake must answer `pr list --state merged` itself, or the test passes on dashes. Use its own fake, not `shipFakeGH`, and a `GH_LOG` to assert offline runs none.
- **`cmd/factory` test helpers are per-file** (`out*` in `outcomes_test.go`) so parallel branches compile together; `toolsPathDir` from `tools_test.go` can be reused.
- **Stale doc**: process-view.md:13 and development-view.md:85 say `log` reads "no adapter, no engine": true only without `--outcomes` once stage 1 lands; scenarios.md:435's planned row moves into a scenario.
