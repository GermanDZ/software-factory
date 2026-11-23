# T-082 plan: This repository declares its product directory and its stage and data commands, so a study can walk the factory as its owner, a session, an adopting repository and a reviewer would

## Owner questions

None.

## Answers taken

- The loop pilots on this repository, observed: D-140 §6, §8 (accepted). `filings` stays unset, so it reads 0 (D-141 §1); raising it is the owner's, after T-081's number (the item's Scope).
- The stage and data commands are the repository's, run by the runner with `/bin/sh -c` in an export of the base's tree, with `FACTORY_STAGE` and `FACTORY_SEED` set: D-144 (T-079), as built in `internal/runner/walk.go`.
- `product.dir` joins `checks:` (D-140 §5.8, D-117 §1, §7): the item's Notes, kept; the edit to `.claude/factory.yml` is itself under `checks:`, so the decision this item adds names both paths.
- AC-5 is `[tried]` (D-085): it is read from the base after the merge and spends money. No stage builds it; it ships open.
- Every call below is the agent's choice, written in the draft decision (D-005: none changes scope, safety or privacy past what D-140 accepted):
  - **The stage is a shell script, not `internal/gitfixture`** (the item's Notes say gitfixture). `gitfixture` is test-only and takes a `testing.TB` (Facts); the stage runs in an export with no test binary. `tools/stage/stage.sh` builds the seed with plain git, as `tools/smoke/smoke.sh` does. The Notes' intent (a repository built the way the command tests build theirs) is kept by copying their shapes (a plan, a test naming the criteria, a questions verdict), not their code.
  - **The test reads the stage's known seeds from its refusal**, not from the script's source: AC-3's message names them, and AC-6 compares that list with process.md's `## Seeds`. No coupling to the script's internals.
  - **`## Seeds` is unnumbered**, after §9: AC-6 names the heading `## Seeds`, and its anchor is then `docs/process.md#seeds` for `read_first`.
  - **`docs/product/README.md` is committed with the adapter**, so `checks:`'s new entry names a tracked file (`TestThisRepositoryNamesItsChecks` requires it) and `product.Load` reads `Found`. `product.Files` reads only `personas/` and `journeys/`, so a README is neither a persona nor a journey and does not count as study design's change.
  - **`make stage` refuses an unset `FACTORY_STAGE` or a non-empty one**, and checks the seed before building anything, so a refusal leaves the directory empty (AC-3).
  - **Stage layout**: `$FACTORY_STAGE/factory`, `$FACTORY_STAGE/origin.git` (bare) and `$FACTORY_STAGE/repo` (the clone, with a local `user.name`/`user.email` so a walker's commit works). The stage prints `cd "$FACTORY_STAGE/repo" && ../factory --help` and the clone's path; that output is what the walk's prompt carries (`walk.go`'s `staged`).
  - **The seed's adapter leaves `judges:` unset** (every judge, owner included, as an adopting repository gets), so the proposed decision is a row and `needs-owner` comes from a current questions verdict `owner` on a plan with an open question.

## Facts

- The walk runs `commands.stage` in `src`, an export of the base's tree with no `.git`, with `FACTORY_STAGE=<empty temp dir>` and `FACTORY_SEED=<journey's seed>`, and fails the walk on a non-zero exit: `internal/runner/walk.go:170`, `:173` to `:180`. So `make stage` runs from an export: the Makefile's `$(HERE)` resolves there, and `go build` must not need VCS (`-buildvcs=false`, as `tools/smoke/smoke.sh:13`).
- The walker's session runs in `$FACTORY_STAGE` and reads `record.md` there; the stage's output goes into the prompt: `internal/runner/walk.go:187` to `:188`, `:196`.
- `commands.product_data` runs after the session in `src` with the same variables, and its stdout is the data file; a failure is recorded, not fatal: `internal/runner/walk.go:215` to `:225`.
- An empty `seed` reaches the stage as `FACTORY_SEED=` (a journey's `seed` is optional): `internal/product/product.go:63`, `internal/runner/walk.go:173`.
- `internal/gitfixture` is test-only: "Only tests import it", and `Copy` takes a `testing.TB`: `internal/gitfixture/gitfixture.go:1` to `:6`, `:44`. The item's Notes ("built with ... `internal/gitfixture`") cannot hold for a script run in an export.
- `tools/smoke/smoke.sh` already builds the binary into a temp directory, scrubs `GIT_CONFIG_COUNT`, its pairs and `GIT_CONFIG_PARAMETERS` (a session's push lock), sets an identity, and seeds a bare origin and a clone with an adapter and one item: `tools/smoke/smoke.sh:12` to `:45`. `tools/smoke/smoke_test.go:82` pins the scrub.
- A runner session's environment sets `remote.origin.pushurl` to nowhere through `GIT_CONFIG_COUNT`: `internal/runner/runner.go:1397`. Environment config outranks the clone's own `.git/config`, so inside a walk a persona's push to the staged origin (`factory claim`) is refused.
- The run log is `<git common dir>/factory/runs.jsonl` of the clone the factory runs in: `internal/runner/runner.go:1470` to `:1486`. A fresh staged clone has none.
- `--json` is a global flag: `cmd/factory/internal/cli/cli.go:105`.
- `checkProduct` refuses a set `product:` with an empty, absolute or `..` dir, `repeats` below 1, `filings` outside 0..5; `defaults()` fills `repeats: 2`, `filings: 0` when nil: `internal/adapter/adapter.go:241` to `:262`, `:567` to `:575`.
- `product.Load` reads `Found` from the directory's tree at the ref; a missing directory loads empty: `internal/product/product.go:73` to `:77`.
- `TestThisRepositoryNamesItsChecks` fixes this repository's `checks:` to exactly `Makefile, tools/process, steps/judge-*.md, .claude/factory.yml` and requires each to match a tracked file: `tools/process/checks_test.go:20` to `:36`. Adding `docs/product` breaks it until the list grows and a file is tracked there.
- `TestReadFirstSets` requires every `read_first` key to be `all` or a step and every entry to resolve: `tools/process/readfirst_test.go:59` onward. A `study` key and `docs/process.md#seeds` resolve only once `## Seeds` is on the same tree.
- `read_first.study-design` names only `docs/vision.md`, with the comment "product: waits for T-082 (D-141 §7)": `.claude/factory.yml` (the `study-design:` key). There is no `study:` key yet.
- D-141 §7 says this adapter names no `product:` "until T-078 merges its first personas and journeys": `docs/decisions/D-141.md:21`. This item sets `product:` before any persona exists (personas are `study-design`'s, after the merge), so §7 needs superseding; `docs/gotchas.md:35` already says "until T-082".
- `steps/study-design.md:62` gives `e.g. empty` as a seed example; AC-3 refuses `empty` here. The step is every repository's; this repository's list reaches the design session through `read_first` (the item's Notes).
- A needs-owner item with the owner judge running stays `needs-owner` while no owner verdict is current: `internal/state/state.go:1950` to `:1976`; fixtures for a questions verdict: `internal/state/state_test.go:374` (`TestQuestionsJudge`).
- `make smoke` and `tools/smoke` are described in `docs/architecture/development-view.md:69` and `:206`; the walk's commands in `docs/architecture/physical-view.md:70`; the Makefile's `.PHONY` and targets in `Makefile:13`, `:44` to `:47`.
- The next free decision id at planning time is D-147 (`make next-id P=D`); take it again in the build.

## Stages

### Stage 1: `make stage` and the `roadmap` seed (AC-1, AC-3, AC-6)

Adds `tools/stage/stage.sh`, `tools/stage/stage_test.go` (a test-only package with `TestMain` from `testgit.Main`, as `tools/smoke`), the `stage` target in the `Makefile` (`@sh $(HERE)/tools/stage/stage.sh`, in `.PHONY`), and process.md's `## Seeds` section (after §9: what a seed is, that `FACTORY_SEED` unset or empty means `roadmap`, and a list with one bullet per seed, `` - `roadmap`: <what it holds> ``).

The script: refuse an unset or non-empty `FACTORY_STAGE` and a seed it does not know (`stage: unknown seed "<name>"; known seeds: roadmap`, exit 2) before writing anything; scrub the git config variables as `smoke.sh` does; `go build -buildvcs=false -trimpath -o "$FACTORY_STAGE/factory" ./cmd/factory` from the script's repository; build `origin.git` and `repo`, with the seed's adapter (`forge: none`, `decisions: docs/decisions`, `judges:` unset) and items reading ready, planned, building, built, needs-owner and done, and one proposed decision, each branch pushed; print how to run the binary in the clone. Leaves `smoke.sh` alone (a shared helper would change the gate's smoke for nothing).

The test reaches the system as a walk does: it copies the checkout's tracked files (`git ls-files -z`) into a temp directory outside the checkout, with no `.git`, and runs `make -C <copy> stage` with `FACTORY_STAGE` a fresh temp directory.

- `T-082 AC-1`: `FACTORY_SEED=roadmap`; the stage holds an executable `factory`; `factory --json status --all` run in `repo` (with `--offline`) decodes and names at least four distinct states; stdout names `repo` and the binary; walking the stage finds no `*.go` file, no `steps/` or `skills/` directory, and no `docs/process.md`, `docs/design.md`, `docs/vision.md` or `docs/architecture` (the clone's own `docs/work-items` and `docs/decisions` are the seed's, and allowed).
- `T-082 AC-3`: `FACTORY_SEED=empty` exits non-zero, its output names `roadmap`, and the stage directory is empty; unset and `FACTORY_SEED=` each stage and the states match AC-1's run.
- `T-082 AC-6`: reads `## Seeds` from `docs/process.md` (bullets' first backticked name), compares the set with the names AC-3's refusal lists, and runs the stage once per name, each exiting zero.

Run the staging subtests in parallel; each `make stage` is a cached `go build` plus a few dozen git commands.

### Stage 2: `make product-data` (AC-2)

Adds `tools/stage/data.sh`, the `product-data` target in the `Makefile`, and a subtest in `tools/stage/stage_test.go`. The script refuses an unset `FACTORY_STAGE` or one with no `repo`; scrubs git config as Stage 1; prints, under one heading each: `factory --offline --json status --all` run in `repo`; `git -C origin.git for-each-ref refs/heads` with each branch's sha and subject; `git -C origin.git log --all -n 20 --format=...`; and `repo`'s run log (`git -C repo rev-parse --git-common-dir`/`factory/runs.jsonl`), or the line `no run log` when there is none. It never fails on an empty log.

- `T-082 AC-2`: stage as AC-1 (copied tree), run `make -C <copy> product-data` with the same `FACTORY_STAGE`; the output holds JSON the test decodes as status rows, the origin's `main`, and `no run log`; then run the staged `factory claim <a ready item>` in `repo` and `product-data` again; its output names `feat/<ID>-` (the claim's branch, now on the origin).

Leaves the walk's runner alone: it already snapshots whatever the command prints.

### Stage 3: the adapter and the docs (AC-4; AC-5 ships open)

Changes `.claude/factory.yml`: `product: {dir: docs/product}` with no `filings`; `commands.stage: make stage`, `commands.product_data: make product-data`; `checks:` gains `docs/product/`; `read_first.study-design` gains `docs/process.md#seeds` (and its comment loses "waits for T-082"); a new `read_first.study` with `docs/process.md#seeds`. Adds `docs/product/README.md` (what lives there, that `factory study-design` writes personas and journeys and the owner merges them, that studies land under `studies/`). Updates `tools/process/checks_test.go`'s `want` list. Writes the decision (below). Updates `CLAUDE.md`'s Commands line (`make stage`, `make product-data`, with `FACTORY_STAGE`/`FACTORY_SEED`), `docs/architecture/development-view.md` (a `tools/stage` package row beside `tools/smoke`, and `make stage`/`make product-data` rows beside `make smoke`), `docs/architecture/physical-view.md:70` (this repository's stage: the binary and a seeded bare origin and clone, no source), a scenario `docs/architecture/scenarios/T-082.md` (a study's walk staging this repository), and `docs/gotchas.md:35` (this repository now declares `product:`).

- `T-082 AC-4`: a test in `tools/process` (`product_test.go`) loads `.claude/factory.yml` with `adapter.Load` and asserts `Product.Dir == "docs/product"`, `Commands["stage"] == "make stage"`, `Commands["product_data"] == "make product-data"`, and that the file's raw YAML sets no `filings` under `product:` (decode `product:` as a `map[string]any` and check the key is absent; after `defaults()` `*Filings` is 0 either way, so the parsed adapter alone cannot tell).
- `T-082 AC-5 [tried]`: no test; it ships `waiting for a try`, closed by a person's record after `factory study-design` and the first `factory study` at a release.

Leaves `steps/study-design.md` alone (its `e.g. empty` is every repository's example), and every runner and engine file.

## Decisions to record

### D-147 — This repository stages itself as a built binary and a seeded bare origin and clone, from seeds listed in process.md; its adapter names `product:` before any persona exists

**status**: proposed. Origin: T-082's plan, from the item's draft decisions (its Notes). Every point is the agent's choice under D-005.

**Context**: D-140 §8 pilots product feedback on this repository; a walk needs the product staged without its source and its data read after (D-144). `make smoke` seeds one item; a persona needs a repository with work waiting, in flight and done. D-141 §7 held `product:` back until personas exist, but `factory study-design` refuses with no `product:` (D-143), so the adapter has to name it first.

**Decision**:

1. `make stage` (`tools/stage/stage.sh`) builds `factory` from the tree it runs in into `$FACTORY_STAGE`, and makes `$FACTORY_STAGE/origin.git` (bare) and `$FACTORY_STAGE/repo` (its clone) from the seed `$FACTORY_SEED` names, with plain git, as `make smoke` does (agent's choice; the item's Notes named `internal/gitfixture`, which is test-only). It holds no source, test, step or `docs/` of this repository: a walker meets the factory as an adopter does, through the binary and `--help`.
2. One seed, `roadmap`: an adapter with `forge: none`, a decisions directory and every judge, items reading ready, planned, building, built, needs-owner and done, and one proposed decision. A seed is added by the item that adds the journey needing it.
3. The seeds are listed in process.md's `## Seeds`, which `read_first` names for `study-design` and `study`. An unset or empty `FACTORY_SEED` is `roadmap`; a name the script does not know is refused before anything is written, naming the known seeds. A test keeps the list and the script equal.
4. `make product-data` prints the staged clone's `factory --json status --all`, the origin's branches and last commits, and the clone's run log.
5. A session persona's journeys run `factory brief`, never `factory step` or `run`: a walk that starts sessions of its own spends past its budget, and the brief is what a session receives. Inside a walk the runner's push lock (`remote.origin.pushurl`, D-096) also refuses a push to the staged origin, so a journey that needs `factory claim` to push meets that as a finding, not a fault of the stage.
6. This repository's adapter names `product: {dir: docs/product}`, `commands.stage: make stage` and `commands.product_data: make product-data`, and no `filings` (0, observed, D-140 §6). `docs/product/` joins `checks:` (D-140 §5.8), with `docs/product/README.md` tracked so the entry names a file; this decision names `.claude/factory.yml`, `Makefile` and `docs/product/` for D-117.

**Consequences**: `factory study-design` can run on this repository once this merges; `make test` stages the seed a few times (a cached build each). A walk of this repository costs its session and a `go build`.

**Supersedes**: D-141 §7 (the adapter names `product:` before T-078's personas and journeys merge).

## Verification

- `make test-fast` while working; `go test -count=1 -run 'T-082|Stage|Product' ./tools/stage ./tools/process -v` for the item's tests.
- `go test ./tools/process` after Stage 3 (checks, read_first, conformance: every AC named, the `[tried]` one skipped).
- By hand, after Stage 1: `d=$(mktemp -d); FACTORY_STAGE=$d FACTORY_SEED=roadmap make stage; cd $d/repo && ../factory status --all` reads the six states and the decision row; `ls -R $d | grep '\.go$'` prints nothing. `FACTORY_SEED=empty make stage` with a fresh empty `FACTORY_STAGE` exits non-zero naming `roadmap`, and the directory stays empty.
- By hand, after Stage 2: `FACTORY_STAGE=$d make product-data`; `cd $d/repo && ../factory claim <ready id>`; again `make product-data` names the branch.
- After Stage 3: `bin/factory journeys` exits 0 with no journeys; `bin/factory evidence T-082` shows `## Checks changed` for `Makefile`, `.claude/factory.yml` and `docs/product/README.md`, each naming the new decision.
- `make check` before handing to ship (the gate runs the new `tools/stage` tests).

## For the build session

- **`internal/gitfixture` cannot build the seed**: test-only, `testing.TB`. Write the seed in the shell script; copy the state shapes from the command tests, not their code.
- **Scrub the git config environment in both scripts** as `smoke.sh` does (`GIT_CONFIG_COUNT`, `KEY_n`/`VALUE_n`, `GIT_CONFIG_PARAMETERS`), and set `GIT_CONFIG_GLOBAL=/dev/null GIT_CONFIG_NOSYSTEM=1` and an identity, or a gate under a runner session refuses the seed's pushes (T-050, T-073). Write a local `user.name`/`user.email` into `repo/.git/config` too, so a walker or the AC-2 test can commit there.
- **A walker's push to the staged origin is refused** by the session's `remote.origin.pushurl` (`runner.go:1397`); the stage must not undo it (D-096). Say it in D-147 and the scenario; AC-2's claim runs outside a session, so its test passes.
- **`make stage` runs in an export with no `.git`**: `go build -buildvcs=false`; never call `git describe` or `git -C $(HERE)` from the script. The Makefile's `VERSION` is a lazy `=`, so it is not evaluated by `stage`. Test from a copy of the tracked files, not the checkout, or a dependence on `.git` passes the test and fails the walk.
- **Check the seed before building**: AC-3 wants the stage directory empty after a refusal; a `go build` first would leave the binary.
- **`needs-owner` with the owner judge running** needs a questions verdict `owner` that is current for the plan's blob (the verdict pins the plan after the judge's edit, gotchas "The engine reads git"); the spec judge's verdict pins the item blob after the claim commit. Build each branch and read `factory --offline status --all` in the clone to confirm the six states before writing the test's expectation; the test asserts at least four distinct states, not the exact six, so a later engine change to a route does not break the stage.
- **The proposed decision row** needs `decisions:` set in the seed's adapter and the owner judge running (`judges:` unset): gotchas "A decision is a row only where `decisions` is a directory and `owner` runs".
- **`TestThisRepositoryNamesItsChecks` and `TestReadFirstSets`** fail on Stage 3's adapter edit unless `docs/product/README.md`, the test's `want` list and process.md's `## Seeds` are on the same tree. Stage 1 adds `## Seeds`; Stage 3 must come after it.
- **AC-4 "sets no `filings`"** is invisible after `adapter.Load` (defaults fill 0); read the raw YAML for the key.
- **Stale after the build**: `docs/gotchas.md:35` ("until T-082 (D-141 §7)"), the `.claude/factory.yml` comment "product: waits for T-082 (D-141 §7)", `docs/architecture/physical-view.md:70` (name this repository's stage), `docs/architecture/development-view.md:69`, `:206` (add `tools/stage` and the two targets), `CLAUDE.md`'s Commands line.
- **A `## Seeds` heading outside the numbered sections**: check `tools/process/process_test.go`'s `section` helper and any test that walks process.md's headings before choosing the place; keep the anchor `#seeds`.
- **`steps/study-design.md:62`'s `e.g. empty`** stays: editing a step means `make skills` and changes every repository's step for this one's list. The design session learns this repository's seeds from `read_first`.

## Read first

- `docs/architecture/physical-view.md#for-the-next-milestones`
- `docs/architecture/development-view.md#for-the-next-milestones`
- `docs/architecture/scenarios/T-079.md`
- `docs/architecture/scenarios.md#adding-or-changing-a-scenario`
- `docs/process.md#2-criteria-are-named-by-tests`
- `docs/gotchas.md#writing-tests`
- `docs/gotchas.md#working-in-this-checkout`
