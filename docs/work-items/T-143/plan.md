# T-143 plan: make test creates a tenth of the files it does today, every test repository coming from one shared fixture, and a test keeps the churn from creeping back

## Owner questions

None.

## Answers taken

- **Test-only, no engine change** (the item's Scope, D-001). Nothing here changes what `factory` runs on a real repository; the counter, the fixture and the source test live in test-only packages (`internal/testgit`, `internal/gitfixture`, `cmd/factory/internal/factorytest`) and in `tools/churn`, a tool like `tools/testtimes` (D-152).
- **`make test-churn` is a person's and a try's command, not the gate's** (the item's Notes; D-152 §2 for `test-times`). Draft decision C below records it, since the `Makefile` is in the adapter's `checks:` (`.claude/factory.yml:12`, as D-183 did).
- **The count is taken by sampling each test process's own `TMPDIR`, not by a tally the fixture keeps** (agent's choice, draft decision A). This replaces the item's draft "how the churn is counted". The fixture-side tally counts only repositories the fixture makes, so the baseline on `origin/main`, where most repositories bypass the fixture, would count a fraction of the churn (the spec judge's note, `docs/work-items/T-143/judgments/spec.md:21`), and the count before and after would measure different things. A sampler counts every file the process and its children (git, the factory binary, fake sessions) leave under its `TMPDIR` for longer than one interval, with no change to any test, so the same instrument measures `origin/main` and the branch. It is what AC-1's words say ("the number of files the suite created under [a fresh `TMPDIR`]").
- **The baseline is measured in stage 1, on `origin/main`'s tests with only the counter added** (agent's choice, draft decision B). Stage 1 changes no fixture and no test, so its count is `origin/main`'s churn. The bound is set in stage 5, once the sharing is in.
- **Writable repositories stay copies, of lean snapshots; `git clone --shared` is not the default** (agent's choice, draft decision D, replacing the item's draft "cheap writable copies"). A copy starts no process (T-086 cut processes, D-158); a `clone --shared` pair starts two. Measured below, a template-less base is 16 files against today's 48, and a `--shared` clone plus a `--shared --bare` origin is 14: two files saved for two processes. A build that measures otherwise may switch, recording it in decision D.
- **A shared repository is read with `GIT_OPTIONAL_LOCKS=0`** (agent's choice, in decision D). Parallel readers of one checkout would otherwise race for `index.lock` when `git status` refreshes the index.
- **AC-2's scan covers test code only** (agent's choice, draft decision E): every `_test.go` file of the module and the non-test files of the test-only packages (`cmd/factory/internal/factorytest`, `internal/testgit`). The non-test code of `tools/bench`, `tools/judgeeval` and `tools/replay` (`prepare.go`, `score.go`) builds repositories as tools, outside `make test`'s fixtures; the item puts the first two out of scope and `replay` is the same case.
- **A tenth may not be reachable; the criterion's fallback is a decision with the reached figure** (AC-1's own words). See Facts, "What a repository costs": tests that write keep what they write. Stage 5 says which.

## Facts

### What the fixture does today

- `gitfixture.Copy` copies the whole base, origin and clone, with `os.CopyFS` into every caller's directory (`internal/gitfixture/gitfixture.go:45-61`, the copies at `:52` and `:55`). The base is built once per branch per process (`baseFor`, `gitfixture.go:95-113`) by `build` (`gitfixture.go:118-141`), whose two `git init` (`:121`, `:122`) and `git clone` (`:125`) pass no `--template=`, and which sets `user.email` and `user.name` with two `git config` processes (`:126-127`) where `clone --config` would do in one.
- `gitfixture.Built` runs a keyed builder once per process and copies the snapshot into each caller, first caller included (`internal/gitfixture/built.go:37-62`; the copy per caller at `:57-58`; `copyTree` at `built.go:83-122` copies everything and rewrites absolute paths in git configs, `.git` files and `gitdir` records). Its one caller is `factorytest.ShipPRRepoFiles` (`cmd/factory/internal/factorytest/ship.go:71-78`), whose builder `shipPRRepoFiles` builds its repositories itself.
- `Copy`'s callers: `internal/runner` (`runner_test.go:46` in `bugRepo`, `:282` in `newRepo`, 47 calls of `newRepo`; `split_test.go:25`; `personqueue_test.go:48`), `internal/state` (`state_test.go:27`), `cmd/factory/statustest` (`main_test.go:20` in `clone`, 21 calls in 16 files; `adapternote_test.go:25`), and `factorytest.NewRepo` (`new.go:16`). Every one of them then writes files, commits and pushes in its copy (e.g. `statustest/main_test.go:21-27`, `runner_test.go:46-54`, `state_test.go:27-30`).
- `gitfixture.Cleanup` is called from `factorytest.Main` (`cmd/factory/internal/factorytest/bin.go:36`), `internal/runner/fixture_test.go:56`, `internal/state/fixture_test.go:60` and `internal/gitfixture/gitfixture_test.go:14-16`; other packages do not call it, since they do not use the fixture.

