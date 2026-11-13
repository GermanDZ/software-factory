# T-026 plan: A retrospective step reads the run log and the outcomes, and what it finds is filed as items or written as gotchas

## Owner questions

None.

## Answers taken

- **Where the output lands**: one `docs/retro-<date>` branch from the base, holding the retrospective file and any `docs/gotchas.md` change, pushed for the owner to merge. The item's Notes, agent's choice; recorded as D-050 §2 in the build.
- **How a finding is filed**: the retrospective session runs `factory file "<sentence>"` once per finding (the item's Notes, agent's choice, T-003, D-035). D-050 §3.
- **Not the engine's**: a finding is an item against `steps/`, a test or a gotcha, never a rule in the engine (D-001, D-029 §5). No schedule (D-019 §1, D-029 §7).
- **Model**: opus, since the step judges what other steps did and runs no weaker than they do (D-006 §1–2). Effort is D-050 §5.
- **No owner question**: nothing here changes scope, safety or privacy. The retrospective reads only this clone's own run log and transcripts, writes to a branch the owner merges (`merge: owner` holds), and files through T-003's door. The cap on filings bounds cost with a number the owner can overrule in review, so it is a default, not a question.

## Facts

- `factory file` is the pattern to copy: `cmd/factory/main.go:164-176` checks one argument, calls `withPlugin`, then `r.File` and prints the id. `runner.File` (`internal/runner/runner.go:709-753`) fetches first, notes what it reads, renders the step with `brief.Project`, runs one session in `r.Root` (the main checkout) with the adapter's session settings, writes one run-log `Entry` with `Item: "-"`, then fetches again and checks with a fresh engine (`filed`, `runner.go:757-792`); anything else is `stuck`, logged, and returned as an error. No retry.
- `pushedFor` (`runner.go:795-812`) lists refs under `refs/remotes/origin` with `git for-each-ref` and reads a file at a ref with `e.Show` (`internal/state/state.go:347`). There is no engine method that lists a directory at a ref; `runner` already shells git through `gitOut` (`runner.go:974`).
- Inception (`runner.go:630-704`) is the other project step: `Item: "-"`, `Reached: "incepted"` on success (`runner.go:701`).
- `brief.Project` (`internal/brief/brief.go:432-480`) refuses a non-project step, applies the adapter's `models:` (`ModelFor`), renders the body with `Ctx(e, "")` and `Input`, then appends judgment, the adapter's `read_first` for `all` and the step, and the commands. `brief.ProjectCommand` (`brief.go:417-426`) falls through to `"factory " + step`, so `retro` needs no case there; `brief.Build` uses it to refuse a project step (`brief.go:80-81`).
- `steps.Step.Scope` (`steps/steps.go:34-36`): `project` exempts a step from `from`/`to` (`steps.go:117`), and `SkillFile` renders a project skill as body plus judgment (`steps.go:211-217`).
- T-003's AC-1 test is the model for this AC-1: `steps/steps_test.go:44-77` (`TestSkillsInSync`, the sub-test that flips one byte of a copied skill and expects `checkSkill` to fail with "out of date with steps/item.md").
- `factory log` rendering lives in `cmd/factory`, not in a package: `logCmd` (`cmd/factory/main.go:342-375`) reads `<git common dir>/factory/runs.jsonl` (no file is an empty report), `runner.ReadLog`, `runner.Report`, then `logReport` (`main.go:377-397`) prints to `os.Stdout`. `outcomesCmd` (`main.go:418-478`) reads the forge (a failed read is a stderr note, `main.go:422-424`), `outcome.Rows`, and prints to `os.Stdout`. Both write to stdout directly; `factory retro` needs them as text, so the build gives them an `io.Writer`.
- `factory log` without `--outcomes` needs no adapter and no engine; `--outcomes` needs both and the forge (`main.go:87-98`, `main.go:139-145`).
- `commands` (`cmd/factory/main.go:50`) lists factory's own command names so no tool shadows them; `retro` must join it. The usage line is `main.go:66` (and repeated in the empty-args error).
- Every session's output and prompt is kept under `<git common dir>/factory/sessions/` as `<time>-<tag>-<step>.json` and `.prompt.md` (`runner.go:849-855`); `logDir` is `git rev-parse --git-common-dir` + `factory` (`runner.go:941-952`).
- `runner.Runner` has no clock field (`runner.go:35-50`); the date of the branch has to come from somewhere a test can set.
- The adapter here allows only safe commands (`.claude/factory.yml` `session.allowed_tools`); `factory` and `gh` reach a headless session only with the operator's `--allow-cmd` (`runner.go:907-930`, `checkSession`). The permission mode defaults to `auto` (`internal/adapter/adapter.go:180-181`).
- Branch names do not collide with items: `next-id` matches a branch segment starting with the prefix (`internal/tools/nextid.go:126`, `^T-(\d+)(?:-|$)`), and `pushedFor`'s `(^|/)<ID>(-|$)` needs an item id, so `docs/retro-2026-11-13` claims nothing and takes no id.
- The architecture test requires every step's skill in the logical view (`tools/process/architecture_test.go:96-114`), so `sf-retro` must be named there in the commit that adds the step.
- The views already plan this: `docs/architecture/scenarios.md:759` (planned scenario, T-026, D-029) and the extension point "A project-scope step (like inception or item): its own command in `cmd/factory` and a `runner` method; one that runs where an adapter exists renders with `brief.Project`" (`docs/architecture/development-view.md:178`).
- The item's claim that "`runner.go` keeps every session's output for the retrospective, and no step reads it" holds: the comment is `runner.go:849` and no step names `sessions/` (`grep -rn sessions steps/` is empty).

