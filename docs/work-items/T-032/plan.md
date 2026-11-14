# T-032 plan: factory run paces itself to hourly and daily budgets and the account's usage limits, waiting instead of stopping, and gives each item an estimated cost and due date

## Owner questions

None.

## Answers taken

- **Reading every project's usage on the machine through `ccusage`** (AC-3; was owner question 1, kept by the questions judge as privacy exposure). Answered by the owner judge as the agent's choice: allow it, opt-in and local, on the terms of decision G below. None of D-054 §2's cases holds. Nothing is sent outside the repository (case 3): the runner reads a local command's output on the owner's own machine, and the numbers it keeps are the owner's own account's spend. Nobody's data is exposed to anyone (case 5): the runner keeps no path, project, model, prompt or token detail, only the block times and costs the pacing compares, and writes only a limit's name, the total compared, the limit and the times into the wait line, which lives in the untracked `.git/factory/runs.jsonl`. Nothing runs unless a person sets `block_usd` or `weekly_usd` (in the adapter or `FACTORY_BLOCK_USD` / `FACTORY_WEEKLY_USD`), and this repository's adapter sets neither (Stage 1 sets only `hourly_usd` and `daily_usd`), so shipping this item starts no outside tool here. Installing `ccusage` and turning the read on stays a person's own act on their machine, not this item's. The adapter could already run any shell line through `tools:` (logical view, the adapter), so `budget.usage_command` widens nothing.
- **The vision's out-of-scope line "Orchestrating sessions: parallel runs, schedules, queues. The platform does it."** (`docs/vision.md:42`; was owner question 2). Answered by the questions judge from an existing decision, D-054 §5 (accepted by the owner): "`factory run` keeps going and waits for the next window instead of stopping." The owner has already made the scope call, so case 1 (a change to the vision's scope) is settled, not open. What is left is the wording, and that is the build's. The build's commit narrows the line to "Orchestrating sessions: parallel runs, and schedules or queues started by the platform; `factory run` paces itself to the adapter's budgets (D-054 §5)", as D-054's Consequences did for the owner judge's line at `docs/vision.md:40`. No new decision (D-054).
- The owner set the budgets at $5 an hour and $40 a day, as adapter fields; the run waits instead of stopping, waits on a 429 until its reset, stops on 401 and 403, and estimates each item and its due date (D-054 §5, accepted).
- T-032 comes after T-031 in D-054 §7's order. T-031 is merged on the base, and this branch has merged it (`6c3299e`).
- `factory run` stays sequential (D-053). `session.max_budget_usd` stays the per-session cap. `factory step` does not wait (item, Scope).
- D-049 §1 (the `api_error_status` field is the refusal test) and §2 (one attempt, no resume) stand. Only §3 (the run stops) is superseded, and only for 429 (decision A below).
- The engine stays a reader: the estimate is arithmetic over the run log, never a grade and never state (D-001; logical view, "The run log stays write-only for the engine").
- The item's Notes carry the draft decisions below, the spec judge passed them (`judgments/spec.md`), and the plan keeps them with the numbers the Notes left to it.

## Facts

