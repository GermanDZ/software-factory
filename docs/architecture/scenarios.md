# Scenarios (+1 view)

The use cases that tie the [logical](logical-view.md), [process](process-view.md), [development](development-view.md) and [physical](physical-view.md) views together. Each gives its trigger, the path through the packages, the guarantees it keeps, and the tests that prove it. Planned scenarios come last, with the items that build them. The index of all views is [README.md](README.md).

Tests are listed as `` `file` `TestFunc` "t.Run name" ``; `tools/process/architecture_test.go` fails when a listed function or subtest does not exist in that file. A scenario with no test says so.

## The item's life

Every scenario is a stretch of this path. Each arrow is a step a session runs, a merge, or the owner; the engine derives the box an item is in from git and the forge, every time it is asked.

```mermaid
flowchart LR
    P[pending item<br/>on the base] --> R{derived}
    R -->|dependency open| BL[blocked]
    R -->|no criteria| UN[unready] -->|owner writes criteria| R
    R --> RD[ready]
    RD -->|sf-plan| PL[planned]
    RD -->|sf-plan, open questions| NO[needs-owner] -->|owner answers| PL
    RD -->|sf-build for bug, chore| BU
    PL -->|sf-build| BU[building] -->|sf-build| BT[built]
    BT -->|sf-ship| SH[shipped] -->|owner merges| DN[done]
    RD -.->|PR that only files| FI[filing] -.->|merge| RD
```

## Summary

| # | Scenario | Main packages | Decisions |
|---|---|---|---|
| 1 | The owner asks what is in flight and what is next | `state`, `items`, `cmd/factory` | D-001 |
| 2 | A session builds an item by hand from its brief | `brief`, `steps`, `state` | D-001, D-002 |
| 3 | `factory step`: a session falls short, is resumed, advances | `runner`, `state`, `brief` | D-003 |
| 4 | A build is committed but not pushed yet | `state` | D-001 |
| 5 | An item is filed through a pull request | `state` | D-001 |
| 6 | Ship, merge, done | `state`, `steps` (ship) | D-001, D-004 |
| 7 | A plan has questions only the owner can answer | `state`, `brief` | D-005 |
| 8 | An adapter tries to widen what sessions may do | `runner`, `adapter` | D-003 |
| 9 | A step's text changes | `steps`, `state` | D-002 |
| 10 | A new repository starts from a stakeholder brief | `runner`, `steps` (inception) | D-001 |
| 11 | `factory run` works through the roadmap | `runner`, `state` | D-003 |
| 12 | The owner reads cost and retries per item | `runner` (report), `cmd/factory` | D-003, D-013 |

## 1. The owner asks what is in flight and what is next

**Trigger.** `make roadmap`, `bin/factory status`, `bin/factory next`.

**Steps.**

1. `cmd/factory` loads the adapter from `origin/main` (else the checkout), fetches with `--fetch`.
2. `state.New` reads every item at the base in one `git cat-file --batch` (`items.LoadRef`), lists branches, and overlays each branch's own item.
3. `Engine.All` derives each item in the adapter's `order`; `NextReady` returns the first `ready` one. `status` without `--all` keeps only items with a branch or waiting on the owner.

**Guarantees.** Every state comes from refs and the forge; an edit in a working tree changes nothing. A branch named for `T-15` never claims `T-1`. Done, parked, blocked and unready are told apart before any branch is read. A bug is `ready` for `sf-build`, a feature for `sf-plan`.

**Tests.**

- `internal/state/state_test.go` `TestStates`
- `internal/state/state_test.go` `TestStates` "next is the first ready item in order"
- `internal/state/state_test.go` `TestStates` "an uncommitted edit in the checkout changes nothing"

**Not proved by a test.** The CLI's output and flags (T-002).

## 2. A session builds an item by hand from its brief

**Trigger.** `bin/factory brief T-7`, or `/sf-build T-7` in Claude Code.

**Steps.**

1. `brief.Build` derives the state, picks the step `nextStep` names (or `--step`), and renders its body with the adapter's commands, merge rule and forge.
2. It adds where the item stands (state, branch, pull request, missing criteria, notes), the judgment bullets, `read_first`, the commands, then the item and plan as the item's ref holds them, the items they cite, and the decisions they cite.
3. The session works in the item's worktree; when it commits and pushes, `factory state T-7` moves.

**Guarantees.** The brief is read from git, so two sessions get the same text. A command the adapter does not name is called out, not invented. A step named out of order is briefed with a warning; an item that waits on the owner or a merge gets no brief unless a step is named.

**Tests.**

