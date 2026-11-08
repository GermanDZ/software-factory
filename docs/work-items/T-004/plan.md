# T-004 plan: a report over the run log

**First, where the item's wording and the code part ways.** The item is right about today's behaviour: `factory log` reads the whole file and prints it unchanged (`cmd/factory/main.go:60-71`), and a repository with no run log fails with the `os.ReadFile` error (`cmd/factory/main.go:65-68`). Two things the item does not say but the plan must handle: the `Entry.Outcome` comment lists `error` (`internal/runner/runner.go:70`), but no code path writes it (an attempt that errored is logged as `retry` or `stuck` with `error` set, `:132-149`); and an attempt whose engine re-read fails returns before `r.record` (`:122-129`), so its cost is in the step's `Result` but never in the log. The report folds what the log holds and says nothing about what it misses; the second gap is a separate bug (see "For the build session").

Invariants kept: the run log stays write-only for the engine and append-only (`docs/architecture/logical-view.md:172`, `docs/architecture/process-view.md:126`): the report reads it, never writes or rewrites it, and nothing reads it as state. `log` stays a read-only command with no side effect (`docs/architecture/development-view.md:119`) and keeps needing no adapter and no engine (`docs/architecture/process-view.md:21`). Dependencies keep pointing one way: no new package, no new import in `runner`. Stateless processes: the report is recomputed from the file each time.

Extension points used: "`factory log` reporting (T-004): a reader of `runs.jsonl`; the file stays append-only" (`docs/architecture/process-view.md:126`), and "A CLI command: a case in `cmd/factory`'s `run`; keep read-only commands free of side effects" (`docs/architecture/development-view.md:134`).

## Owner questions

None.

## Answers taken