### Who bypasses it (checked 2026-12-19 with `grep -rnE '"(init|clone)"\s*,' --include='*.go'`, commit messages `-qm "init"` removed)

- `factorytest`'s helpers, each `git init --bare` then `git clone` with two `config` processes: `ClaimRepoFiles` (`claim.go:34-40`, and a second clone `v` at `:46-48`; 17 callers of `ClaimRepo`/`ClaimRepoFiles`), `PlugRepo` (`plugin.go:54-58`), `OwnerRepo` (`ownerjudge.go:21-22`), `parityFixture` (`parity.go:130-133`).
- `cmd/factory` test files that run `init`/`clone` themselves: `claimtest` (`nextid_test.go:35,50,104,176,224`, `overrule_test.go:28`, `tools_test.go:33-34`, `claimsingle_test.go:21` a `--single-branch` clone, `version_test.go:49` an `init` of a module copy), `mergetest` (`outcomes_test.go:40-41`, `observed_test.go:19-20`, `tried_test.go:108-109`, `tryalso_test.go:17-18`, `headmatch_test.go:83` a second clone), `sessiontest` (`adopt_test.go:50-51`, `models_test.go:20-23`, `ownerjudge_test.go:170-171`, `pace_test.go:23-24`, `maxline_test.go:15-16`), `statustest` (`ask_test.go:48-49`, `audit_test.go:80-81`, `waiting_test.go:63-64`, `gitcalls_test.go:47-48` a non-bare `init` and `remote add` at `:49`, `concurrent_test.go:27-28`, `decisions_test.go:56-57`, `log_test.go:44-45`, `explain_test.go:52-53`, `branchblob_test.go:55-56`, `main_test.go:117-136` in `remote`, `decisions_none_test.go:40-41`).
- `internal/*`: `brief` (`brief_test.go:42-43,215-216,309-310,411-412`, `spec_test.go:18-19`, `verdictfields_test.go:23-24`), `dashboard` (`board_test.go:95-96`, `board_product_test.go:97-98`, `dashboard_test.go:80-81` and a second clone at `:247`, `pause_test.go:42`), `items` (`items_test.go:41-42`), `gitcat` (`gitcat_test.go:25`, no remote), `product` (`product_test.go:27`, no remote), `tools` (`sweep_test.go:46-47` and `:241` a clone `-b`, `worktree_test.go:27-28,57-58`), `runner`'s "another clone" in `sweep_test.go:68`, `retro_test.go:73`, `walk_test.go:310`, `paused_test.go:26`, `file_test.go:183`, `studydesign_test.go:75`.
- A fake session's shell: `internal/runner/around_test.go:192` runs `git clone` inside the fake `claude` script, a string literal in a Go file.
- `tools/*` tests: `mutants` (`evidence_test.go:50-51`, `main_test.go:34`), `replay` (`acceptance_test.go:267`, `score_test.go:38`), `judgeeval` (`judgeeval_test.go:171`), `smoke` (`smoke_test.go:20` a bare repository whose hook refuses, `:56`, `:60`), `process` (`strayfiles_test.go:139,160`, `scenarios_test.go:350`, `bugbunny_test.go:73,177` clones of this repository itself with `--no-checkout`, `:157,:234`, `nextid_test.go:79-88`, `testgithostile_test.go:42` an `init` that proves the hostile config bites).
- Tool code outside tests that runs `init`/`clone`: `tools/bench/main.go:146,169-173`, `tools/judgeeval/main.go:265-269,427`, `tools/replay/prepare.go:33-35`, `tools/replay/score.go:72`.
- No Go file passes `--template=` (`grep -rn -- '--template' --include='*.go' .` finds none, 2026-12-19).

