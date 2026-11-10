# T-016 plan: A pinned benchmark run reports, for a release, what the factory shipped, what it cost, and how much of a held-out scenario suite the result passes

## Owner questions

None.

## Answers taken

- **What the tool is and is not.** `tools/bench` is a tool of this repository, run by `make bench`; it is not a `factory` command, adds no state, step or adapter field, and nothing in the engine reads its report (D-001, D-019 §1, §4).
- **The holdout runs outside the repository the sessions see** (D-019 §4): it is run in place from `benchmarks/<name>/holdout/` against a clone of the finished origin, and never copied into the output's repository, origin or worktrees (the item's AC-1).
- **The real run is not part of this item's stages.** A real ShareShed run costs about $52 plus the judges (the item's Notes); running it for a tagged release, and committing its `report.json` under `benchmarks/<name>/reports/`, is M1's (b) (D-019 §2) and is spent by the owner when cutting a release. The build proves the tool with the fake `claude`, as the item's Notes say. No stage here spends money beyond a session's budget, so D-005 §3's money case is not reached.
- **The smoke command (T-018) is not waited for.** The item's Notes allow the holdout to start the application by itself until T-018 lands; T-018 is pending and depends on T-013 (`docs/work-items/T-018.md:8`). The benchmark's brief names how the application starts (draft decision B below), so the holdout does not depend on a generated adapter's commands.
- **Owner questions are `None.`** The calls below (output directory, holdout contract, what "own tests" counts, the brief's acceptance interface, exit codes) change neither the vision's scope nor a success measure: D-019 §3 already defines the holdout measure, and these say how this tool computes it. Each is a proposed decision the owner can overrule in review (D-005 §4).

## Facts

- `factory inception <brief.md>` runs one opus session in the main checkout, then fetches and checks that the base holds an adapter and at least one item; it logs one entry with item `-` and step `inception` (`internal/runner/runner.go:332`, `:361`, `:392-399`; dispatch `cmd/factory/main.go:75-83`).
- Inception's base is origin's default branch, from `refs/remotes/origin/HEAD`, else `main`; a clone of an empty remote has no `origin/HEAD` (`internal/runner/runner.go:341-342`, `docs/gotchas.md` "Running sessions"). The fixture `newRepo` seeds one commit on the bare origin before cloning for this reason (`internal/runner/runner_test.go:276-297`).
- The inception step tells the session to write `forge: none` and `merge: self` and that T-001 is a skeleton serving one page with a test that reaches the running server; it names no command that starts the server (`steps/inception.md:52-76`). So with no forge, ship takes an item to `done` by itself and `factory run` can work the whole roadmap with no owner.
- `factory run [--max N] [--budget USD]` loops `Runner.Run`: in-flight items first, then ready ones, until none needs a session, `max` steps ran or `budget` is spent; inception's cost is not counted in that budget (`cmd/factory/main.go:160-174`, `internal/runner/runner.go:272-306`). `--max` defaults to 20 (`cmd/factory/main.go:162`).
- `step`, `run` and `inception` refuse to start without the plugin; `FACTORY_PLUGIN_DIR`, else the checkout above the binary's `bin/`, else the install record (`cmd/factory/main.go:275`, `cmd/factory/plugin.go:20`). A test must clear the plugin variables and set `HOME` (`plugEnv`, `cmd/factory/plugin_test.go:82-94`).
- The runner calls `claude` from `PATH` unless `Runner.Claude` is set; `cmd/factory` never sets it (`internal/runner/runner.go:404-408`, `cmd/factory/main.go:73`). A test puts a fake `claude` first on `PATH`.
- The run log is `<git common dir>/factory/runs.jsonl` of the repository the run used (`internal/runner/runner.go:500-531`). Each `Entry` has `item`, `step`, `attempt`, `model`, `cost_usd`, `seconds`, `outcome`, `tokens` (`internal/runner/runner.go:111-133`).
- `runner.ReadLog`, `runner.Report` and `runner.Totals` already fold the log into per-item rows with steps, first-attempt steps, retries, cost, seconds and cycle time, and a totals row (`internal/runner/report.go:15-36`, `:52`, `:75`, `:126`). Inception's entry folds into a row for item `-`.
- A retried step's attempt 2+ logs the whole session's cost, so an item's cost with retries reads high until BUG-009 lands (`docs/gotchas.md` "Running sessions"). The report inherits this.
- `factory version` prints the ldflags version, else the module version, else `dev` (`cmd/factory/version.go:12-21`); `make build` sets no ldflags and a build in a worktree embeds no VCS info, so it prints `dev` there (`Makefile:15-16`, `docs/gotchas.md` "Writing tests"). `make dist` stamps `VERSION = git describe --tags --always --dirty` (`Makefile:9`).
- Item worktrees default to `../<repo>-worktrees` next to the repository (`internal/adapter/adapter.go:79-81`, `:116-117`), so a generated repository at `<out>/repo` puts its worktrees at `<out>/repo-worktrees`.
- The architecture test requires every Go package, outside `testdata`, `bin`, `dist` and dot-directories, to be named in the development view's package map (`tools/process/architecture_test.go:37-80`, skip at `:45`). `tools/bench` is a new package and must be named there.
- `cmd/factory` tests isolate git from the operator's config with `GIT_CONFIG_GLOBAL` and `GIT_CONFIG_NOSYSTEM`, because commit signing would leak in (`cmd/factory/main_test.go:21-29`). A bench test that drives git and `factory` needs the same.
- The fake sessions in `internal/runner/runner_test.go` (`fakeClaude` `:27`, `fakeInception` `:254`) are shell scripts that read the prompt from stdin, commit, push, and print one JSON result. `fakeShipFix` (`:341`) switches on the prompt's first line (`# sf-ship `, `# sf-judge-tests `); a bench fake can switch the same way on `# sf-inception`, `# sf-build`, `# sf-judge-tests`, `# sf-ship`.
- The planned scenario for this item reads "A tool of this repository beside `tools/process`; `benchmarks/`" (`docs/architecture/scenarios.md:478`). Scenarios end at 18 (`docs/architecture/scenarios.md:438`).
- The vision already names the measures this tool reports: holdout beside own tests, and cost per shipped item on the pinned benchmark (`docs/vision.md:53-55`).
- The ShareShed stakeholder brief exists only as the prompt of the 2026-11-07 inception session, in the git-ignored run directory of the main checkout (`benchmarks/shareshed/shareshed/.git/factory/sessions/20261107-192805-inception-inception.json.prompt.md`, under `## The stakeholder brief (stakeholder-brief.md)`). That path is in the main checkout's `.git/info/exclude` as `/benchmarks/`.

## Stages

Each stage is one session and merges on its own. The tool is one `package main` under `tools/bench/` with its tests beside it; the fixture benchmark is `tools/bench/testdata/tiny/` (skipped by the architecture test). Tests build `bin/factory` once in `TestMain` into a temp `bin/` (with `-ldflags -X main.version=v0.0.0-bench`), set `FACTORY_PLUGIN_DIR` to the module root, `HOME` to a temp dir, the git isolation variables, and put a fake `claude` first on `PATH`. They run the tool's `main`-level function (`bench(args, stdout) error`, not `os.Exit`), so the test reaches the system as `make bench` does, through real `git` and the real `factory` binary.

### Stage 1: `make bench` builds the repository and origin and runs inception and the roadmap, without the holdout (AC-1)

Adds:
- `tools/bench/main.go`: flags `-name`, `-benchmarks` (default `benchmarks`), `-out`, `-budget` (USD, default 80), `-max` (steps, default 200), `-factory` (default `bin/factory`). It:
  1. refuses an output directory that is inside the factory checkout (`git rev-parse --show-toplevel` of the benchmarks dir) or that exists and is not empty: Claude Code reads `CLAUDE.md` from parent directories, and a session under the checkout could reach `benchmarks/<name>/holdout` by relative path;
  2. makes `<out>/origin.git` (`git init --bare -b main`), seeds one empty commit on `main` from a temp seed outside `<out>/repo`, clones it to `<out>/repo` (so `origin/HEAD` exists), sets a local `user.name`/`user.email` if none;
  3. copies `brief.md`, and only it, to `<out>/brief.md`; runs `factory --repo <out>/repo inception <out>/brief.md`;
  4. runs `factory --repo <out>/repo --offline run --max <max> --budget <budget minus inception's cost>`, the inception cost read from the run log's `-` entry;
  5. writes progress to stderr. Report writing is Stage 2; here it ends after `run`.
- `tools/bench/bench_test.go` with `TestBench` "T-016 AC-1: make bench builds a fresh repository and bare origin from the brief, runs inception and factory run within the budget, and never copies the holdout". The fake `claude` pushes an adapter (`forge: none`, `merge: self`, `test_globs: ["*_test.go"]`, `judges: []`) and one chore `T-001` on inception, then builds (claim, a test naming `T-001 AC-1`) and ships (`status: done`). The holdout fixture holds a file with a unique marker string; the test then greps every file under `<out>` and every object in `<out>/origin.git` (`git cat-file --batch-all-objects --batch`) for the marker and finds none, and checks `<out>/repo/.git/factory/runs.jsonl` has an `inception` entry and a `ship` entry that advanced. A second subtest gives `-budget` below inception's fake cost and checks `run` was passed a budget that stops it (no `build` entry).
- `tools/bench/testdata/tiny/brief.md`, `tools/bench/testdata/tiny/holdout/run` and its marker file.
- `Makefile`: `bench: ` target, `B` and `O`, `BUDGET`, `MAX` passed through; builds `bin/factory` with `-ldflags "-X main.version=$(VERSION)"` so the version in the report is a tag or a describe, then `go run ./tools/bench`. Default `O` is `$(HERE)../software-factory-bench/$(B)-<UTC stamp>`, a sibling of the checkout like the worktrees.
- Docs in the same commit: `docs/architecture/development-view.md` (layout line and package map row for `tools/bench`; the Makefile line), `docs/architecture/physical-view.md` (the output directory beside the checkout and why), `docs/architecture/scenarios.md` (scenario 19 "The owner runs the pinned benchmark", AC-1's test; drop the planned row), `CLAUDE.md` commands line (`make bench B=<name>`), `docs/gotchas.md` entries from "For the build session".

Leaves alone: `internal/*` and `cmd/factory` (no engine change); report and holdout (Stage 2); `benchmarks/shareshed` (Stage 3).

### Stage 2: the holdout runs, and the run writes `report.json` and a table (AC-2, AC-3)

Adds to `tools/bench`:
- After `run`: clone `<out>/origin.git` at its default branch to `<out>/result`. Own tests: run the result's adapter `commands.gate` there (`sh -c`), record command, exit code and the last 20 lines; when `<out>/result/go.mod` exists, also `go test -json ./...` and count passed and total tests (draft decision C).
- The holdout: run `benchmarks/<name>/holdout/run <out>/result` with the holdout directory as its working directory, `BENCH_SCRATCH=<out>/holdout-scratch` (outside `result`), and a timeout (`-holdout-timeout`, default 10m). Its stdout is TAP: `1..N` then `ok n - name` / `not ok n - name`. Total is the plan's `N`; a check missing from the output, or a holdout that exits early, counts as failed with the exit status recorded; no plan line means total 0 and an error note.
- `report.json` in `<out>`: `benchmark`, `factory_version` (from `factory version`), `started`, `finished`, `budget_usd`, `models` (each step's distinct models from the log, `{"inception":["opus"],"build":["opus"],...}`), `items` (`runner.Report` rows), `total` (`runner.Totals`), `own_tests` (`command`, `exit`, `passed`, `total`, `tail`), `holdout` (`passed`, `total`, `checks` with name and pass, `exit`, `error`).
- The table on stdout: the `factory log` columns per item and total (ITEM, STEPS, FIRST, RETRIES, COST, CYCLE), then lines `factory <version>`, `models: build opus, ship sonnet, …`, and `own tests  <passed>/<total>  holdout  <passed>/<total>` on one line.
- Exit status: 0 once the report is written, whatever the holdout or own tests say; non-zero only when the tool could not make the repository, inception failed (report still written, with `error`), or the report could not be written (draft decision D).

Tests in `tools/bench/bench_test.go`:
- `TestBenchReport` "T-016 AC-2: the run writes report.json and prints per item and in total steps, first-attempt steps, retries, cost and cycle time, the factory version, each step's model and the holdout's passed and total checks": checks the JSON fields against the fake's known costs, `v0.0.0-bench`, the fake's model names and the tiny holdout's `2/3`.
- `TestBenchReport` "T-016 AC-3: a result whose own tests pass and whose holdout has a failing check shows both numbers side by side and exits 0": the fake builds a Go module whose test passes, the holdout fails one check; asserts the one table line holds both numbers and `bench` returned nil.
- Docs: scenario 19 gains these tests and the report's shape; the development view's test layers table names `tools/bench`.

Leaves alone: anything that would read `report.json` as state; the engine.

### Stage 3: the ShareShed benchmark and its holdout (no AC; the content the tool runs)

Adds:
- `benchmarks/shareshed/brief.md`: the stakeholder brief from the 2026-11-07 prompt (Facts), unchanged, plus one appended section "How the association will try it" (draft decision B): `make serve` starts the application on `$PORT` with its data under `$DATA_DIR`, and the HTTP JSON requests the association's checker makes for sign up, approve a member, list a tool, reserve it for dates, return it, and rate the lender, with the status codes and fields each answer carries. Nothing else of the brief changes.
- `benchmarks/shareshed/holdout/run` and its scenarios: starts `make serve` in a copy of the result under `$BENCH_SCRATCH` (so the result's checkout is not written to), waits for the port, runs the composed scenarios from the item's Scope (sign up, be approved, lend a tool, reserve it, return it, rate) plus the compositions a builder's own tests rarely make (a reservation over dates already taken is refused; an unapproved member cannot reserve; a returned tool is available again; a rating is visible on the lender), prints TAP, and stops the server. Written in POSIX `sh` with `curl`, or Go run with `go run` from the holdout directory: the build's choice, recorded in the README.
- `benchmarks/README.md`: what a benchmark is, the holdout contract (TAP, argument, `BENCH_SCRATCH`), who may author a holdout, how to run `make bench B=shareshed` and where to commit `reports/<tag>.json`.
- `tools/process`: `TestBenchmarksAreWellFormed`, every `benchmarks/*/` has `brief.md` and an executable `holdout/run` (a conformance test of this repository, not an engine rule).
- The holdout is checked by hand against a throwaway stub server written by the build session from the brief's appended section alone (Verification), not against any generated repository.
- `.gitignore`: nothing needed if the output stays outside the checkout; see "For the build session" on `.git/info/exclude`.

Leaves alone: the real run and `reports/` (the owner's, at a release); the ignored `benchmarks/shareshed/shareshed*` directories of the main checkout.

## Decisions to record

Ids are taken with `make next-id P=D` in the build, right before writing.

**A — `make bench` runs a benchmark from a brief into a directory outside the checkout, and the holdout is run in place against a clone of the result (agent's choice).**
Context: T-016, D-019 §3–4. A session started under the factory's checkout reads its `CLAUDE.md` and can reach `benchmarks/<name>/holdout` by path.
Decision: 1. `tools/bench` (`go run ./tools/bench`, `make bench B=<name> [O=] [BUDGET=] [MAX=]`) is a tool of this repository; nothing in the engine reads its output. 2. The output directory defaults to `../software-factory-bench/<name>-<UTC stamp>` beside the checkout and is refused inside it or when not empty. It holds `origin.git`, `repo`, `repo-worktrees`, `brief.md`, `result`, `holdout-scratch` and `report.json`. 3. Only `brief.md` is copied; the holdout runs from `benchmarks/<name>/holdout/` with the result's path as its argument. 4. `BUDGET` (default 80 USD) covers inception and the run: the run gets what inception left. `MAX` defaults to 200 steps. 5. The holdout speaks TAP (`1..N`, `ok`/`not ok`); a check it never reports counts as failed.
Consequences: isolation is by not copying and by distance, not by a sandbox: a session with file access could still open the holdout by absolute path. The report for a tagged release is copied by hand to `benchmarks/<name>/reports/<tag>.json`.

**B — The ShareShed brief gains a section naming how the residents' association will try the application: `make serve` and an HTTP JSON interface (agent's choice).**
Context: the original brief names no interface, and the inception step names no start command (`steps/inception.md:52-76`); a holdout run from outside needs both. T-018's smoke command is not there yet and would start the app, not say how to drive it. SpecBench's hidden suites likewise rely on an interface the spec states.
Decision: `benchmarks/shareshed/brief.md` is the 2026-11-07 brief plus one section, "How the association will try it", stating the start command, `$PORT`, `$DATA_DIR`, and the requests and answers for the six scenarios. The holdout uses only that section. Changing that section changes the benchmark: its reports before and after are not compared.
Consequences: the generated application is shaped by the section (an HTTP JSON interface beside its pages); the holdout measures composition of features, not guessing an interface. The 2026-11-07 run is not comparable with the first report.

**C — "Own tests" in the report is the result's gate command, with a passed/total count when the result is a Go module (agent's choice).**
Context: D-019 §3 asks for the holdout's share "beside the share of its own tests"; a generic repository's gate gives only an exit status.
Decision: the report runs `commands.gate` from the result's adapter and records its exit status; when `go.mod` is at the result's root it also runs `go test -json ./...` and counts passed and total tests, which the table shows as `own tests p/t`. Without a count the table shows `own tests pass|fail`.
Consequences: another stack's count is added when a benchmark in it exists.

**D — `make bench` exits 0 once its report is written, whatever the holdout and the tests say (agent's choice).**
Context: the report is evidence, not a gate (D-001, D-019 §4); AC-3.
Decision: non-zero only when the tool cannot make the repository, when inception fails (the report is still written with the error), or when the report cannot be written. A stuck item or a spent budget is in the report, not the exit status.

## Verification

- Stage 1: `go test -count=1 ./tools/bench -run 'TestBench$' -v` names "T-016 AC-1"; `make check`; `go test ./tools/process` passes with `tools/bench` in the package map and scenario 19's test names real. By hand: `make bench B=tiny BENCH_DIR=tools/bench/testdata` with a fake `claude` on `PATH` (or the `-benchmarks` flag) creates `../software-factory-bench/tiny-*` and nothing inside the checkout (`git status` clean, `git status --ignored` shows no new ignored files); `O=$(pwd)/x make bench …` is refused.
- Stage 2: `go test -count=1 ./tools/bench -v` names "T-016 AC-2" and "T-016 AC-3"; `make check`. By hand: `jq . <out>/report.json` shows every field; the table's last line holds both numbers; `echo $?` is 0 with a failing holdout check.
- Stage 3: `go test ./tools/process -run TestBenchmarksAreWellFormed`; `make check`. By hand: write a stub server from the brief's appended section alone in a temp dir outside the checkout with a `make serve` target, run `benchmarks/shareshed/holdout/run <stub>` and see `1..N` and the expected `ok` lines; break one handler and see the matching `not ok` and an exit the tool tolerates. Diff `benchmarks/shareshed/brief.md` against the 2026-11-07 prompt's brief: only the appended section differs.
- Not checked in this item: a real run (`make bench B=shareshed`, about $52 plus the judges), which the owner runs when cutting the release that closes M1 (b).

## For the build session

- **`/benchmarks/` is in the main checkout's `.git/info/exclude`**, which every worktree shares. `git add benchmarks/...` silently adds nothing; use `git add -f` for the new files in Stage 3 (tracked files are then followed normally), and check with `git ls-files benchmarks`. Do not edit `info/exclude`: it is the owner's local file and keeps their old run directories ignored. Write this into `docs/gotchas.md` ("Working in this checkout").
- **The holdout's author must not have read a generated repository** (the item's Notes). The ignored `benchmarks/shareshed/shareshed`, `shareshed-origin.git` and `shareshed-worktrees` in the main checkout are a generated repository: the Stage 3 session must not open them, nor any `<out>/repo` or `<out>/result`. The brief text is taken from the inception prompt file named in Facts, which holds only the step and the brief. This plan was written without reading the generated code; it read that run's adapter and run log only.
- **The generated sessions must not run under the factory checkout.** Claude Code loads `CLAUDE.md` from parent directories, and this repository's `CLAUDE.md` would steer the benchmark's sessions; a relative path from there also reaches `benchmarks/<name>/holdout`. Hence the refusal in Stage 1; put it in `docs/gotchas.md` and the physical view.
- **Inception needs `origin/HEAD`.** Seed the bare origin with one commit before cloning (`newRepo`, `internal/runner/runner_test.go:276`), or inception falls back to `main` regardless.
- **A bench test needs git isolation and plugin isolation together**: `GIT_CONFIG_GLOBAL` to an empty file and `GIT_CONFIG_NOSYSTEM=1` (`cmd/factory/main_test.go:21-29`), and `HOME`, `FACTORY_PLUGIN_DIR`, `CLAUDE_CONFIG_DIR`, `CLAUDE_CODE_PLUGIN_CACHE_DIR`, `CLAUDE_CODE_PLUGIN_DIRS` set or cleared (`plugEnv`, `cmd/factory/plugin_test.go:82`). Without the first, the owner's commit signing reaches the test repositories (D-022).
- **The fake session must reach `done` through the real graph.** With the defaults `judges` runs the questions and tests judges; the fake adapter either sets `judges: []` (a chore skips the plan anyway) or the fake answers `# sf-judge-tests` with a passing verdict at the head, like `fakeShipFix` (`internal/runner/runner_test.go:341`). A chore with `merge: self` and `forge: none` ships to `done` on `status: done` merged to the base; read `steps/ship.md` for what a self-merge pushes.
- **Cost with retries is over-counted until BUG-009** (`docs/gotchas.md` "Running sessions"). The report says so in a footnote when any item has retries; don't correct it in the tool.
- **`factory version` prints `dev` for `make build` in a worktree**; the `bench` target must build with `-ldflags -X main.version=$(VERSION)`, as `make dist` does, or every report from a worktree reads `dev`.
- **Scenario numbering**: the new scenario is 19; quote test names exactly, since `tools/process/architecture_test.go` checks them.
- Stale doc: `docs/architecture/scenarios.md:478` lists T-016 as planned; Stage 1 moves it to scenario 19.

## Read first

- `docs/architecture/scenarios.md#10-a-new-repository-starts-from-a-stakeholder-brief`
- `docs/architecture/scenarios.md#11-factory-run-works-through-the-roadmap`
- `docs/architecture/scenarios.md#13-the-owner-reads-cost-tokens-and-retries-per-item`
- `docs/architecture/development-view.md#package-map`
- `docs/architecture/development-view.md#for-the-next-milestones`
- `docs/architecture/physical-view.md#for-the-next-milestones`
- `docs/gotchas.md#running-sessions`
- `docs/gotchas.md#writing-tests`
- `docs/decisions/D-019.md`
