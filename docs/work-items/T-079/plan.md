# T-079 plan: `factory walk <journey> <persona>` stages the product outside the checkout, runs one session that does the journey as the persona and records what happened, snapshots the product's data, and commits both to the study's branch

## Owner questions

None.

## Answers taken

- M4 is product feedback; a walk is a fresh session in a stage outside the checkout that holds the product and not its source, records without grading, and pins what it ran on; the product's data is taken by the runner with a command the repository owns (D-140 §5.3 to §5.5). `sf-walk` is a project step that `factory run` never starts (D-140 §2).
- Personas and journeys are read at the base through `internal/product`, in D-141's formats (D-141 §2 to §4); a journey's `seed` is "a name the repository's stage command understands" (D-141 §3). The runner already reads the product directory for one command, study design (D-143 §5); this item adds the walk as a second, in that one respect (decision A §7 below).
- A session the runner starts holds no forge credentials; the runner pushes (D-096 §1 to §4). The walk's session is no exception: `tag != "adopt"`.
- A repository's own command runs with `/bin/sh -c`, as the operator, its output evidence and never a grade (D-033 §1, §2, §6); the engine sets no timeout on it.
- A pinned record carries the step's blob id, the release, the model and the effort, supplied by the engine, never typed by the session (D-112 §1 to §4).
- Outside the checkout by distance and by not copying, not by a sandbox (D-030, Consequences); the stage is no fence (design.md, "No fences").
- Every other call below is the agent's choice, under D-005, drafted as decision A.

## Facts

