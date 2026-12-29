# T-144 plan: make test creates about a tenth of the files it did before T-143, with tools/process reading one shared tree, writing tests starting from shared histories and the factory binary built once per run

## Owner questions

None.

## Answers taken

- **The item's claims are checked against `origin/main` (48e51b11), where T-143 has merged.** Its line numbers were taken on T-143's branch; they still hold for `built.go:57-59` (`Built`'s copy), `factorytest/bin.go:41`, `plugin.go:20`, `bugbunny_test.go:65`, `:75`, `:179` and `scenarios_test.go:310-337`. The bound in `tools/churn/main.go` is now at `:37`, not `:29-37`.
- **The figures differ from the item's, and the item is planned on the measured ones.** At `make test`'s defaults (`TEST_P=2`, `TEST_PARALLEL=4`), `TMPDIR` on the scratch volume, on 2026-12-21: the whole suite created **173,053** files, already above D-236's bound of 173,000, which was measured at `TEST_P=4 TEST_PARALLEL=8`; `tools/process` created **20,921** in that run and **24,390** run alone, not about 41,000. D-236's figure came from wider parallelism. AC-1's and AC-2's bounds stay as written; the build's starting figure is the median of three runs at the defaults (item Notes), written beside the bound.
- **AC-4 saves processes and seconds, not files.** One warm-cache `go build ./cmd/factory` with `TMPDIR` polled every 20 ms left 2 files there. The shared binary is for AC-5's wall clock and the machine's load. It buys almost nothing toward AC-1, and the plan does not count on it there.
- **The three moves the item names do not reach AC-1's ceiling of 86,500 on their own.** `tools/process` saves about 16,000 (AC-2). Alternates save only the fixture's own objects, and `gitfixture.Copy`'s base, which most writers start from, holds one empty commit (`gitfixture.go:126-150`). Most of what remains is the tests' own commits, pushes, refs and worktrees, spread over every writing package (Facts: `internal/runner`'s breakdown). Reaching 86,500 means the writers' *setup* (the commits and pushes each test makes before it acts) moves into `gitfixture.Built` keys that every caller borrows, package by package. The item's Notes name that move ("writers on shared histories (AC-3), package by package"), so Stage 4 does it. If the median after Stage 4 is still above 86,500, the build stops (a build stop, D-116) and names the figure and what stays. It does not raise the ceiling, which AC-1 forbids. This is the agent's call under "decide, record, go on", not an owner question: it changes no scope and no criterion.
- Not in scope, as the item says: what the engine does on a real repository (its worktrees, gate records and session directories stay as they are), BUG-049's leftovers, and `make check` running `make test-churn` (T-143's plan, decision C).
- The stamped builds stay their own (item Notes; D-B below): `cmd/factory/binary_test.go:20` (`-X main.version=v9.9.9-t064`), `tools/bench/bench_test.go:39`, `tools/judgeeval/judgeeval_test.go:43` and `tools/replay/acceptance_test.go:524`. Each asserts or records its stamp.

## Facts

- `tools/churn/main.go:30` `baseline = 255783`, `:37` `bound = 173000`, with D-236's reasoning in the comment at `:31-36`. `run(in, stdout, stderr, limit)` at `:55` takes the bound as an argument, so a test can feed it synthetic `go test -json` lines.
- `internal/testgit/testgit.go:39` is the tests' git config (`transfer.unpackLimit = 1`, `core.logAllRefUpdates = false`, no maintenance). `ChurnVar` (`:111`) makes `Setup` give each test *process* its own `TMPDIR` (`startChurn`, `:126-151`) and `Cleanup` print `churn: <n> files` (`stopChurn`, `:166-186`). A file made outside that per-process directory (the Makefile's own `mktemp -d`, say) is not counted.
- `internal/gitfixture/built.go:37-62` `Built`: one build per key per process, snapshotted with `copyTree` (`:51`), then a full `copyTree(b.dir, dst)` per caller (`:58`), objects included. `copyTree` (`:144-181`) rewrites absolute paths in `.git` files, `gitdir` records and git configs. `Shared` (`:75-98`) hands one read-only snapshot (`readOnly`, `:104-116`) with no copy.
- `internal/gitfixture/gitfixture.go:44-61` `Copy`: an `os.CopyFS` of the base's bare origin and clone per caller, then `setURL`. The base (`build`, `:126-150`) is one empty commit pushed and cloned with `--template=`. `Init` (`:157-171`) and `Clone` (`:179-205`) are the only places a test starts `git init` or `git clone`. `source_acceptance_test.go` holds that, so a `--shared` clone goes through `gitfixture.Clone`'s flags.
- Most writers start from `Copy` and commit their own setup: `internal/runner/runner_test.go:43-57` (`bugRepo`) and `:279-292` (`newRepo`), `internal/state/state_test.go:23-32`, and `cmd/factory/internal/factorytest/new.go:13-26` (`NewRepo`). `Built`'s callers are few: `internal/runner/{split,personqueue,leftpass}_test.go`, `cmd/factory/statustest/{main,cli,adapternote}_test.go` and `factorytest/ship.go`.
- `cmd/factory/internal/factorytest/bin.go:24-46` `Main`: `os.MkdirTemp` (`:25`) *before* `testgit.Setup` (`:34`), so the binary itself sits outside the churn directory, and `go build` (`:41`) runs after `Setup`, under it. `bin == nil` (`cmd/factory/main_test.go:11`) builds nothing. The six command-test packages pass `&bin` (`{claim,gate,merge,pr,session,status}test/testmain_test.go:13`).
- `factorytest/plugin.go:17-25` `PlugBuild` builds into `<t.TempDir()>/bin/factory`. It is called 17 times: `cmd/factory/help_test.go:75,256,407`, `sessiontest/{file,inbox,models×2,ownerjudge×2,plugin,settings×2,tmpdir}_test.go`, `mergetest/{study,tried}_test.go`. The location matters: `cli.pluginDir` (`cmd/factory/internal/cli/plugin.go:76-101`) takes `filepath.Dir(filepath.Dir(os.Executable()))`, symlinks resolved, as the plugin when it holds `.claude-plugin/plugin.json`. So a shared binary must sit at `<dir>/bin/factory` with no plugin in `<dir>`, never a symlink into a checkout.
- Other unstamped builds of `cmd/factory`: `tools/process/bugbunny_test.go:63-69`, `internal/dashboard/tried_test.go:35-50` (once per process, its `TestMain` at `internal/dashboard/dashboard_test.go:24-32` removes `filepath.Dir(factoryBin)`) and `tools/mutants/evidence_test.go:39-45`. `factorytest` is under `cmd/factory/internal/`, so `tools/process`, `internal/dashboard` and `tools/mutants` cannot import it: a shared helper needs a package outside it.
- `Makefile:25-27` `TEST_P ?= 2`, `TEST_PARALLEL ?= 4`, `GOTEST`. `:29-30` `test`, `:39-40` `test-fast`, `:59-60` `test-times`, `:69-70` `test-churn` (already `mktemp -d`, `rm -rf`, keeps go test's exit), `:93` `check: lint test test-race build`.
- Tests pin the shape of those recipes. `tools/process/testfast_test.go:77` wants `make -s -n test` to match `^nice -n 10 go test -count=1 -p \d+ -parallel \d+ \./\.\.\.$` exactly, and `:81` composes `check` from the four targets' dry runs. `tools/process/testload_test.go:37` (`gotestLine`, same anchors) and `:123` do the same. `tools/process/churn_acceptance_test.go:90-101` wants `test-churn`'s go test once, with `mktemp`, piped to `./tools/churn`.
- `tools/process` at the defaults, each test file's tests run alone with the counter (2026-12-21): `deadcode_test.go` 8,625, `lint_test.go` 5,757, `bugbunny_test.go` 5,639, `scenarios_test.go` 328, `testgithostile_test.go` 176, `nextid_test.go` 121, every other file under 100. Package total 24,390 run alone, 20,921 inside the suite.
- `tools/process/lint_test.go:30-60` `checkoutCopy` copies every tracked and untracked, not ignored, file: 2,517 files today (`git ls-files | wc -l`), of which 512 are `.go`. It is called five times: `lint_test.go:106,113` and `deadcode_test.go:33,40,61`. Two of those (`:106`, `:33`) run `make lint` on the unchanged tree; three add a file to `internal/items` and expect a different result. Each `make lint` run adds about 250 to 350 files (go vet's, staticcheck's and deadcode's work directories): `lint_test.go`'s 5,757 less two copies.
- `make lint` (`Makefile:84-88`) reads only Go inputs: `gofmt -l .` (every `.go` file), `go vet ./...`, `go tool staticcheck ./...`, `go tool deadcode -test ./...`. The module embeds 25 files (`go list -f '{{.EmbedFiles}}…' ./...`), and `go.mod`, `go.sum` and `Makefile` are needed besides. A copy of only those is about 560 files.
- `tools/process/bugbunny_test.go:75` `gitfixture.Clone(t, abs, clone, "--no-checkout")` of this repository, and `:177-209`, a full clone with checkout per status (`in-progress`, `done`): two checkouts of 2,517 files plus hardlinked objects (this repository holds 123 loose objects and 3 packs, `git count-objects -v`). `pilotCommit` (`:242-247`) runs `git add -A`, which on a `--no-checkout` clone with no index would commit a tree holding only the item. `root` is `"../.."` (`tools/process/conformance_test.go:17`).
- `tools/process/scenarios_test.go:337` is the only `copyTree` call (`docs/architecture`, 102 files) in `TestScenarios`. The test then commits and merges in that directory, so it is a writer with one copy per process already.
- `internal/runner` at the defaults, every file seen under its `TMPDIR` by an outside poll (2026-12-21, 31,839 paths): loose objects 7,337, other `.git` files 6,127, pack files 5,600, working-tree files 4,571, `go-build` 3,452 (BUG-047's sandbox test runs `go test` with a cold cache under the session's `TMPDIR` on purpose, `internal/runner/sandbox_bug047_test.go:265`), refs 2,627, worktree admin files 2,125.
- One cheap lever, measured once: adding `[pack] writeReverseIndex = false` to `testgit.Config` (git 2.56 writes a `.rev` beside every received pack) gave `internal/runner` 32,051 (from 35,116) and `internal/state` 12,825 (from 14,568), about 10%, in a single noisy run.
- Per-package figures of the 173,053 run: `internal/runner` 35,116, `tools/process` 20,921, `prtest` 17,641, `mergetest` 14,793, `internal/state` 14,568, `statustest` 14,173, `claimtest` 11,132, `tools/bench` 9,382, `tools/judgeeval` 6,608, `gatetest` 5,618, `sessiontest` 5,187, `tools/replay` 5,070, `tools/stage` 4,560, `internal/dashboard` 3,930, every other package under 1,500.
- `docs/architecture/development-view.md:69` names `gitfixture` and its `Copy`, `Built`, `Shared`, `Init`, `Clone`, `Cleanup`; `:70` `testgit` with its config keys; `:77` `tools/churn`; `:189` says each command-test package's `TestMain` builds the binary "once for the package"; `:230` `make test-churn`. The package map (`:48-84`) and dependency table (`:85-129`) must name a new package (`TestPackageDependencies`, `tools/process/architecture_test.go`).

## Stages

### Stage 1: the factory binary built once per run (AC-4)

- Add `internal/testbin` (test-only; agent's choice of name, D-B): `Factory(t testing.TB) string`, the unstamped `cmd/factory` binary, and `Cleanup()`.
  - With `FACTORY_TEST_BIN_DIR` set (`testbin.DirVar`), it returns `<dir>/bin/factory`. When that path is missing, it builds it under an exclusive `syscall.Flock` on `<dir>/lock` (darwin and linux, the only platforms), into a temporary name in `<dir>/bin`, then renames. A process that takes the lock and finds the binary already there builds nothing.
  - Unset, it builds once per test process into an `os.MkdirTemp` directory that `Cleanup` removes. Build it before `testgit.Setup`, as `Main` does today, so the binary is not counted.
  - The build is an injectable `func(out string) error`, so a test can count builds.
- `factorytest.Main` sets `Bin` from `testbin` (built only when `bin != nil`, as now). `PlugBuild` returns `testbin.Factory(t)`. `tools/process/bugbunny_test.go:63-69`, `internal/dashboard/tried_test.go`'s `factoryBinary` and `tools/mutants/evidence_test.go:39-45` take `testbin.Factory(t)`. `internal/dashboard`'s `TestMain` stops removing `filepath.Dir(factoryBin)` and calls `testbin.Cleanup()` instead.
- `Makefile`: `test`, `test-fast`, `test-times` and `test-churn` run `GOTEST` with `FACTORY_TEST_BIN_DIR` set to a `mktemp -d` that the recipe removes after, keeping go test's exit status (the shape `test-churn` already has). For `test-churn`, use a directory beside its `TMPDIR` directory, not inside a package's per-process one.
- Update the dry-run assertions so they read the `go test` command out of the recipe and keep their claims (nice, `-p`, `-parallel`, `./...`, once), and add that the variable is set: `testfast_test.go:56-81`, `testload_test.go:37,123` and `churn_acceptance_test.go:90-101`.
- Test (`internal/testbin/testbin_test.go`), named `T-144 AC-4`:
  - Two calls against one shared directory, from two goroutines and then from two processes (the test binary re-executed with the variable set), count one build.
  - The binary is at `<dir>/bin/factory`, and `<dir>` holds no `.claude-plugin`.
  - With the variable unset, one build per process.
  - A test in `tools/process`, beside the Makefile tests, holds that `make -s -n test` (and `test-fast`, `test-times`, `test-churn`) sets `FACTORY_TEST_BIN_DIR` and removes it.
- The test reaches the system through the helper's exported functions and `make -n`, as the existing Makefile tests do.
- Files: new `internal/testbin/{testbin.go,testbin_test.go}`, `cmd/factory/internal/factorytest/{bin.go,plugin.go}`, `tools/process/{bugbunny_test.go,testfast_test.go,testload_test.go,churn_acceptance_test.go}`, `internal/dashboard/{tried_test.go,dashboard_test.go}`, `tools/mutants/evidence_test.go`, `Makefile`, `docs/architecture/development-view.md` (package map, dependencies, `:57`, `:189`, Tooling), `tools/process/testgit_test.go` only if its wiring rule needs the new package. A decision for the `Makefile` change, which is in `checks:` (D-B).
- Left alone: `cmd/factory/binary_test.go`, `tools/bench`, `tools/judgeeval` and `tools/replay`, the stamped builds (D-C).

### Stage 2: tools/process reads one tree (AC-2)

- Lint and dead-code tests (`lint_test.go`, `deadcode_test.go`):
  - `lintTree(t)` is one copy per test process, made once under a `sync.Once` and read-only, of the Go inputs `make lint` reads. That is every `.go` file `git ls-files -co --exclude-standard` lists that still exists, the embed files `go list` names, and `go.mod`, `go.sum` and `Makefile`; about 560 files where `checkoutCopy` makes 2,517. Its directory is removed by the package's `TestMain` after `m.Run`.
  - The two "this tree" subtests share one `make lint` run on it, memoized per process (`lintThisTree`): the second asker reads the first's output and creates nothing.
  - The three subtests that add a file get `lintCopy(t)`: the same Go inputs, copied into their own `t.TempDir()`. A writer cannot share, since each expects a different `make lint` result.
  - `checkoutCopy` goes, or becomes `lintCopy`.
- `bugbunny_test.go`:
  - The binary comes from `testbin.Factory` (Stage 1).
  - Both clones are `gitfixture.Clone(..., "--shared", "--no-checkout")`: no hardlinked objects, no checkout.
  - The BUG-016 AC-3 loop commits with `git read-tree HEAD` (one index file) and `git add docs/work-items/T-057.md`, never `add -A`, so the clone's tree stays this repository's tree plus the edit. What the test proves is unchanged.
- `scenarios_test.go`: unchanged. Its one copy (102 files) is already one per process, and the test writes in it (Facts). That is the agent's reading of AC-2's "one copy per test process".
- `tools/churn`: a per-package bound, `packageBounds = map[string]int{"github.com/GermanDZ/software-factory/tools/process": 5000}`. `run` fails naming the package, its count and its bound when the package is above it, and prints that bound on the package's line (D-E).
- Tests, named `T-144 AC-2`:
  - `tools/churn/main_test.go` feeds `run` a stream where `tools/process` prints `churn: 5001 files` and expects a failure naming it, and one with `5000` that passes; it also holds `packageBounds[tools/process] <= 5000`.
  - `tools/process` holds that no test file in the package calls a whole-checkout copy (`checkoutCopy` gone), and that `lintTree` asked twice returns one directory and creates no file the second time (the count of files under `TMPDIR` is unchanged).
  - The test reaches the system through `run`'s input and output, and through the helpers themselves.
- Files: `tools/process/{lint_test.go,deadcode_test.go,bugbunny_test.go,testmain_test.go}`, `tools/churn/{main.go,main_test.go}`, `docs/architecture/development-view.md` (`:77`, `:230`).
- Measure `tools/process`'s line in `make test-churn` (three runs at the defaults) before committing the bound. The estimate is about 3,500 to 4,500: copies 560 + 3×560, about four `make lint` runs at about 300 each, `bugbunny` under 100, and the rest about 1,000.

### Stage 3: writers borrow the fixture's objects (AC-3)

- `gitfixture.Built` and `gitfixture.Copy` hand each caller every file of the snapshot (or base) except the object store.
  - For each repository in the tree (a directory holding `HEAD` and `objects`), the caller's `objects/` gets only `objects/info/alternates`, naming the snapshot's own `objects` directory.
  - At snapshot time, run `git pack-refs --all` and `git repack -a -d -q` once in each repository of the snapshot, so a caller copies one `packed-refs` file rather than loose refs, and borrows packs. Make the snapshot read-only, as `Shared`'s is (D-D), so no borrower can change or prune what another borrows. `Cleanup` already makes the root writable before removing it.
  - `copyTree` gains a skip for `objects/` contents, writing the alternates instead. A linked worktree's `gitdir` and `.git` rewrites stay as they are.
- A test that rewrites the shared origin's own history (force-push, `gc`, `prune`) still works: its writes land in its own object store, and git never deletes an alternate's objects.
- Test (`internal/gitfixture/borrow_test.go`), named `T-144 AC-3`:
  - A `Built` key and a `Copy` base are each asked by two parallel tests. After the ask, the caller's object directories hold no object file (only `info/alternates`, which names the snapshot), and `git fsck --connectivity-only` and `git log` work.
  - Each caller commits, pushes a branch, adds a worktree and claims a ref. The other caller's `for-each-ref`, `worktree list` and origin's refs show none of them.
  - The snapshot's object files are unchanged after both (names and mtimes listed before and after).
- The test reaches the system through `Built`, `Copy` and real `git`.
- Files: `internal/gitfixture/{built.go,gitfixture.go,borrow_test.go}` and `docs/architecture/development-view.md:69`. No caller changes in this stage. Run the whole suite (`make test`): every caller of `Built` and `Copy` now borrows.

### Stage 4: writers' setup moves into shared histories, package by package (toward AC-1; named by Stage 5's test)

Work in order of the measured figures, measuring the package alone after each change with `FACTORY_TEST_CHURN=1 go test -json -p 2 -parallel 4 ./<pkg>`:

1. `testgit.Config` adds `[pack] writeReverseIndex = false` (measured: about 10% on `runner` and `state`; D-F). Every package gets it.
2. Turn each fixed-content setup helper into a `gitfixture.Built` key whose builder makes the commits and pushes the helper makes today. The test then borrows that history and makes only its own commits:
   - `internal/runner`: `bugRepo`, `newRepo` and the per-file fixture builders that commit fixed content.
   - `internal/state`: `newRepo` (README commit and push), and the common helpers that build fixed item and adapter commits.
   - `cmd/factory/internal/factorytest`: `NewRepo`, `ClaimRepo`, the `Ship*`, `Plug*` and `Review*` repositories, used by `prtest`, `mergetest`, `statustest`, `claimtest`, `gatetest` and `sessiontest`.
   A helper whose content depends on the test's own arguments becomes one key per distinct argument set when the set is small, and stays as it is otherwise.
3. Each change keeps every assertion: a test's commit shas may differ from before only where the test never read them.

- Stop rule: if the suite's median of three is still above 86,500 after the packages above, the build ends with a build stop, `kind` other than `spec_mismatch`, naming the figure and each large part that stays. It never raises AC-1's ceiling.
- Files: `internal/testgit/testgit.go` (and `docs/architecture/development-view.md:70` for the config key), the helpers and tests of the packages listed, `docs/architecture/development-view.md:69,188-189` where they describe how fixtures are made.
- Left alone: the engine's own worktrees and records; BUG-047's cold-cache `go test` session (`internal/runner/sandbox_bug047_test.go:265`), which is what it proves; the stamped benchmark, judge-eval and replay tests (`tools/bench`, `tools/judgeeval`, `tools/replay`), which run whole factory runs on generated repositories; `tools/stage`, which runs `make stage` on an export of this repository.

### Stage 5: the bound and its decision (AC-1)

- Measure `make test-churn` three times at the defaults with `TMPDIR` on the scratch volume. Set `tools/churn`'s `bound` to the highest of the three, rounded up to the next hundred.
  - At or below 25,600: no decision needed.
  - Above 25,600 and at most 86,500: a new decision supersedes D-236 (D-G). D-236 gets `**Superseded by**` per process.md §6.
- Write the new starting figure (the median at the defaults on `origin/main` before Stage 1, measured first) as a second baseline beside `baseline`, dated. D-236's figure was at other flags.
- Test (`tools/churn/main_test.go`), named `T-144 AC-1`:
  - It fails, naming `bound`, when `bound > 86500`.
  - When `bound > 25600`, it requires a decision under `docs/decisions/` with `**Supersedes**: D-236` (read from the checkout, `../../docs/decisions`) whose text names the bound's figure; with none, it fails naming the bound.
  - Against `bound = 173000` (the base) it fails. A table case passes the figures to the check function.
  - The test reaches the system by reading the tool's constants and the decision files.
- Files: `tools/churn/{main.go,main_test.go}`, the new decision, `docs/decisions/D-236.md` (`Superseded by` line only), `docs/architecture/development-view.md:77`.

### AC-5 (try, after the merge)

- `[tried]`, not built: a person runs `make test-times` three times on `origin/main` before the merge and three times after, idle machine, `TMPDIR` on the scratch volume, defaults. Its record is `docs/work-items/T-144/tried/AC-5.md` on the base (T-037).

## Decisions to record

Ids come from `make next-id P=D` in the build. The letters here are placeholders.

- **D-A: AC-1's ceiling is 86,500, half of D-236's figure (agent's choice).** Context: the item's Notes. A bound allowed to stay at "whatever was reached" would let the item pass having cut nothing. Decision: `tools/churn`'s test fails above 86,500 whatever any decision says, and above 25,600 without a decision superseding D-236. Consequences: an item that cannot reach 86,500 stops rather than lowers its aim. Fold this into D-G if Stage 5 writes one.
- **D-B: the factory binary is built once per `make test` run, in a directory the Makefile makes and removes (agent's choice).**
  - Context: each command-test package built `cmd/factory` in its `TestMain` (`factorytest/bin.go:41`), `PlugBuild` once per test (17 calls), and `tools/process`, `internal/dashboard` and `tools/mutants` once each.
  - Decision: `internal/testbin`, a test-only package outside `cmd/factory/internal` so every package can import it, builds the unstamped binary once into `$FACTORY_TEST_BIN_DIR/bin/factory` under an exclusive `flock` on `$FACTORY_TEST_BIN_DIR/lock`. A package that finds it starts no `go build`. Without the variable (a lone `go test`), one build per test process, removed by its `Cleanup`.
  - `make test`, `test-fast`, `test-times` and `test-churn` set the variable to a `mktemp -d` and remove it after, keeping go test's exit status. The `Makefile` is in `checks:`, so this decision covers the change.
  - The binary sits at `<dir>/bin/factory` because `cli.pluginDir` reads `<dir>` as a possible plugin; `<dir>` holds none.
  - Rejected: building in the Makefile before `go test` (a lone `go test ./cmd/factory/...` must still work), and a directory keyed by the parent `go test` process's pid (nothing could remove it).
  - Consequences: one `go build` per run where there were about 25. The saving is in processes and seconds, not files (a warm build leaves 2 files under `TMPDIR`). The dry-run tests of the Makefile read the `go test` command out of the recipe.
- **D-C: the stamped builds stay their own (agent's choice, from the item's Notes).** `cmd/factory/binary_test.go:20` asserts its stamp (T-064 AC-3, T-039 AC-1). `tools/bench`, `tools/judgeeval` and `tools/replay` stamp the binary they measure. Each keeps its one build, outside the shared directory.
- **D-D: writers borrow the fixture's objects by `objects/info/alternates`, not by worktrees (agent's choice, from the item's Notes).**
  - Decision: `gitfixture.Built` and `Copy` copy every file but the object store, write `objects/info/alternates` naming the snapshot's, and make the snapshot read-only. The snapshot's refs are packed and its objects repacked once, so a caller copies one `packed-refs` file.
  - Rejected: one worktree of a shared repository per test, since worktrees share refs and config and parallel tests move refs (T-143's plan, decision D); `git clone --shared` per caller, which would lose a `Built` tree's layout (origin and clone, linked worktrees, the configs `copyTree` rewrites).
  - Consequences: no test may gc, prune or repack the snapshot. It is read-only, and the tests' git keeps automatic gc and maintenance off (T-068).
- **D-E: `tools/churn` carries a per-package bound, `tools/process` at 5,000 (agent's choice).** It makes AC-2 a figure `make test-churn` checks, as `bound` does for the total. Like the total, it is a person's and a try's command, never the gate's (D-001, D-152).
- **D-F: the tests' git writes no reverse index beside a pack (agent's choice).** `pack.writeReverseIndex=false` joins `testgit.Config`. Git computes the index in memory when it needs one, and no test reads a `.rev` file. Measured: about a tenth fewer files in `internal/runner` and `internal/state`.
- **D-G (only when Stage 5's figure is above 25,600): the churn bound is `<figure>`, superseding D-236.**
  - Context: the defaults' starting figure, the three runs after, and the median.
  - Decision: `bound` is the highest run rounded up to the next hundred, at most 86,500 (D-A).
  - Why the rest stays: one line per part the final `make test-churn` lists above about 2,000, each saying what it is and why it stays. Expect at least:
    - the engine's own worktrees and gate records in writing tests;
    - BUG-047's cold-cache session;
    - the stamped benchmark, judge-eval and replay runs;
    - `tools/stage`'s export and stage.
  - Consequences: a change that lowers the count lowers the bound in the same commit.

## Verification

- Stage 1: `go test -count=1 ./internal/testbin ./tools/process -run 'T144|Makefile|TestFast|TestLoad|Churn'`. Then `make test` with `FACTORY_TEST_BIN_DIR` traced: the run starts exactly one `go build ... cmd/factory` that is not stamped (check with `ps` sampling, or a `GOFLAGS=-toolexec` logger, by hand). Then `go test -count=1 ./cmd/factory/claimtest` alone still passes with the variable unset. Then `ls` the directory after `make test`: it is gone.
- Stage 2: `FACTORY_TEST_CHURN=1 TMPDIR=<scratch dir> go test -count=1 -p 2 -parallel 4 -json ./tools/process | grep churn:` three times, each at most 5,000. Then `make test-churn`'s `tools/process` line, and `go test ./tools/churn`.
- Stage 3: `go test -count=1 -race ./internal/gitfixture`, then `make test` (every borrower). Then `find <a borrower>/.git/objects -type f`, by hand in a kept test directory: only `info/alternates`.
- Stage 4: the per-package counter command above, before and after each helper, written into the commit message; then `make check`.
- Stage 5: `make test-churn` three times at the defaults with `TMPDIR` on `/Volumes/FactoryScratch` (the operator's scratch volume), figures into the bound's comment and D-G. Then `go test ./tools/churn` (AC-1's test, which fails at `bound = 173000`). Then `make check`.
- Every stage: `make check` before pushing; the default `TEST_P` and `TEST_PARALLEL`, never raised (BUG-050).

## For the build session

- **D-236's bound already fails at the defaults.** `make test-churn` at `TEST_P=2 TEST_PARALLEL=4` read 173,053 on 2026-12-21 (`origin/main` 48e51b11), above 173,000. D-236 measured at `TEST_P=4 TEST_PARALLEL=8`. The counter misses files that live under one 25 ms walk, so the figure moves with parallelism and machine load. Measure every figure this item writes at the defaults, three runs, and say so beside the bound. Add this to `docs/gotchas.md` under Writing tests.
- **The Makefile's dry-run tests pin `make test`'s recipe to one line** (`tools/process/testfast_test.go:77,81`, `testload_test.go:37,123`, `churn_acceptance_test.go:90-101`). Wrapping the recipe in `mktemp`/`rm` fails them, so Stage 1 changes those tests to find the `go test` command inside the recipe, keeping every claim they make (T-069, T-109, T-143 criteria).
- **`factorytest` is under `cmd/factory/internal/`**: `tools/process`, `internal/dashboard` and `tools/mutants` cannot import it. The shared builder lives outside it (`internal/testbin`), and the development view's package map and dependency table name it, or `TestPackageDependencies` and the architecture test fail.
- **`internal/dashboard`'s `TestMain` removes `filepath.Dir(factoryBin)`** (`dashboard_test.go:29`). Pointed at the shared binary, it would delete the run's directory under the other packages. Replace it with `testbin.Cleanup()`, which removes only a directory it made itself.
- **The binary's location is part of what `PlugBuild`'s callers test.** `cli.pluginDir` reads `dir(dir(exe))`, symlinks resolved, as a plugin. Keep the shared binary at `<run dir>/bin/factory` as a real file, never a symlink into the checkout.
- **A `--no-checkout` clone has no index**: `git add -A` there commits a tree of only the files written. `bugbunny_test.go`'s BUG-016 AC-3 loop needs `git read-tree HEAD` first and `git add <the item path>`.
- **A `--shared` clone of this repository from a linked worktree** writes alternates to the main repository's common `objects` directory (`git rev-parse --git-common-dir`). That is fine while the test runs; the clone must not outlive the test, which `t.TempDir()` ensures.
- **`go test`'s churn counter starts in `testgit.Setup`.** `factorytest.Main` makes the binary's directory before `Setup` (`bin.go:25` before `:34`). Keep `testbin`'s own directory (the per-process fallback) made before `Setup` too, so the binary is not counted in one package and missed in another.
- **Borrowed objects and `git gc`:** the tests' git config turns off automatic gc (T-068), and the snapshot is read-only. A test that runs `git gc` or `prune` explicitly in a borrower still cannot touch the alternate. Search for any test that copies a repository's `objects` directory by hand, or reads object files by path; it would find none in a borrower.
- **`source_acceptance_test.go` fails on a test that runs `git clone` itself**, so `--shared` goes through `gitfixture.Clone`'s flags, and any new fixture `init` takes `--template=`.
- **AC-1 may not be reachable within the item.** The projection, from the facts: about 16,000 from Stage 2 and about a tenth of the writers from D-F, so about 145,000 before Stage 4. Stage 4 must take about 60,000 more. If it cannot, stop (Stage 4's stop rule); do not stretch the ceiling.
- **Stale docs to fix in the stages that make them stale:**
  - `docs/architecture/development-view.md:57` and `:189` say each package's `TestMain` builds its own binary (Stage 1).
  - `:69` says `Built` copies "its whole directory" (Stage 3).
  - `:70` lists `testgit.Config`'s keys (Stage 4).
  - `:77` and `:230` describe `tools/churn`'s single bound (Stages 2 and 5).
  - `tools/churn/main.go:31-36` comments D-236's reasoning (Stage 5).
  - `factorytest/bin.go:19-23` says "Each package builds its own binary" (Stage 1).

## Read first

- `docs/architecture/development-view.md#package-map`
- `docs/architecture/development-view.md#package-dependencies`
- `docs/architecture/development-view.md#test-layers`
- `docs/architecture/development-view.md#tooling`
- `docs/architecture/development-view.md#for-the-next-milestones`
- `docs/gotchas.md#writing-tests`
- `docs/decisions/D-236.md`
- `docs/decisions/D-183.md`
- `docs/decisions/D-152.md`
