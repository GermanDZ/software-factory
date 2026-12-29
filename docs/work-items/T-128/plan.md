# T-128 plan: make bench B=replay re-runs merged items of this repository from their parent commits and scores each run with the tests that merged

## Owner questions

None.

## Answers taken

- **A real run is the owner's, at a release** (the item's Scope; D-019 §3, D-129 for judge-eval). Nothing in this item spends money: every test fakes `claude`.
- **Cases are items proved by `cmd/factory` tests** (the item's Notes, drafted there as an agent's choice; recorded in the decision below). The `cmd/factory/*test` packages run the built binary (`cmd/factory/internal/factorytest`), so a held-out test reaches the replayed build through its commands, not its Go names.
- **Arms reuse judge-eval's arm format and overlay** (AC-4 says "as `make judge-eval` does", T-071, D-130, D-131): an arm is a `step` and a `model` (optional `effort`) or a text overlay (optional `replace`); a text arm builds its own `factory` from a copy of the module with the step overlaid.
- **The spec judge's three calls** (`judgments/spec.md`, "For the plan") are answered below as agent's choices: helper files are not carried, and a held-out file that does not compile counts each of its tests failed with cause `build` (decision §4); `benchmarks/replay/` changes the benchmark contract in the same build (decision §7); the make variable is `ARM=`, as the criterion names it (decision §6). The case's repository pushes only to a bare origin in the output directory (decision §2).
- **Nothing here is an owner case of D-005**: no scope change (the tool and ten cases, as Scope says), nothing irreversible, nothing outside the repository (the tool writes only under its output directory, refused inside the checkout by `scratch.OutDir`), no privacy change (the cases are this repository's own history and stay on this machine).

## Facts

- `make bench` takes `B`, `O`, `BUDGET` (default 80), `MAX` (default 200) and runs `go run ./tools/bench -name $(B) -benchmarks $(BENCH_DIR) …`; there is no `ARM` (`Makefile:128-140`). `make judge-eval` names its arms `A=` and refuses `A=` with a `J` other than `tests`/`build` (`Makefile:142-158`).
- `tools/bench` builds a fresh repository from `brief.md` and runs `inception` then `--offline run` (`tools/bench/main.go:36-156`); its `newRepo` makes the bare origin and clone (`tools/bench/main.go:162`), `readLog` reads a repository's run log through `runner.LogPath`/`runner.ReadLog` (`tools/bench/main.go:207`). Its report types are `package main` (`tools/bench/report.go:30-70`), so another tool cannot import them.
- `runner.Report` folds run-log entries into one `Row` per item (steps, first, retries, refused, cost, seconds, tokens) and `runner.Totals` sums them (`internal/runner/report.go:16-40`, `:98`, `:191`).
- `TestBenchmarksAreWellFormed` fails any directory under `benchmarks/` but `judge-eval/` without `brief.md` and an executable `holdout/run` (`tools/process/benchmarks_test.go:334-398`, `judgeEvalDir` at `:373`, `benchmarkProblems` at `:378`); `benchmarks/README.md:5` states that rule. `tools/process/` and `Makefile` are in this adapter's `checks:` (`.claude/factory.yml`, the `checks:` line), so changing either needs a decision naming it (D-117).
- judge-eval already builds case repositories from this repository's history: `main` at a commit pushed from the source's git directory with `-c core.hooksPath=/dev/null … push`, then a clone (`tools/judgeeval/main.go:256-273`); `self` resolves to `git rev-parse --git-common-dir` (`tools/judgeeval/main.go:415-431`). A push sends only the objects reachable from the refs pushed, so the case's origin holds no later commit.
- An arm's step must be one of `ArmSteps = {judge-tests, build}` (`tools/judgeeval/evalcase/arm.go:16`, checked in `Arm.check` at `:61-85`); `LoadArms` reads `<evals>/arms/*.md` only (`:116`). `prepareText` (copy the module, overlay the step, `go test ./steps -update`, build stamped with the baseline's version) and `writeConfig` (the base's adapter with a model arm's `models:` and optionally `forge: none`) are unexported in judge-eval's `package main` (`tools/judgeeval/arms.go:62`, `:130`); a text arm's sessions load its plugin through `FACTORY_PLUGIN_DIR` (`tools/judgeeval/main.go:160-166`); `--config` is passed to every `factory` call of a case (`tools/judgeeval/main.go:397-410`).
- `factory run` takes only `--max` and `--budget`, no item (`cmd/factory/internal/cli/cli.go:473-494`): on a parent commit of this repository it would pick whatever item sorts first, not the case's. `factory step <ID>` runs one step of one item, its before and after tools included (`cmd/factory/internal/cli/cli.go:377-401`, `internal/runner/runner.go:351`).
- With `forge: none` and `merge: self` the merge tool merges locally and pushes to origin (`internal/tools/merge.go:101-102`, `mergeNoForge` at `:190`). Every chosen case's parent adapter says `forge: github` and `merge: self` (`git show <parent>:.claude/factory.yml`), so the replay overrides `forge` with `--config`.
- `scratch.OutDir` refuses an output directory inside the checkout or not empty (`tools/internal/scratch/*.go`, `OutDir` at `:36`, `Checkouts` at `:17`).
- CI clones with `fetch-depth: 0` (`.github/workflows/check.yml:13`), so a test that reads this repository's history (the pinned cases) has it in CI and in an item worktree.
- Item merges on `main` are first-parent merge commits whose subject names the branch (`Merge pull request #N from GermanDZ/<type>/<ID>-…`); 133 such merges (`git log --first-parent --merges origin/main`).
- **The ten cases**, checked with `git` on 2026-12-18 (merge commit, the merge's added `cmd/factory` test files; each item reads `status: pending` at the merge's first parent; no merge changed a `helpers_test.go`, `testmain_test.go`, `cmd/factory/internal/factorytest` file or any other `_test.go` file of a held-out file's package; every criterion of each item is named in those files, but T-092's AC-4, which is named in `internal/dashboard/judged_test.go`):

  | Item | Merge | Own held-out files | Later bug held out (rule of decision §3) |
  |---|---|---|---|
  | T-092 | `5b4a939700fe424b0d321fff518972bbf64b273b` | `cmd/factory/statustest/decisions_test.go` | BUG-029 `e47c68e860036a2bf1dc7ccc8b4eecfafd6cc634`: `cmd/factory/statustest/decisions_none_test.go` |
  | T-097 | `5b22b41459b85a35f588b1047494e8ec8066155d` | `cmd/factory/claimtest/overrule_test.go` | BUG-034 `6596072d994ca6cf3c8380ed5debfc580540d37c`: `cmd/factory/{claimtest,prtest,sessiontest}/hooks_test.go` |
  | T-048 | `af0f4a8959457c4117b1a4ce426b1780c80ab13b` | `cmd/factory/prtest/verify_test.go`, `cmd/factory/statustest/verify_test.go` | BUG-023 `7844ba78b3ca1ed10e05d5db8cef8c733406f893`: `cmd/factory/prtest/template_test.go` |
  | T-107 | `033ab38718704cae4cfb1646c1adfa1357ee9f34` | `cmd/factory/claimtest/claimsingle_test.go` | none |
  | T-108 | `803194039852d9733d090d3e5f5bf0bbfef6e2ba` | `cmd/factory/claimtest/claimundo_test.go` | none |
  | T-096 | `85fbe4c7f51147ca6e5d59489737990d18635ccd` | `cmd/factory/statustest/explain_test.go` | none |
  | T-112 | `fdc19f65b76557fce277d7d7ddaf87c07f424900` | `cmd/factory/claimtest/verdict_test.go`, `cmd/factory/sessiontest/verdict_test.go` | none |
  | T-110 | `3f88f064850d2146a3cd804581f26f19ff66dfb1` | `cmd/factory/sessiontest/timeout_test.go` | BUG-040 (its fix changed lines T-110 wrote in `internal/runner/runner.go`, but added no `cmd/factory` test: listed with no tests) |
  | T-076 | `a2e65f57a8906f008e689519c28b94a4a52da676` | `cmd/factory/statustest/stopcount_test.go` | none |
  | T-044 | `19c6032658bc34ae5eca6adcd217053dfd7a433f` | `cmd/factory/mergetest/checks_test.go`, `cmd/factory/prtest/checks_test.go`, `cmd/factory/statustest/checks_test.go` | none |

