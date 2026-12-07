# T-096 plan: factory state shows the owner what a needs-owner item and a proposed decision wait for

## Owner questions

None.

## Answers taken

- The item's three draft decisions (its Notes) are taken as written, as the agent's choice under D-005; the build writes them as one proposed decision (below).
- Where the text is filled: by a new `Engine.Explain(*State)` that only `factory state` calls, not inside `Engine.Of`, so `factory status` (text and `--json`), the dashboard and `factory brief`, which all read `Of`/`All`, stay exactly as they are (the item's scope). (agent's choice, in the decision below)
- AC-2's "owner decides first" line names the base status edit; F-4 (a command to overrule) is its own item, so no command is named. (the item's Notes)
- Fixtures that commit set their own identity (D-172 §2): the new fixtures pass `GIT_AUTHOR_*`/`GIT_COMMITTER_*` as `askRepo` does.

## Facts

The item's line numbers were checked against the code at `dfdbc8e4`; they hold.

- `factory state` prints one row through `p.print(*asJSON, e.Adapter.Base, []state.State{s}, nil)`: `cmd/factory/internal/cli/cli.go:469-477`. `p.print` (`cli.go:1003-1068`) prints the table `ID STATE NEXT BRANCH DETAIL`, never the title, and in `--json` encodes the one `state.State` as an object (`cli.go:1018-1020`). So D-1's title is printed by nothing today in text.
- `state.State` (`internal/state/state.go:103-159`) has every field `omitempty` but `id`, `title`, `state`; `Ask` (T-091) is embedded and flattened (`state.go:154-158`, `internal/state/ask.go:13-18`): the precedent for informational fields nothing routes on.
- An item reaches `needs-owner` from plan questions only in `Engine.planned` (`state.go:1097-1130`): with no questions judge (`state.go:1102-1104`) or a current `owner` questions verdict (`state.go:1117-1120`), both through `Engine.owner` (`state.go:2373-2401`), which returns `NeedsOwner` unless a current owner verdict is `person` (`NeedsPerson`, `state.go:2387-2393`). `planned` is called at `state.go:1030` (no branch: base, base) and `state.go:1080` (branch: `ref`, `planRef`, where `planRef` falls back to the base when the branch holds no plan, `state.go:1040-1043`).
- `openQuestions(ref, id)` (`state.go:2193-2208`) reads plan.md at `ref`, else at the base, and matches `questionsRe` (`state.go:2189`: `(?ims)^##+\s*owner questions\s*$(.*?)(^##\s|\z)`); the captured group is the section's text as the plan words it. The questions judge leaves only the kept questions in that section (`steps/judge-questions.md:47-59`), so that text is "the kept questions".
- Other `needs-owner` routes (spec `owner`, `state.go:1624-1629`; fix-loop rounds, `internal/state/rounds.go:207-227`; build stops, `stopRoute`) never call `planned`; they are out of scope.
- `state.branchDecided` runs after `planned` in `Of` (`state.go:1083`) and may change the state; the explanation must check the final `s.State`.
- Decisions: `Decision{ID, Title, Status, Path}` (`internal/state/decisions.go:33-35`); `loadDecisions` reads each base file's body and keeps only the status and title (`decisions.go:48-87`). `Engine.Of` returns `decisionOf(d)` first for a decision id (`state.go:923-925`). `decisionOf` sets next `""` and the note "the adapter runs no owner judge" when the state is `Proposed` and the adapter does not run `owner` (`decisions.go:129-135`); otherwise `nextStep[Proposed]` is `sf-judge-owner`.
- `decided` is "the base's status is not `proposed`, or the base holds a current accept or supersede" (`docs/architecture/logical-view.md:234`); `proposed` is `logical-view.md:231`.
- Every decision here writes `**Decision**:` and ends it at the next `**<Label>**:` line (`docs/decisions/D-172.md`: Decision, then `**Consequences**:`). `section(body, name)` (`internal/state/ask.go:68-`) reads a `## <name>` section, trimming each line, case-sensitive; reusable for the `## Decision` form.
- `Engine.Show(ref, path)` reads a blob at a ref (used by `openQuestions`, `state.go:2195`).
- The command tests for `state` live in `cmd/factory/statustest` (one of the six slow packages, D-105): `cli_test.go:161-180` (`state --json` keys), `ask_test.go` (`askRepo`, a bare-origin fixture with a proposed decision and the owner judge; the model for the new fixture), `decisions_test.go:20-78` (`judgedRepo`).
- `docs/architecture/development-view.md:126` is the row `factory state <ID>` → `state.Engine.Of`; the logical view's decision table is `logical-view.md:228-236`, its "For the next milestones" `logical-view.md:248-268`.