- `runner.StudyDesign` is the pattern to copy for a project step the runner judges after the session: fetch first (`internal/runner/studydesign.go:40`), `r.Engine()` and `ErrNoProduct` on no `product:` (`studydesign.go:43-50`), the local day from `r.now()` (`studydesign.go:52`, `internal/runner/retro.go:193-198`), one session through `r.claude(e.Adapter, dir, st, prompt, "", tag)` (`studydesign.go:71`), one run-log `Entry` with `Item: "-"` (`studydesign.go:73-80`, `:100-105`), the runner's own push through `r.toolFunc` (`studydesign.go:84-94`).
- The CLI's `study-design` case checks `a.Product == nil` before `withPlugin`, then calls the runner (`cmd/factory/internal/cli/cli.go:259-278`); the command list is `cli.Commands` (`cli.go:97`), the usages `cli.Usages` (`cli.go:501`, `:515`), which `cmd/factory/help_test.go` reads.
- `brief.Project` copies the adapter's `read_first` for `all` and the step (`internal/brief/brief.go:575`, `ReadList.For` at `internal/adapter/adapter.go:760-768` prepends `all`) and then the adapter's commands. On this repository `all` is `CLAUDE.md` and a section of `docs/process.md` (`.claude/factory.yml`, `read_first.all`): the repository's development rules, which a walker must not get (D-140 §5.3). So the walk's prompt cannot be `brief.Project`'s (decision A §4).
- `brief.judgedBy` sets `StepHash`, `Release`, `Model`, `Effort` from the step (`internal/brief/brief.go:647-650`); `Project` takes the model and effort after `models:` with `e.Adapter.ModelFor` (`brief.go:562`). The walk's frontmatter takes the same four values from the same calls.
- `brief.ProjectCommand` maps a project step to its command and defaults to `"factory " + step` (`internal/brief/brief.go:537-547`): `walk` needs its arguments named (`factory walk <journey> <persona>`).
- `runner.claude` sets `cmd.Dir = dir`, so the session's working directory is whatever the caller passes (`internal/runner/runner.go:1268-1269`); it locks every session but adopt's (`runner.go:1223`, `:1255-1259`, `:1270-1276`) and saves each prompt under the run log's `sessions/` (`runner.go:1285-1291`).
- `product.Load` returns `Journey{ID, Title, Personas, Seed, Expectations, Path}` and drops the body: the journey's task is not in the struct (`internal/product/product.go:32-39`, `:116`), and a persona is `{ID, Name, Path}` with no body (`product.go:18-22`). The walk reads the persona's whole file and the journey's body itself (stage 2).
- The expectations are in the journey's frontmatter (`product.go:59-65`): a prompt that copies the journey file whole leaks them; only the body after the frontmatter is the task (`items.Frontmatter` returns it, `internal/items/items.go:188`).
- `gitcat.Reader` reads a blob with `Read(name)` and a tree with `Tree(name)` (`internal/gitcat/gitcat.go:84`, `:161`); `product.Files` lists the files `Load` reads (`product.go:230`).
- `tools.CommitOnRef(dir, ref, edits, msg)` commits files on a ref's tip in a temporary index, with no worktree and no local branch (`internal/tools/steer.go:20-24`), and `tools.PushSHA` pushes a sha to `refs/heads/<branch>` and fetches (`steer.go:86-99`); `tools.BaseRemote` splits the base into remote and branch (`steer.go:78-84`). The walk commits and pushes with these, not with a worktree (decision A §6).
- `tools.runShell` runs a repository command with `/bin/sh -c`, the operator's environment (`childEnv`) and `WaitDelay`, and counts an `ErrWaitDelay` after exit 0 as a pass (`internal/tools/gate.go:103-124`). It is unexported, and it reads output through a pipe: a stage that starts a server in the background holding stdout would make `Run` wait `WaitDelay` and drop later output.
- `make bench` stops a holdout by process group: `SysProcAttr{Setpgid: true}` and `Cancel` killing `-pid` (`tools/bench/report.go:138-139`).
- `adapter.Commands` is a free map of the repository's commands (`internal/adapter/adapter.go:35-37`); `commands.stage` and `commands.product_data` need no new field or parse rule. `session.permission_mode` defaults to `auto` (`adapter.go:445`, `:560-561`) and `max_budget_usd` caps a session (`adapter.go:447`).
- The skill-sync tests are one `checkGenerated(t, step, skill)` per step (`steps/steps_test.go:48-52`); `steps/locked_test.go:17` lists the steps that must say the runner pushes, by name.
- Stale once this ships: `docs/architecture/logical-view.md:205` ("Nothing else reads the directory but `factory study-design`"); `docs/architecture/process-view.md:16` (the runtime table has no `walk` row), `:194` (no walk paragraph), `:210` (failure table), `:249` (commands with no start line); `docs/architecture/development-view.md:130-134` (commands table) and `:55` (`internal/product`'s importers and fields).
- This repository declares no `product:` and no `commands.stage` (`.claude/factory.yml`); T-082 adds them, so no walk runs here until it merges. Every test runs on a fixture.

## Stages

### Stage 1: the step (AC-1)

Adds `steps/walk.md` (`step: walk`, `skill: sf-walk`, `scope: project`, `model: sonnet`, `effort: medium`, `source: T-079; D-140 §5.3 to §5.5`) and its generated `skills/sf-walk/SKILL.md` (`go test ./steps -update`). The body: you are the persona below doing the task below on the product, from the directory you are in; reach the product only the way `## How to reach the product` says; do not look for the product's source, its tests or its docs, and do not read a file outside your working directory but what the product shows you; do the task as the persona would, in their words and with their patience; write your record to the path the prompt names, with four sections, `## What I did` (step by step, each command or action and what came back), `## What I saw`, `## Where I got stuck` (and what I tried), `## What I believe I achieved`; do not grade the product and do not guess what was expected; commit nothing and push nothing, the runner does. Its judgment lists those points. It names no `{{tool}}` and no `{{.Base}}`.

Also `brief.ProjectCommand("walk")` returns `factory walk <journey> <persona>`, and `steps/locked_test.go:17`'s list gains `walk` if the test's rule fits (it must say the runner commits and pushes).

Test: `steps/steps_test.go` `TestSkillsInSync` gains `t.Run("T-079 AC-1: skills/sf-walk/SKILL.md is generated from steps/walk.md, and go test ./steps fails when they differ", …checkGenerated(t, "walk", "sf-walk"))`. It reaches the system as every skill test does: the embedded step rendered and compared with the file on disk.

Leaves alone: the runner and the CLI (nothing starts the step yet; a person can run `/sf-walk` by hand). Mergeable alone.

### Stage 2: stage, session and teardown (AC-2, AC-5)

Adds `internal/runner/walk.go` with `(r *Runner) Walk(journey, persona string) (string, error)` and its helpers, `brief.Walk` (or a `walkPrompt` in the runner, the build's choice) and the CLI's `walk` case. In order:

1. Fetch origin; `r.Engine()`; `ErrNoProduct` with no `product:`; resolve `e.Adapter.Base` to its commit sha once, and read everything at that sha.
2. `product.Load` at the sha: a fault is the error. The journey must exist by its id as given (`J-01` is not `J-1`: the path is what is committed), the persona by its slug, and the journey's `personas` must name it; else an error naming which, before anything runs.
3. `commands.stage` trimmed empty: error `no stage command is declared: the adapter has no commands.stage`.
4. Two directories from `os.MkdirTemp("", "factory-walk-*")`, apart, neither inside `r.Root` (refuse if `TMPDIR` puts them there): the export (`git archive <sha> | tar -x`) and the stage, empty. `defer` the teardown first, so every later path runs it.
5. Run `commands.stage` with `/bin/sh -c` in the export, `Setpgid: true`, the operator's environment (`r.Environ`) plus `FACTORY_STAGE=<stage>` and `FACTORY_SEED=<journey's seed>`, stdout and stderr into one file in the walk's own temp directory (not a pipe, so a background child never holds the runner; not in the stage). Non-zero exit: print the output and the exit code, return an error, start no session.
6. The prompt: `TurnEnds`, the rendered step body and judgment, then `## Who you are` (the persona's whole file, `brief.Fence`d), `## What you came to do` (the journey's title and the body after its frontmatter, fenced; never its frontmatter), `## How to reach the product` (the stage's output, fenced), `## Your record` (the absolute path `<stage>/record.md`). No `read_first`, no commands section.
7. One session, `r.claude(e.Adapter, stage, st, prompt, "", "walk")`, model and effort after `models:` (`ModelFor("walk", …)`).
8. Teardown (deferred): `syscall.Kill(-pgid, SIGTERM)`, a short wait, then `SIGKILL`; `chmod -R u+w` where `os.RemoveAll` fails, then remove both directories and the output file.

In this stage the walk ends after the session with one run-log line (`item -`, `step walk`, `advanced` when `record.md` is there, `stuck` when not) and commits nothing; stage 3 adds the record, the data and the push.

CLI: `case "walk"`: exactly two arguments, else `usage: factory walk <journey> <persona>`; `a.Product == nil` returns `runner.ErrNoProduct` before `withPlugin`; then `withPlugin` and `r.Walk`. `walk` joins `cli.Commands` and `cli.Usages`, and the `factory` usage line.

Tests:

- `internal/runner/walk_test.go` `TestWalk` on `bugRepo` with a base holding `docs/product/personas/owner.md`, `personas/reviewer.md` and `journeys/J-01.md` (personas `[owner]`, seed `empty`, an expectation text the test searches for), a fake `claude` that saves its prompt and `pwd -P` beside the fixture, and a stage command that writes `$FACTORY_STAGE/marker`, starts `sleep 300 &` writing its pid to a file under a test directory passed in `r.Environ`, and prints `run ./factory in this directory`.
  - "T-079 AC-2: factory walk J-01 owner runs commands.stage outside the checkout with the base's tree and the journey's seed, and the session runs in that directory with the persona, the task and the stage's output in its prompt and no expectation": the stage ran in a directory holding a file only the base holds (a checkout-only file absent), outside `r.Root`; `FACTORY_SEED` was `empty`; the session's `pwd` is `FACTORY_STAGE`; the prompt holds the persona file's text, the journey body and the stage's printed line, and not the expectation's text, `E-1` or `CLAUDE.md`'s section.
  - "T-079 AC-5: a journey or persona the base does not hold, a persona the journey does not name, no commands.stage, or a stage that exits non-zero starts no session; the stage's processes are stopped and its directories removed whatever the outcome": a table of the five refusals, each with no `claude` call (the fake writes a file when it runs) and a non-zero error naming the cause; the failing stage's output in the error; after the failing stage and after a walk that succeeds, the `sleep` pid is gone and both directories are removed. A journey only on a branch or only in the checkout is refused.
- `cmd/factory/mergetest/walk_test.go` `TestWalkCommand` runs the binary with the plugin (as `studydesign_test.go`): "T-079 AC-5: factory walk exits non-zero printing why, starting no session, for an unknown journey, an unknown persona, a persona the journey does not name, no commands.stage and a failing stage" (exit code, stderr, no fake-session file), with no `product:` (`ErrNoProduct`), and the usage line for a wrong argument count.

Leaves alone: committing and pushing (stage 3), `commands.product_data` (stage 3), `factory run` (never runs a walk), the dashboard.

### Stage 3: the record, the data and the study's branch (AC-3, AC-4)

Extends `runner.Walk` after the session, before the teardown:

1. Read `<stage>/record.md`. Missing or empty after trimming: one run-log line `stuck` (`no record at <path>`), commit nothing, run no `product_data`, return an error.
2. `commands.product_data`, when declared, runs as the stage command did (export as working directory, same two variables, output to a file): its output is the data file; a non-zero exit writes `factory: commands.product_data exited <n>` as the first line, a blank line, then the output, and the walk still commits. Not declared: the data file is the one line `No product data command is declared (commands.product_data).`
3. `<date>` is `r.now()`'s local day; the branch is `docs/study-<date>`; fetch; the start ref is `refs/remotes/<remote>/docs/study-<date>` when it exists, else the base's sha. The repeat `n` is one more than the highest `n` of `<journey>.<persona>.<n>.md` under `<dir>/studies/<date>/walks/` at the start ref (`gitcat.Tree`), 1 when none.
4. Write `<dir>/studies/<date>/walks/<journey>.<persona>.<n>.md`: frontmatter written by the runner, `journey`, `persona`, `repeat`, `sha` (the base's commit), `seed`, `model`, `effort`, `step_hash`, `release`, then the session's record verbatim; and `<dir>/studies/<date>/data/<journey>.<persona>.<n>.txt`. One `tools.CommitOnRef` commit, `docs(study-<date>): walk <journey> <persona> <n>`, then `tools.PushSHA` to `docs/study-<date>`, through `r.toolFunc` so the run log names the push. A refused push (another walk pushed first): fetch, renumber and commit once more; a second refusal keeps the record under the run log's `walks/` and names it in the error.
5. The run-log line reads `advanced` and the CLI prints the two paths.

Tests, in `internal/runner/walk_test.go` with a bare origin:

- "T-079 AC-3: after the session the runner runs commands.product_data against the stage and commits the record with its pinned frontmatter and the data file to docs/study-<date>, pushed to origin; a second walk the same day writes J-01.owner.2": `git show refs/remotes/origin/docs/study-2026-11-23:docs/product/studies/2026-11-23/walks/J-01.owner.1.md` parses with all nine fields equal to the base's sha, the seed, the step's model and effort after `models:`, `steps.Get("walk").Hash`, `release.String()`; the body is the fake's record; the data file is what a `product_data` that reads `$FACTORY_STAGE/marker` printed; a second `Walk` the same `Now` writes `J-01.owner.2` and keeps `.1`; a third walk from a fresh clone (fetch first) writes `.3`.
- "T-079 AC-4: a session that leaves no record is stuck with one run-log line and commits nothing; a product_data that fails leaves the record committed with its exit code and output in the data file": the fake in `norecord` mode: the error, exactly one run-log line `stuck`, no `docs/study-<date>` on origin, `product_data` not run (it writes a file when it runs); `product_data` `echo boom; exit 3`: the record committed, the data file starts `factory: commands.product_data exited 3` and holds `boom`.
- `cmd/factory/mergetest/walk_test.go` gains "T-079 AC-3: factory walk prints the record's and the data's paths and exits 0" (the binary, `--offline`, `forge: none`).

Leaves alone: opening a pull request (decision A §6), the analyst and the study (T-080), this repository's adapter (T-082).

Each stage's build also updates the architecture: stage 1 the step library's line in `docs/architecture/logical-view.md#steps-skills-and-briefs` if it lists project steps; stage 2 `process-view.md` (runtime table row, a `factory walk` paragraph after study design's, the failure table's refusals and the "no start line" limit), `development-view.md` (commands table, `internal/runner` and `internal/product` rows), `physical-view.md#trust-boundaries` (the stage command is repository content run as the operator, outside the checkout, its processes stopped by group) and `logical-view.md#personas-and-journeys` (the walk reads the directory) and `#the-adapter` (`commands.stage`, `commands.product_data`), and the scenario `docs/architecture/scenarios/T-079.md`; stage 3 the scenario's steps and tests, the record's place and frontmatter in `logical-view.md#personas-and-journeys`, and decision A's file.

## Decisions to record

### A: `factory walk` (one file, D-NNN from `make next-id P=D` at stage 2's build; every point the agent's choice)

`# D-NNN — `factory walk <journey> <persona>` runs the repository's stage command in an export of the base outside the checkout, one session in the stage, the repository's data command after it, and commits the record under the runner's frontmatter and the data to origin's docs/study-<date>`

**Origin**: T-079's item and plan, under D-005 and D-140 §5.3 to §5.5. It names no path in `checks:`.

**Decision**:

1. `commands.stage` and `commands.product_data` are entries of the adapter's `commands` map, the repository's commands (D-033 §1). The runner runs each with `/bin/sh -c`, as the operator, with the operator's environment, in an export of the base's tree (`git archive` of the base's commit, not a worktree, so no `.git` points back at the clone), with `FACTORY_STAGE` naming an empty directory and `FACTORY_SEED` the journey's `seed`. The export and the stage are two directories from `os.MkdirTemp`, apart and outside the checkout. The stage command builds the product, seeds it, starts what must run and leaves in `$FACTORY_STAGE` only what a user would have; what it prints is how to reach the product. `product_data` prints the product's data. The engine reads neither output for anything but the prompt and the data file, and sets no timeout on either (D-033 §6).
2. `factory walk` refuses, exit non-zero, before any session: with no `product:` (`runner.ErrNoProduct`, before the plugin is looked for); with a fault `product.Load` reports at the base; for a journey or persona the base does not hold, or a persona the journey does not name; with no `commands.stage`; and when `commands.stage` exits non-zero, printing its output.
3. The stage command runs in a process group of its own; when the walk ends, by any path after the stage starts, the runner signals the group (`SIGTERM`, then `SIGKILL`) and removes both directories. A process that leaves the group (`setsid`, a daemon) is the repository's to stop.
4. The session runs in `$FACTORY_STAGE`, locked as every runner session (D-096), with the step's model and effort (sonnet, medium) after `models: {walk: …}`. Its prompt is the step, the persona's whole file, the journey's title and the body after its frontmatter, the stage's output and the record's path; never the journey's expectations, and none of the adapter's `read_first` nor its commands, which are the repository's development rules, not the product.
5. The session writes `$FACTORY_STAGE/record.md`. Missing or empty, the walk is stuck: one run-log line (`item -`, `step walk`), nothing committed, no `product_data` run, no retry. A session that ended in error but left a record is committed, its error in the run-log line.
6. The runner writes `<product.dir>/studies/<date>/walks/<journey>.<persona>.<n>.md`, frontmatter `journey`, `persona`, `repeat`, `sha` (the base's commit), `seed`, `model`, `effort`, `step_hash`, `release` (D-112's names and sources) then the record verbatim, and `<product.dir>/studies/<date>/data/<journey>.<persona>.<n>.txt`, the data command's output, headed `factory: commands.product_data exited <n>` when it failed, or one line saying none is declared. `<date>` is the runner's local day; `<n>` is one more than the highest the branch holds for the pair after a fetch. One commit by `tools.CommitOnRef` on origin's `docs/study-<date>` or, when there is none, the base's commit, pushed by `tools.PushSHA`; a refused push is renumbered and tried once more, then the record is kept under the run log's `walks/`. The walk opens no pull request: the study's is T-080's.
7. The runner reads the product directory here, at the base, to choose the journey, persona and seed and to write the prompt, and at the study's branch to number the repeat. Nothing reads it as state, a row or a route (D-001). This supersedes D-141 §5's runner clause in this second respect, as D-143 §5 did for study design.

**Consequences**: `walk` joins factory's commands and shadows a tool of that name (D-012 §4). `factory run` never runs it (D-140 §2). A walker can still reach the export by path; the stage keeps the source away by not holding it and by distance (D-030). The stage command runs repository content with the operator's credentials, as the gate and smoke do. A walker needs permission to run the product: `permission_mode: auto` decides, or `allowed_tools` with `--allow-cmd`. A walk writes no start line, so the dashboard does not show it running.

**Supersedes**: D-141 §5, in part (the runner clause, a second respect after D-143).

## Verification

- Stage 1: `go test ./steps -run TestSkillsInSync -count=1`; `make skills` leaves no diff; `make test-fast`.
- Stage 2: `go test ./internal/runner -run TestWalk -count=1`; `go test ./cmd/factory/mergetest -run TestWalkCommand -count=1`; `go test ./cmd/factory -run Help`; by hand, after the test: `ls -d $TMPDIR/factory-walk-*` lists nothing and `pgrep -f 'sleep 300'` finds nothing.
- Stage 3: the same two test runs; by hand on a scratch clone with `product:`, a stage command `make build && cp bin/factory "$FACTORY_STAGE"/` and `product_data: ls -R "$FACTORY_STAGE"`, run `bin/factory --config <adapter> walk J-01 owner` with `FACTORY_PLUGIN_DIR` set and a fake `claude` on `PATH`, then `git show origin/docs/study-$(date +%F):…/walks/J-01.owner.1.md`.
- Every stage: `make check` before the push; `grep -n walk docs/architecture/*.md` shows the views name `runner.Walk`, `commands.stage` and `commands.product_data` (the views test fails otherwise).

## For the build session

- **`brief.Project` is the wrong prompt for a walker.** It copies `read_first.all` (here `CLAUDE.md`) and the adapter's commands (`make check`), the repository's development rules; a walker must see the product, not how it is made (D-140 §5.3). Write the walk's prompt without them, and assert in the AC-2 test that `CLAUDE.md`'s text is absent.
- **The journey's expectations sit in its frontmatter.** Copy only the body after `items.Frontmatter`, never the file or `Journey` as JSON. `product.Journey` has no body field; add `Task string` with `json:"-"` (so `factory journeys --json` is unchanged) or read the blob at `Journey.Path` in the runner; either way the AC-2 test greps the prompt for the expectation's text.
- **Never read a pipe from the stage command.** A stage that starts a server in the background (`server &`) keeps the pipe open; `exec.Cmd.Run` then waits for `WaitDelay` or forever. Send stdout and stderr to a file (an `*os.File`, inherited directly), read it after the shell exits. `tools.runShell` reads a pipe and is unexported: do not reuse it here.
- **Start the teardown before the stage runs** (`defer` right after `MkdirTemp`), so the non-zero stage of AC-5 also stops its group and removes the directories. `syscall.Kill(-pid, …)` needs `Setpgid: true` (`tools/bench/report.go:138`); a process the stage started with `setsid` escapes, and that is the repository's to stop.
- **`os.RemoveAll` fails on read-only directories**, which a Go build in the stage leaves (the module cache's directories are `0555`). On failure, `chmod -R u+w` (walk with `os.Chmod`) and remove again; the AC-5 test can make one read-only directory to prove it.
- **Read everything at the base's commit, resolved once**, not by ref: the export, the persona, the journey and the frontmatter's `sha` must agree even if a fetch moves `origin/main` mid-walk.
- **Number the repeat from the highest `n`, not the first gap**, after a fetch; `J-01` and `J-1` are one journey to `product.Load` but different file names: use the id as the base's file spells it (the argument must match it exactly).
- **A walk opens no pull request** (decision A §6); `tools.OpenPRIfNone` is study design's, not the walk's.
- **The fake `claude` sees the locked environment** (`lockedEnv`), not `r.Environ`; pass test paths to it through files beside the fixture, as `fakeDesign` does with `../design-prompt.md`, and to the stage command through `r.Environ`.
- **`logical-view.md:205` says nothing but study design reads the directory**; `process-view.md:249` lists the commands that write no start line. Both change with stage 2. Add `docs/gotchas.md` entries for the pipe, the read-only removal and the prompt without `read_first`.
- **No walk runs on this repository until T-082** declares `product:`, `commands.stage` and `commands.product_data`; every test builds its own fixture.

## Read first

- `docs/architecture/process-view.md#for-the-next-milestones`
- `docs/architecture/physical-view.md#trust-boundaries`
- `docs/architecture/logical-view.md#personas-and-journeys`
- `docs/architecture/development-view.md#commands-and-the-code-behind-them`
- `docs/architecture/scenarios/T-078.md`
- `docs/architecture/scenarios.md#adding-or-changing-a-scenario`
- `docs/gotchas.md#the-engine-reads-git-not-your-checkout`