- `Runner.Run(max int, budget float64)` loops on pick, then `Step`; the only money control is `spent >= budget`, which stops the run (`internal/runner/runner.go:569`, `:574`). `spent` counts only this run's steps, not the run log.
- An `*APIError` from `Step` ends the run, whatever its status (`internal/runner/runner.go:600`–`:604`). The step records the status in `entry.APIStatus` (`:356`–`:360`). `APIError` holds only `Status` and `Err` (`:210`). There is no reset time anywhere.
- `Session.Result` holds the result text (`internal/runner/runner.go:72`). `sessionError` puts its first line into the error as `the API refused the session: API error <n>: <result>` (`:890`–`:896`).
- The real 429 results in this clone's `.git/factory/sessions/` read `You've hit your 5-hour limit · resets 1:30pm (Europe/Madrid)` (21 files), `… resets 6:40pm (Europe/Madrid)` (16), and `You've hit your weekly limit · resets 8am (Europe/Madrid)` (1). That last one has **no minutes**. All 38 carry `"api_error_status":429` with `is_error: true`.
- `Runner.Now` exists, but only `retro.go` reads it (`internal/runner/runner.go:51`, `internal/runner/retro.go:180`). Every other time in `Step` is `time.Now()` (`runner.go:263`, `:326`, `:338`). There is no sleep or clock seam.
- `Entry` has `Time`, `Item`, `Step`, `CostUSD`, `Seconds`, `Outcome`, `APIStatus` and others; it has no kind and no reset (`internal/runner/runner.go:156`–`:190`). `record` appends one `O_APPEND` line (`:978`). `LogPath` is `<git common dir>/factory/runs.jsonl` (`:973`).
- `Report` folds entries into one row per item, and `countSteps` starts a step at each `attempt: 1` (`internal/runner/report.go:98`, `:154`). `IsRefused` is the refusal test (`:86`). An entry with a new step name would become a row today, so a wait line must be filtered out of `Report` and `Totals`.
- This clone's run log holds 280 lines with these step names: build 49, item 12, judge-questions 2, judge-spec 57, judge-tests 72, plan 20, retro 1, revise-item 17, ship 50.
- The adapter has no `budget` field. `Session.MaxBudgetUSD` is per session (`internal/adapter/adapter.go:100`–`:108`), and `Order` sorts items (`:31`). `defaults()` is at `:161` after the merge. This repository's adapter is `.claude/factory.yml` (order `[milestone, priority, id]`, `max_budget_usd: 10`).
- An item's kind is `items.Item.Kind` (`internal/items/items.go:29`). The engine holds `Items` and `BaseItems` by id (`internal/state/state.go:148`–`:150`). `state.State` has no kind and no estimate (`:97`–`:113`).
- `Engine.All` lists decisions first, then items, in the adapter's order (`internal/state/state.go:1088`; logical view, "Decisions"). `pick` takes the first in-flight item whose next is `sf-*`, then the first ready item or proposed decision (`internal/runner/runner.go:627`).
- `factory status` filters `All` and prints through `print`, a table `ID STATE NEXT BRANCH DETAIL`, or with `--json` the `[]state.State` as it is (`cmd/factory/main.go:215`–`:233`, `:564`). `cliTable` in `cmd/factory/cli_test.go:83`–`:92` splits on whitespace, and `TestReadOnlyCommands` checks that header exactly (`:99`).
- `factory run`'s flags are `--max` (default 20) and `--budget` (`cmd/factory/main.go:192`–`:201`), and it calls `r.Run(*max, *budget)`. Other `Run` callers: `internal/runner/runner_test.go:217`, `:417`, `internal/runner/around_test.go:207`, `internal/runner/apierror_test.go:137`, `:220`.
- The tests that pin today's 429 stop are `TestASessionTheAPIRefused` "BUG-012 AC-4" (`internal/runner/apierror_test.go:77`, its `Run` at `:137`) and scenario 11's guarantee "A session the API refused stops the run" (`docs/architecture/scenarios/11.md`).
- The process view says "`factory run` stops" on an API refusal (`docs/architecture/process-view.md:128`, `:134`, `:152`). Its invariant "Bounded" names `--max` and `--budget` (`:180`). Its "Known limits" says "(one, when the API refused it: D-049)" (`:192`).
- `ccusage` is not installed on this machine (`which ccusage` fails), and `npx` is. The output shape below comes from ccusage's published `blocks --json`, `{"blocks":[{"id","startTime","endTime","actualEndTime","isActive","isGap","entries","tokenCounts","totalTokens","costUSD","models",…}]}`. **Not checked against a real run.**

## Stages

All three stages are one build session (the build step builds every stage left, D-034), each a commit that keeps `make check` green and could merge alone. **Invariants kept** (process view, "For the next milestones"):

- **Stateless processes:** a wait keeps nothing in memory that a restart needs, because the windows are re-read from the run log.
- **Judge after, by state.**
- **The run log is append-only:** a wait is one more line, written by `record`.
- **Bounded:** each wait has an end, and so does each refused attempt; see decision D.
- **One session per item at a time.**