## Stages

The invariants kept (logical view, "Invariants a change must not break"): no new state, nothing routes on the new fields, verdicts stay files; the read-only commands stay free of side effects (development view). Extension point: a CLI command's case in `cmd/factory/internal/cli` printing on `p.stdout` (development view, "Extension points"), with informational `omitempty` fields on `state.State` as T-091's `Ask` did.

### Stage 1: a needs-owner item's questions (AC-1)

- `internal/state/state.go`: split `openQuestions` into `questionsSection(ref, id) (string, bool)` (the raw captured text, at `ref` else the base, as now) and `openQuestions` on top of it, unchanged in behaviour. In `planned`, where `e.owner(...)` returns `NeedsOwner` (both calls), record the plan ref in an unexported `State.questionsAt` (not serialized).
- New `internal/state/explain.go`: `func (e *Engine) Explain(s *State)`: when `s.State == NeedsOwner && s.questionsAt != ""`, sets `s.OwnerQuestions` (new field `json:"owner_questions,omitempty"`) to the trimmed section text. Reads nothing for any other row.
- `cmd/factory/internal/cli/cli.go` `case "state"`: call `e.Explain(&s)` before `p.print`; in text, after the row, print `owner questions:` and the text indented two spaces per line. `--json` carries the field through the existing encoder.
- Test: `cmd/factory/statustest/explain_test.go` `TestStateExplains` "T-096 AC-1: …": a bare-origin fixture (identity in env, D-172) with item T-5 on a pushed branch, plan.md whose `## Owner questions` holds two questions each with a recommendation, and a current `questions` verdict `owner` (adapter `judges: [questions, owner]`, `forge: none`); runs the built binary `state T-5` and checks both questions and both recommendations verbatim after the row, and `status` prints T-5 as exactly one line (no `owner questions:`). Unit: `internal/state/explain_test.go` for `questionsSection` and for no text on a `questioned` row.
- Leaves alone: `p.print`, `status`, the dashboard, `brief`.

### Stage 2: a proposed decision's subject and who decides it (AC-2, AC-3, AC-4)

- `internal/state/decisions.go`: `Decision` gains `Text` (filled in `loadDecisions` from the body it already reads: the `**Decision**:` paragraph up to the next `^\*\*[^*\n]+\*\*:` line, else the `## Decision` section via `section`). Nothing in `decisionOf` changes.
- `internal/state/explain.go`: for a `Proposed` row of a decision, set `State.Decision` (`json:"decision,omitempty"`, the text, or "<path> has no decision part" when empty) and `State.DecidedBy` (`json:"decided_by,omitempty"`): with `owner` run, "the owner judge (sf-judge-owner) decides it in the owner's place, unless the owner decides it first: set D-1's **status** to something other than proposed on <base short>, and it reads decided"; without, "the owner: no owner judge runs; set its **status** to something other than proposed on <base short>". Only `proposed` rows; `judged`, `needs-person` and `decided` unchanged.
- `cli.go` `case "state"`: in text, for a decision, print the title line (`D-1 — <title>`), `decision:` with the text indented, and `decided by:` with the line.
- Tests, same file `explain_test.go`: "T-096 AC-2: …" (fixture: decision D-1 proposed, `judges: [owner]`, `decisions: docs/decisions`; checks the title, the decision text, the owner-judge line naming `sf-judge-owner` and the status edit on the base); "T-096 AC-3: …" (same decision, `judges: [questions]`: title, text, waits on the owner, no `owner judge` substring); "T-096 AC-4: …" (`--json state T-5` and `--json state D-1` each decode to one object with `owner_questions`, resp. `decision` and `decided_by`, equal to the text; and `--json status --all` rows carry none of the three keys). Unit: the decision text parser on D-172's shape, a `## Decision` heading, and neither.