### What a repository costs (measured 2026-12-19, git 2.56.0, this Mac, global config empty)

| Shape | Files |
|---|---|
| Today's base: bare origin with one empty commit + its clone, plain `init` | 21 + 27 = 48 |
| The same with `--template=` on the `init` and the `clone` | 5 + 11 = 16 |
| `clone --template= --shared` of that origin | 10 |
| `clone --template= --bare --shared` of that origin | 4 |
| A test's life on a plain origin+clone: 3 items committed and pushed, a worktree on a branch, one commit pushed from it | 93 |
| The same with `--template=` | 61 |
| The same with `--template=`, `transfer.unpackLimit=1` and `core.logAllRefUpdates=false` | 48 |

So templates alone cut a writing test by about a third, and the git config cuts a fifth more; what a writing test commits and the worktrees the binary adds stay. A tenth of the whole needs most of the saving from tests that only read, which share one repository per key and cost nothing after the first.

### Where the count can hook

- Every package whose tests run git calls `testgit.Setup` from its `TestMain`, through `testgit.Main` (`internal/testgit/testgit.go:91-95`) or `factorytest.Main` (`bin.go:34-36`), and `testgit.Cleanup` after (`testgit.go:82-88`); `tools/process/testgit_test.go` fails on a package that runs git without it (`docs/gotchas.md`, "Every package whose tests run git"). 24 Go files call `testgit.Main` or `testgit.Setup`.
- `go test -json` attributes a line a test binary prints after `m.Run` to its package, as an `output` event with no `Test`; `tools/testtimes` (`tools/testtimes/main.go`) already reads that stream for `make test-times` (`Makefile:59-60`).
- The `Makefile`'s `GOTEST` is `nice -n 10 $(GO) test -count=1 -p $(TEST_P) -parallel $(TEST_PARALLEL)` (`Makefile:24-26`, D-183); `make test` runs `$(GOTEST) ./...` (`Makefile:28-29`). `tools/process/testload_test.go` holds the targets' commands to it.

### What the moves must keep