- **"Bugs whose fix changed the same files" by file is nearly every bug.** `internal/runner/runner.go`, `cmd/factory/internal/cli/cli.go` and `internal/state/state.go` are in most merges: by file, T-110 collects ten later bugs, T-089 fifteen, T-003 seventeen, almost none of which name the item. By the lines the item's merge wrote (`git blame` at the bug's parent, of the lines its fix changed or removed, against `git rev-list <merge>^1..<merge>`), the ten cases collect the four above; BUG-029's item file names T-092.

## Stages

### Stage 1: the cases, their repositories and the held-out score (AC-2, AC-3)

Adds `tools/replay/` (`package main`): `cases.go`, `prepare.go`, `score.go`, `report.go`, `main.go` and their tests, `benchmarks/replay/cases.yml` (the ten cases above), `benchmarks/replay/README.md`; changes `tools/process/benchmarks_test.go` and `benchmarks/README.md` (decision §7), and the development and physical views. Leaves `tools/bench` and `tools/judgeeval` alone.

- `cases.yml`: `source: self`, `until: <40-hex main commit the cases were pinned at>`, and per case `item`, `merge` (40 hex), `own: [paths]`, `bugs: [{item, merge, tests: [paths]}]`.
- `loadCases` + `checkCase(src, c, until)`: each `merge` is a first-parent merge of `until`'s history whose subject names the item as a whole segment; the item file exists at `merge^1` with `status: pending`; each `own` path is added by the merge and absent at `merge^1`; the bugs are recomputed by decision §3's rule over the first-parent merges in `merge..until` and must equal the pinned list, each `tests` the `cmd/factory/**/_test.go` files that bug's merge added. A mismatch names the case and the field.
- `prepare(src, c, dir)`: `origin.git` bare with only `merge^1` pushed as `main` (no tags, no other ref, hooks off, as `tools/judgeeval/main.go:264-268`), `repo` cloned from it, `user.name`/`user.email` set as `newRepo` does, and `factory.yml` beside them: the parent's adapter with `forge: none` and `merge: self` (and an arm's `models`, stage 2). The item file stays as the parent holds it ("as it was filed"; every pinned item reads `pending` there, which `checkCase` holds).
- `score(src, c, result, dir)`: clones `result` into `dir/score`, writes each held-out file at its path from its commit (`git show <merge>:<path>`, `git show <bug merge>:<path>`), removes any `_test.go` file the result added since `merge^1` that declares a top-level name a held-out file declares (read with `go/parser`; decision §4), and runs `go test -json -count=1 -run '^(TestA|TestB)$' <pkg>` per package. A held-out test is a top-level `func Test…` of a held-out file; it passes when `go test -json` reports `pass` for it; else it is failing with cause `fail`, `build` (the package did not compile) or `missing` (no result for it). Each failing test is labelled `own` or `bug` (with the bug's id).
- `replay -cases benchmarks/replay/cases.yml -out <dir> -reference [-case <ID>]`: no session; scores each case's merge commit itself (the "merged" reference row), writes `report.json` and the table, exit 0 once written (as D-032).

Tests (each a `t.Run` named `T-128 AC-n: …`), on a fixture source repository the test builds with `git` (a tiny Go module with an item file, a feature branch merged with `--no-ff` adding a held-out test file, later commits, a later `fix/BUG-1-…` merge that changes a line the item's merge wrote and adds a test, and a `fix/BUG-2-…` merge that changes only other lines of the same file):

- **AC-2**: `prepare` on the fixture: origin's `main` is `merge^1`; `git rev-list --all` in `origin.git` and in `repo` contains no commit of `merge^1..until`; `git rev-list --objects --all` lists no held-out path and no blob of a held-out file; the item file at `main` equals `git show merge^1:<item>`; the clone's only remote is `origin.git`. Reaches the system as the tool does, through `git` on disk.
- **AC-3**: `checkCase` on the fixture computes BUG-1 and not BUG-2; a pin that omits BUG-1, or lists an own path the merge did not add, is refused naming the case. `replay -reference` on the fixture writes `report.json` whose case has its own test passing and BUG-1's test failing, labelled `bug` with `BUG-1`; `score` of a result that breaks the item's behaviour reports the own test failing labelled `own`; a held-out file that cannot compile reports its tests with cause `build`. Reaches the system through `replay(args, env, stdout, stderr)` and the written `report.json`.
- Not a criterion, but kept: `TestReplayCasesPinned` (in `tools/process/`, beside `TestBenchmarksAreWellFormed`) runs `checkCase`'s git checks on this repository's history for the ten pinned cases, so a pin that drifts fails `make check`. Put the check in a small importable package (`tools/replay/replaycase`) so `tools/process` imports it, as it imports `evalcase`.

### Stage 2: the run, the report and the arms (AC-1, AC-4)

Adds `tools/replay/run.go`, `tools/replay/arms.go`, `benchmarks/replay/arms/` (one model arm, `build-sonnet.md`: `step: build`, `model: sonnet`, so a real run has one to try), `docs/architecture/scenarios/T-128.md`; changes `Makefile` (decision §6), `tools/judgeeval/evalcase/arm.go` (an arm check that takes the allowed steps; `LoadArms` keeps `ArmSteps`), moves `prepareText` and `writeConfig` from `tools/judgeeval/arms.go` to `evalcase` (exported; judge-eval calls them there, its tests unchanged), and updates the views. Leaves `tools/bench`'s `B=shareshed` path unchanged.

- Per case, per arm (baseline first, then each arm, case by case so every case that runs has every arm beside it): `prepare`, then a step loop: `factory --repo repo --config factory.yml --offline --json state <ID>`; while its next is an `sf-` step and the loop has steps and budget left, `factory … --offline step <ID>`; stop at `done`, a next that is not `sf-`, the same state and next after two steps in a row, `MAX` steps (per case and arm), or the budget (all cases and arms; checked before each step; a case not started for the budget is a row `not run: budget`). A step that errors is the case's result, not the tool's failure (D-032). Then `score` the result: origin's `main` when the item reads `done` there, else the item's branch as origin holds it, else the clone's local branch; no branch is a row with no score.
- Report: `report.json` with, per case, per arm: the state reached, the sessions (run-log entries), steps and cost (`runner.Report`/`Totals` over the case's own run log), own passed/total, bug passed/total, the failing tests with kind and cause, and the arm's `overlay` and `step_hash`; the table one row a case with the arms' columns side by side (`state`, `cost`, `own`, `bug`), then a total row per arm. `-reference` adds the `merged` column.
- `ARM=a,b`: arms under `benchmarks/replay/arms/<name>.md`, any step under `steps/` allowed; a model arm writes `models.<step>` into the case's `factory.yml`; a text arm builds `arms/<name>/bin/factory` with `prepareText` and its sessions get `FACTORY_PLUGIN_DIR`. An unknown arm, `baseline`, or one named twice is the usage error before any case runs.

Tests, with a fake `claude` first on `PATH` (dispatching on the brief's first line, as `tools/bench/bench_test.go:53-86` does; it writes a plan, a build that implements the fixture behaviour and names the criterion, and lets the runner's gate, evidence and local merge take the item to `done`), and `TestMain` building `factory` stamped `v0.0.0-replay`:

- **AC-1**: `replay` with the `Makefile`'s flags (read with `make -s -n bench B=replay …` as `tools/process/testload_test.go:16` does, then run in-process with a fixture `-cases`) over a fixture `cases.yml` of two cases: `report.json` and the table have one row a case with the state reached (`done` for one; the other's fake build breaks the behaviour), the sessions and the fake's cost, and own and bug passed/total; nothing is pushed anywhere but the case's `origin.git`. A `make -n bench B=replay ARM=x` dry run names `./tools/replay` and `-arms x`; `ARM=` with `B=shareshed` is refused with the usage line (exit 2).
- **AC-4**: the same two cases with `-arms build-fake` (a model arm in the fixture's arms directory): the fake sees `--model sonnet` on the build's command line only in the arm's sessions; `report.json` has the baseline and the arm for both cases, and the table prints them on one row per case. One text arm case, reusing `prepareText`, checks that the arm's binary is the one its sessions ran (its plugin directory in the fake's environment).

## Decisions to record

Run `make next-id P=D` at the build; `D-223` was free on 2026-12-18.

### D-NNN — make bench B=replay re-runs ten merged items of this repository from their parents and scores each with the command tests that merged and the later bug tests of its lines

**Date**: (the build's) · **status**: proposed · **Accepted by**: (agent's choice)

**Context.** T-128: ShareShed scores 10 of 10 and cannot show a difference; this repository's merged items are cases nobody has to write, on an existing codebase. Arms need a measure to be decided on (docs/reviews/2026-12-09.md).

**Decision.**

1. **Cases** (agent's choice, the item's Notes): items whose merge added `cmd/factory` command-test files naming their criteria, whose merge changed no test helper of those packages, and whose item reads `pending` at the merge's first parent. Ten, pinned in `benchmarks/replay/cases.yml` with an `until` commit: T-044, T-048, T-076, T-092, T-096, T-097, T-107, T-108, T-110, T-112. Command tests reach the build through the binary, so a replay that names its Go code differently is not failed for that; one that words its output differently is, which is the item's criteria speaking.
2. **The case's repository** is a bare `origin.git` holding only the merge's first parent as `main`, pushed from this repository's git directory with no tags and no hooks, and its clone; `--config` overrides the parent's adapter with `forge: none` and `merge: self`, so ship merges locally and nothing reaches a forge. The output directory is outside the checkout (`scratch.OutDir`).
3. **Held-out tests**: the `cmd/factory` test files the item's merge added; and, for each later bug merge up to `until`, the `cmd/factory` test files it added, when its fix changed or removed a line of a non-test file that the item's merge wrote (by `git blame` at the bug's parent). AC-3 says "changed the same files"; by file, `runner.go`, `cli.go` and `state.go` make nearly every bug a bug of every item (T-110 would take ten, T-003 seventeen) and their tests exercise features the replay never had, so the line rule is the reading of "the same files" that measures the item's own work. A bug whose fix added no command test is listed with none.
4. **Score**: a held-out test is a top-level `Test` function of a held-out file, passing when `go test -json` says `pass`; a failing one is `own` or `bug` and `fail`, `build` or `missing`. Helper files are not carried (no pinned merge changed one); a result test file the build added that redeclares a held-out name is removed before scoring. The merge itself is scored as the `merged` reference, with no session, so a bug test that fails on the merge for a reason other than the bug is visible.
5. **The run** steps the one item with `factory step` (`factory run` takes no item, and on a parent commit would pick others), per case and arm, within `MAX` steps per case and `BUDGET` for the whole run, case by case so every case run has every arm beside it.
6. **`ARM=`** (agent's choice): the criterion names it; `make judge-eval`'s `A=` stays. Replay arms are judge-eval's format under `benchmarks/replay/arms/`, overlaying any step; `prepareText` and `writeConfig` move to `evalcase` and both tools call them.
7. **The benchmark contract** (agent's choice): a directory under `benchmarks/` holding `cases.yml` is a replay benchmark, checked for well-formed cases (`TestReplayCasesPinned`), not for `brief.md` and `holdout/run`; `tools/process/benchmarks_test.go`, `Makefile` and `benchmarks/README.md` change with it. This decision names `Makefile` and `tools/process/` for D-117.

**Consequences.** A real run is the owner's (`make bench B=replay [ARM=…] BUDGET=…`); the default `BUDGET` of 80 runs only the first cases, which the report marks `not run: budget`. Sessions run with the operator's file access: a session can read this checkout from disk, which no part of the replay prevents (a known limit; run with `O=` under a directory that does not sit beside the checkout). The held-out set is frozen at `until`; re-pinning is a new decision.

**Supersedes**: none.

## Verification

- Stage 1: `go test -count=1 ./tools/replay/ ./tools/process/ ./tools/judgeeval/...`; `make check`. By hand, once (CPU only, no session): `go run ./tools/replay -cases benchmarks/replay/cases.yml -out "$(mktemp -d)/r" -reference`, one `-case` at a time if a call would pass ten minutes; every case's own tests pass on its merge, and each pinned bug test fails there with cause `fail`. A case whose own tests do not all pass on its merge, or whose bug test does not compile there, is dropped or replaced (rerun the selection of the Facts), and the build says so in `benchmarks/replay/README.md`. Record the reference counts in that README.
- Stage 2: `go test -count=1 ./tools/replay/ ./tools/judgeeval/... ./tools/process/`; `make -s -n bench B=replay ARM=build-sonnet` names `./tools/replay`, `-arms build-sonnet`, the budget and max; `make bench B=replay ARM=x` with an unknown arm exits 2 before any case; `make check`.
- Not run: a real replay (the owner's).

## For the build session

- **The step brief's AC-n list is the item's.** Each AC lands once: AC-2, AC-3 in stage 1; AC-1, AC-4 in stage 2.
- **A plan does not run `go test` of an old tree; the build must, once.** The pins were checked with `git` only. The `-reference` run is what shows each case's own tests pass on their merge; do it before stage 1 ships.
- **Sessions' `factory`.** The case's repository is this repository at an old commit: its `CLAUDE.md` tells a session to run `bin/factory`, which `make build` in a worktree would build from the old tree. Check how briefs name the factory binary and that a session resolves it to the binary under test (put its directory first on the sessions' `PATH`, as `tools/bench` and `tools/judgeeval` arrange for theirs); otherwise a nested `factory verdict` (T-112's tool, absent before it) fails in the old binary.
- **`--config` reaches the runner's tools, not a session's nested `factory`.** A nested call reads `origin/main`'s adapter, `forge: github`; with origin a local bare path `gh` has no GitHub repository to resolve, so nothing reaches the forge, but such a call may fail. judge-eval's build cases live with the same (`tools/judgeeval/main.go:348`); write it as a gotcha under "Running sessions" if a fixture shows it.
- **The parent's gate is `make check` of the old tree**, minutes per gate. Tests never use the real history for a run: their fixture source repository's gate is `go test ./...` of a tiny module.
- **Merge commits by subject.** `checkCase` finds a merge's item by the subject's branch (`(^|/)(T|BUG)-\d+(-|$)`); T-122 and T-095 have no such merge on `main` (merged otherwise), so a bug whose merge is not found is skipped with a note, never guessed.
- **`git rev-parse <ref>:<path>^{tree}` reads `^{tree}` as path** (docs/gotchas.md): list with `git ls-tree`.
- **Development view** rows to add: `tools/replay` and `tools/replay/replaycase` in the package map (`docs/architecture/development-view.md:70-74`), the test-layers row (`:211`), the `make bench` tooling row (`:234`), `evalcase`'s arm check and the moved `prepareText`/`writeConfig` (`:71`, `:74`); the physical view's pieces table gets a replay run's output directory (`docs/architecture/physical-view.md:49`); `benchmarks/README.md` gets a `## replay` section; `CLAUDE.md`'s `make bench B=<name>` gains `[ARM=…]`. The scenario is `docs/architecture/scenarios/T-128.md` (D-052).
- **Stale doc**: `benchmarks/README.md:5` and the test-layers row say every directory but `judge-eval/` needs `brief.md` and `holdout/run`; stage 1 changes both.

## Read first

- `docs/architecture/development-view.md#package-map`
- `docs/architecture/development-view.md#test-layers`
- `docs/architecture/development-view.md#tooling`
- `docs/architecture/development-view.md#for-the-next-milestones`
- `docs/architecture/physical-view.md#the-pieces`
- `docs/architecture/scenarios/19.md`
- `docs/architecture/scenarios/T-071.md`
- `benchmarks/README.md`
- `docs/gotchas.md#writing-tests`
- `docs/gotchas.md#running-sessions`