**Extension points used:** an adapter field (logical view, extension points: `adapter.Adapter`, `defaults()`, the adapter table, `examples/*.yml`, the inception step), and a new runtime piece inside `runner.Run` (the run's loop). A CLI command's output grows in `cmd/factory`. The state function and `state.State` stay as they are, because the estimate is joined in `cmd/factory`, not in the engine.

### Stage 1: budget windows and the wait line (AC-1, AC-5)

Adds `internal/runner/pace.go`, with these parts:

- **`Budget`:** read from the adapter.
- **`windowOpen(entries, now, need, budget)`:** the time at which the rolling hour and the rolling 24 hours each have room for `need`.
- **`median(entries, kinds, kind, step)`:** the estimate per kind and step, with its all-kinds fallback. Pacing needs it for `need`, and stage 3 reuses it.
- **`Runner.wait(ctx, reason, until)`:** prints, sleeps, and records the wait line.

Changes:

- **`internal/adapter/adapter.go`:** adds `Budget Budget \`yaml:"budget"\`` with `HourlyUSD`, `DailyUSD`, `BlockUSD`, `WeeklyUSD` and `UsageCommand`. Absent means zero, and zero means no limit. `UsageCommand` gets no default in `defaults()`; stage 2 reads it.
- **`internal/runner/runner.go`:**
  - `Run(ctx context.Context, max int, budget float64)`.
  - A `Sleep func(ctx, time.Duration) error` field, which defaults to a wall-clock wait (see "For the build session").
  - `Now` is read through one helper everywhere `Run` and the pacing read time.
  - Before each `Step`, `Run` re-reads the run log and computes `need`, the median of the picked item's next step for its kind, or `0` with none. When either window lacks room it calls `wait`, then picks again.
  - An interrupted wait records its line with `interrupted: true` and returns `context.Canceled` wrapped as `interrupted while waiting: …`. No `Step` starts.
- **`Entry`:**
  - gains `Wait *Wait` (`reason`, `started`, `until`, `ended`, `interrupted`).
  - A wait line is `item: "-"`, `step: "wait"`, `outcome: "waited"`, with `seconds` the time waited.
  - `internal/runner/report.go`: `Report` skips `Wait != nil` lines, and a new `Waited(entries) WaitTotals` gives the time per reason.
- **`cmd/factory/main.go`:**
  - `run` uses `signal.NotifyContext(ctx, os.Interrupt, syscall.SIGTERM)` and passes `ctx` to `Run`.
  - `logReport` prints `waited <duration> (budget <d>, refused <d>, usage <d>)` under the totals line when any wait exists. `--json` and `--raw` stay as they are (decision F).
- **This repository's `.claude/factory.yml`:** `budget: {hourly_usd: 5, daily_usd: 40}`.
- **Docs:**
  - Logical view: the adapter table's `budget` row, and the run log's `wait` line.
  - Process view: "A run", the runtime table's `factory run` row, the "Bounded" invariant, and the failure row "`factory` killed during a wait".
  - Scenario 11's guarantee, and a new scenario file `docs/architecture/scenarios/T-032.md`.
  - `docs/design.md`'s "What comes next" if it lists this.
  - `examples/*.yml` and `steps/inception.md` (a commented `budget:`), then `make skills`.
  - `docs/vision.md:42` as owner question 2 answers.

Tests reach the system as follows:

- **`internal/runner/pace_test.go`:** a `Runner` with the fake `claude` from `runner_test.go`, a fake `Now` and a `Sleep` that advances it, and a run log written first.
  - **"T-032 AC-1: entries in the last hour already cost hourly_usd; factory run starts no session, prints when the window opens, waits until then, and runs the next item":** checks the progress output, the fake's call count before and after the wait, and that the wait duration equals the aged-out entry's time + 1h − now.
  - **The daily window:** the same check for the last 24 hours.
  - **No `budget:`:** no wait, as today.
  - **`--budget`:** still stops.
- **`cmd/factory/pace_test.go`:** the built binary, with a fake `claude` and an adapter with `budget:`.
  - **"T-032 AC-5: a wait is a run log line with reason, start and end, and factory log shows waited apart from seconds":** a wait line written to the log, and `factory log`'s last line.
  - **"T-032 AC-5: a run interrupted during a wait starts no session and commits nothing":** starts `factory run` as a child, reads stdout until the `waiting until` line, sends SIGINT, then checks a non-zero exit, no session file under `sessions/`, the worktree's and the origin's heads unchanged, and the last log line `interrupted: true`.

Leaves alone: the 429 path (stage 2), `factory status` (stage 3), `factory step` (it never waits), `IsRefused`.

### Stage 2: waiting on a 429 and on the account's usage (AC-2, AC-3)

Changes:

- **`internal/runner/runner.go`:**
  - `APIError` gains `Reset time.Time`.
  - When the status is 429, `Step` parses `Session.Result` with `parseReset(result, at)` (in `pace.go`) and sets `Entry.Reset` (`reset`, RFC 3339 in the zone the text names) and `APIError.Reset`.
  - `Run`'s refusal branch:
    - **429:** wait until `Reset`. With none, wait the back-off (decision C), then run `Step(id, "")` on the same item, without re-picking. If the refused session still advanced the item, `Step(id, "")` runs its next step.
    - **Any other status:** stop, as today, with the status in the message.
  - A refused attempt that did not advance does not count toward `--max` (decision D).
- **`pace.go`:**
  - **`readUsage(ctx, command)`:** runs `sh -c <command>` with a timeout (60 s; `npx` may download), from `FACTORY_USAGE_COMMAND`, else `budget.usage_command`, else `ccusage blocks --json`. It parses `blocks[].startTime, endTime, isActive, isGap, costUSD` and nothing else.
  - **`usageOpen(blocks, now, blockUSD, weeklyUSD)`:** applies the block rule (the active block's `costUSD >= block_usd` waits until its `endTime`) and the week rule (the sum over non-gap blocks with `startTime` after `now − 7×24h` at or above `weekly_usd` waits until the oldest counted block's `startTime + 7×24h`; it checks again after that, since one block may not be enough).
  - `FACTORY_BLOCK_USD` and `FACTORY_WEEKLY_USD` override the limits.
  - A command that fails, is missing, or prints what does not parse logs `factory: account usage not read (<first line>); pacing on the run log's budgets` **once per run**, and stage 1's windows go on alone.
  - The usage read runs only when `block_usd` or `weekly_usd` is set (by the adapter or the environment).
- **Docs:**
  - The process view's "One step" diagram and prose, its "A run" section, and the failure row for the API refusal: a 429 waits, 401 and 403 stop.
  - Its "Known limits" line on refused steps.
  - The logical view's run log `reset` field, and the adapter's `budget` subfields.
  - Scenario 11.
  - `docs/gotchas.md`'s BUG-012 bullet, "and `factory run` stops", becomes "and `factory run` waits on a 429, stops on any other status".
  - The decision files A to D.

Tests reach the system as follows:

- **`internal/runner/apierror_test.go`:** the fake `fakeRefused` already prints a 429 result.
  - **"T-032 AC-2: a 429 whose result reads resets 6:40pm (Europe/Madrid) records 18:40 Madrid as its reset, waits until then and runs the same step again":**
    - The fake answers 429 on its first call and advances on its second.
    - The run log's first entry has `reset` 18:40 at +01:00 on the session's day (the next day when the session ran after 18:40).
    - The output names it.
    - The `Sleep` was asked for exactly that.
    - The second call is the same item and step.
  - **The same test, more cases:**
    - `resets 8am (Europe/Madrid)`: no minutes.
    - A result with no reset: the back-off of decision C, doubling on a second 429.
    - **403 and 401:** the run ends non-zero, the message names the status, and no wait line is written.
  - **The BUG-012 AC-4 case:** it changes to use a 403, since a 429 no longer stops. Its name stays, since the criterion is BUG-012's and still holds for 403. The build says so in the commit.
- **`internal/runner/pace_test.go`:**
  - **"T-032 AC-3: with block_usd and weekly_usd, factory run reads the usage command before each session and waits for the active block's end, or for the oldest counted block to leave the 7 days":**
    - `FACTORY_USAGE_COMMAND` points at a script that prints a fixed `blocks --json` (with a gap block that has to be ignored).
    - The cases: block over (waits until `endTime`), week over (waits until the oldest block's start + 7 days), both under (no wait), and the env limits overriding the adapter's.
    - A missing command and unparsable output each print the note once over two sessions, and pace on the run log only.

Leaves alone: `factory status`, the run log's existing fields, `IsRefused`, inception, `file` and `retro` (they still stop on any refusal).

### Stage 3: estimates and due dates in `factory status` (AC-4)

Changes:

- **Adds `internal/runner/estimate.go`:**
  - `PassPath(kind, state, next, judges, skipPlan)` gives the steps from the item's state to done (decision E).
  - `Estimate(entries, kinds, item)` gives the cost (the sum of medians), the seconds (the sum of median seconds), and `all_kinds`, the steps whose median came from every kind.
  - `Due(entries, queue, budget, now)` walks the queue, placing each step at the first time stage 1's `windowOpen` allows and adding its median seconds.
- **`cmd/factory/main.go`:**
  - `status` reads the run log through `runner.LogPath`, which needs a `Runner` with `Root` and no plugin, and joins the result in a `statusRow{state.State; Estimate *runner.ItemEstimate \`json:"estimate,omitempty"\`}`.
  - `--json` gains `estimate: {cost_usd, seconds, due, steps, all_kinds}` per open row.
  - The table gains `COST` and `DUE` columns before `DETAIL`, each `-` when there is no estimate. `DETAIL` gets `estimate from all kinds: <steps>` when it applies.
  - `factory state` stays as it is.
  - With no run log, every estimate is `-`.
- **`cmd/factory/cli_test.go:99`:** the header changes to the new columns.
- **Docs:**
  - The process view's runtime table, for `factory status`: it now reads the run log file too. That is still read-only, and the state is still not derived from it.
  - The logical view's "The run log": a second reader, the estimate, never as state.
  - Scenario T-032.md.
  - `docs/design.md` on estimates, if a section names status's columns.

Tests reach the system as follows:

- **`cmd/factory/estimate_test.go`:** the built binary with `--offline`, a fixture repository (`cliRepo`), and a run log written into its git common dir.
  - **"T-032 AC-4: factory status --json gives each open item the sum of its kind's step medians on its pass path and a due date from the queue order and the budgets; a kind with no entries for a step reads from all kinds and says so":**
    - One feature at `ready`, one bug at `claimed`, and a chore with no entries for its kind.
    - Each item's `cost_usd` equals the medians summed by hand.
    - `due` equals the time computed by hand for `hourly_usd: 5, daily_usd: 40` against a fixed `FACTORY_NOW`. That variable is a test-only clock read by `cmd/factory`, as `Runner.Now` is; see "For the build session".
    - `all_kinds` lists the chore's steps.
    - The table shows `COST` and `DUE`.
- **`internal/runner/estimate_test.go`:** the medians over odd and even counts. A refused entry is left out. A retried step is summed into one value.

Leaves alone: `state.State`, the engine, `factory next`, the run's pick order.

## Decisions to record

The build takes each id with `factory next-id D` when it writes the file (D-056 onward on today's base). Each one is `proposed`, and the owner judge decides it.

**A — A 429's reset is read from its result's text; the run waits for it instead of stopping (agent's choice).**
- **Context:** D-049 §3 stops the run on any refusal, and rejected reading the reset from the wording. D-054 §5 (accepted) says to wait on a 429 until its reset. The CLI's 429 results read `You've hit your 5-hour limit · resets 6:40pm (Europe/Madrid)` or `resets 8am (Europe/Madrid)`.
- **Decision:**
  1. Only when `api_error_status` is 429, the reset is the first time strictly after the session's start that matches `resets <h>[:<mm>]<am|pm> (<IANA zone>)` in that zone (`time.LoadLocation`, with `time/tzdata` embedded so a machine without zoneinfo still reads it). The run log entry records it as `reset`.
  2. `factory run` waits until it has passed, then runs the same item's next step. That is the same step when the refusal left the state where it was.
  3. Wording that does not parse falls to decision C, so a change in the CLI's wording makes the wait slower, never a stop.
  4. Any other status (401, 403, 5xx) stops the run as D-049 §3 says.
  5. `factory step`, inception, `file` and `retro` do not wait.
- **Supersedes:** D-049 §3 for 429 only, and D-049's "Rejected: reading the reset time out of the result text". D-049 §1, §2 and §4 stand.

**B — The budget windows are rolling, and a session started under budget is never cut short (agent's choice).**
- **Decision:**
  1. `budget.hourly_usd` and `budget.daily_usd` (USD, zero or absent meaning no limit) bound the run log's `cost_usd` summed by `time` over the last 60 minutes and the last 24 hours. Every line of the clone's run log counts: `factory step`, `file` and `retro` included.
  2. Before each session, `factory run` needs room for the step's estimate (decision E's median for the item's kind and step), capped at the budget, or for any spend at all (spent below the budget) when there is no estimate.
  3. When there is no room, it waits until enough entries age out, then reads the log again.
  4. A session that runs past the window's remainder finishes. Its cap stays `session.max_budget_usd`.
  5. `--budget` still stops the run at a total.
- **Rejected:** clock hours and calendar days (a run at 23:50 gets two daily budgets in ten minutes), and killing a session at the window's edge (half a step and a resume, BUG-012's trouble).

**C — The account's usage limits come from `ccusage blocks --json`, in USD the adapter names, and a 429 with no reset waits a back-off (agent's choice).**
- **Decision:**
  1. `budget.block_usd` and `budget.weekly_usd` have no default. With neither set, no usage command runs.
  2. `budget.usage_command` defaults to `ccusage blocks --json`. `FACTORY_USAGE_COMMAND`, `FACTORY_BLOCK_USD` and `FACTORY_WEEKLY_USD` override them, since the limits are the account's, not the repository's.
  3. Only each block's start, end, active flag, gap flag and cost are read, and they are kept only in the wait line.
  4. The block limit waits for the active block's end.
  5. The week is rolling: the blocks that started in the last 7 days, waiting until the oldest counted block ages out.
  6. A command that is missing or prints what does not parse is noted once per run, and the run paces on the run log alone.
  7. A 429 with no reset waits 15 minutes, doubling on each consecutive unreadable 429 of the run, up to the active block's end when `ccusage` answers, else 5 hours. It resets to 15 minutes after a session that is not refused.
- **Rejected:** guessing the plan's limits from published numbers (they differ by plan and change), and counting tokens (the run log holds cost).

**D — A refused attempt does not count toward `--max`; the run's bound is the wait (agent's choice).**
- **Decision:**
  1. A 429 attempt that did not advance the item is logged and refused as D-049 §2 says. `factory run` does not count it among its `--max` steps (`factory log` already does not count it as a step, D-051).
  2. The process view's "Bounded" invariant reads: every loop has a bound (`retries` per step, `--max` and `--budget` per run, `max_budget_usd` per session), and every refused attempt is followed by a wait of at least the back-off, never an immediate retry.
- **Rejected:** counting refusals toward `--max`. A night of 5-hour refusals would end a 20-step run having done nothing.

**E — The estimate is the pass path's sum of medians per kind and step, a floor, not a forecast (agent's choice).**
- **The median:**
  - It is taken over the item's step runs of that kind. A step run is the entries from one `attempt: 1` to the next, with the costs and seconds of its retries summed.
  - Entries `IsRefused` reads as refused are left out, as are wait lines.
  - A step with no runs for the kind takes the median over every kind and is listed under `all_kinds`. A step with no runs at all counts $0 and is listed too.
  - An entry's kind comes from the engine's items by id. An id no item holds counts only toward "all kinds".
- **The pass path:**
  - **Steps by state:** `ready` and `claimed` from their next step (`judge-spec`, `revise-item` or `plan`), then `plan` (features only), `build`, `judge-tests`, `ship`. `questioned`: `judge-questions`, then `build`, …. `needs-owner`: `judge-owner`, then `build`, …. `planned`, `building`, `refuted` and `commented`: `build`, `judge-tests`, `ship`. `built`: `judge-tests`, `ship`. `verified` and `conflicted`: `ship`. `shipped`: $0, waiting on the merge. `blocked` and `filing`: the whole path for the kind.
  - **Judges:** a judge the adapter's `judges:` leaves out is dropped from the path.
  - **No estimate:** `done`, `parked`, `needs-person` and `unready` with no step.
  - **Decisions:** a `proposed` decision is one `judge-owner` step.
- **Due date:**
  - The queue is the run's order: items with a branch whose next is `sf-*` first, then `All`'s order.
  - Each step starts at the first time both budget windows (the real log plus the steps already placed) have room for it, and ends after its median seconds. The item's due date is its last step's end.
  - With no budget, only the seconds count.
  - The account's usage is not read by `status` (it runs no outside command).
- **Rejected:** a mean (outliers: a $0 refusal, a build of many turns); adding send-back branches (a later item once the log holds enough of them); storing the estimate (it is recomputed on every `status`, D-013).

**F — `factory log` shows waited time under its table, and wait lines form no row (agent's choice).**
- **Decision:**
  1. The table's last line is `waited <d> (budget <d>, refused <d>, usage <d>)`, shown when any wait exists.
  2. `--json` stays the array of rows (D-013's shape), and `--raw` shows the wait lines as they are.
- **Rejected:** a `-wait-` row (it would read as an item to every reader of `--json`).

**G — The account-usage read is opt-in and stays on the machine (agent's choice; the owner judge's answer to owner question 1).**
- **Decision:**
  1. No usage command runs unless `block_usd` or `weekly_usd` is set (adapter or environment). This repository's adapter sets neither.
  2. The default command is `ccusage blocks --json`, a binary on `PATH` the operator installs; the runner never defaults to `npx` or an unpinned `@latest`. A pinned `npx ccusage@<version> blocks --json` is the operator's choice in `budget.usage_command` or `FACTORY_USAGE_COMMAND`.
  3. The runner parses only each block's `startTime`, `endTime`, `isActive`, `isGap` and `costUSD`, and drops the rest of the output unread (no paths, projects, models, prompts or token counts).
  4. The wait line holds only the limit's name (`block` or `weekly`), the total compared, the limit and the times; no per-block list. Nothing from the command is committed, pushed or printed beyond the progress line saying which limit and when it clears.
- **Rejected:** asking the owner before each machine turns it on (the setting is already that act); reading the account's limits or usage from Anthropic's servers (sending outside the repository, and no such interface is on the machine).

## Verification

- Each stage: `make lint test` (10 min timeout), then `make check` before the last commit.
- **Stage 1:** `go test -count=1 -run 'AC-1|AC-5|Pace' ./internal/runner ./cmd/factory`.
  - **By hand:** in a scratch clone, write a run log line costing $5 at now−10m, then run `bin/factory run --max 1` with `budget: {hourly_usd: 5}` and a fake `claude` on `PATH`. It prints `waiting until <now+50m> (hourly budget)`.
  - **Interrupt:** press Ctrl-C. `factory log` then shows `waited`, and `factory log --raw | tail -1` shows `interrupted: true`.
- **Stage 2:** `go test -count=1 -run 'AC-2|AC-3|BUG-012' ./internal/runner`.
  - **By hand:** `FACTORY_USAGE_COMMAND='cat /tmp/blocks.json' FACTORY_BLOCK_USD=1 bin/factory run --max 1` with a block over $1 prints the block limit and its end.
  - **Real ccusage:** `npx ccusage@latest blocks --json | head -c 2000`, to check the field names the parser reads (Facts: not checked yet). Record the version that matched in the decision C file.
- **Stage 3:** `go test -count=1 -run 'AC-4' ./cmd/factory ./internal/runner`. Then `bin/factory status --all --offline` on this repository: every open item shows a cost and a due date, and the sum for a ready feature equals the median `factory log --raw` gives by hand for plan, build, judge-tests and ship.
- **Whole item:**
  - `make check`.
  - `make smoke`, since the adapter and status change.
  - `go test ./tools/process`, so the views still name the code and the scenario file `T-032.md` exists and is listed.

## For the build session

- **`resets 8am` has no minutes.** The weekly-limit result in this clone's sessions reads `resets 8am (Europe/Madrid)`, so the pattern must make `:mm` optional, and a test must cover it.
- **macOS's monotonic clock stops while the machine sleeps** (gotchas.md, "A Mac that sleeps mid-session"). A `time.Sleep(5h)` can outlast the reset by the time asleep. Make the default `Sleep` wait in chunks of at most a minute, comparing `time.Now().Round(0)` (wall clock) with the deadline, and returning on `ctx.Done()`. A test's `Sleep` only advances the fake `Now`.
- **`Now` must be one seam.** `Step` dates entries with `time.Now()` (`runner.go:263`, `:326`, `:338`). The pacing compares the log's times against `Now`. A test with a fake `Now` and real entry times must write the log lines it needs itself, dated from the fake `Now`, and never mix in a real session's time, or the windows read wrong. `cmd/factory` has no clock seam for the stage 3 binary test. Add `FACTORY_NOW` (RFC 3339, test-only, documented in the logical view as such) or test `Due` in `internal/runner` and only the shape through the binary. The second is simpler and is the plan's preference if `FACTORY_NOW` feels like a fence.
- **`Run`'s signature changes.** Five test callers (Facts) need `context.Background()`.
- **BUG-012 AC-4's test uses a 429 today.** Switch its fake to a 403 rather than deleting it: `TestDoneItemsCriteriaAreNamedByTests` needs every done item's criteria still named.
- **Old binaries read the new wait lines as a row `-`.** That is harmless, but the logical view should say a wait line is `item: "-"`, `step: "wait"`, as retro's line is `-`/`retro`.
- **`ccusage`'s output is not verified here** (not installed). Check the field names with `npx ccusage@latest blocks --json` before trusting the parser, and keep the parser lenient: unknown fields are ignored, and a missing `blocks` key is "does not parse".
- **Stale doc found:** `docs/architecture/process-view.md:22` still says "Parallel steps inside one run are T-006"; D-053 §3 said the views stop listing it. Fix it in stage 1's view edit.
- **A status table header change breaks `cmd/factory/cli_test.go:99`'s exact header check,** and possibly the `make roadmap` readers. `tools/smoke/smoke.sh` greps status output: run `make smoke`.
- **The run log the pacing reads is this clone's** (`<git common dir>/factory/runs.jsonl`). A second clone on the same machine spends the same budget unseen. Write that as a known limit in the process view; the account-usage read (AC-3) is what sees across clones and projects.

## Read first

- `docs/architecture/process-view.md#a-run`
- `docs/architecture/process-view.md#one-step`
- `docs/architecture/process-view.md#failure-and-recovery`
- `docs/architecture/process-view.md#for-the-next-milestones`
- `docs/architecture/logical-view.md#the-adapter`
- `docs/architecture/logical-view.md#the-run-log`
- `docs/architecture/logical-view.md#for-the-next-milestones`
- `docs/architecture/development-view.md#for-the-next-milestones`
- `docs/architecture/scenarios/11.md`
- `docs/architecture/scenarios/13.md`
- `docs/gotchas.md#running-sessions`
- `docs/gotchas.md#writing-tests`
- `docs/decisions/D-049.md`
- `docs/decisions/D-054.md`