## Decisions to record

**D-NNN (`make next-id P=D` at build) — `factory state` prints what a needs-owner item's plan questions and a proposed decision wait on; `status` does not**

**status**: proposed. **Origin**: T-096's item Notes and plan; the agent's choice under D-005.

**Context**: the 2026-12-06 study (F-3) had owners find T-5 `needs-owner` and D-1 `proposed` with no way to read the question, what D-1 proposes, or who decides it.

**Decision**:

1. `factory state <ID>` (only it) calls `Engine.Explain`, which adds informational `omitempty` fields to the row: `owner_questions` for an item `needs-owner` through the plan's questions (`Engine.planned`), the `## Owner questions` section verbatim at the ref `openQuestions` reads; `decision` and `decided_by` for a decision `proposed`. Nothing routes on them (D-001). In text they print after the row under `owner questions:`, `decision:` and `decided by:`, with a decision's title line. `status`, the dashboard and `brief` stay one row each and their JSON is unchanged. (agent's choice)
2. A decision's text is the paragraph after `**Decision**:` up to the next `**<Label>**:` line; else a `## Decision` heading's section; else "`<path>` has no decision part". (agent's choice)
3. The questions are shown only for `needs-owner` reached through the questions judge's `owner` verdict or no questions judge; a `questioned` item is the judge's. Other `needs-owner` routes (spec `owner`, round limits, build stops) already print their findings as notes. (agent's choice)
4. `decided_by` names `sf-judge-owner` and the base status edit when the adapter runs the owner judge, the owner alone when it does not; no command to overrule is named (F-4 is its own item). (agent's choice)

**Consequences**: the owner reads a wait's subject without opening a file. A new needs-owner route that wants its subject shown adds it to `Explain`. A `**Decision**:` paragraph containing a line that starts `**X**:` is cut there.

## Verification

- `go test ./internal/state -run 'Explain|Questions|Decision' -count=1`
- `go test ./cmd/factory/statustest -run 'TestStateExplains|TestReadOnlyCommands|TestPersonAsk|TestDecisions' -count=1`
- `make test-fast`, then `make check` before pushing.
- By hand: `make build && bin/factory state T-096` on this repository (planned, nothing extra) and `bin/factory state <a proposed D-NNN on origin/main>` if one exists, checking the title, text and the owner-judge line; `bin/factory status` unchanged.

## For the build session

- Update in the same commit: `docs/architecture/development-view.md:126` (`factory state <ID>` → `state.Engine.Of`, `state.Engine.Explain`), the logical view's States/Decisions text (`factory state` adds `owner_questions`, `decision`, `decided_by`; next to `Ask`'s description), the package map row for `internal/state` if it lists files' exports, and a new scenario `docs/architecture/scenarios/T-096.md` (the owner reads what a wait is for), quoting the AC tests by name for `TestScenarios`.
- The unexported `questionsAt` on `State`: a test that builds a `State` literal and compares with `==` or `reflect.DeepEqual` against `Of`'s result would now differ for needs-owner rows; none was found in `internal/state` tests (`verdictfields_test.go:87` normalizes), but run the whole `internal/state` package.
- `cmd/factory/statustest/concurrent_test.go:49` runs `state T-9` in process and compares with the binary: the in-process path must go through the same `case "state"`, so both print the block.
- `section` trims every line; using it for `## Decision` loses a nested list's indentation. Use `questionsRe`'s raw capture for plan questions (AC-1 says "as plan.md words them").
- Fixtures commit with `GIT_AUTHOR_*`/`GIT_COMMITTER_*` in env (D-172); `make test-fast` fails otherwise.
- A gotcha worth writing at build: `factory state` shows more than its `status` row only for `needs-owner` (plan questions) and `proposed` decisions; `status --json` does not carry those fields.

## Read first

- `docs/architecture/logical-view.md#decisions`
- `docs/architecture/logical-view.md#for-the-next-milestones`
- `docs/architecture/development-view.md#commands-and-the-code-behind-them`
- `docs/architecture/development-view.md#extension-points`
- `docs/architecture/scenarios.md#adding-or-changing-a-scenario`
- `docs/architecture/scenarios/T-091.md`
- `docs/gotchas.md#planning`
- `docs/decisions/D-172.md`
