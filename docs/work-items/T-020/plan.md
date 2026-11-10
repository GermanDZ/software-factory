# T-020 plan: The run log records the tokens each session used and the size of what it was told, so what goes into a brief is decided on numbers

## Owner questions

None.

## Answers taken

- Tokens and the brief's bytes go into the run log and `brief --json`, and nothing is cut from a brief in this item; cutting is T-021 (D-019 §6, the item's Scope).
- The run log stays write-only for the engine and is read only by the report, never as state (D-013 §5; logical view, "Invariants a change must not break").
- `factory log`'s fold depends on no line order, a line that does not parse is skipped and counted, and `--json` prints rows with no totals object (D-013 §2, §4, §5). The token columns follow the same rules.
- The engine adds no check or gate: a brief part's size, or a `read_first` file that is missing, is reported and never refused (D-001).
- Invariants kept: dependencies point one way (`brief` → `state`, `runner` → `brief`, `cmd/factory` → all; no new import into `adapter`, `items` or `steps`); the read-only commands (`brief`, `log`) have no side effect (development view, "For the next milestones"). Extension points used: "A part of the brief" (each block of `brief.Build` gets measured, no new `reads` key), and the run log's `Entry`, which only `runner.record` writes.

## Facts

- `runner.Entry` holds `turns`, `cost_usd` and `seconds` and nothing about tokens or the prompt's size: `internal/runner/runner.go:59-75`.
- `runner.Session` decodes `session_id`, `total_cost_usd`, `num_turns`, `duration_ms`, `is_error`, `result` and `subtype` from `claude -p --output-format json`; the usage fields are ignored: `internal/runner/runner.go:48-56`, decoded at `internal/runner/runner.go:380-381`.
- `Step` sends the brief (`b.Text`) on attempt 1 and `retryPrompt(...)` on every later attempt, resuming the same session with `--resume`: `internal/runner/runner.go:112`, `:164`, `:363-364`. The entry is filled from the session at `:118-124`. `Inception` sends its own prompt and logs `item: "-"`: `:285-299`.
- Every session's raw JSON and prompt are kept in `<git common dir>/factory/sessions/`: `internal/runner/runner.go:373-379`. On this clone there are 30 such outputs; their keys include `usage` and `modelUsage`.
- **Checked against those outputs, not documented by the CLI:** on a resumed session, `total_cost_usd` and every `modelUsage[model]` count (`inputTokens`, `outputTokens`, `cacheReadInputTokens`, `cacheCreationInputTokens`, `costUSD`) are **cumulative over the whole session**, while `usage` counts only the latest invocation. T-017's build: attempt 1 `modelUsage` cache reads 1,366,407 and cost $1.3918; attempt 2 (same `session_id`) 2,547,452 and $1.8477; attempt 2's `usage.cache_read_input_tokens` is 1,181,045, exactly the difference. T-013's build shows the same (1,330,526 + 3,479,737 = 4,810,263).
- **`usage` leaves out subagents and other models; `modelUsage` does not.** T-017's ship: `usage` cache reads 307,343, `modelUsage` (sonnet and opus) 969,700; the sum of `modelUsage[*].costUSD` equals `total_cost_usd` in all 30 outputs. So the counts that match the cost are the sums over `modelUsage`.
- The cumulative cost is already a bug in the run log: attempt 2 of a step is logged with the whole session's cost (`cost_usd: 1.8477` for T-017 build attempt 2 in this clone's `runs.jsonl`), and `Report` sums `CostUSD` over entries (`internal/runner/report.go:79`), so a retried step's first attempt is counted twice. `Result.CostUSD` and `Run`'s budget add it the same way (`internal/runner/runner.go:123`, `:236`). Not this item's criterion; see Decisions (BUG-009).
- `brief.Build` writes the brief into one `strings.Builder` block by block, in this order: title and "Where the item stands" (`internal/brief/brief.go:71-101`), the step and its judgment (`:103-106`), read first (`:108-113`), commands (`:115-126`), the item (`:128-130`), the plan (`:131-137`), items it cites (`:140-153`), the decisions, each `### D-NNN` block from `decision()` (`:154-179`). `Brief` returns only `Step`, `State`, `Text` (`:27-31`).
- `factory brief --json` prints `id, step, skill, model, effort, from, to, state, brief` and no size: `cmd/factory/main.go:216-224`. Tests call `brief` as text only (`cmd/factory/cli_test.go:140`, `:151`); none calls `brief --json`.
- `read_first` is a plain `[]string` on the adapter (`internal/adapter/adapter.go:44-46`); this repository's is `[CLAUDE.md, docs/process.md, docs/architecture/README.md, docs/gotchas.md]` (`.claude/factory.yml:8`). Brief lists the paths only (`internal/brief/brief.go:110-112`); it reads none of them.
- `Engine.Show(ref, path)` is `git show ref:path` (`internal/state/state.go:308-311`): for a directory it succeeds and prints a tree listing, so it cannot tell a file's size from a directory's listing.
- The item's ref is the claiming branch or the base: `e.Ref(id)`, used at `internal/brief/brief.go:63`.
- `factory log` prints `ITEM STEPS FIRST RETRIES COST SECONDS CYCLE` and a totals line: `cmd/factory/main.go:358-371`. `Row` and `Totals` are in `internal/runner/report.go:15-31`, `:110-120`. A missing field in an old JSON line decodes to zero (`ReadLog`, `internal/runner/report.go:42`), so a plain `int` cannot tell "no tokens recorded" from zero: the fields must be pointers or a nested pointer struct.
- Tests that reach these: `TestStepResumesUntilTheStateIsReached` with a fake `claude` script (`internal/runner/runner_test.go:27-38`, `:64`); `cmd/factory/log_test.go` builds the real binary and writes `runner.Entry` lines into a temp clone's git common dir (`logBinary`, `logLines`, `logSample`, `:22-123`); `cliOK` runs the real binary against a temp repo (`cmd/factory/cli_test.go:72`).
- The logical view lists `Entry`'s fields (`docs/architecture/logical-view.md:169`) and its class diagram (`:45-49`); scenario 13 describes the report (`docs/architecture/scenarios.md:299-320`); the roadmap row for this item is `docs/architecture/scenarios.md:473`; the development view's tests table names `report_test.go` and `log_test.go` (`docs/architecture/development-view.md:128`).

