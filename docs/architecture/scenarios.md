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
| 12 | An installed `factory` finds the installed plugin | `cmd/factory` | D-014 |
| 13 | The owner cuts a release | `cmd/factory`, the `Makefile`, the release workflow | D-015 |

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

## 12. An installed `factory` finds the installed plugin

**Trigger.** `factory --repo . step T-7` with a binary from `go install` or a release, outside any factory checkout, after `/plugin install software-factory@software-factory`.

**Steps.**

1. `cmd/factory` parses the command, then `withPlugin` calls `pluginDir`: `FACTORY_PLUGIN_DIR` if set (it must hold `.claude-plugin/plugin.json`), else the checkout above the binary's `bin/`, else the plugins root (`CLAUDE_CODE_PLUGIN_CACHE_DIR`, `$CLAUDE_CONFIG_DIR/plugins`, `~/.claude/plugins`) and its `installed_plugins.json`: the first `installPath` of `software-factory@software-factory`, then of another marketplace, user scope first, that holds `plugin.json`.
2. Found: `factory: plugin <dir>` on stderr, and scenario 3 runs with `--plugin-dir <dir>` on every `claude` call.
3. Not found: the command exits 1 with a message naming `FACTORY_PLUGIN_DIR`, the install commands and the places looked in; no worktree, no session.

**Guarantees.** No session starts without the plugin. The variable wins, then the checkout, then the install. A stale or unreadable install record is "not found", never a crash. The read-only commands never look, so they work with no plugin anywhere.

**Tests.**

- `cmd/factory/plugin_test.go` `TestPluginDir` "T-005 AC-2: an installed binary passes the installed plugin, or fails before any session naming FACTORY_PLUGIN_DIR"
- `cmd/factory/plugin_test.go` `TestPluginDir` "CLAUDE_CODE_PLUGIN_CACHE_DIR wins over HOME"
- `cmd/factory/plugin_test.go` `TestPluginDir` "FACTORY_PLUGIN_DIR wins over an installed plugin"
- `cmd/factory/plugin_test.go` `TestPluginDir` "a binary in a checkout's bin passes the checkout over an installed plugin"
- `cmd/factory/plugin_test.go` `TestPluginDir` "inception with no plugin fails before any session"
- `cmd/factory/plugin_test.go` `TestPluginDir` "the read-only commands never look for the plugin"

**Not proved by a test.** A real `/plugin install` writing the record (the test writes the format seen on the owner's machine).

## 13. The owner cuts a release

**Trigger.** The owner bumps `"version"` in `.claude-plugin/plugin.json` to `0.2.0`, merges, and pushes the tag `v0.2.0`.

**Steps.**

1. `.github/workflows/release.yml` starts on the tag and compares it with `v` plus `plugin.json`'s `version`; a tag that differs fails the job before anything is built.
2. `make check`, then `make dist VERSION=v0.2.0`: one `CGO_ENABLED=0 -trimpath` build per platform, `dist/factory_darwin_arm64` and `dist/factory_linux_amd64`, each with `-X main.version=v0.2.0`.
3. `gh release create v0.2.0 dist/* --generate-notes` attaches both binaries; `releases/latest/download/factory_<os>_<arch>` now serves them.
4. An adopter downloads the binary (README, Install), runs `factory version` (`v0.2.0`), and, with the plugin updated to `0.2.0`, runs scenario 12.

**Guarantees.** A release's binary and plugin carry the same version. No session pushes a tag, so nothing is published without the owner.

**Tests.**

- `cmd/factory/dist_test.go` `TestDist` "T-005 AC-3: make dist builds darwin/arm64 and linux/amd64 into dist with the version embedded"
- `cmd/factory/dist_test.go` `TestDist` "the version defaults to git describe"

**Not proved by a test.** The workflow itself, which review reads and the owner's first tag runs (T-005's scope).

## Planned scenarios (not built yet)

| Scenario | Changes | Items | Decisions |
|---|---|---|---|
| A spec judge sends an item with weak criteria back before a plan is spent on it | A verdict file read by `Engine.Of`; a new route from `ready` | T-008 | D-005 |
| A questions judge answers what it can and parks only what the owner must decide | Between `sf-plan` and `needs-owner` | T-007 | D-005 |
| A tests judge passes or fails a built item at its sha before ship | Between `built` and `sf-ship`; stale verdicts owed again | T-009 | D-005 |
| A repository runs the ship step's known parts as tools, and the session only reviews and fixes | `runner.Step` runs `before`/`after` tools; steps call `{{tool}}` | T-011 to T-014 | D-007 |
| A repository pays less by running plan on a cheaper model | Adapter override of `model` and `effort` per step | T-010 | D-006 |
| `factory run` steps independent items in parallel within one budget | `runner.Run`, `pick` | T-006 | |
| kaze-webapp and studiolo run their process through the factory | Their adapters, with the binary and plugin installed (scenario 12) | M2 | D-014 |
