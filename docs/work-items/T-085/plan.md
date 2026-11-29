# T-085 plan: make test finishes in under 60s on an 8-core Mac, measured first on a quiet machine with a per-package timing report

## Owner questions

None.

## Answers taken

- **The kind is feature, staged, and the timing target stays a `[tried]` criterion, never an assertion in `make check`** (the item's Notes, agent's choice; D-001: the engine and the suite grade the code, not the machine's load).
- **`make check`, the gate and `make test` keep running every package** (D-105 §3; the item's Scope rules out running fewer).
- **AC-1's report is a small Go program under `tools/` reading `go test -json` on stdin** (the item's Notes, agent's choice); drafted below as a decision.
- **The quiet-machine measurement at `origin/main` is the owner's try, not this session's** (agent's choice). This session's machine was not quiet: load average 7.9 before the first run, 35 before the CPU run, 124 to 150 while the suite ran (`uptime`, 2026-11-29 13:24 to 13:44). The numbers below are what it measured under that load, with CPU seconds beside wall seconds so the load matters less. AC-2's try re-runs the measurement at `origin/main` on a quiet machine and writes it into this section's Facts under "Quiet measurement" (see For the build session: `make test-times` does not exist at `origin/main`).
- **If a stage's tip already meets AC-2's targets on the build machine, the stages after it are left out** (agent's choice, the item's Notes): the build says so with `make test-times`'s output in `ship-notes.md`, and AC-2 is attached to the last stage built.

## Facts

### The suite at `origin/main` (e6ba345), measured 2026-11-29 on this 8-core Mac, under load

`go test -count=1 -json ./...` (the same packages and flags as `make test`), each package's `Elapsed` from its final `pass` event, slowest first; wall 287s, exit 0:

| s | package |
|---|---|
| 219.3 | internal/runner |
| 156.7 | cmd/factory/prtest |
| 135.1 | cmd/factory/mergetest |
| 131.6 | cmd/factory/gatetest |
| 125.4 | tools/judgeeval |
| 122.2 | internal/dashboard |
| 119.3 | cmd/factory/sessiontest |
| 116.4 | cmd/factory/statustest |
| 101.9 | cmd/factory/claimtest |
| 68.5 | internal/state |
| 67.2 | tools/bench |
| 64.5 | tools/process |
| 20.8 | tools/stage |
| 20.7 | cmd/factory |
| 16.9 | internal/brief |
| 8.1 | tools/smoke |
| ≤ 5.8 | the other ten packages (gitfixture, gitcat, items, testgit, product, steps, tools, docs/work-items/T-063/bin, adapter, outcome) |

- **The suite is CPU-bound, and mostly in the kernel**: `/usr/bin/time -l go test -count=1 ./...` read 274s real, 541s user, 824s sys (1365 CPU seconds; 7.3 million involuntary context switches). On 8 cores that is a floor of 171s wall however the tests are arranged; under 60s needs the suite's CPU cut by about two thirds (to under 480 CPU seconds), not only more parallelism. sys above user on every CPU-heavy package says process starts (fork/exec of git, the factory binary, fake `claude` shell scripts) are the cost.
- **Each slow package run alone** (`/usr/bin/time -p go test -count=1 ./<pkg>`, one after another, load still 36 to 57):

| package | real s | user s | sys s | what it means |
|---|---|---|---|---|
| internal/runner | 88 | 99 | 145 | CPU-heavy; 2.8 cores busy, so a few long tests bound it |
| tools/judgeeval | 90 | 32 | 38 | serial: no test calls `t.Parallel` |
| cmd/factory/mergetest | 49 | 57 | 87 | CPU-heavy |
| cmd/factory/prtest | 43 | 59 | 93 | CPU-heavy |
| internal/dashboard | 38 | 12 | 16 | serial: no test calls `t.Parallel` |
| internal/state | 31 | 50 | 89 | CPU-heavy, fixture building |

- **`tools/judgeeval` alone takes 90s, over the 60s target on an idle machine**: its ten top-level tests run one after another (`grep -c t.Parallel tools/judgeeval/*_test.go` is 0), the slowest `TestJudgeEvalArms` 24.4s, `TestJudgeEvalRegression` 21.3s, `TestJudgeEvalReport` 8.9s, `TestJudgeEvalGrading` 8.2s. They cannot simply be marked parallel: `evalEnv` sets `PATH`, `HOME`, `GOMODCACHE`, `GOCACHE`, `FACTORY_PLUGIN_DIR`, `FAKE_DIR`, `FAKE_LOG` with `t.Setenv` (`tools/judgeeval/judgeeval_test.go:113-133`), which panics under `t.Parallel`, and `run` calls `judgeEval` in-process (`tools/judgeeval/judgeeval_test.go:189-194`), whose children inherit the process environment (`tools/judgeeval/main.go:397-401`, `cmd.Env = append(os.Environ(), ev.env...)`) and whose `claude` is found on the process's `PATH` (`tools/judgeeval/grade.go:64`, `tools/judgeeval/buildcase.go:260`).
- **`internal/dashboard` is serial too** (0 `t.Parallel`), slowest `TestDashboardTries` 11.3s, `TestDashboardSteers` 4.8s; its tests use `t.Setenv` for `FACTORY_BLOCK_USD`, `FACTORY_WEEKLY_USD`, `FACTORY_USAGE_COMMAND` (`internal/dashboard/dashboard_test.go:168-169`, `:264-265`, `:343-345`, `:374-389`; `internal/dashboard/pause_test.go:30-31`), which `runner` reads through `environ.Get(env, …)` from an env it is given (`internal/runner/pace.go:170`, `:176`), so the dashboard can pass them instead of setting them. `tools/bench` is serial (3 tests, 0 `t.Parallel`) and sets `GOCACHE` in `TestMain` (`tools/bench/bench_test.go:23-39`), which is safe.
- **`internal/runner`'s long tests run their subtests one after another**: `TestStudy` 42.0s, `TestGateOwnerExit` 28.3s, `TestPushFiledOnlyTheSessionsFilings` 21.2s, `TestFileReadsANewItem` 19.9s, then eight more between 15 and 19s (alone, `go test -json`). Each top-level test calls `t.Parallel` but its `t.Run` subtests do not (`internal/runner/study_test.go:165-178`, `internal/runner/gateowner_test.go:97-134`).
- **Git starts per package run alone**, counted with a `git` wrapper first on `PATH`: internal/runner 16,088 (rev-parse 3,311, diff 2,631, for-each-ref 2,202, cat-file 1,428, rev-list 954, worktree 947); cmd/factory/prtest 8,843 (diff 1,238, rev-parse 1,049, worktree 782, for-each-ref 710, show 704); internal/state 5,868 (diff 931, commit 893, add 892, push 672, for-each-ref 576); tools/process 2,898. So runner's and prtest's git starts are mostly the engine's and the tools' reads; state's are mostly fixture building (add, commit, push per test).
- **The engine already memoises within one `Engine`**: one `git cat-file --batch` for every lookup (`internal/state/state.go:202-203`, T-062), `mergedCache`, `aheadCache`, `staleCache` (`internal/state/state.go:210-215`), one `for-each-ref` of branches in `New` (`internal/state/state.go:250`). What repeats is building a new `Engine` (each a new `for-each-ref`, adapter read and `rev-parse` of the base, `internal/adapter/adapter.go`) per command and per runner loop, and the tools' own `rev-parse` calls (`internal/tools/gate.go`, `push.go`, `merge.go`, `pr.go`, `evidence.go`, `git.go`).
- **A base repository built once and copied already exists** (`internal/gitfixture/gitfixture.go:45`, `Copy`, T-060) and is used by only five test files: `cmd/factory/statustest/main_test.go`, `internal/runner/runner_test.go` (2), `internal/runner/split_test.go`, `internal/state/state_test.go`.
- **`make test` is `go test -count=1 ./...`** (`Makefile:18-19`); `make test-fast` leaves out the six command-test packages (`Makefile:26`); `make check` is `lint test build` (`Makefile:38`). The development view's commands table names `make test` and `make test-fast` (`docs/architecture/development-view.md:204-205`).
- **`go test -json` already parses in this repository**: `tools/bench/report.go:183-189` reads `Action` and `Test` events to count tests, unexported in a `package main`, so nothing can import it; the new tool reads its own small struct.
- **`tools/process/testpackages_test.go:143-164` already holds that no top-level test name or criterion was lost** in the T-061 split, comparing against the packages it names; the item's "no test asserts less" across this branch is checked by the verification commands below, not by a new test.
- **`go list ./...` skips `testdata` directories**, so a fixture module under `tools/testtimes/testdata/` is not one of the suite's packages.

## Stages

Every stage is a commit series on this one branch; each leaves `make check` green and every test name and criterion of the merge-base in place, so the branch can merge after any of them.

### Stage 1: `make test-times` (AC-1)

- Adds `tools/testtimes/main.go`: a `package main` reading `go test -json` events on stdin; for each package its final `pass`, `fail` or `skip` event's `Elapsed` (a package-level event, `Test` empty), printed one line per package, `<seconds with one decimal>s  <package>`, slowest first, ties by package name; then `wall <seconds>s`, the time from its start to stdin's end. It exits 1 and prints `FAIL <package>` for each package whose final action is `fail` (a build failure is one: `go test -json` ends such a package with a package `fail`), and exits 1 with `no packages` when it read none. It echoes `output` lines of failed tests to stderr so the failure is readable.
- Adds `tools/testtimes/main_test.go`: copies `tools/testtimes/testdata/mod/` (a module with `slow/` whose test sleeps 2s, `quick/` whose test sleeps 0.1s, and a `fails/` package added only in the failing subtest's copy) to `t.TempDir()`, and runs `make -s -f <module root>/Makefile test-times` with the copy as its directory, so it reaches the system through the Makefile target a person runs. `T-085 AC-1` in the subtest names: the `slow` line is first and reads at least 2.0, a `wall` line is last, exit 0; with `fails/` present the exit is non-zero and the output names `fails`.
- Changes `Makefile`: `test-times`, `$(GO) test -count=1 -json ./... | $(GO) run -C '$(HERE)' ./tools/testtimes` (the same packages and flags as `test`, plus `-json`), in `.PHONY`, with a comment naming T-085. The program's exit is the pipeline's, so a failing package fails the target.
- Updates `docs/architecture/development-view.md`: `tools/testtimes/` in the repository layout and the package map, `make test-times` in the commands table (D-008; `tools/process/architecture_test.go` fails without the package map row). `CLAUDE.md`'s command list gains `make test-times`.
- Writes the decision drafted below as "a timing report".
- Leaves alone: `make test`, `make test-fast`, `make check`, the adapter's commands.

### Stage 2: the serial packages run their tests in parallel (part of AC-2's wall)

- `tools/judgeeval`: `judgeEval` takes the environment its children see (`judgeEval(args, env, stdout, stderr)`, `main` passes `os.Environ()`), resolves `claude` on that env's `PATH` and sets `cmd.Env` from it in `grade.go`, `buildcase.go`, `main.go`'s `eval` runner and `arms.go`'s `go` builds; `evalEnv` returns an env slice instead of calling `t.Setenv`; every top-level test calls `t.Parallel`. The tests that run `make judge-eval` (`tools/judgeeval/arms_test.go:237`, `judgeeval_test.go:265`) set `cmd.Env` the same way.
- `internal/dashboard`: tests pass `FACTORY_BLOCK_USD`, `FACTORY_WEEKLY_USD`, `FACTORY_USAGE_COMMAND` through the env the dashboard hands `runner` (find the field the dashboard's server takes; if it reads `os.Environ()` itself, add the field, as the CLI's `p.env` does) and call `t.Parallel`.
- `tools/bench`: its three tests call `t.Parallel` where each has its own output directory.
- `internal/runner`: in `TestStudy`, `TestGateOwnerExit`, `TestPushFiledOnlyTheSessionsFilings`, `TestFileReadsANewItem` and the other tests over 15s, each subtest that builds its own fixture calls `t.Parallel`; a subtest reading a fixture an earlier one changed stays serial.
- Its test reaches the system as before: the same tests, now side by side; `go test -race` on the four packages shows no shared state was missed.
- Updates `docs/architecture/development-view.md`'s `tools/judgeeval` row (`judgeEval`'s environment) and the test-layers text if a helper's contract changes.
- Leaves alone: what any test asserts, and every package's test names.

### Stage 3: fixtures copied, not rebuilt (part of AC-2's CPU)

- In `internal/state` and the cmd/factory command-test packages, the tests whose setup is the same sequence of `add`, `commit`, `push` on a fresh repository take it from `gitfixture.Copy` (one base per package and branch, built once), as `internal/state/state_test.go` and `cmd/factory/statustest/main_test.go` already do for theirs.
- Measured with the git wrapper (For the build session): the stage names, in `ship-notes.md`, each package's git starts before and after.
- Updates the development view's test-layers row for `internal/gitfixture` if `Copy` gains a form.
- Leaves alone: what each fixture holds; a test whose fixture differs is not forced onto a shared base.

### Stage 4: fewer engine and tool git starts per command, and the try (AC-2)

- Profiles where `internal/runner`'s 3,311 `rev-parse`, 2,631 `diff` and 2,202 `for-each-ref` and prtest's 1,049 `rev-parse` come from (the wrapper logging the parent's arguments, or a counter in `gitcat` and `internal/tools/git.go` behind a test-only hook), and removes the repeats the engine or a tool makes within one command: a base resolved once per command, not per tool call; repeated reads inside one engine or one tool call shared. It keeps the process view's invariant "An engine is a snapshot" (`docs/architecture/process-view.md:239`): a command that commits, fetches or pushes builds a new engine before it reads again, and nothing is cached across commands; a repeat that crosses a write (a commit, a push, a session) stays (D-001 §2). Breaking that invariant would be a decision first; this plan does not.
- Its tests are the existing ones: the state every scenario derives is unchanged; a new count, if any, is a test in `internal/state` or `internal/tools` naming the call it saves, never a time.
- **AC-2** reaches the system through the owner's try, not a test: on a quiet 8-core Mac with a warm cache, the measurement at `origin/main` (For the build session gives the command, since `make test-times` is not there), then `time make test` and `make test-times` at the branch's tip. The build of the last stage built runs `make test-times` at the tip and copies its output into `ship-notes.md`, saying how loaded the machine was (`uptime`), so the owner sees how far the try is from the target before trying.
- Updates the process view where it describes a command's git calls (`docs/architecture/process-view.md:9`, `:51`) if what one command starts changes.
- Leaves alone: what any command prints or derives.

## Decisions to record

### D-NNN — make test-times reports each package's elapsed seconds and the wall clock from go test -json; the timing target is a try, never a test (agent's choice)

**Context**: T-060, T-061 and T-064 each missed their `[tried]` timing criteria on 2026-11-29, and each try read elapsed times off `ok` lines by hand. T-085's plan measured the suite: 1365 CPU seconds, most in the kernel, so no package alone says how far it is from under 60s.

**Decision**:
1. `make test-times` runs `go test -count=1 -json ./...`, the same packages and flags as `make test`, into `tools/testtimes`, a `package main` that prints one line per package with its elapsed seconds, slowest first, then the wall clock, and exits non-zero naming each failed package (agent's choice).
2. It is a person's and a try's command: `make check`, the gate and the adapter's `commands` do not run it, and no test fails on elapsed time; a timing target stays a `[tried]` criterion (D-001).
3. It reads its own event struct rather than share `tools/bench`'s, which is a `package main`.

**Consequences**: a try of a timing criterion runs one command and reads a ranked report. A package's elapsed time under `go test ./...` includes waiting on the others; the CPU cost is not in it (`/usr/bin/time -l` gives that).

### D-NNN — tests that run children pass them an environment instead of setting the process's, so they can run in parallel (agent's choice)

**Context**: `tools/judgeeval` (90s alone) and `internal/dashboard` (38s alone) ran serially because their tests set the process environment with `t.Setenv`, which `t.Parallel` refuses; the code under test read `os.Environ()`.

**Decision**: `tools/judgeeval`'s `judgeEval` takes the environment its children see, as the CLI's `p.env` and `environ.Command` already do (development view, extension points: "A CLI command"); the dashboard passes its pacing variables through the env it gives the runner. Their tests build that env and call `t.Parallel`. A new test that would need `t.Setenv` passes an env instead.

**Consequences**: `make judge-eval` behaves the same (`main` passes `os.Environ()`); the two packages no longer bound `make test`.

## Verification

- Stage 1: `go test -count=1 -run 'T-085' -v ./tools/testtimes` passes both subtests; `make test-times` in this checkout prints every package `go list ./... | wc -l` counts, slowest first, then `wall`; a deliberately failing test in a scratch copy makes it exit non-zero naming the package; `go test ./tools/process` (architecture) passes.
- Every stage: `make check`; no test lost, against the branch's merge-base `B=$(git merge-base origin/main HEAD)`:
  - `git worktree add /tmp/t085-base $B && (cd /tmp/t085-base && go test -list '.*' ./... | grep -v '^ok' | sort) > /tmp/base.list`; the same at the tip into `/tmp/tip.list`; `comm -23 /tmp/base.list /tmp/tip.list` is empty.
  - `go test -count=1 -v ./... | grep -c -- '--- PASS'` at the tip is at least the merge-base's.
  - `grep -rhoE '[A-Z]+-[0-9]+ AC-[0-9]+' --include='*_test.go' .` at the merge-base, sorted unique, is a subset of the tip's.
- Stage 2: `go test -count=1 -race ./tools/judgeeval ./internal/dashboard ./tools/bench ./internal/runner`; `go test -count=1 ./tools/judgeeval` alone well under its 90s.
- Stage 3 and 4: the git wrapper's counts per package, before and after, in `ship-notes.md`; `/usr/bin/time -l go test -count=1 ./...`'s user and sys, before and after.
- AC-2 (the owner's try): at `origin/main` on a quiet machine the before command below; at the tip `time make test` and `make test-times`; `make test` under 60s, `internal/runner` under 30s, no `cmd/factory/...` package over 30s. The same run can accept T-060 AC-5, T-061 AC-5 and T-064 AC-5.

## For the build session

- **`make test-times` does not exist at `origin/main`**, so AC-2's "before" run cannot be `make test-times` there. Run, from a worktree at `origin/main`: `go test -count=1 -json ./... | go run -C <this branch's worktree> ./tools/testtimes`. Write that into `ship-notes.md` for the owner's try.
- **This machine is rarely quiet**: 32 sessions and load average 7.9 at rest on 2026-11-29; the suite alone drives it to 124 to 150. Report `uptime` beside every timing, and compare CPU seconds (`/usr/bin/time -l`) when wall seconds disagree.
- **The suite is CPU-bound (1365 CPU s, sys 824 s), so parallelism alone cannot reach 60s**: Stage 2 only removes the serial packages as bounds; Stages 3 and 4 have to cut process starts by about two thirds. Say in `ship-notes.md` how far each stage got rather than claim the target.
- **Counting git starts**: a wrapper first on `PATH`, `#!/bin/sh` / `echo "$*" >> "$T085_LOG"` / `exec <real git> "$@"`, then `T085_LOG=/tmp/x.log PATH=<dir>:$PATH go test -count=1 ./<pkg>`; `wc -l` and the first word after `-C <dir>` give the breakdown. On this Mac the real git is `/opt/homebrew/bin/git`; the wrapper used for the Facts called `/usr/bin/git`, so the counts are right but the timings under it are not. `testgit.Main` keeps the operator's global config out (T-068); it does not touch `PATH`, so the wrapper reaches every package's git.
- **`t.Setenv` panics in a test, or a parent, that called `t.Parallel`**: Stage 2 must remove every `t.Setenv` from a test before marking it parallel, including in helpers (`evalEnv`); `os.Unsetenv` in `evalEnv` (`tools/judgeeval/judgeeval_test.go:131`) changes the whole process and goes too.
- **`go test -json` reports a build failure as a package `fail` with `FailedBuild`, and a package with no test files as `skip`**; print skipped packages too (the AC says every package `go list ./...` returns), with their elapsed.
- **Under make, `sh` has no `pipefail`**: the pipeline's exit is `tools/testtimes`'s, so the program must fail on any failed package and on an empty input (go test that could not start).
- **A new package must be in the development view's package map** or `tools/process/architecture_test.go` fails (D-008); `tools/testtimes/testdata/mod` is its own module (its own `go.mod`), so `go vet ./...` and `gofmt -l .` must still pass with it: gofmt reads testdata too, so format the fixture's files.
- **`tools/process/testfast_test.go` reads the Makefile** (T-069): adding `test-times` near `test-fast` must not change the lines it matches.

## Read first

- `docs/architecture/development-view.md#package-map`
- `docs/architecture/development-view.md#test-layers`
- `docs/architecture/development-view.md#tooling`
- `docs/architecture/development-view.md#for-the-next-milestones`
- `docs/architecture/process-view.md#for-the-next-milestones`
- `docs/decisions/D-105.md`
- `docs/gotchas.md#the-engine-reads-git-not-your-checkout`