## Stages

### Stage 1: the run log records each attempt's tokens and the brief's bytes (AC-1)

Changes `internal/runner/runner.go`, `internal/runner/runner_test.go`, `docs/architecture/logical-view.md` (Entry's fields, the class diagram), `docs/architecture/process-view.md` if its run-log lines name fields, `docs/decisions/D-026.md`.

- `Session` gains `ModelUsage map[string]ModelUsage \`json:"modelUsage"\`` with `inputTokens`, `outputTokens`, `cacheReadInputTokens`, `cacheCreationInputTokens`.
- A new `Tokens` struct, `{input, output, cache_read, cache_creation}` (int64, JSON snake case), and `Entry.Tokens *Tokens \`json:"tokens,omitempty"\`` and `Entry.BriefBytes *int \`json:"brief_bytes,omitempty"\``. Pointers so an entry written before this change, or by a session whose JSON had no `modelUsage`, has no value rather than zero.
- `Step` keeps the session's previous cumulative sums; each attempt's `Tokens` is the sum over `modelUsage` minus that snapshot (D-026 §2). If any count went down (the CLI changed to per-invocation numbers), the attempt's own sums are taken as they are. A `nil` session or a session with no `modelUsage` leaves `Tokens` nil.
- `BriefBytes` is `len(b.Text)` on every attempt of `Step` (the brief is in the resumed session's context too) and `len(prompt)` for `Inception`.
- Leaves alone: `cost_usd` and `Result.CostUSD` (BUG-009), `ReadLog`, `Report`.

Test, reaching the system: in `runner_test.go`, a fake `claude` that prints cumulative `modelUsage` over two models across a resume (attempt 1: 100 input, 10 output, 1000 cache read; attempt 2 cumulative: 150, 25, 2600), run through `Runner.Step` on the temp repository of `bugRepo`; the run log file it appends is read back with `ReadLog`. Named `"T-020 AC-1: every run log entry of a session records the input, output and cache-read tokens the session reported and the brief's size in bytes"`, asserting: attempt 1's tokens are 100/10/1000, attempt 2's are 50/15/1600 (the session's own report, per attempt), both entries' `brief_bytes` equal `len` of `brief.Build`'s text for the item, and a session whose JSON has no `modelUsage` (the existing `fakeSession`) is logged with no `tokens` key in the raw line.

### Stage 2: `factory brief --json` reports the size of each part and of each file to read first (AC-2)

Changes `internal/brief/brief.go`, `internal/state/state.go` (one read-only method), `cmd/factory/main.go` (the `brief` case), `cmd/factory/cli_test.go` or a new `cmd/factory/brief_test.go`, `docs/architecture/logical-view.md` (the Brief), `docs/architecture/development-view.md` (the `brief` row names `Part`; the tests table), `docs/architecture/scenarios.md` (the brief scenario's steps and its test).

- `Brief` gains `Parts []Part` (`Name string`, `Bytes int`), measured as `b.Len()` before and after each block of `Build`, so the parts tile the text: their sum is `len(Text)`. Names: `head` (title and where the item stands), `step` (the step and what good looks like), `read_first`, `commands`, `item`, `plan`, `items`, `decisions` (the heading and the "Also cited" line), and one `decision D-NNN` per decision copied in. A part the step does not read is absent, not zero.
- `Brief` gains `ReadFirst []File` (`Path string`, `Bytes *int64`, `Note string`): each path the `read_first` part lists, sized at the item's ref (`e.Ref(id)`: the branch the session works on, or the base). Read with a new `Engine.FileSize(ref, path) (int64, bool)` on `git cat-file -s` after `git cat-file -t` says `blob`; a directory or a missing path has `bytes: null` and a note (`"not a file at <ref>"`), never an error (D-001).
- `brief --json` adds `"bytes"` (the brief's length), `"parts"` (the list, in order) and `"read_first"` (the list of files). The text output is unchanged byte for byte.
- Leaves alone: what the brief contains and in what order; `read_first`'s shape and `path#heading` (T-021, which will add a part per section through the same `Parts`).

Test, reaching the system: the real binary, `factory --json brief T-n` against a temp git repository whose adapter's `read_first` names a committed file, a directory and a missing path, and whose item cites a decision committed in the decisions directory and has a plan. Named `"T-020 AC-2: factory brief <ID> --json reports the size in bytes of each part of the brief (the step, the item, the plan, each cited decision, the list of files to read first) and of each file that list names"`, asserting: the parts include `step`, `item`, `plan`, `decision D-1`, `read_first`; their bytes sum to `len(brief)` and to `bytes`; each part's bytes equal the length of the substring of `brief` it names (the item part contains the item file, `decision D-1` contains the decision's text); the committed file's `bytes` equals its `os.Stat` size; the directory and the missing path have `bytes: null` and a note; plain `factory brief T-n` prints exactly the JSON's `brief`.

### Stage 3: `factory log` shows tokens per item and in total, and an old entry as a dash (AC-3)

Needs stage 1 merged (the `Entry` fields). Changes `internal/runner/report.go`, `internal/runner/report_test.go`, `cmd/factory/main.go` (`logReport`), `cmd/factory/log_test.go`, `docs/architecture/scenarios.md` (scenario 13's step 3 and tests, the row at `:473`), `docs/architecture/development-view.md` (the tests table).

- `Row` gains `Tokens *Tokens \`json:"tokens"\`` (null when no entry of the item has tokens) and `Untokened int \`json:"untokened,omitempty"\``, the entries that had none; `Report` sums tokens over the entries that have them, in any line order. `Totals` sums the rows the same way.
- `factory log` adds three columns after `COST`: `IN` (input + cache creation: what the model read uncached), `CACHED` (cache read), `OUT` (output), in thousands with one decimal (`412.3k`) (D-026 §4). A row with no tokens prints `-` in all three; a row with some entries untokened prints its sum with a trailing `*`, and a footnote line under the table says what `*` means when any row has one. `--json` rows carry the four raw counts; `--raw` is unchanged.

Test, reaching the system: the real binary over a run log in a temp clone's git common dir (`logRepo`, `logLines`), mixing entries marshalled from `runner.Entry` with tokens and raw JSON lines copied from the format before this change (no `tokens` key). Named `"T-020 AC-3: factory log shows tokens per item and in total beside cost, and an entry written before this change reads as a dash, not as zero"`, asserting: the header has `IN CACHED OUT` after `COST`; an item with tokens shows their sums; an item whose every entry predates the change shows `-` in the three columns and `null` in `--json`, not `0`; the totals line sums the tokened entries; a mixed item shows `*`. A `report_test.go` case checks `Report` on shuffled lines gives the same tokens.

## Decisions to record

### D-026 — The run log records each attempt's tokens as the session's `modelUsage` sums, minus what the session had reported before; a brief is measured in parts that tile its text

(agent's choice, all points)

**Context**: D-019 §6 wants what a session is told cut on numbers. `claude -p --output-format json` reports `usage` (the latest invocation, main model only) and `modelUsage` (per model, including subagents, cumulative over a resumed session); the sum of `modelUsage[*].costUSD` is `total_cost_usd`.

**Decision**:

1. An entry's `tokens` are `input`, `output`, `cache_read` and `cache_creation`, summed over every model in `modelUsage`, so they match `cost_usd` and include subagents. `usage` is not used: it leaves out a ship's reviewer.
2. A resumed attempt records what it added: the session's cumulative sums minus the previous attempt's. If any count went down, the attempt's sums are taken as they are.
3. `brief_bytes` is the length of the brief the session started from, on every attempt of the step (the resumed session holds it); for inception, its prompt. The retry prompt is not counted separately.
4. Entries written before this change, or from a session that printed no `modelUsage`, have no `tokens`; the report shows a dash, sums only entries with tokens and marks a partial row `*`. `factory log` shows `IN` (input + cache creation), `CACHED` and `OUT` in thousands.
5. `brief --json` reports `bytes`, `parts` that tile the text (`head`, `step`, `read_first`, `commands`, `item`, `plan`, `items`, `decisions`, `decision D-NNN`), and each `read_first` path's size at the item's ref, `null` with a note for a directory or a missing path. Files a session opens on its own are not counted; the input tokens stand in for them (T-020 Notes).

**Consequences**: A retried step's tokens are not double counted; its `cost_usd` still is until BUG-009. If the CLI changes `modelUsage` to per-invocation numbers, point 2's fallback keeps counts non-negative but a resumed attempt's numbers would be off until the runner follows. T-021 adds its sections as parts through the same list.

### BUG-009 (to file, agent's choice): a resumed attempt's `cost_usd` is the whole session's cost

Filed by the stage 1 build session on its own branch from the base (`fix/BUG-009-…`), not fixed in T-020: the item's criteria are about tokens, and changing what `cost_usd` means changes every measure computed from the log. Draft criterion: "AC-1 A resumed attempt's run log entry, and the step's result, carry the cost that attempt added, so factory log counts a retried step's cost once." The fix reuses stage 1's snapshot of the previous attempt.

## Verification

- Stage 1: `go test -count=1 ./internal/runner -run 'TestStep'`; then `make check`. Manually: `bin/factory step <a cheap item>` on a scratch repo or this one, then `tail -1 "$(git rev-parse --git-common-dir)/factory/runs.jsonl"` shows `tokens` and `brief_bytes`, and the `tokens` match the `modelUsage` sums in the matching `sessions/*.json`.
- Stage 2: `go test -count=1 ./cmd/factory ./internal/brief`; `make check`. Manually: `bin/factory --json brief T-021 --step plan | jq '.bytes, (.parts|map(.bytes)|add), .read_first'` prints equal first two numbers and the four `read_first` files with sizes matching `wc -c` on `origin/main` (`git show origin/main:docs/gotchas.md | wc -c`); `diff <(bin/factory brief T-021 --step plan) <(bin/factory --json brief T-021 --step plan | jq -r .brief)` is empty.
- Stage 3: `go test -count=1 ./internal/runner ./cmd/factory -run 'Log|Report'`; `make check`. Manually: `bin/factory log` on this clone (whose 30 entries all predate the change) shows `-` in `IN CACHED OUT` for every row and the totals.

## For the build session

- **`modelUsage` is cumulative across `--resume`, `usage` is not and leaves out subagents.** Found from this clone's `.git/factory/sessions/*.json` (Facts). Stage 1 should put this in `docs/gotchas.md` under running sessions, and say it in a comment on `Session`.
- **The run log already double counts a retried step's cost** (`cost_usd` of attempt 2+ is cumulative). File BUG-009 (draft above) on its own branch from `origin/main`; don't fix it on T-020's branch. Until it lands, `factory log`'s COST for items with retries is high; the gotcha should say so.
- The fake `claude` scripts in `runner_test.go` print no `modelUsage`; keep them, they are the "no tokens" case. Add a new fake for AC-1 rather than changing `fakeClaude`, which `TestStepResumesUntilTheStateIsReached` checks for `CostUSD == 1.0` (two $0.5 reports summed: that test encodes the cumulative-cost bug's arithmetic; BUG-009 will change it, not T-020).
- `git show ref:dir` succeeds and prints a listing, so `Engine.Show` cannot size a `read_first` entry; use `git cat-file -t`/`-s` (stage 2). An adapter path may end in `/`; strip it before asking git.
- Measuring parts with `b.Len()` before and after each block keeps the text unchanged; don't build the parts separately and concatenate, or the text could drift from what `brief` prints today, and many brief tests compare substrings.
- `docs/architecture/logical-view.md:169` lists `Entry`'s fields and must gain `tokens` and `brief_bytes` in stage 1 (D-008: the architecture test fails when a view stops naming the code). The roadmap table row at `docs/architecture/scenarios.md:473` moves to the scenarios when stage 3 lands.
- The item's Why says `gotchas.md` is 16 KB and `docs/architecture/` 106 KB; on `origin/main` today they are 24.8 KB and 138 KB (`wc -c`). Use stage 2's numbers, not the item's, when writing anything down.