- `tools/process/testnames_test.go` fails when a test name or `t.Run` name of a package is lost against `beforeT060` (`testnames_test.go:19`); moving a helper keeps every name.
- `testgit`'s config sets `user.useConfigOnly = true` (`testgit.go:29`), so every clone a test commits in needs `user.name` and `user.email` of its own (BUG-027).
- The development view names `internal/gitfixture` and `internal/testgit` (`docs/architecture/development-view.md:22-23`, `:69-70`), the fixture under "Engine against real git" (`:187`), and the tooling table (`:221` on); `tools/process/architecture_test.go:41-85` fails on a package missing from the package map, so `tools/churn` goes in it in the stage that adds it. The dependency table lists non-test imports only (`internal/runner`'s row, `:110`, has no `gitfixture`), so a test that starts importing `gitfixture` changes no row.
- The view's invariants (`development-view.md:246-257`) are kept: no dependency changes direction (`gitfixture` → `testgit` only; `tools/churn` imports nothing of the module), no package goes unnamed. The extension point used is "A package" (`:271`), for `tools/churn`.

## Stages

Each stage leaves `make check` green and can merge alone. Stages 3 and 4 move callers; each moved test keeps its name and what it asserts.

### Stage 1: the counter and `make test-churn`, and the baseline (proves no criterion alone; AC-1's report half)

- `internal/testgit`: when `FACTORY_TEST_CHURN` is set (name agent's choice), `Setup` makes a directory of the process's own under `TMPDIR`, points `TMPDIR` at it (`os.Setenv`, before any test, so `t.TempDir`, `os.MkdirTemp` and every child inherit it) and starts a sampler goroutine that walks it every 25 ms (agent's choice; the build may tune it) and adds every non-directory path it sees to a set. `Cleanup` stops it, takes a last walk, prints one line `churn: <n> files` to stdout and removes the directory. Unset, nothing changes. `factorytest.Main` gets it through `testgit.Setup`/`Cleanup` already.
- `tools/churn` (new `package main`, beside `tools/testtimes`): reads `go test -json` on stdin, takes each package's `churn:` line, prints one line per package (`<files>  <package>`, largest first) and the total; exits non-zero naming each failed package (as `testtimes` does), and naming the total and the bound when the total is above `-bound` (a flag in this stage; the constant comes in stage 5). A package that prints no line counts 0 and is not listed.
- `Makefile`: `test-churn`, `TMPDIR` a fresh `mktemp -d` removed after, `FACTORY_TEST_CHURN=1`, `{ $(GOTEST) -json ./...; echo "go-test-exit $$?"; } | $(GO) run ./tools/churn`, as `test-times` does (`Makefile:59-60`). Not in `check`.
- The baseline: run `make test-churn` three times on this stage's tree (only the counter differs from `origin/main`) with the default `TEST_P`/`TEST_PARALLEL`, and write the median, the three runs, the commit and the date as comments and a constant `baseline` in `tools/churn/main.go`. Record in `ship-notes.md` too.
- Tests: `tools/churn/main_test.go` on `testdata` streams (per-package lines, total, a failed package, above and below `-bound`); `internal/testgit/testgit_test.go` gets a case that with the variable set a file a test writes under `TMPDIR` is counted and the line is printed (run the package's test binary as a child with the variable, as `testgit_test.go` already runs children).
- Docs: the development view's package map and tooling table (`tools/churn`, `make test-churn`), `internal/testgit`'s row; the `Makefile` comment; decision A, and C for the `Makefile`.
- Leaves alone: every fixture and every test's repository.

### Stage 2: the shared fixture: lean, shared for readers, own for writers (AC-3)

- `internal/gitfixture`:
  - `Init(t, dir, opts)` and `Clone(t, src, dst, opts)`: the only places in the module's test code that start `git init` and `git clone`. Every `init` passes `--template=`; `Clone` passes `--template=` and sets the identity with `--config user.name=… --config user.email=…` (no `config` processes); options cover what the callers above use: bare, branch (`-b`), `--single-branch`, `--no-checkout`, `-b <branch>` on clone, a remote added to a non-bare `init`.
  - The base (`build`, `gitfixture.go:118`) and `Built`'s snapshots built lean: `Init`/`Clone` above, the two `config` processes dropped.
  - `Shared(t, key, build) string`: build once per key per process, as `Built` does, and hand the snapshot itself to every caller, no copy. The snapshot's tree is made read-only after the build (directories `0555`, restored by `Cleanup`, whose `RemoveAll` fails otherwise; `docs/gotchas.md` on `os.RemoveAll`). `Built` stays as the writer's ask, renamed or aliased `Own` if the build finds the name clearer (agent's choice).
  - `internal/testgit`: `Env()` adds `GIT_OPTIONAL_LOCKS=0`; `Config` adds `core.logAllRefUpdates = false` and `transfer.unpackLimit = 1` if stage 2's `make test-churn` shows they save files and `make test` stays green (a test may read a reflog; `grep -rn 'reflog\|@{' --include='*.go'` finds none outside tests on 2026-12-19).
- AC-3 test: `internal/gitfixture/shared_test.go`, top-level, not parallel (so no other test of the package writes meanwhile), named `T-143 AC-3: …`: two `Shared` asks for one key return the same path and the second creates no file under `TMPDIR` (walk `os.TempDir()` and the fixture's root before and after it); a write into a shared repository fails; two `Built`/`Own` asks return different directories, and a commit and push in one is not in the other's origin or clone. It reaches the system as callers do, through the package's exported functions.
- Leaves alone: callers outside `internal/gitfixture` except the base's effect on `Copy`'s callers, who get lean copies with no change of theirs.

### Stage 3: `cmd/factory`'s helpers and tests on the fixture (no criterion alone)

- `factorytest`: `ClaimRepoFiles`, `PlugRepo`, `OwnerRepo`, `parityFixture`, `NewRepo` and `shipPRRepoFiles` build through `gitfixture` (`Built`/`Own` keyed by their arguments where they commit content, `Init`/`Clone` otherwise). `ClaimRepoFiles`' second clone `v` becomes a `Clone` of the origin.
- The `claimtest`, `mergetest`, `sessiontest` and `statustest` files listed in Facts: their `init`/`clone` go through `Init`/`Clone`, or a keyed `Built`/`Shared` where several tests build the same content. A test that runs only read-only commands (`status`, `next`, `brief`, `state`, `decisions`, `journeys`, `log`, without `--fetch`; the view's invariant that they have no side effect, `development-view.md:253`) asks `Shared`: first candidates `statustest`'s `clone` (`main_test.go:17`) and `remote` (`main_test.go:113`), keyed by their files. A test that claims, files, gates or fetches asks for its own.
- `version_test.go:49`'s `init` of a module copy goes through `gitfixture.Init` on that directory.
- Tests: the moved tests themselves, green and with every name kept (`tools/process/testnames_test.go`).
- Leaves alone: `internal/*` and `tools/*`.

### Stage 4: `internal/*` and `tools/*` tests on the fixture, and the source test (AC-2)

- The `internal/*` and `tools/*` files listed in Facts move to `Init`/`Clone`/`Shared`/`Built`. Each package now asking `gitfixture` calls `gitfixture.Cleanup` from its `TestMain` (a `gitfixture.Main(m)` that wraps `testgit.Main` and `Cleanup` is the agent's choice).
- `internal/runner/around_test.go:192`: the fake session's `git clone` goes: the test makes the "other" clone with `gitfixture.Clone` before the step and passes its path in the fake's environment (`Runner.Env`, `docs/gotchas.md` "A runner test's fake claude"); the script only works in it.
- `tools/process/bugbunny_test.go:73,177` clone this repository through `gitfixture.Clone`. `tools/process/testgithostile_test.go:42` proves the hostile config with `Init` under its environment (an `opts` field for extra environment), or with a commit in a fixture repository; it keeps T-068 AC-3's name and what it proves. `tools/smoke/smoke_test.go:20`'s refusing origin is an `Init` bare whose hook the test writes.
- AC-2 test: `internal/gitfixture/source_test.go`, `T-143 AC-2: …`. It walks the module from its root (`go list -m -f {{.Dir}}`, or up from the package to `go.mod`), parses with `go/parser` every `_test.go` file and every non-test file of `cmd/factory/internal/factorytest` and `internal/testgit`, skipping `internal/gitfixture`'s own files, `internal/testgit/testgit_test.go`, `vendor`, `testdata` and `.git`. It reports `file:line` for (a) a string literal `"init"` or `"clone"` that is an argument of a call or an element of a composite literal, unless the literal before it is a message flag (`-m`, `-qm`, `-am`) or the call is not a git call (the build tunes the rule against the false positives in Facts: `transcript_test.go:21` holds `"init"` inside a JSON string, not as an element), and (b) a string literal matching `\bgit\s+(-C\s+\S+\s+)?(init|clone)\b` (a shell script). It also parses `internal/gitfixture`'s non-test files and fails when an `init` there has no `--template=` beside it. A planted file under `t.TempDir()` with `exec.Command("git", "init")` checks that the scan finds it (the scan takes the root as an argument).
- Docs: the development view's `internal/gitfixture` row (its API, sharing, the scan), "Engine against real git" (`:187`), gotchas' "Repository fixtures copy a base" and the testgit entry (`docs/gotchas.md:126-128`).
- Leaves alone: tool code outside tests (`tools/bench`, `tools/judgeeval`, `tools/replay`'s `prepare.go`/`score.go`), decision E.

### Stage 5: the bound and the tries (AC-1, AC-4, AC-5)

- Run `make test-churn` three times on the tip. Set `tools/churn`'s bound constant to `ceil(baseline / 10)`, beside the baseline, its date and commit; drop the `-bound` flag's default use or keep it as an override for tests only. If the median is above a tenth, set the bound at the reached median rounded up to the next hundred and write decision F naming the figure, the baseline, why the rest stays (what writing tests commit, see Facts), and that the title's "a tenth" reads as that figure.
- AC-1 test: `tools/churn/main_test.go`, `T-143 AC-1: …`: the tool on a stream above the constant exits non-zero naming the total and the bound, on one at or below it exits 0, prints each package and the total; and `tools/process/testload_test.go` gets a case that `test-churn` runs `$(GOTEST) -json ./...` (the same packages and flags as `test`) with a fresh `TMPDIR`, as it holds `test-times` today. On the base the target does not exist (the test fails there).
- AC-4 and AC-5 are tries after the merge; the build writes them into `ship-notes.md` as T-086 did: `make test-times` three times each at the merge-base and at `origin/main` after, same `TEST_P`/`TEST_PARALLEL` on an idle machine; `make check` with `top -o cpu` open, `fseventsd`'s CPU.

## Decisions to record

### D-NNN (A) — make test's churn is counted by sampling each test process's own TMPDIR (agent's choice)

**Context**: T-143 bounds the files `make test` creates. macOS gives no unprivileged way to count every file a process creates (`fs_usage` and `eslogger` need root, FSEvents needs cgo), and `t.TempDir` removes its files before a count at the end can see them. The item's draft counted at the fixture, but on `origin/main` most test repositories bypass it, so the baseline would count a fraction and the before and after would measure different things.

**Decision**: with `FACTORY_TEST_CHURN` set, `testgit.Setup` gives the test process a `TMPDIR` of its own and walks it every 25 ms, keeping every non-directory path it sees; `testgit.Cleanup` prints `churn: <n> files`. `make test-churn` sets the variable and a fresh `TMPDIR`, and `tools/churn` sums the lines from `go test -json` per package. A file that lives less than one interval is not counted (git's lock and temporary files), nor a file a package without `testgit` writes; both are the same before and after. The count varies a little between runs; the bound is checked against the median of three. Rejected: the fixture's own tally (partial on the base); `inotify` (Linux only); `df -i` on a dedicated volume (not portable).

**Consequences**: the same instrument measures `origin/main` and the branch; with the variable unset tests run as before.

### D-NNN (B) — The churn bound is a tenth of the baseline measured with the counter alone, written in tools/churn (agent's choice)

**Decision**: the baseline is the median of three `make test-churn` runs on stage 1's tree, which differs from `origin/main` by the counter alone, written in `tools/churn/main.go` with the runs, commit and date. The bound is the baseline divided by ten, rounded up. If the fixture's work leaves the total above it, the bound is the reached figure, written in a decision of its own with why (never raised silently).

### D-NNN (C) — make test-churn runs make test's packages and flags under the counter; make check does not run it (agent's choice)

**Context**: the `Makefile` is in `checks:` (`.claude/factory.yml:12`). **Decision**: `test-churn` runs `$(GOTEST) -json ./...` (D-183's flags) with `FACTORY_TEST_CHURN=1` and a fresh `TMPDIR`, removed after, into `go run ./tools/churn`. It is a person's and a try's command like `test-times` (D-152 §2): running the suite twice would double the gate. The gate keeps AC-2's source test, which catches the usual way the churn returns.

### D-NNN (D) — Tests that only read share one repository per key; tests that write get a copy of a lean snapshot (agent's choice)

**Context**: D-099 and D-158 copy a base or a keyed snapshot into every test. A copy of today's base is 48 files, 16 with `--template=`.

**Decision**: `gitfixture.Shared` builds once per key per process and hands the same read-only tree to every caller; git reads it with `GIT_OPTIONAL_LOCKS=0`, so parallel readers take no `index.lock`. A writer gets its own copy, as `Built` does. Every `git init` and `git clone` of the fixture passes `--template=` and sets the identity with `--config`. Copies stay rather than `git clone --shared`: a copy starts no process and a `--shared` pair saves two files for two processes. `testgit`'s config adds `core.logAllRefUpdates=false` and `transfer.unpackLimit=1` when the count shows they save files. Supersedes nothing; refines D-099 and D-158.

### D-NNN (E) — Only internal/gitfixture's code starts git init or git clone in the module's tests, and a source test holds it (agent's choice)

**Decision**: `internal/gitfixture/source_test.go` scans every `_test.go` file and the non-test files of `cmd/factory/internal/factorytest` and `internal/testgit` for a `"init"`/`"clone"` git argument or a shell `git init`/`git clone`, naming `file:line`; exempt are `internal/gitfixture` itself and `internal/testgit/testgit_test.go`. Tool code outside tests (`tools/bench`, `tools/judgeeval`, `tools/replay`'s `prepare.go` and `score.go`) is not scanned: it builds repositories as a tool, outside `make test`. A fixture `init` without `--template=` fails it too. It runs in `make check`.

### D-NNN (F) — only if stage 5's median is above a tenth: the churn bound is <figure>, not a tenth (agent's choice)

Draft at stage 5 with the measured figures: baseline, median after, what stays (writing tests' commits and worktrees, the factory binary's worktrees, Go's build directories under `TMPDIR`), and that T-143's title reads as that figure.

## Verification

- Stage 1: `make test-churn` prints one line per package and a total and exits 0; `FACTORY_TEST_CHURN= make test` prints no `churn:` line; `go test ./tools/churn ./internal/testgit`; three runs' figures in `tools/churn/main.go` and `ship-notes.md`; `make check`.
- Stage 2: `go test -run 'T-143' ./internal/gitfixture -v`; `make test-churn`, its total lower than stage 1's baseline; `make check`.
- Stage 3 and 4: `make check`; `make test-churn` after each, total falling; `grep -rnE '"(init|clone)"\s*,' --include='*_test.go' . | grep -v -- 'm", "init"'` lists only `internal/gitfixture` and `internal/testgit/testgit_test.go`; stage 4: revert one moved file locally and see `T-143 AC-2` fail naming it.
- Stage 5: `make test-churn` passes on the tip; in a scratch worktree of the merge-base (`git worktree add`), `make test-churn` fails with "No rule to make target"; `go test -run 'T-143 AC-1' ./tools/churn ./tools/process`; `make check`.
- Every stage: `make test-times` once, to see no package got slower by much (the try, AC-4, is after the merge).

## For the build session

- **The session's git environment carries a push URL to nowhere** (`GIT_CONFIG_COUNT`/`GIT_CONFIG_KEY_n`, seen while planning: a probe's `git push` failed with `.git/factory/no-push/nowhere.git`). `testgit.Setup` unsets those for the tests; a probe by hand outside `go test` needs `env -u GIT_CONFIG_COUNT -u GIT_CONFIG_PARAMETERS …` and the `GIT_CONFIG_KEY_n`/`VALUE_n` pairs, and `git -c` is refused by this session's permission rules: write a config file and point `GIT_CONFIG_GLOBAL` at it.
- **Top-level parallel tests wait until every serial test of the package ends**: AC-3's test is serial so the `TMPDIR` walk sees only its own asks.
- **A read-only snapshot fails `os.RemoveAll`**: `gitfixture.Cleanup` makes its directories writable first, as `runner.removeAll` does (`docs/gotchas.md`, `os.RemoveAll`).
- **`git status` writes `index.lock` opportunistically**; two parallel readers of one shared checkout collide without `GIT_OPTIONAL_LOCKS=0`. The read-only commands' invariant (`development-view.md:253`) is about the repository's content, not git's optional locks.
- **A "read-only" command with `--fetch` writes** (`FETCH_HEAD`, remote refs): such a test asks for its own repository.
- **`user.useConfigOnly`**: a clone the fixture makes that the binary or a fake session commits in carries `user.name`/`user.email` in its config (`Clone`'s `--config`), or the commit fails (BUG-027).
- **`go list ./...` includes `docs/work-items/T-063/bin`**, a package under `docs/` with a `testmain_test.go`: the AC-2 scan walks it like any other.
- **The commit message `-qm "init"` and JSON `"subtype":"init"` are not git inits**: the grep in Facts drops the first; `internal/runner/transcript_test.go:21` is the second. The AST rule must not flag either.
- **Moving a helper must keep every test and `t.Run` name** (`tools/process/testnames_test.go`), and the first commit of a `Copy` fixture stays the shared empty `init` (`docs/gotchas.md:128`): a test that counts commits counts it.
- **`factorytest.Main` builds the binary under `TMPDIR` before `m.Run`**: with the counter on, Go's build directory is in the count. Start the sampler before or after the build in every `TestMain` the same way, before and after the change, or the baseline and the bound count different things.
- **Stale after the build**: `docs/gotchas.md:126` ("a repository a test makes with `git init` or `git clone`, not from `gitfixture`") and `:128` ("copy a base built once per test process"), the development view's `internal/gitfixture` row (`:69`) and `:187`.

## Read first

- `docs/architecture/development-view.md#package-map`
- `docs/architecture/development-view.md#test-layers`
- `docs/architecture/development-view.md#tooling`
- `docs/architecture/development-view.md#for-the-next-milestones`
- `docs/gotchas.md#writing-tests`
- `docs/decisions/D-158.md`
- `docs/decisions/D-152.md`
- `docs/decisions/D-183.md`