- `internal/brief/brief_test.go` `TestBrief`
- `internal/brief/brief_test.go` `TestBrief` "a decision log in one file gives the decision's section"
- `internal/brief/brief_test.go` `TestBrief` "a named step out of order is briefed with a warning"
- `steps/steps_test.go` `TestRenderFillsTheRepositorysCommands`

## 3. `factory step`: a session falls short, is resumed, advances

**Trigger.** `bin/factory step BUG-1`.

**Steps.**

1. `runner.Step` builds the brief and makes the item's worktree (detached at the base: no branch claims it yet).
2. It runs `claude -p` with the step's model and effort, the adapter's permission mode and budget, and the plugin directory; it keeps the output and prompt under `.git/factory/sessions/`.
3. A fresh engine reads `claimed`, not `built`: the run log gets `retry`, and the session is resumed with `retryPrompt` naming the state, the branch and the missing criteria.
4. The second attempt names the criterion in a test; the engine reads `built`; the run log gets `advanced`.

**Guarantees.** The session's report is never believed; only the state counts. Every attempt is logged. Sessions run in the item's worktree, never the main checkout. The worktree path is only ever an item id.

**Tests.**

- `internal/runner/runner_test.go` `TestStepResumesUntilTheStateIsReached`
- `internal/runner/runner_test.go` `TestAWorktreeIsOnlyMadeForAnItemID`

## 4. A build is committed but not pushed yet

**Trigger.** A session commits its tests on `feat/T-3-x` locally; the remote branch is behind.

**Steps.** `branchFor` sees the local and remote branches of the same name; the local one holds every remote commit and more (`ahead`), so it is read. `missing` greps its test files.

**Guarantees.** A session's unpushed work moves the item on for the runner judging it on the same machine; a local branch behind its remote does not hide pushed work.

**Tests.**

- `internal/state/state_test.go` `TestStates` "a local branch ahead of its remote is read before it is pushed"

## 5. An item is filed through a pull request

**Trigger.** A session writes `docs/work-items/T-9.md` on its own branch and opens a pull request with nothing else.

**Steps.** The overlay reads the item from the branch; the branch has no work beyond `items_dir`; the open pull request makes it `filing`, next `merge`. Once merged, the pull request releases the branch and the item is `ready`.

**Guarantees.** Filing or planning is not work. A merged or closed pull request never keeps claiming an item.

**Tests.**

- `internal/state/state_test.go` `TestStates` "a PR that only files an item is filing; once merged the item is ready"

## 6. Ship, merge, done

**Trigger.** `sf-ship` on a `built` item.

**Steps.** The ship step merges the base, runs the reviewer and `/code-review`, runs the gate, sets `status: done`, pushes and opens the pull request with the evidence table. The engine reads `shipped` while the pull request is open, even though the branch says `done`. The owner merges (`merge: owner`); the base now says `done` and no open pull request carries the item, so it is `done`.

**Guarantees.** `done` is never claimed by bookkeeping alone: an open pull request keeps the item `shipped`. With `forge: none`, `done` waits for the base.

**Tests.**

- `internal/state/state_test.go` `TestStates` "an open PR with the work is shipped even when the branch says done"
- `internal/state/state_test.go` `TestStates` "a branch walks claimed, planned, building, built"