Invariants kept (from the views' "For the next milestones"): the run log stays append-only and is read only through the report (`process-view.md:169`, `logical-view.md:204`): the retrospective gets `factory log`'s and `log --outcomes`' output, never the engine reading the log as state; judge after, by what git holds (D-003): `factory retro` is judged by the file on the pushed branch, not the session's report; stateless processes; bounded (one session, no retry, the adapter's `max_budget_usd`); steps are the only source of skills (D-002). Extension point used: a project-scope step with its own `cmd/factory` command and a `runner` method rendering with `brief.Project` (`development-view.md:178`).

## Stages

### Stage 1: the `retro` step and its skill (AC-1)

Adds `steps/retro.md` and the generated `skills/sf-retro/SKILL.md`.

- Frontmatter: `step: retro`, `skill: sf-retro`, `scope: project`, `model: opus`, `effort: medium` (D-050 §5), a `description` that says when to use it, `source:` (this item, D-029 §5, landscape third read), and 3 to 8 `judgment` bullets taken from the item's Scope: which steps were retried or stuck and whether the cause was the step's text, a tool or the item; which items were reworked after the merge and whether the tests judge had passed them; which pull requests took commits after opening and what the owner had asked for; what cost most per item and why; which judge, retry or tool no row of the log justifies any more; each finding ends as an item filed, a gotcha written, or a written reason for neither.
- Body (a Go template; mind `{{` escapes): the reports are below in the prompt (stage 2 puts them there; when run by hand, run `factory log` and `factory log --outcomes`); read a session's transcript under `$(git rev-parse --git-common-dir)/factory/sessions/` only where a row needs it; don't switch, reset or stash the main checkout; make a worktree outside the checkout and outside `<worktrees>/<ID>`: `git fetch`, then `git worktree add --no-track -B docs/retro-<date> <dir> <start>` where `<start>` is `origin/docs/retro-<date>` when that exists and `{{.Base}}` otherwise; write `docs/retros/<date>.md`, or `<date>-2.md`, `-3`, … when that name is already on the branch (D-050 §2); the file names the rows it read and, per finding, the item id it filed, the gotcha it wrote, or why neither ("nothing to file, because …" is a finding); file each item with `factory file "<sentence>"` from the main checkout, at most five per run (D-050 §4), the rest listed in the file as not filed with the sentence a later run or a person can file; gotchas go into `docs/gotchas.md` in the retro worktree; never edit a step, a rubric, or engine code (that is the filed item's work); commit `docs(retro): <date>`, `git push -u origin docs/retro-<date>`, open (or leave open) its pull request when the forge is GitHub, remove the worktree.
- Test: `steps/steps_test.go` `TestSkillsInSync` gets a sub-test `"T-026 AC-1: skills/sf-retro/SKILL.md is generated from steps/retro.md, and go test ./steps fails when they differ"`, a copy of T-003's (`steps_test.go:44-77`) for `retro`/`sf-retro`: `Get("retro")` is `sf-retro` and `project`, `checkSkill` passes on the real tree, the skill says "Generated from steps/retro.md", and a copy one byte off fails with "out of date with steps/retro.md". It reaches the system through `steps.Get`, the embedded step and the skill file on disk, as `make check` does.
- Docs in the same commit: the logical view names the step and skill `sf-retro` (the architecture test fails otherwise); the development view's step list if it enumerates project steps.
- Leaves alone: `cmd/factory`, `runner`, `brief`. Mergeable alone: `brief.Build` refuses the step with "run factory retro", and a person can run `/sf-retro` by hand in Claude Code.

### Stage 2: `factory retro`, its prompt and its check (AC-2, AC-3)

Changes `cmd/factory/main.go`, adds `Runner.Retro` in `internal/runner/retro.go` (or beside `File` in `runner.go`), a `Now func() time.Time` field on `runner.Runner` (nil is `time.Now`; agent's choice), and tests.

- `cmd/factory`: `retro` joins `commands` and the usage line; a `case "retro"` after the engine is built (it needs the adapter for the session settings and `--outcomes` needs the engine), takes no argument, `withPlugin`, renders the two reports into buffers, calls `r.Retro`, prints the new file's path. Refactor `logReport` and the printing half of `outcomesCmd` to take an `io.Writer` and return how many rows they printed, so `log`, `log --outcomes` and `retro` print the same text from one function. The forge's "pull requests not read" note goes into the outcomes text too, so the session knows the half it lacks. `--offline` and `forge: none` read no pull requests, as for `log --outcomes`.
- `runner.Retro(rep Reports) (path string, err error)`, with `Reports{Log, Outcomes string; LogRows, OutcomeRows int}`: date `d := r.now().Format("2006-01-02")` (local time), branch `docs/retro-<d>`, ref `refs/remotes/origin/docs/retro-<d>`. Fetch; list `docs/retros/` at that ref with `git ls-tree -r --name-only <ref> -- docs/retros/` (a missing ref is an empty set); `brief.Project(e, "retro", "")`; append `## The run log (\`factory log\`)` and `## The outcomes (\`factory log --outcomes\`)`, each fenced verbatim, preceded by one line per empty report: `` `factory log` is empty: this clone's run log has no session. `` and `` `factory log --outcomes` is empty: no item is done. `` (D-050 §6); one session in `r.Root` with tag `retro`; one run-log `Entry` (`Item: "-"`, `Step: "retro"`, cost, turns, tokens, `BriefBytes`); fetch; list again. Success when a path is in the second list and not the first: `Outcome: "advanced"`, `Reached: "retro"`, return the path (the first new one, sorted). Otherwise `stuck`, the reason in `Error` (`no new file under docs/retros/ on origin/docs/retro-<d>`), return `retrospective did not leave a new file: …`. No retry, as `File` (D-035).
- AC-2 test: `cmd/factory/retro_test.go` `TestRetroCommand` (helpers named `retro*`, per the development view's known limits), with `plugBuild`/`plugRepo`/`plugEnv` and a fake `claude` that saves its prompt and pwd. Sub-test `"T-026 AC-2: the prompt factory retro gives its session holds factory log's and factory log --outcomes' output, and says which is empty"`: write a `runs.jsonl` line for `T-1` into the repo's `.git/factory/`, run `factory --offline log` and `factory --offline log --outcomes` with the same binary, then `factory --offline retro`; the saved prompt contains both stdouts verbatim, contains the outcomes-empty line and not the log-empty line. A second case with no run log and a done item on the base (as `outcomes_test.go` builds one) contains the log-empty line and not the outcomes one. It reaches the system through the built binary, as an operator runs it.
- AC-3 tests: `internal/runner/retro_test.go` `TestRetroReadsANewFile`, a fake `claude` like `file_test.go`'s, `Runner.Now` fixed, modes: `branch` (pushes `docs/retros/<d>.md` on `docs/retro-<d>`: ok, returns that path); `local` (commits, never pushes: stuck); `nothing` (stuck); `misnamed` (pushes it on `docs/retros-x`: stuck); `again` (the branch already holds `<d>.md` on origin and the session rewrites the same path: stuck); `second` (the branch already holds `<d>.md` and the session adds `<d>-2.md`: ok). Sub-test `"T-026 AC-3: factory retro runs the step in the main checkout and succeeds only when the engine afterwards reads a new retrospective file on the docs/retro-<date> branch"` covers the table, checks the session's pwd is the main checkout and the run-log entry (`step retro`, `item -`, `advanced` or `stuck`). A `cmd/factory` sub-test `"T-026 AC-3: factory retro prints the new file and exits 0; a session that leaves none exits 1"` runs the binary with the fake writing on a pushed branch dated by `date +%F` (the same local day as `Now`).
- Docs in the same commit: process view (a row in the runtime table beside `factory file`, a paragraph under `## Inception` beside `factory file`'s, a failure row), development view (the `factory retro` row in the command table, the test file in the test table, `retro*` in the helper-name list), logical view (`runner.Entry`'s filing sentence names the retro line), scenarios (a new scenario "A retrospective reads the run log and the outcomes and files what it finds" with its tests, and the planned row at `scenarios.md:759` removed), `CLAUDE.md`'s command list, `docs/process.md` §4 if it lists project steps, `design.md`'s lineage if it says the retrospective is not built, and D-050's file.
- Leaves alone: `internal/state` (no new state, no engine read of the log, no new engine method; the runner lists files with git as `pushedFor` does), `factory run` (never runs a retrospective), the adapter (no new field).

## Decisions to record

### D-050 — A retrospective is a project step, `factory retro`, judged by a new file on a dated branch; its findings go through `factory file` and the gotchas

**status**: proposed (agent's choice throughout, from T-026 and D-029 §5)

**Context**: D-029 §5 made the retrospective a step in M2, after T-003. The run log and `factory log --outcomes` hold what it needs; the session transcripts sit in `.git/factory/sessions/`. A retrospective whose result is a thought has nothing to check, and the engine must not grade it (D-001).

**Decision**:

1. `sf-retro` is a project-scope step (`steps/retro.md`): not a node of the item graph, run once in the main checkout by `factory retro`, as `factory file` and inception are. `factory run` never runs it; no schedule (D-019 §1).
2. Its output is one file, `docs/retros/<date>.md` (`<date>-2.md`, `-3`, … for later runs the same day), on a `docs/retro-<date>` branch from the base, with any `docs/gotchas.md` change, pushed for the owner to merge. `<date>` is the local date the command runs. A retrospective has no item id, so the date names the branch; pushing to the base would go around `merge: owner`.
3. Each finding that needs work is filed with `factory file "<sentence>"`, so it gets T-003's id, criteria rules and filing branch; each filing is its own run-log line and its own session budget. A finding never becomes a rule in the engine; it is an item against `steps/`, a test or a rubric, a gotcha, or a written reason for neither.
4. At most five filings per run. The rest are listed in the file as not filed, with their sentence. Worst case a run costs six sessions at the adapter's `max_budget_usd`; `factory retro` has no `--budget`.
5. `opus` at `medium` effort: it judges what other steps did and runs no weaker than they do (D-006 §2); medium matches the judges. A repository raises it with `models: {retro: …}`.
6. `factory retro` puts `factory log`'s and `factory log --outcomes`' output in the prompt, verbatim, and one line for each that is empty. It succeeds only when, after a fetch, `refs/remotes/origin/docs/retro-<date>` holds a path under `docs/retros/` it did not hold before the session; anything else is `stuck`, one run-log line (`item -`, `step retro`), no retry, as D-035.

**Consequences**: a retrospective needs the operator's `--allow-cmd factory` to file and `--allow-cmd gh` to open its pull request (D-010); without `factory` it can still write the file and list the findings as not filed. The engine reads no retrospective file as state. The runner lists files at a ref with git, not through the engine.

**Supersedes**: nothing.

## Verification

- Stage 1: `go test -count=1 ./steps -run TestSkillsInSync -v` shows the T-026 AC-1 sub-test passing; edit one character of `skills/sf-retro/SKILL.md` and see it fail, then `go test ./steps -update` restores it. `go test -count=1 ./tools/process` passes (logical view names `sf-retro`). `bin/factory brief T-026 --step retro` refuses with "run factory retro".
- Stage 2: `go test -count=1 ./internal/runner -run TestRetroReadsANewFile -v` and `go test -count=1 ./cmd/factory -run TestRetroCommand -v`; then `make check`.
- By hand (costs a real session, owner's call): `bin/factory --allow-cmd gh --allow-cmd factory retro` in this repository's main checkout prints `docs/retros/<today>.md`; `git ls-tree -r --name-only origin/docs/retro-<today> docs/retros/` lists it; `bin/factory log` shows a `-` line with step `retro`; a second run the same day prints `<today>-2.md` or fails stuck.
- `bin/factory state T-026` reads `built` once both stages' tests name AC-1 to AC-3.

## For the build session

- `factory retro` must go into `commands` (`cmd/factory/main.go:50`) or an adapter tool named `retro` would shadow it, and into both usage strings (`main.go:66` and the empty-args error).
- `logReport` and `outcomesCmd` print to `os.Stdout` directly; refactor to an `io.Writer` without changing `factory log`'s output byte for byte (`cmd/factory/log_test.go`, `outcomes_test.go` compare it).
- A project step's `judgment` must have 3 to 8 bullets, or every command fails with `steps/retro.md: …` (gotchas, Steps and skills). The body is a Go template with `missingkey=error`: no literal `{{`. `brief.Project` renders with `Ctx(e, "")`, so `{{.ID}}` is empty; use `{{.Base}}`, `{{.Items}}`, `{{cmd …}}`, `{{tool …}}`.
- The skill is rendered with `SkillCtx` too (`steps.go:196`): whatever the body says about "the reports below" must also read sensibly in the hand-run skill, where nothing is below; say "run `factory log` and `factory log --outcomes` if they are not below".
- `factory retro` refuses to start without the plugin (`withPlugin`); its tests use `plugEnv` with `HOME` and `FACTORY_PLUGIN_DIR` set (gotchas, Running sessions), and `cmd/factory`'s `TestMain` already isolates git config.
- `git worktree add -B` fails when the branch is checked out in another worktree (a previous run's worktree not removed); the step says to remove its worktree after the push, as `sf-item` does. A nested `factory file` runs in the main checkout while the retro worktree is elsewhere: no conflict.
- The run log is in the git common dir, shared by worktrees: a retro's own line, and each nested filing's line, appear in the next retrospective's `factory log`. That is expected, not a loop: `factory retro` is never run by `factory run`.
- Write gotchas the build learns, and the trap that `factory retro` needs `--allow-cmd factory` (to file) and `--allow-cmd gh` (to open the pull request), into `docs/gotchas.md` "Running sessions", beside `factory file`'s.
- Take D-050's id again with `make next-id P=D` right before writing it; another branch may have taken 050 since this plan.

## Read first

- `docs/architecture/development-view.md#for-the-next-milestones`
- `docs/architecture/process-view.md#inception`
- `docs/architecture/scenarios.md#20-a-session-files-a-work-item-through-the-factory`
- `docs/gotchas.md#steps-and-skills`
- `docs/gotchas.md#running-sessions`
- `docs/gotchas.md#writing-tests`
- `docs/decisions/D-035.md`
