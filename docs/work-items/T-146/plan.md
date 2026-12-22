# T-146 plan: The run log and the judge evaluation report name the exact model each session ran on, not only its alias

## Owner questions

None.

## Answers taken

- The log's `model` and `effort` stay what the step asked for (D-040, `docs/architecture/logical-view.md:227`); the exact id is a field beside them.
- A value the log lacks is absent, not empty or guessed, as `effort` is on older lines (D-040 §8).
- `modelUsage` covers subagents and other models (D-026 §1), so it is not a source for the session's own model.
- The evaluation report takes what a case ran with from the engine's records, never from what the judge writes (`docs/gotchas.md:90`, T-056); the clone's run log is such a record.
- The views change in the same commit as the code (D-008).
- The remaining calls are the agent's (D-005), drafted under Decisions to record.

## Facts

**One claim of the item differs from the code.** Its Notes say `tools/judgeeval/main.go:303` takes a case's model from the verdict's frontmatter. It takes it from `factory --json brief`, run before the session (`eval.brief`, `tools/judgeeval/main.go:288-306`). The brief holds the alias too, so the conclusion stands: no id can be known there, and it must be read after the step.

The runner:

- The runner passes `--model st.Model`, the alias, with `--output-format stream-json --verbose` (`internal/runner/runner.go:1775`), and holds the whole stream in `stdout` when the session ends (`:1857-1863`).
- `resultJSON` reads only the last `type: result` line (`runner.go:119-143`); nothing reads the `system`/`init` event. `sessionJSON` overwrites the whole `Session` (`runner.go:152`).
- A session with no result event returns a nil `*Session` and a `keptError` carrying its transcript (`runner.go:1863-1870`, `:1884-1898`); `transcriptOf` reads the transcript from either (`:1902-1911`).
- Eight places build a line from a session, and each calls `transcriptOf(sess, runErr)` once: `runner.go:488` (Step's attempts), `:1409` (inception), `:1517` (filing), `adopt.go:97`, `retro.go:81`, `study.go:193`, `studydesign.go:76`, `walk.go:197`.
- The other lines have no session: start lines (`runner.go:477`), failed before tools and worktrees (`:384`, `:398`, `:444`), waits (`pace.go:73`, `:88`, `:139`), inbox, sweep and study failures.
- `runner.ReadLog` decodes each line leniently, so an absent or unknown key is no error (`internal/runner/report.go:59-78`). `factory log --raw` prints lines as they are; the table and `--json` print `Row`s, which have no model.

The stream, from the 261 transcripts under `.git/factory/sessions/*.jsonl` on 2026-12-22:

- Every one has a `system`/`init` event with a full id in `model`: `claude-opus-5-5`, `claude-opus-5-6`, `claude-sonnet-5-5` or `claude-sonnet-5-6`. It is not always the first line: hook events come before it in 110 files (as far as the eighth line).
- Three ship transcripts have two `init` events, both with the same session id and model. No `init` carries a parent tool id, and every main-thread assistant message names the first `init`'s model.
- Seven list more than one model in `modelUsage`.
- T-144's lines confirm the item's Why: its judge ran on `claude-opus-5-5` at 20:51 and `claude-opus-5-6` at 21:32, its ship on `claude-sonnet-5-5` at 21:07 and `claude-sonnet-5-6` at 21:19, all logged under the alias.

The evaluation:

- `eval.step` runs `factory step` in the case's clone and then reads that clone's run log for the cost (`tools/judgeeval/main.go:310-328`, `logCost` `:517-533`). Judge cases (`eval.run`) and build cases (`eval.runBuild`, `tools/judgeeval/buildcase.go:83`) both go through it.
- `runner.Step` stops at the first attempt that advances, so the last attempt is the one whose work the case reads. A session may also run a nested `factory file`, whose line (step `item`) lands in the same log.
- `CaseResult` has `model` (`tools/judgeeval/report.go:99`); `Tally` folds the cases' `model` to one value or `mixed` (`:197`).
- `tools/process/judgeevalreport_test.go:35` decodes the committed `v0.2.0` report leniently, so a new key breaks nothing.

Invariants kept: the run log is append-only and write-only for the engine (`docs/architecture/logical-view.md`, "Invariants a change must not break"); nothing in the engine reads the new field. The views name no extension point for a log field; the pattern is `transcript`'s (T-124): a field of `Session` and `Entry`, filled from the stream.

## Stages

### Stage 1: the run log names the exact id (AC-1, AC-2, AC-3)

Changes:

- `internal/runner/runner.go`: `Entry.ModelID string` with `json:"model_id,omitempty"`, after `Effort`; `Session.ModelID` with `json:"-"`.
- A function `startedOn(stdout []byte) string`: the `model` of the first line that decodes as `type: system`, `subtype: init`; empty when there is none. A line that is not JSON is passed over.
- `claudeWith` calls it once, sets it on the `Session` after `resultJSON`, and passes it to `kept`, so a session that timed out or crashed after its `init` still names its id. `keptError` gains the id; `kept` returns the bare error only when it has neither a transcript nor an id.
- `transcriptOf` becomes one method on `Entry` that sets both `Transcript` and `ModelID` from `(sess, runErr)`, and the eight callers use it, so no kind of session line is left out.
- `docs/architecture/logical-view.md`: `model_id` in the `RunLogEntry` class (`:44-50`) and in "The run log" (`:227`): what it is, where it is read, when it is absent. `docs/architecture/scenarios/T-124.md`: step 3 and its tests. The new test file goes in `docs/architecture/development-view.md:206`.
- The decision below, as its own file.

Tests, in a new `cmd/factory/sessiontest/modelid_test.go`, through the built binary: `factory step BUG-1` on `modelsRepo` with a fake `claude` that prints a stream, then the clone's `runs.jsonl` read as raw JSON.

- **AC-1**: a hook event, `init` with `claude-opus-5-6`, then a result. The attempt's ending line has `model` `opus` and `model_id` `claude-opus-5-6`; its start line has no `model_id`.
- **AC-2**: the same stream, its result's `modelUsage` listing `claude-haiku-5-5` with the larger counts beside `claude-opus-5-6`. `model_id` is `claude-opus-5-6`.
- **AC-3**: with `retries: 1`, the first attempt prints an `init` and falls short, and the resumed one prints none and builds the bug. The first line has the key and the second lacks it (check the key, not an empty value). Then `factory log` and `factory log --json` on that log exit 0 with no `skipped` on stderr, and count both attempts.

In `internal/runner/transcript_test.go`, beside the T-124 cases: a session cut before its result still logs its id; `startedOn` takes the first of two `init` events; and one line written outside `Step` (`factory file`'s) carries the id.

Left alone: `factory log`'s columns, the verdict and walk records' `model:`, the dashboard, `tools/bench`, `tools/replay`.

### Stage 2: the evaluation report names it per case (AC-4)

Needs stage 1 merged or on the same branch.

- `tools/judgeeval/report.go`: `CaseResult.ModelID` with `json:"model_id,omitempty"`, after `Model`.
- `tools/judgeeval/main.go`: `logCost` becomes one read of the clone's log that returns the cost, as now over every entry, and the `ModelID` of the last ending line (not `runner.IsStart`) whose `Item` is the case's item and whose `Step` is the skill without `sf-`. `eval.step` sets both, before the verdict is read, so a case that ends in `error` after its session still names its model.
- `docs/architecture/scenarios/T-056.md` steps 5 and 9 and its tests, `docs/architecture/scenarios/T-071.md` step 8, `docs/architecture/development-view.md:76`, and the gotcha at `docs/gotchas.md:90`, which lists where the report's values come from.

Test, in `tools/judgeeval/judgeeval_test.go`:

- **AC-4**: `judgeEval`, the function `make judge-eval` runs, over a tune set of two cases with the built factory binary and the fake `claude` first on `PATH`. The fake prints an `init` whose id comes from a per-case file: `claude-opus-5-6` for one case, `claude-opus-5-5` for the other. `report.json`, read as raw JSON, gives each case its own `model_id` beside `model: opus`. A third case with no such file has no `model_id` key.

Left alone: the printed table, the `Tally` and arm headers (AC-4 asks for it per case), the grader sessions, and the committed `v0.2.0` report.

## Decisions to record

One file, in stage 1 (`make next-id P=D` gave D-250 today; take the id again at build time):

**The run log records the exact model a session started on as `model_id`, read from its stream's first `init` event, beside the alias in `model`**

- Context: steps name models by alias; the alias moved on 2026-12-21 between two sessions of T-144 and no log line shows it. The transcripts that do are pruned after `session.keep_days`.
- Decision, each point (agent's choice):
  1. `model` keeps D-040's meaning, what the step asked for. `model_id` is a new field beside it, so an alias that moves shows as one `model` with two ids.
  2. The id is the `model` of the stream's first `system` event of subtype `init`. A later `init` in the same stream does not replace it. `modelUsage` is not used: it lists subagents' models too.
  3. With no such event the field is absent. The runner never falls back to the alias or to `modelUsage`. Old lines are not filled in.
  4. Each attempt takes the id from its own stream, a resumed one included; a session that ended before its result still records it. A start line never has one.
  5. `make judge-eval` reports `model_id` per case, from the clone's run log: the judged step's last attempt, the one that left the verdict. Its totals keep the alias alone.
- Consequences: cost, time and verdicts can be split by exact model from this change on. A change to the CLI's `init` event shows as lines without `model_id`, not as an error. A model switched inside a session (a fallback) is not recorded.
- Supersedes: nothing; it adds to D-040 and D-026.

## Verification

- Stage 1: `go test -count=1 ./internal/runner ./cmd/factory/sessiontest ./cmd/factory/statustest`.
- Stage 1, by hand and at no cost: compare the ids `startedOn` gives with the facts above for a few kept transcripts in `.git/factory/sessions/`. After the merge and a rebuilt binary, the next real session's line in `bin/factory log --raw` shows `model_id`.
- Stage 2: `go test -count=1 ./tools/judgeeval ./tools/process`. No real `make judge-eval` run: it spends money and is a person's to start.
- Both: `make test-fast` while working, `make check` before the ship.

## For the build session

- **Set `Session.ModelID` after `resultJSON` succeeds.** `sessionJSON` does `*s = raw.Session`, which wipes anything set before it.
- **A fake `claude` that prints an `init` line must give its result line `"type":"result"`.** The older fakes print one untyped object, which `resultJSON` accepts only when it is the whole output; with a line ahead of it the session reads as having printed no result. Gotcha for `docs/gotchas.md`, "Writing tests".
- **In `tools/judgeeval`'s fake, print the `init` line for judged and build sessions only.** The graders run with `--output-format json` and `grade` decodes their whole stdout as one object (`tools/judgeeval/grade.go`), so an extra line loses the grading cost with no error.
- **`init` is not always the first line**: hook events precede it when the operator has hooks. Put one ahead of it in the tests' stream. Gotcha for "Running sessions".
- The architecture tests do not check `runner.Entry`'s fields against the logical view (`tools/process/architecture_test.go`), so `make check` passes with the view stale: update it by hand.
- `internal/gitfixture/source_acceptance_test.go` reports a bare `"init"` string passed as an argument in a test as a git call. Keep it inside the stream's JSON text.
- Scenario files quote test names exactly, and `tools/process/scenarios_test.go` fails on a mismatch.
- The item's Notes name the wrong source for the evaluation's `model` (see Facts). The plan corrects it; the item needs no edit.

## Read first

- `docs/architecture/logical-view.md#the-run-log`
- `docs/architecture/scenarios/T-124.md`
- `docs/architecture/scenarios/T-056.md`