**Not proved by a test.** The ship step itself (a session's work); the `forge: none` path to `done`.

## 7. A plan has questions only the owner can answer

**Trigger.** `sf-plan` writes `plan.md` with an `## Owner questions` section that is not "None".

**Steps.** `openQuestions` reads the section; the item is `needs-owner`, next `owner`. `brief.Build` refuses a brief unless a step is named. The owner answers in the plan (moving them to "Answers taken"), and the item is `planned`.

**Guarantees.** The engine never answers for the owner; it only reads whether questions are open. Which questions truly need the owner is the questions judge's call (T-007, planned).

**Tests.**

- `internal/state/state_test.go` `TestStates` "a branch walks claimed, planned, building, built"
- `internal/brief/brief_test.go` `TestBrief` "an item waiting on the owner has no brief unless a step is named"

## 8. An adapter tries to widen what sessions may do

**Trigger.** A merged branch sets `session.permission_mode: bypassPermissions`, or `allowed_tools: ["Bash"]`.

**Steps.** `checkSession` runs before every `claude` call: a mode outside the supervised list is an error; a tool rule that is not `Bash(<cmd>:*)` for a command on `SafeCommands` or named by `--allow-cmd` is dropped and logged.

**Guarantees.** The repository can narrow what sessions do, never widen it; widening is the operator's flag.

**Tests.**

- `internal/runner/runner_test.go` `TestTheAdapterCannotWidenPermissions`

## 9. A step's text changes

**Trigger.** Someone edits `steps/build.md`.

**Steps.** `go test ./steps` fails until `go test ./steps -update` regenerates `skills/sf-build/SKILL.md`; the same test fails if the step names a state the engine does not derive. `make build` embeds the new text for `factory brief`.

**Guarantees.** One source for what a session is told; the hand-run skill and the rendered brief never drift.

**Tests.**

- `steps/steps_test.go` `TestSkillsInSync`
- `steps/steps_test.go` `TestStepsMatchTheGraph`

## 10. A new repository starts from a stakeholder brief

**Trigger.** `bin/factory --repo ../new inception brief.md`.

**Steps.** `runner.Inception` renders the `inception` step with the brief, runs one opus session at high effort in the main checkout, then fetches and checks that `origin/main` holds an adapter and at least one readable item.

**Guarantees.** Inception is judged like a step: by what the repository holds afterwards, not by the session's report.

**Not proved by a test.** Inception has no test yet; `origin/main` is hardcoded in it (BUG-001).

## 11. `factory run` works through the roadmap

**Trigger.** `bin/factory run --max 10 --budget 20`.

**Steps.** Each round builds a fresh engine and picks the first in-flight item whose next step is a skill, else the first `ready` item, and runs scenario 3 on it. A stuck item is skipped for the rest of the run; merges and owner waits are never picked.

**Guarantees.** Bounded by `--max`, `--budget`, `retries` and each session's budget; nothing to recover after a kill.

**Not proved by a test.** `pick`'s order and the budget stop (T-006 will need them).

## 12. The owner reads cost and retries per item

**Trigger.** `bin/factory log`; `bin/factory log --json` (or `bin/factory --json log`) for a script; `bin/factory log --raw` for the lines themselves.

**Steps.**

1. `cmd/factory` dispatches `log` before loading the adapter or building an engine; `runner.Runner.LogPath` finds `<git common dir>/factory/runs.jsonl`, the file every worktree of the clone shares.
2. `runner.ReadLog` reads one `Entry` per line; a line that is not an entry (a partial line a kill left) is counted and named on stderr, not an error.
3. `runner.Report` folds the entries by `item`: steps run, first-attempt successes, retries, cost, session seconds, and cycle time to the end of the last `ship` that advanced. Rows are ordered by first session, then id; `runner.Totals` gives the totals line with `first/steps`.
4. With `--json` the rows are printed as an indented JSON array, `[]` for none and no totals object; with `--raw` the file is copied to stdout as it is. `--raw` with `--json` is a usage error.
5. A missing log is an empty log: the header and a zero totals line, `[]`, or nothing for `--raw`, all exit 0. The report never creates the file or its directory.

**Guarantees.** Read-only: the log is never written or rewritten, and nothing reads it as state. The same lines in any order give the same rows, so lines interleaved by parallel workers report the same (T-006). The report counts what the log holds; an attempt the runner did not log is missing (BUG-003).

**Tests.**

- `cmd/factory/log_test.go` `TestLogReportsPerItem` "T-004 AC-1: factory log prints one row per item with steps, retries, cost, seconds and cycle time"
- `cmd/factory/log_test.go` `TestLogRaw` "T-004 AC-2: factory log --raw prints the run log unchanged"
- `cmd/factory/log_test.go` `TestLogJSON` "T-004 AC-3: factory log --json prints the same rows, and no run log prints an empty table or list"
- `cmd/factory/log_test.go` `TestLogJSON` "--raw with --json is a usage error"
- `internal/runner/runner_test.go` `TestStepResumesUntilTheStateIsReached` "the report folds the log the step wrote"
- `internal/runner/report_test.go` `TestReport` "rows are ordered by first session, ties by id, whatever the line order"

## Planned scenarios (not built yet)

| Scenario | Changes | Items | Decisions |
|---|---|---|---|
| A spec judge sends an item with weak criteria back before a plan is spent on it | A verdict file read by `Engine.Of`; a new route from `ready` | T-008 | D-005 |
| A questions judge answers what it can and parks only what the owner must decide | Between `sf-plan` and `needs-owner` | T-007 | D-005 |
| A tests judge passes or fails a built item at its sha before ship | Between `built` and `sf-ship`; stale verdicts owed again | T-009 | D-005 |
| A repository runs the ship step's known parts as tools, and the session only reviews and fixes | `runner.Step` runs `before`/`after` tools; steps call `{{tool}}` | T-011 to T-014 | D-007 |
| A repository pays less by running plan on a cheaper model | Adapter override of `model` and `effort` per step | T-010 | D-006 |
| `factory run` steps independent items in parallel within one budget | `runner.Run`, `pick` | T-006 | |
| kaze-webapp and studiolo run their process through the factory | Their adapters; the installed binary | T-005, M2 | |