- The fold lives in `internal/runner` (a new file `report.go`), not a new `internal/runlog` package. `Entry` is a runner type (`internal/runner/runner.go:58`); a new package would either import all of `runner` or move `Entry` out from under T-006, which reworks `Run` next. (agent's choice; D-NNN)
- **Steps run** is the number of entries with `attempt == 1`; **attempts beyond the first** is the number with `attempt > 1`. Every step starts its loop at attempt 1 (`internal/runner/runner.go:109`) and inception logs attempt 1 (`:267`), so the two sum to the entry count, and a step cut short by a kill still counts. (agent's choice; D-NNN)
- **Cost** is the sum of `cost_usd`; **session seconds** the sum of `seconds`. (the item's AC-1)
- **Cycle time** runs from the earliest entry's `time` to the end (`time + seconds`) of the latest entry with `step: ship` and `outcome: advanced`; no such entry prints a dash. The end of the session, not its start, because `time` is when the session started (`internal/runner/runner.go:111-114`) and the ship step is done when it ends. (the item's Notes; the end-of-session reading is the agent's choice; D-NNN)
- The fold does not depend on line order: start is a minimum, end a maximum. Interleaved lines from parallel workers (T-006) fold to the same rows. (agent's choice; D-NNN)
- Entries with `item: "-"` (inception, `internal/runner/runner.go:267`) get their own row `-`, whose cycle is always a dash. (the item's Notes)
- One extra column, **first** (steps whose attempt-1 entry is `advanced`), because the first success measure is "steps that reach their target state on the first attempt" (`docs/vision.md:49`) and the item's Why names it. It is a count, not a rate; the totals line shows the rate as `first/steps`. (agent's choice; D-NNN)
- Rows are ordered by the item's first session time, ties by id. The report reads no work items, so it cannot use the adapter's order, and must not: `log` runs before the adapter is loaded (`cmd/factory/main.go:60`). (agent's choice; D-NNN)
- A line that does not parse as an `Entry` (a partial last line after a kill) is skipped, and `factory: skipped N unreadable lines in <path>` goes to stderr; the exit code stays 0. (agent's choice; D-NNN)
- `--json` prints a JSON array of row objects and no totals object; a script sums what it needs. Both `factory --json log` (the global flag, `cmd/factory/main.go:43`) and `factory log --json` work. (agent's choice; D-NNN)
- `--raw` with `--json` is a usage error. `--raw` with no run log prints nothing and exits 0, like the table and the list. (agent's choice; D-NNN)
- Output formats: `COST` as `$%.2f`; `SECONDS` as whole seconds; `CYCLE` as a Go duration rounded to the minute (`50h12m0s`), `-` when unshipped. JSON: `item`, `steps`, `first`, `retries`, `cost_usd`, `seconds`, `start`, `shipped` (RFC 3339 or `null`), `cycle_seconds` (number or `null`). (agent's choice)
- The run log is per clone; a report across clones or repositories stays out of scope (the item's Scope; `docs/architecture/physical-view.md:87`).

## Facts

- `cmd/factory/main.go:54-71`: `inception` and `log` are dispatched before `loadAdapter` and the engine (`:72`, `:87`). `log` reads `r.LogPath()` with `os.ReadFile` and writes the bytes to stdout; a missing file is returned as an error (`:65-68`), so `factory log` exits 1 in a fresh clone.
- `cmd/factory/main.go:43`: `--json` is a global flag parsed before the command; `:46-49` the command's own arguments are `rest[1:]`, which `log` ignores today. `:102-109`, `:116-121`: other commands parse their own flags with a `flag.NewFlagSet`; `log` will do the same.
- `cmd/factory/main.go:11` and `:51`: the package comment and the usage line name `log` with no flags; both change.
- `cmd/factory/main.go:234-248`: `report` prints the step results of `step` and `run` with `tabwriter` and a totals line (`\t\t\t\t\ttotal\t$%.2f`). The log report follows the same layout; it does not reuse `report`, which prints `runner.Result`, not rows.
- `internal/runner/runner.go:58-74`: `Entry`, the line format: `time`, `item`, `step`, `attempt`, `model`, `session`, `turns`, `cost_usd`, `seconds`, `from`, `reached`, `outcome`, `missing`, `error`, `worktree`.
- `internal/runner/runner.go:109-152`: one entry per attempt; `outcome` is `advanced` (`:136`), `stuck` (`:143`) or `retry` (`:148`). `:111-114`: `time` is the session's start, `seconds` its wall time measured right after `claude` returns.
- `internal/runner/runner.go:122-129`: when the fresh engine or `Of` fails, `Step` returns before `r.record`, so that attempt is not in the log.
- `internal/runner/runner.go:266-302`: inception logs one entry with `item: "-"`, `step: inception`, `attempt: 1`, outcome `advanced` (reached `incepted`) or `stuck`.
- `internal/runner/runner.go:433-449`: the log is `<git common dir>/factory/runs.jsonl`, so every worktree of a clone shares it (`docs/architecture/physical-view.md:44`).
- `internal/runner/runner.go:451-464`: `record` opens with `O_APPEND` and writes each line in one `Write`; nothing else writes or reads the file.
- `steps/ship.md:2`: the ship step's `step` is `ship`, which is what `Entry.Step` holds (`internal/runner/runner.go:113`).
- `internal/runner/runner_test.go:26-38`, `:40-84`: the fake `claude` and `TestStepResumesUntilTheStateIsReached` produce a real two-line log (`retry`, then `advanced`, $0.50 each) in a temp repository. A report over it must read 1 step, 0 first, 1 retry, $1.00.
- `cmd/factory/` has no tests on `origin/main`. `fix/BUG-002-malformed-item-reported` adds `cmd/factory/main_test.go` with `TestMain` (builds the binary into `bin`) and helpers `clone`, `sh`, `write`, `item`, `factory` (`git show origin/fix/BUG-002-malformed-item-reported:cmd/factory/main_test.go`).
- `docs/vision.md:49` and `:51`: the measures "first attempt" and "cost per shipped feature item" name the run log as their source.
- Docs that describe `log` today: `docs/architecture/development-view.md:35` (runner's main types), `:75` ("`runner.Runner.LogPath`, printed as is"); `docs/architecture/process-view.md:13`, `:126`; `docs/architecture/logical-view.md:150`; `README.md:11`; scenarios has no scenario for `log` (`docs/architecture/scenarios.md` sections 1-11).

## Stages

### Stage 1: the report, as `factory log`'s default (AC-1, AC-2)

Adds `internal/runner/report.go`:

- `ReadLog(r io.Reader) (entries []Entry, skipped int, err error)`: one `Entry` per line; blank lines ignored; a line that does not unmarshal counted in `skipped`. `err` only for a read error.
- `type Row struct` with the JSON tags above, and `Report(entries []Entry) []Row`: fold by `Item`, order by start then id. `Totals(rows []Row) Row` with `Item: "total"`.
- Kept separate from the CLI so T-006 can fold a subset (the entries since its run started) for its own report.

Changes `cmd/factory/main.go`: `log` gets its own flag set with `--raw`; without it, it opens `r.LogPath()`, runs `ReadLog` and `Report`, and prints `ITEM STEPS FIRST RETRIES COST SECONDS CYCLE` with `tabwriter` and the totals line; with `--raw` it copies the file to stdout unchanged. Package comment and usage line updated.

Tests, both reaching the real binary on a temp repository with a bare origin, with the log written where the runner writes it (`git rev-parse --git-common-dir` + `factory/runs.jsonl`) from `json.Marshal(runner.Entry{…})` values, so the field names are the runner's own:

- `cmd/factory/log_test.go` `TestLogReportsPerItem` "T-004 AC-1: factory log prints one row per item with steps, retries, cost, seconds and cycle time": lines out of order for three rows: an item planned, built on a retry, shipped twice (the later ship ends the cycle); an item stuck after retries (cycle `-`); an inception line `-`. Asserts each row's counts, `$` cost, seconds and cycle, and the totals line.
- `cmd/factory/log_test.go` `TestLogRaw` "T-004 AC-2: factory log --raw prints the run log unchanged": stdout byte-equal to the file, including an unreadable line.
- `internal/runner/runner_test.go`: a subtest in `TestStepResumesUntilTheStateIsReached` (no AC name) runs `ReadLog` and `Report` over the log the real `Step` just wrote and expects 1 step, 0 first, 1 retry, $1.00. This ties the reader to the writer.
- `internal/runner/report_test.go` `TestReport`: unit cases (no AC name): a skipped partial line, order independence (the same entries shuffled give the same rows), an unshipped item's nil cycle.

Docs in the same commit: `docs/architecture/development-view.md:35` adds `ReadLog`, `Report`, `Row`; `:75` becomes "`factory log [--raw] [--json]` | `runner.ReadLog`, `runner.Report`; `--raw` prints `runner.Runner.LogPath` as is"; `docs/architecture/process-view.md:13` and `:126` (the extension point is now built: move it out of the "plug in" table or mark it done); `docs/architecture/logical-view.md:150` names the report as the run log's reader; `docs/architecture/scenarios.md` gains scenario 13 (planned as 12; T-011 took 12 first), "The owner reads cost and retries per item", quoting the tests above, and its summary row; `README.md:11` "`log` reports the run log". The decision file D-NNN.

Leaves alone: `Entry`, `record`, `Step`, `Run`, `report` (the step-results table), the session transcripts in `sessions/`.

### Stage 2: `--json`, and no run log is not an error (AC-3)

Changes `cmd/factory/main.go`: `log --json` (or the global `--json`) encodes `Report`'s rows as an indented JSON array (`[]` for none, never `null`); `--raw` with `--json` is a usage error. A missing run log (`errors.Is(err, fs.ErrNotExist)`) is an empty log: the table prints its header and a zero totals line, `--json` prints `[]`, `--raw` prints nothing; all exit 0. Any other open error is still an error.

Tests, real binary:

- `cmd/factory/log_test.go` `TestLogJSON` "T-004 AC-3: factory log --json prints the same rows, and no run log prints an empty table or list": the stage-1 log through `log --json` and `--json log` decodes to the same rows the table printed (item, steps, retries, cost, seconds, cycle); then a fresh clone with no `.git/factory`: `log` prints the header and totals, `log --json` prints `[]`, `log --raw` prints nothing, each exit 0.

Docs: `docs/architecture/development-view.md:75` already names `--json` from stage 1; `docs/architecture/process-view.md` failure table gains "No run log yet: `log` prints an empty table or `[]`." `docs/gotchas.md`'s "The run log and session transcripts live in `.git/factory/`, so a fresh clone has none" gets "; `factory log` then prints an empty report."

Leaves alone: the stage-1 table format.

The two stages are small enough for one build session; they are split so each can merge on its own, and stage 1 does not depend on stage 2.

## Decisions to record

### D-NNN — `factory log` folds the run log into one row per item; how steps, retries and cycle time are counted

(Take the id with `make next-id P=D` when the file is written; D-009 is already drafted by BUG-002 and T-007.)

**Date**: (build date)

**status**: proposed

**Accepted by**: agent's choice, in T-004's plan; the owner can overrule it in review.

**Context**: The vision's success measures (first-attempt rate, cost per shipped item, cycle time) come from the run log (D-003 §4), and `factory log` printed it raw. The report needs definitions that later items (T-006's parallel runs, judges, per-step models) will lean on.

**Decision**:

1. `factory log` prints one row per `item` in `runs.jsonl`: steps run (entries with `attempt` 1), first (steps whose attempt 1 is `advanced`), retries (entries with `attempt` above 1), cost (sum of `cost_usd`), session seconds (sum of `seconds`), and cycle time: from the item's earliest `time` to the end (`time + seconds`) of its latest `ship` entry that `advanced`, or a dash. Inception's `item: "-"` is a row like any other. A totals line sums the counts and shows `first/steps`.
2. The fold depends on no line order, so lines interleaved by parallel workers report the same.
3. Rows are ordered by first session; the report reads no work items and no adapter.
4. A line that does not parse is skipped with a count on stderr, never an error; a missing log is an empty report.
5. `--raw` prints the file unchanged; `--json` prints the rows as an array. The report lives in `internal/runner` beside `Entry`. The log stays append-only, written only by `runner.record`, and read by nothing but this report.

**Consequences**: The measures are one command away, per clone. An attempt the runner fails to log (an engine error after the session) is invisible to the report until the runner logs it. A report across clones remains manual.

**Supersedes**: nothing; it applies D-003 §4.

## Verification

- `go test -count=1 ./internal/runner ./cmd/factory` after each stage; `make check` before the pull request.
- `go test -count=1 -run 'TestLog' -v ./cmd/factory` shows the T-004 AC-1, AC-2 (stage 1) and AC-3 (stage 2) subtests passing.
- By hand, in this checkout after `make build`: `bin/factory log` prints the table over the real `.git/factory/runs.jsonl` (or the empty report when this clone has none); `bin/factory log --raw | diff - "$(git rev-parse --git-common-dir)/factory/runs.jsonl"` is empty; `bin/factory log --json | jq length` equals the number of table rows minus the totals line; `bin/factory --repo ../software-factory-worktrees/T-004 log` prints the same table (the log is shared by worktrees).
- `go test ./tools/process` passes: the new scenario quotes tests that exist, and no new package needs naming.

## For the build session

- **Do not collide with BUG-002's test harness.** `fix/BUG-002-malformed-item-reported` adds `cmd/factory/main_test.go` with `TestMain`, `bin`, `clone`, `sh`, `write`, `item`, `factory`. If it is on `origin/main` when you start, use those helpers. If not, put everything in `cmd/factory/log_test.go` with names of your own (`logBinary(t)` built once with `sync.Once`, `logRepo`, `logRun`), and declare no `TestMain`, `sh`, `write`, `clone` or `factory` in package `main`, or the two branches will not compile once both merge.
- **Write the test log where the runner writes it.** Use `git rev-parse --git-common-dir` in the temp clone, not a hardcoded `.git`, so the same test works from a worktree.
- **Marshal `runner.Entry` values to build the log**, don't hand-write JSON: a renamed field must break the test.
- **The fake claude's `$0.50` per attempt** is what the runner subtest expects ($1.00 over two entries); `res.CostUSD != 1.0` at `internal/runner/runner_test.go:69` already relies on it.
- **The global `--json` is parsed before `log` is dispatched** (`cmd/factory/main.go:43-49`); `log`'s own flag set must read `rest[1:]` and OR its `--json` with the global one.
- **Do not fix `internal/runner/runner.go:122-129`** (an attempt is not logged when the engine re-read fails) in this item; it changes what `Step` records and belongs to its own bug. File it with `make next-id P=BUG` if nobody has, and name it in the development view's known limits.
- **For T-006** (`docs/work-items/T-006.md`): the fold is order-independent and `Report` takes a slice, so a parallel run can fold the entries since it started for its own totals. `record` writes one `O_APPEND` line per `Write`; T-006 should still serialize `record` with a mutex, since the runner will then write from several goroutines. Don't add a run id or other field to `Entry` here; if T-006 needs one, it adds it and `Report` ignores it.
- **Architecture test**: the new scenario's tests must be quoted as `` `file` `TestFunc` "t.Run name" `` exactly; `tools/process/architecture_test.go` fails on a name that does not exist.
