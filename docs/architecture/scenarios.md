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
    RD -->|sf-judge-spec, fail| UN
    UN -->|sf-revise-item| RD
    RD -->|sf-judge-spec, owner| NO
    RD -->|sf-judge-spec, pass; then sf-plan| PL[planned]
    RD -->|sf-plan, open questions| QU[questioned]
    QU -->|sf-judge-questions, none kept| PL
    QU -->|sf-judge-questions, kept| NO[needs-owner] -->|owner answers| PL
    RD -->|sf-judge-spec, pass; then sf-build for bug, chore| BU
    PL -->|sf-build| BU[building] -->|sf-build| BT[built]
    BT -->|sf-judge-tests, pass| VE[verified]
    BT -->|sf-judge-tests, fail| RF[refuted] -->|sf-build| BT
    VE -->|sf-ship| SH[shipped] -->|owner merges| DN[done]
    SH -->|a review thread unanswered| CO[commented] -->|sf-build, a fix| BT
    CO -->|sf-build, answers only| SH
    SH -->|the base moved, the branch conflicts| CF[conflicted] -->|sf-ship, resolved in items_dir or no judge| SH
    CF -.->|sf-ship, a resolution in code| BT
    BT -.->|sf-ship, no tests judge| SH
    VE -.->|sf-ship, a fix or a conflict resolution the judge has not seen| BT
    RD -.->|PR that only files| FI[filing] -.->|merge| RD
```

## Summary

| # | Scenario | Main packages | Decisions |
|---|---|---|---|
| 1 | The owner asks what is in flight and what is next | `state`, `items`, `cmd/factory` | D-001 |
| 2 | A session builds an item by hand from its brief | `brief`, `steps`, `state` | D-001, D-002, D-026 |
| 3 | `factory step`: a session falls short, is resumed, advances | `runner`, `state`, `brief` | D-003 |
| 4 | A build is committed but not pushed yet | `state` | D-001 |
| 5 | An item is filed through a pull request | `state`, `tools` (claim) | D-001, D-020 |
| 6 | Ship, merge, done | `state`, `steps` (ship) | D-001, D-004 |
| 7 | A plan leaves owner questions; the questions judge decides which reach the owner | `state`, `adapter`, `brief`, `steps` (judge-questions) | D-005, D-011 |
| 8 | An adapter tries to widen what sessions may do | `runner`, `adapter` | D-003 |
| 9 | A step's text changes | `steps`, `state` | D-002 |
| 10 | A new repository starts from a stakeholder brief | `runner`, `steps` (inception) | D-001 |
| 11 | `factory run` works through the roadmap | `runner`, `state` | D-003 |
| 12 | A step calls a tool, and a repository or the operator swaps it | `tools`, `brief`, `cmd/factory` | D-007, D-012, D-018 |
| 13 | The owner reads cost, tokens and retries per item | `runner` (report), `cmd/factory` | D-003, D-013, D-026 |
| 14 | An installed `factory` finds the installed plugin | `cmd/factory` | D-014 |
| 15 | The owner cuts a release | `cmd/factory`, the `Makefile`, the release workflow | D-015 |
| 16 | A built item is judged before ship | `state`, `adapter`, `brief`, `steps` (judge-tests, build) | D-005, D-017 |
| 18 | The owner sees what happened to each pull request after it opened | `outcome`, `cmd/factory` | D-019, D-025 |
| 19 | The owner runs the pinned benchmark | `tools/bench`, `runner` (log and report), `adapter`, the `Makefile` | D-019, D-030, D-031, D-032 |
| 20 | A session files a work item through the factory | `runner`, `brief`, `steps` (item), `cmd/factory` | D-005, D-035 |
| 21 | An item's criteria are judged before a plan is spent on it | `state`, `adapter`, `runner`, `brief`, `steps` (judge-spec, revise-item) | D-005, D-036, D-037, D-038 |
| 22 | A repository runs a step on another model, and a judge is never below its work | `adapter`, `brief`, `steps`, `runner`, `cmd/factory` | D-006, D-040 |
| 23 | A review thread on an open pull request sends the item back to the build | `state`, `cmd/factory`, `brief`, `runner`, `steps` (build, ship) | D-042, D-043 |
| 24 | A branch that no longer merges into the base sends its item back to ship | `state`, `runner`, `steps` (ship), `cmd/factory` | D-024, D-041, D-044 |
| 25 | The runner runs a step's before and after tools around its session | `runner`, `steps`, `tools`, `cmd/factory` | D-007, D-012, D-047 |

## 1. The owner asks what is in flight and what is next

**Trigger.** `make roadmap`, `bin/factory status`, `bin/factory next`.

**Steps.**

1. `cmd/factory` loads the adapter from origin's default branch (`adapter.FromBase`: `refs/remotes/origin/HEAD`, else `origin/main`, then once from the `base` that copy names), else the checkout; `--config` wins over both. The checkout never chooses the ref (D-010). It fetches with `--fetch`.
2. `state.New` refuses a base git would read as an option or that names no commit (`adapter.CheckRef`).
3. `state.New` reads every item at the base in one `git cat-file --batch` (`items.LoadRef`), lists branches, and overlays each branch's own item. A file that does not parse, at the base or on the item's own branch, goes into `Engine.Broken` with its error instead of failing the command.
4. `Engine.All` derives each item in the adapter's `order`, broken items last; `NextReady` returns the first `ready` one. `status` without `--all` keeps only items with a branch or whose next step is the owner's.

**Guarantees.** Every state comes from refs and the forge; an edit in a working tree changes nothing, the adapter's `base` included. A branch named for `T-15` never claims `T-1`. Done, parked, blocked and unready are told apart before any branch is read. A bug is `ready` for `sf-build`, a feature for `sf-plan`. An item whose file does not parse is `unready`, next owner, with a note naming the file and the error; every other item is derived as if it were not there (BUG-002).

**Tests.**

- `internal/state/state_test.go` `TestStates`
- `internal/state/state_test.go` `TestStates` "next is the first ready item in order"
- `internal/state/state_test.go` `TestStates` "an uncommitted edit in the checkout changes nothing"
- `internal/items/items_test.go` `TestLoadRef` "T-001 AC-4: LoadRef reads an item as the ref holds it while the working tree holds another version"
- `internal/items/items_test.go` `TestSort` "T-001 AC-3: milestone, then priority, then id by number with prefixes kept apart"
- `internal/adapter/adapter_test.go` `TestParse` "T-001 AC-1: an adapter that names only commands gets every default"
- `cmd/factory/main_test.go` `TestTheAdapterIsReadFromItsBase`
- `cmd/factory/main_test.go` `TestBrokenItem` "BUG-002 AC-1: factory status lists every other item and the unparsable one as unready with its parse error"
- `cmd/factory/main_test.go` `TestBrokenItem` "BUG-002 AC-2: factory next skips an item that does not parse and returns the next ready one"
- `cmd/factory/main_test.go` `TestBrokenItem` "an item a branch breaks is unready on that branch; the others are untouched"
- `cmd/factory/cli_test.go` `TestReadOnlyCommands` "T-002 AC-1: factory status --offline on a fixture with one claimed and one ready item prints one row, for the claimed item, with its state and next step; --all adds the ready one."
- `cmd/factory/cli_test.go` `TestReadOnlyCommands` "T-002 AC-2: factory next --offline prints the ready item's bare id and nothing else on stdout."
- `cmd/factory/cli_test.go` `TestReadOnlyCommands` "factory next with no ready item exits non-zero and prints nothing on stdout"
- `cmd/factory/cli_test.go` `TestReadOnlyCommands` "T-002 AC-4: factory state --offline --json prints an object whose id, state, next and branch fields match the fixture."
- `cmd/factory/cli_test.go` `TestReadOnlyCommands` "factory state on an unknown id or with no id exits non-zero with the reason on stderr"

**Not proved by a test.** `--fetch` (it needs a remote that moves).

## 2. A session builds an item by hand from its brief

**Trigger.** `bin/factory brief T-7`, or `/sf-build T-7` in Claude Code.

**Steps.**

1. `brief.Build` derives the state, picks the step `nextStep` names (or `--step`), and renders its body with `brief.Ctx`: the adapter's commands, merge rule and forge, and each `{{tool "name" args…}}` as `factory <name> <args>` (or `factory <name> <ID>`), or as the adapter's override, expanded, when the call has no arguments and the line reads no `$FACTORY_*` or `$1` (`tools.Render`; otherwise the override's line is shown beside factory's command). The plan and build steps claim the item with `factory claim <ID>`; they no longer spell out the branch, status, commit and push.
2. It adds, after the line naming the state the step must reach, that the end of the turn ends the session and checks run in the foreground (`brief.TurnEnds`, D-034; `TestTurnEndsTheSession`), then where the item stands (state, branch, pull request, missing criteria, notes), the judgment bullets, the adapter's `read_first` for this step (a list is every step's; a map gives `all`'s entries then the step's), then the item's `reads` and, after the plan step, the plan's `## Read first` bullets (`TestReadsByItem`, `TestReadsByPlan`; this repository's sets by step are held under half the old bytes by `TestReadFirstSets`), with each `path#heading` entry's section copied in below the list, or shown as missing, the commands, then the item and plan as the item's ref holds them, the items they cite, and the decisions they cite. Each block is measured as it is written (`brief.Part`), and each `read_first` entry is sized at the item's ref, a section by its length (`TestReadFirstByStep`, `TestReadFirstSections`, D-027); `factory brief --json` prints `bytes`, `parts` and `read_first` beside the text, which is the same byte for byte (D-026 §5).
3. The session works in the item's worktree. Once every stage it builds is green, and before its done checks, the build step has it run `/code-review` on the branch's diff against the base, fix what it finds test-first, and write what it leaves under `## Not checked` in `<items_dir>/<ID>/ship-notes.md`, which `factory pr` carries into the pull request, so the tests judge sees reviewed code (T-028, D-039). When it commits and pushes, `factory state T-7` moves.

**Guarantees.** The brief is read from git, so two sessions get the same text. A command the adapter does not name is called out, not invented. A tool the adapter overrides shows the override's own command when that line runs on its own, so a session's permission check sees what runs; one that needs what only `factory` sets shows `factory <name> …` with the line beside it; the skill always shows `factory <name> $0` or `factory <name> <args>`. A step named out of order is briefed with a warning; an item that waits on the owner or a merge gets no brief unless a step is named.

**Tests.**

- `internal/brief/brief_test.go` `TestBrief`
- `internal/brief/brief_test.go` `TestBrief` "a decision log in one file gives the decision's section"
- `internal/brief/brief_test.go` `TestBrief` "a named step out of order is briefed with a warning"
- `internal/brief/brief_test.go` `TestBrief` "T-011 AC-1: a step calling a tool renders factory <name> <ID> in the brief and factory <name> $0 in the skill"
- `internal/brief/brief_test.go` `TestBrief` "an adapter's tool override renders as its own command, expanded"
- `internal/brief/brief_test.go` `TestBrief` "T-012 AC-4: the plan and build briefs call claim through the tool and no longer spell out the branch, status, commit and push"
- `internal/tools/tools_test.go` `TestExpand`
- `internal/tools/tools_test.go` `TestRender`
- `steps/steps_test.go` `TestRenderFillsTheRepositorysCommands`
- `cmd/factory/brief_test.go` `TestBriefSizes` "T-020 AC-2: factory brief <ID> --json reports the size in bytes of each part of the brief (the step, the item, the plan, each cited decision, the list of files to read first) and of each file that list names"
- `cmd/factory/turn_test.go` `TestBuildAsksForEveryStage` "BUG-010 AC-1: the build brief for a planned or building item asks for every stage the plan has left, so a session that does what it says reaches built in one attempt, not one per stage"
- `cmd/factory/turn_test.go` `TestTurnEndsTheSession` "BUG-010 AC-2: every step's brief says that the end of the session's turn ends the session, and that a check runs in the foreground with a timeout long enough for it, never in the background or under a watch the turn ends waiting on"
- `cmd/factory/review_test.go` `TestTheBuildReviewsItsBranch` "T-028 AC-1: The build brief, after the stage's criteria pass and before the session ends, runs /code-review on the branch's diff against the base, fixes what it finds and records what it leaves, so the tests judge sees reviewed code."
- `cmd/factory/cli_test.go` `TestReadOnlyCommands` "T-002 AC-3: factory brief --offline on a done item exits non-zero and says on stderr that no step is owed."

## 3. `factory step`: a session falls short, is resumed, advances

**Trigger.** `bin/factory step BUG-1`.

**Steps.**

1. `runner.Step` builds the brief and makes the item's worktree (detached at the base: no branch claims it yet).
2. It runs `claude -p` with the step's model and effort, the adapter's permission mode and budget, and the plugin directory; it keeps the output and prompt under `.git/factory/sessions/`.
3. A fresh engine reads `claimed`, not `built`: the run log gets `retry`, and the session is resumed with `retryPrompt` naming the state, the branch and the missing criteria.
4. The second attempt names the criterion in a test; the engine reads `built`; the run log gets `advanced`.

**Guarantees.** The session's report is never believed; only the state counts. Every attempt is logged, one the fresh engine could not judge included (`stuck`, with the error; the step then fails). A session that ends in error is logged with the result's text and stderr's last line, not a bare exit status; one the API refused (`api_error_status`) is not resumed (D-049), and its entry carries `api_error` (D-051). Sessions run in the item's worktree, never the main checkout. The worktree path is only ever an item id.

**Tests.**

- `internal/runner/runner_test.go` `TestStepResumesUntilTheStateIsReached`
- `internal/runner/runner_test.go` `TestStepLogsAnAttemptTheEngineCannotJudge`
- `internal/runner/runner_test.go` `TestRunReportsAStepTheEngineCannotJudge`
- `internal/runner/runner_test.go` `TestAWorktreeIsOnlyMadeForAnItemID`
- `internal/runner/apierror_test.go` `TestASessionTheAPIRefused` "BUG-012 AC-1: a session that exits non-zero with is_error and an api_error_status logs and prints the result's text and the status, not only exit status 1"
- `internal/runner/apierror_test.go` `TestASessionTheAPIRefused` "BUG-012 AC-2: a session that exits non-zero, prints a JSON result and writes to stderr logs stderr's last line as well"
- `internal/runner/apierror_test.go` `TestASessionTheAPIRefused` "BUG-012 AC-5: a session that exits non-zero with no api_error_status is still resumed up to retries times"
- `cmd/factory/apierror_test.go` `TestAStepTheAPIRefused` "BUG-012 AC-3: factory step on a session that exits non-zero with an api_error_status runs one attempt, logs it stuck naming the API error, and exits non-zero saying the API refused the session"

## 4. A build is committed but not pushed yet

**Trigger.** A session commits its tests on `feat/T-3-x` locally; the remote branch is behind.

**Steps.** `branchFor` sees the local and remote branches of the same name; the local one holds every remote commit and more (`ahead`), so it is read. `missing` greps its test files.

**Guarantees.** A session's unpushed work moves the item on for the runner judging it on the same machine; a local branch behind its remote does not hide pushed work.

**Tests.**

- `internal/state/state_test.go` `TestStates` "a local branch ahead of its remote is read before it is pushed"

## 5. An item is filed through a pull request

**Trigger.** A session writes `docs/work-items/T-9.md` on its own branch and opens a pull request with nothing else.

**Steps.** The overlay reads the item from the branch; the branch has no work beyond `items_dir`; the open pull request makes it `filing`, next `merge`. Once merged, the pull request releases the branch and the item is `ready`; offline, git says the same, since the base holds the branch's head and has moved past it. When a build branch for the item exists, a merged filing branch that sorts before it is skipped and the build branch is read (BUG-006).

**Guarantees.** Filing or planning is not work, nor is a decision filed beside the item, nor a merge of the base into a plan branch once the base moves on (D-028). A merged or closed pull request never keeps claiming an item, and neither does a branch the base already holds, online or offline. The `sf-plan` brief keeps the plan branch inside `items_dir`: a trap found while planning goes into the plan's `## For the build session` section, and the build writes it into the docs (process.md §8, BUG-005).

**Tests.**

- `internal/state/state_test.go` `TestStates` "a PR that only files an item is filing; once merged the item is ready"
- `internal/state/state_test.go` `TestWork` "BUG-007 AC-1: a plan branch that merged the base reads planned, not building, after the base moves on"
- `internal/state/state_test.go` `TestWork` "BUG-007 AC-2: a branch with a commit of its own outside items_dir still reads building after it merges the base and the base moves on"
- `internal/state/state_test.go` `TestWork` "BUG-007 AC-3: a branch that only adds decisions outside items_dir reads filing, not shipped, while its pull request is open"
- `internal/state/state_test.go` `TestBranchChoice` "BUG-006 AC-1: a merged filing branch does not hide the unmerged branch building the item"
- `internal/state/state_test.go` `TestBranchChoice` "BUG-006 AC-2: with only a merged branch named after it, the item is read from the base"
- `internal/state/state_test.go` `TestBranchChoice` "of two unmerged branches the one with work is read, and the note names the other"
- `internal/state/state_test.go` `TestBranchChoice` "a branch at the base's tip still claims, as an interrupted claim with no commit yet does (D-020)"
- `cmd/factory/claim_test.go` `TestClaim` "an item the base already says is in-progress is claimed with a commit of its own, so the base moving on does not release it (D-020)"
- `internal/brief/brief_test.go` `TestBrief` "BUG-005 AC-1: the sf-plan brief sends a trap found while planning to the plan and keeps the plan branch inside the items directory"
- `tools/process/process_test.go` `TestProcessDoc` "BUG-005 AC-2: process.md §8 says that before the build what a session learns goes into the item's plan, and the build moves it to gotchas.md"

## 6. Ship, merge, done

**Trigger.** `sf-ship` on a `verified` item, or a `built` one when the adapter runs no tests judge.

**Steps.** The ship step runs `factory gate <ID>` (it merges the base and runs the gate, scenario 17), then `factory state <ID>`: on `verified` it reads `judgments/tests.md` instead of starting the reviewer; on `built` with the judge running (a conflict with the base was resolved outside `items_dir`; a clean merge keeps the verdict current, D-041) it ends the session, sent back to the judge; with no judge it starts `sf-ac-reviewer` and runs `/code-review` on the branch. On `verified` it runs `/code-review` only on the branch's own commits outside `items_dir` since the verdict's `sha` (`git log --first-parent --no-merges`), none when there are none, since the build reviewed before the judge (D-039, scenario 2). It fixes what was found and runs the gate again, and adds what it leaves under `## Not checked` in `ship-notes.md`, beside the build's lines, which sends nothing back; with the judge running, a fix outside `items_dir` ends the session there, committed, before `evidence` and `pr`, and `factory run` runs `sf-judge-tests` next (the step's `back: [built]`, D-024). Otherwise it writes `ship-notes.md`, reads `factory evidence <ID>`, sets `status: done` with `factory done <ID>` (a commit in the item's worktree, not pushed), and runs `factory pr <ID>`, which pushes and opens the pull request with the evidence table and the gate record. The engine reads `shipped` while the pull request is open, even though the branch says `done`; with the tests judge running, only while a current pass covers its head and the body names it (scenario 16, step 6). The owner merges (`merge: owner`); the base now says `done` and no open pull request carries the item, so it is `done`. A ship that ends after `factory done` and before `factory pr` leaves the branch `done` with no pull request: with a forge the engine reads the state before ship (`verified`, next `sf-ship`, or `built` when the verdict no longer covers the head) with a note that it is not shipped, and the runner logs the step `stuck` or `retry` with that note, not `advanced` (D-048).

**Guarantees.** `done` is never claimed by bookkeeping alone: an open pull request keeps the item `shipped` (or, with work its judge or `pr` has not seen, `built`, `refuted` or `verified`, D-042). With `forge: none`, `done` waits for the base.

**Tests.**

- `internal/state/state_test.go` `TestStates` "an open PR with the work is shipped even when the branch says done"
- `internal/state/doneonbranch_test.go` `TestDoneOnlyOnItsBranch` "BUG-011 AC-1: done only on its branch with no pull request reads as before ship, with a note, local or pushed"
- `internal/state/doneonbranch_test.go` `TestDoneOnlyOnItsBranch` "BUG-011 AC-3: shipped while its pull request is open, done once it merged and the base reads done"
- `internal/state/doneonbranch_test.go` `TestDoneOnlyOnItsBranch` "BUG-011 AC-4: with forge none, done on its branch keeps the not-yet-in-base note, and is done once the base says so"
- `cmd/factory/doneonbranch_test.go` `TestDoneOnlyOnItsBranchOnTheBinary` "BUG-011 AC-2: factory step on a ship that commits status done and opens no pull request logs no advance and says the item is not shipped"
- `internal/state/state_test.go` `TestStates` "a branch walks claimed, planned, building, built"
- `internal/brief/brief_test.go` `TestTestsJudgeBrief` "T-028 AC-2: The ship brief reviews only what the tests judge has not seen as reviewed: it runs /code-review on the commits since the build's review, and says that a finding it leaves rather than fixes goes under Not checked without sending the branch back."

**Not proved by a test.** The ship session's review and fixes (a session's work); the `forge: none` path to `done` beyond BUG-011 AC-4's state. `gate`, `evidence` and `pr` are scenario 17's.

## 7. A plan leaves owner questions; the questions judge decides which reach the owner

**Trigger.** `sf-plan` writes `plan.md` with an `## Owner questions` section that is not "None". It also writes `## Read first`, the sections the later steps of the item need; their briefs copy them in (D-027 §5, §6).

**Steps.**

1. `openQuestions` reads the section at the ref the plan is read from (the branch, else the base). With the adapter's `judges` including `questions` (the default), `Engine.Verdict` reads `judgments/questions.md` at the same ref. With no verdict, or one whose `sha` is not a prefix of the plan's blob there, the item is `questioned`, next `sf-judge-questions`. The plan step counts a `questioned` item as done (`to` includes it).
2. `factory brief <ID>` (or `factory step`, or the `sf-judge-questions` skill) briefs a session with D-005's five cases that reach the owner. It keeps only those questions, answers every other one as the agent's choice (moved to "Answers taken" with a proposed decision), and writes `judgments/questions.md` with `verdict: owner` or `pass` and `sha` from `git hash-object` of the plan as it left it (D-011).
3. A current `owner` verdict makes the item `needs-owner`, next `owner`; `brief.Build` then refuses a brief unless a step is named. No open questions makes it `planned`, whatever the verdict. A current `pass` with questions still open is `questioned` again: the judge did not finish.
4. The owner answers what was kept, in the plan; the edit makes the verdict stale. Answered in full, the item is `planned`; answered in part, it is `questioned` and the judge runs once more.

With `judges: []` there is no questions judge, and open questions are `needs-owner` at once, as before T-007.

**Guarantees.** The engine never answers for the owner and never grades; it reads whether questions are open and what the verdict file says. Which questions truly need the owner is the questions judge's call, a session with the policy in its brief. A missing, stale or unparseable verdict, or one that is neither `pass` nor `owner`, counts as none and never fails a command. Only an edit to the plan makes the verdict stale; merging the base does not.

**Tests.**

- `internal/state/state_test.go` `TestQuestionsJudge` "T-007 AC-1: open owner questions with no questions verdict at the plan's sha go to the questions judge"
- `internal/state/state_test.go` `TestQuestionsJudge` "T-007 AC-3: an owner verdict at the plan's sha is needs-owner; a pass with no open questions is planned"
- `internal/state/state_test.go` `TestStates` "a branch walks claimed, planned, building, built"
- `internal/brief/brief_test.go` `TestBrief` "an item waiting on the owner has no brief unless a step is named"
- `internal/brief/brief_test.go` `TestQuestionsJudgeBrief` "T-007 AC-2: the judge's brief carries D-005's contact policy and tells the session to answer the rest as the agent's choice"
- `internal/brief/brief_test.go` `TestQuestionsJudgeBrief` "with no step named, a questioned item is briefed for the judge, and the owner's item is not"

**Not proved by a test.** The judge session itself (a session's work); `factory run` picking a `questioned` item (it takes only items with a branch, so a `questioned` item whose plan merged through a filing pull request is not picked).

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
- `steps/steps_test.go` `TestSkillsInSync` "T-003 AC-1: skills/sf-item/SKILL.md is generated from steps/item.md, and go test ./steps fails when they differ"
- `steps/steps_test.go` `TestStepsMatchTheGraph`
- `steps/steps_test.go` `TestTheItemStepTakesAFreeID` "T-003 AC-2: the rendered step tells the session to take the id from the adapter's next_id command when it names one, and otherwise from the highest id in items_dir plus one across the base and every branch"

## 10. A new repository starts from a stakeholder brief

**Trigger.** `bin/factory --repo ../new inception brief.md`.

**Steps.** `runner.Inception` renders the `inception` step with the brief, runs one opus session at high effort in the main checkout, then fetches and checks that the base holds an adapter and at least one readable item. The base is origin's default branch (`adapter.DefaultBranch`: `refs/remotes/origin/HEAD`, else `main`); the step is told to push there and to write it as the adapter's `base`.

**Guarantees.** Inception is judged like a step: by what the repository holds afterwards, not by the session's report.

**Tests.**

- `internal/runner/runner_test.go` `TestInceptionUsesTheRepositorysDefaultBranch`
- `steps/steps_test.go` `TestTheInceptionStepAsksForASmokeCommand` "T-018 AC-3: the rendered inception step tells the session to write a smoke command for a project that serves requests or renders pages, one that starts the application and makes at least one request a user would make"
- `internal/runner/runner_test.go` `TestInceptionTurnEndsTheSession` "BUG-010 AC-2: the inception prompt, the project step's brief, says that the end of the session's turn ends the session, and that a check runs in the foreground with a timeout long enough for it, never in the background or under a watch the turn ends waiting on"

**Not proved by a test.** That a real opus session writes a good vision and items; the fake session only pushes an adapter and one item.

## 11. `factory run` works through the roadmap

**Trigger.** `bin/factory run --max 10 --budget 20`.

**Steps.** Each round builds a fresh engine and picks the first in-flight item whose next step is a skill, else the first `ready` item, and runs scenario 3 on it. A stuck item is skipped for the rest of the run; merges and owner waits are never picked.

**Guarantees.** Bounded by `--max`, `--budget`, `retries` and each session's budget; nothing to recover after a kill. A session the API refused stops the run, and the output says why (D-049).

**Tests.**

- `internal/runner/apierror_test.go` `TestASessionTheAPIRefused` "BUG-012 AC-4: factory run over two ready items stops after the first item's session ends in an API error, and says why"

**Not proved by a test.** `pick`'s order and the budget stop (T-006 will need them).

## 12. A step calls a tool, and a repository or the operator swaps it

**Trigger.** A step says `{{tool "claim"}}`; the adapter on `origin/main` may hold `tools: {claim: "bin/claim {id}"}`, and the operator's `PATH` may hold a `factory-tool-claim`. A session or the operator runs `factory claim T-7` or `factory next-id T`, or `factory tools` to see what each name resolves to.

**Steps.**

1. The brief renders the call through `brief.Ctx` and `tools.Render`: `factory claim T-7`, or the override's own line, expanded, when the call has no arguments and the line reads no `$FACTORY_*` or `$1`; an override that does is shown beside `factory claim T-7`, which is what sets them (D-018 §7). A call with arguments, `{{tool "next-id" "D"}}`, renders `factory next-id D`. The skill shows `factory claim $0`.
2. `factory claim T-7` is none of factory's own commands, so `tools.New` resolves it: the adapter's override, else the first `factory-tool-claim` in an absolute `PATH` directory, else the built-in (`noop`, `next-id`, `new`, `claim`, `done`). A name none of them knows is `unknown command`; a tool named like one of factory's own commands is never run.
3. `tools.Run` checks the arguments against what the name takes (`tools.ArgsOf`): by default one id matching `^[A-Z]+-\d+$` that `Engine.Of` knows; for a built-in with its own `Args`, its check (`next-id` takes one prefix, `^[A-Z]+$`; `new` a kind, an id of that kind's shape and an optional one-line title), which an override or path tool of that name takes too. Nothing runs before that. It fills `{id}`, `{branch}`, `{base}` (the full ref, `refs/remotes/origin/main`), `{items_dir}` from `Engine.Ref` and the adapter, finds the main worktree (the first entry of `git worktree list`), and picks the item's worktree (`Adapter.WorktreePath` from the main worktree) when it exists, else the main worktree, so a session that runs `factory` from its own worktree gets the same paths.
4. An override runs as `sh -c <line> <name> <args>` there, so the arguments are `$1…`, a path tool as `<file> <args>` (`<file> T-7`) with no shell, each with `FACTORY_ID`, `FACTORY_BRANCH`, `FACTORY_BASE`, `FACTORY_ITEMS_DIR`, `FACTORY_REPO` and `FACTORY_CLAIM_BRANCH` (the branch that claims the item, else the one `claim` would make) in its environment. A placeholder whose value is empty or outside the safe set refuses the run. The tool reports on stdout and stderr; the next `factory state` reads whatever it committed.
5. The built-in `claim` fetches and builds a fresh engine, so a branch another clone pushed a moment ago counts. A claimed item is reported and left alone. Otherwise the branch `<feat|fix|chore>/<ID>-<slug>` is made from the base with no upstream in the item's worktree (`tools.Worktree`, or the runner's detached one switched onto it), the item is set `in-progress` and committed, and the branch is pushed with `-u`: the push is the lock. A refused push removes what the run made, so the losing clone holds no branch or worktree; a local branch that diverged from the remote's is refused. The main worktree, or a symlink to it, is never taken for the item's. The main worktree only fetches and adds the worktree.
6. The built-in `done` commits only in the item's worktree (`itemWorktree`): a branch claims the item, the worktree exists, git registers it and it is on that branch, and the item's file has no uncommitted change. It sets `status: done`, commits `docs(<ID>): done` and does not push; anything else exits 1 with nothing changed.
7. `factory tools [--json]` reads only the adapter and `PATH`: each name once, its source, what it runs, the sources it hides, and `shadowed by factory <name>` where a command of factory's has its name.

**Guarantees.** The brief depends only on git. The engine adds no rule and reads no tool output as state. An id or other argument is checked before any line runs and reaches a line only as `$1…`, and a branch name never reaches a shell line unless every character is in `[A-Za-z0-9._/-]`, whatever quotes the override puts around it; a path tool gets values only as its argument and environment. `claim` and `done` never switch, reset or commit in the main worktree, and a value from git or a title reaches git only as its own argument, never a shell line. A session sees the override's own command; a path tool shows as `factory <name> <ID>`, so the brief is the same on every machine.

**Tests.**

- `cmd/factory/tools_test.go` `TestTools` "T-011 AC-2: an adapter override renders in the brief and runs instead of the built-in"
- `cmd/factory/tools_test.go` `TestTools` "the built-in noop runs without an override; a bad or unknown id runs nothing"
- `cmd/factory/tools_test.go` `TestTools` "an override runs in the item's worktree when it exists, with the FACTORY_ variables"
- `cmd/factory/tools_test.go` `TestTools` "a branch name holding shell is refused before anything runs, quoted or not"
- `cmd/factory/tools_test.go` `TestTools` "T-011 AC-3: a factory-tool executable on the path is listed and runs for {{tool}} with the item id"
- `cmd/factory/tools_test.go` `TestTools` "T-011 AC-4: factory tools lists every tool with where it comes from"
- `cmd/factory/tools_test.go` `TestTools` "a tool says what it hides: the adapter over the path over the built-in, the first path directory first"
- `internal/tools/tools_test.go` `TestExpand`
- `internal/tools/tools_test.go` `TestRender`
- `internal/tools/tools_test.go` `TestArgsOf`
- `internal/tools/tools_test.go` `TestRemoteOf`
- `cmd/factory/nextid_test.go` `TestNextID` "T-012 AC-2: next-id counts the base, every local and remote branch's files and the worktrees, and two clones asking after one pushes get different ids"
- `cmd/factory/nextid_test.go` `TestNextID` "the widest id seen sets the padding; an id is a whole branch segment or the start of a file name"
- `cmd/factory/nextid_test.go` `TestNextID` "an override or path tool named next-id gets the prefix as its argument, after the built-in's check"
- `cmd/factory/nextid_test.go` `TestNextID` "a tool run from inside an item's worktree resolves the main worktree, not one nested under it"
- `cmd/factory/new_test.go` `TestNew` "T-012 AC-3: new writes an item, a plan and a decision from their templates with the id and frontmatter filled, and refuses to overwrite"
- `cmd/factory/new_test.go` `TestNew` "without a template on the base, new item uses the built-in one; a decisions file or none refuses new decision"
- `internal/tools/new_test.go` `TestNewTemplates`
- `cmd/factory/claim_test.go` `TestClaim` "T-012 AC-1: claim makes the branch from the base with the kind's type, sets in-progress, commits, pushes and adds the worktree; run again it changes nothing"
- `cmd/factory/claim_test.go` `TestClaim` "T-012 AC-4: done sets status done on the item's branch and commits, and refuses outside the item's worktree"
- `cmd/factory/claim_test.go` `TestClaim` "a clone that loses the claim race keeps no branch or worktree, and is told who holds the claim"
- `cmd/factory/claim_test.go` `TestClaim` "claim and done never take the main checkout for the item's worktree, even through a symlink"
- `internal/tools/worktree_test.go` `TestWorktreePlacesFromTheMainWorktree`
- `cmd/factory/claim_test.go` `TestClaim` "a tool's environment names the branch claim would make, or the one that claims the item"
- `internal/tools/claim_test.go` `TestClaimBranch`
- `internal/tools/claim_test.go` `TestSetStatus`
- `internal/brief/brief_test.go` `TestBrief` "T-011 AC-1: a step calling a tool renders factory <name> <ID> in the brief and factory <name> $0 in the skill"
- `internal/brief/brief_test.go` `TestBrief` "T-012 AC-4: the plan and build briefs call claim through the tool and no longer spell out the branch, status, commit and push"

## 13. The owner reads cost, tokens and retries per item

**Trigger.** `bin/factory log`; `bin/factory log --json` (or `bin/factory --json log`) for a script; `bin/factory log --raw` for the lines themselves.

**Steps.**

1. `cmd/factory` dispatches `log` before loading the adapter or building an engine; `runner.Runner.LogPath` finds `<git common dir>/factory/runs.jsonl`, the file every worktree of the clone shares.
2. `runner.ReadLog` reads one `Entry` per line; a line that is not an entry (a partial line a kill left) is counted and named on stderr, not an error.
3. `runner.Report` folds the entries by `item`: steps run, first-attempt successes, retries, sessions the API refused (counted in no other of the three, so a step whose attempt 1 was refused and attempt 2 advanced is one step, first-attempt, no retry; D-051), cost, tokens (summed over the entries that have them, the rest counted as `untokened`), session seconds, and cycle time to the end of the last `ship` that advanced. The table shows tokens beside cost as `IN` (input and cache creation), `CACHED` and `OUT` in thousands; a row with no tokens reads `-`, never `0`, and a row only some of whose entries have them carries a `*`, explained under the table (D-026 §4). Rows are ordered by first session, then id; `runner.Totals` gives the totals line with `first/steps`.
4. With `--json` the rows are printed as an indented JSON array, `[]` for none and no totals object; with `--raw` the file is copied to stdout as it is. `--raw` with `--json` is a usage error.
5. A missing log is an empty log: the header and a zero totals line, `[]`, or nothing for `--raw`, all exit 0. The report never creates the file or its directory.

**Guarantees.** Read-only: the log is never written or rewritten, and nothing reads it as state. The same lines in any order give the same rows, so lines interleaved by parallel workers report the same (T-006). The report counts what the log holds, and every attempt is in it: one the engine could not judge afterwards is logged `stuck` with its cost and the error (BUG-003).

**Tests.**

- `cmd/factory/log_test.go` `TestLogReportsPerItem` "T-004 AC-1: factory log prints one row per item with steps, retries, cost, seconds and cycle time"
- `cmd/factory/log_test.go` `TestLogRaw` "T-004 AC-2: factory log --raw prints the run log unchanged"
- `cmd/factory/log_test.go` `TestLogJSON` "T-004 AC-3: factory log --json prints the same rows, and no run log prints an empty table or list"
- `cmd/factory/log_test.go` `TestLogJSON` "--raw with --json is a usage error"
- `internal/runner/runner_test.go` `TestStepResumesUntilTheStateIsReached` "the report folds the log the step wrote"
- `internal/runner/runner_test.go` `TestStepLogsAnAttemptTheEngineCannotJudge` "BUG-003 AC-1: when the fresh engine or its read of the item fails after a session, factory step still appends that attempt to the run log with its cost, its session and the error"
- `internal/runner/report_test.go` `TestReport` "rows are ordered by first session, ties by id, whatever the line order"
- `internal/runner/report_test.go` `TestReportTokens`
- `cmd/factory/logtokens_test.go` `TestLogTokens` "T-020 AC-3: factory log shows tokens per item and in total beside cost, and an entry written before this change reads as a dash, not as zero"
- `internal/runner/tokens_test.go` `TestTheRunLogRecordsTokensAndBriefBytes` "T-020 AC-1: every run log entry of a session records the input, output and cache-read tokens the session reported and the brief's size in bytes"
- `internal/runner/apierror_test.go` `TestTheRunLogNamesTheAPIError` "BUG-013 AC-1: a session whose result carries an api_error_status is logged with that status on the attempt it ended, whatever the step's outcome"
- `cmd/factory/logrefused_test.go` `TestLogRefused` "BUG-013 AC-2: a step whose attempt 1 the API refused and whose attempt 2 advanced is one step, first-attempt advanced, no retry, one refused, in any line order"
- `cmd/factory/logrefused_test.go` `TestLogRefused` "BUG-013 AC-3: a line from before BUG-012 with error exactly exit status 1, at most one turn and zero cost is refused; with more turns or a cost it counts as before"
- `cmd/factory/logrefused_test.go` `TestLogRefused` "BUG-013 AC-4: factory log --json gives each row a refused count, and the total's REFUSED sums the rows"
- `cmd/factory/logrefused_test.go` `TestLogRefused` "BUG-013 AC-5: a run log with no refused entry gives the same steps, first and retries as before, with refused 0 on every row"

## 14. An installed `factory` finds the installed plugin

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

## 15. The owner cuts a release

**Trigger.** The owner bumps `"version"` in `.claude-plugin/plugin.json` to `0.2.0`, merges, and pushes the tag `v0.2.0`.

**Steps.**

1. `.github/workflows/release.yml` starts on the tag and compares it with `v` plus `plugin.json`'s `version`; a tag that differs fails the job before anything is built.
2. `make check`, then `make dist VERSION=v0.2.0`: one `CGO_ENABLED=0 -trimpath` build per platform, `dist/factory_darwin_arm64` and `dist/factory_linux_amd64`, each with `-X main.version=v0.2.0`.
3. `gh release create v0.2.0 dist/* --generate-notes` attaches both binaries; `releases/latest/download/factory_<os>_<arch>` now serves them.
4. An adopter downloads the binary (README, Install), runs `factory version` (`v0.2.0`), and, with the plugin updated to `0.2.0`, runs scenario 14.

**Guarantees.** A release's binary and plugin carry the same version. No session pushes a tag, so nothing is published without the owner.

**Tests.**

- `cmd/factory/dist_test.go` `TestDist` "T-005 AC-3: make dist builds darwin/arm64 and linux/amd64 into dist with the version embedded"
- `cmd/factory/dist_test.go` `TestDist` "the version defaults to git describe"

**Not proved by a test.** The workflow itself, which review reads and the owner's first tag runs (T-005's scope).

## 16. A built item is judged before ship

**Trigger.** A build names every criterion of the item in a test and commits; the state reads `built`.

**Steps.**

1. `Engine.Of` reads `built` and calls `Engine.tested`. With the adapter's `judges` including `tests` (the default), `Engine.Verdict` reads `judgments/tests.md` on the branch (the local branch when it is ahead of its remote, as the build leaves it). With no verdict, or one `Engine.OwnWorkUnchangedSince` finds stale (D-041), the item stays `built`, next `sf-judge-tests`.
2. `factory brief <ID>` (or `factory step`, or the `sf-judge-tests` skill) briefs a read-only session with `sf-ac-reviewer`'s rubric: run `factory evidence <ID>` first and read its `On base` column (scenario 17), then the five refutation questions per criterion, the first of which reports a test green on the base as a finding unless its criterion describes behaviour the base already had, and the diff checks. A headless judge needs the operator's `--allow-cmd factory` to run `evidence`; without it, it reads. It takes `git rev-parse HEAD` first, writes `judgments/tests.md` with `verdict: pass` or `fail`, that sha, and one `- file:line: …` line per finding, and commits only that file without pushing (D-017).
3. A current `fail` is `refuted`, next `sf-build`; the findings are the state's notes, so the build's brief and `factory status` show them (at most ten, then the file). The build fixes them or answers them with a proposed decision, runs `/code-review` on its fix commits only (those since the refuted verdict's `sha`, read before the verdict is deleted; T-028), and deletes `judgments/tests.md` in the same commit as the fix, since a fix inside `items_dir` alone would leave the verdict current; the item is `built` again, owed to the judge. A `fail` with no `- ` lines carries one note naming the file.
4. A current `pass` is `verified`, next `sf-ship` (scenario 6). Commits that touch only `items_dir` (a plan edit, a gate record, `status: done`) keep the verdict current, and so does a clean merge of the base; a commit of the branch's own outside `items_dir`, or a conflict with the base resolved there, makes it stale (D-041).
5. The ship session merges the base and runs `factory state <ID>`. On `verified` it carries the verdict's findings into the pull request and does not start `sf-ac-reviewer`. A base merge whose conflict was resolved outside `items_dir`, or a fix it commits outside `items_dir`, ends the session at `built`: the runner reads that as the ship step's `back` (outcome `sent back`), and the judge runs again (D-024). `factory pr` opens a draft, naming the branch's own commits outside `items_dir` since the verdict's sha and its merges that differ from a clean one, never the base's, whenever no passing verdict covers the head it pushes.
6. Once the pull request is open, the same reads go on (`Engine.openPR`, D-042): a head pushed to it that no current pass covers is `built`, next `sf-judge-tests` (a current `fail` is `refuted`); a covered head is `verified`, next `sf-ship`, until the body's `## Tests judge` section says `state.CoversHead` of the current verdict's sha and the branch's last commit outside `items_dir`, which only `factory pr` writes, and only for a pass; then `shipped`. `factory step` on such a `built` item runs the judge and counts it done at `verified`, `refuted`, `shipped` or `commented`. A stage of several (a criterion unnamed) reads `shipped`. With no tests judge, an open pull request reads `shipped`, or `built`, next `sf-ship`, while its local claim holds code its remote lacks.

With `judges: []`, or a list without `tests`, `built` goes straight to `sf-ship` and any verdict file is ignored.

**Guarantees.** The engine never grades: it reads `verdict` and `sha`, compares trees with `git diff`, rebuilds a clean merge with `git merge-tree` to compare against, and copies the findings. A missing, stale or unparseable verdict, a sha that is not 7 to 64 hex digits or names no commit (each with its own note), and a verdict that is neither `pass` nor `fail` count as none, with a note, and never fail a command. A sha never reaches git unless it is hex. Nothing caps the rounds between `refuted` and `built`; `factory run`'s bounds do. The judge step carries the reviewer's rubric word for word.

**Tests.**

- `internal/state/state_test.go` `TestTestsJudge` "T-009 AC-1: a built item with no tests verdict at the branch's head is next-stepped to the tests judge"
- `internal/state/state_test.go` `TestTestsJudge` "T-009 AC-2: a fail verdict at the head is refuted, next sf-build, with its findings in the notes; a pass is verified, next sf-ship"
- `internal/brief/brief_test.go` `TestTestsJudgeBrief` "T-009 AC-1: the judge's brief tells the session to write judgments/tests.md with verdict, sha and one line per finding"
- `internal/brief/brief_test.go` `TestTestsJudgeBrief` "T-017 AC-4: the judge's brief tells it to read the evidence table's On base column first and to report a test green on the base as a finding unless the criterion describes behaviour the base already had"
- `internal/brief/brief_test.go` `TestTestsJudgeBrief` "T-009 AC-2: a refuted item is briefed for sf-build with the judge's findings"
- `internal/brief/brief_test.go` `TestTestsJudgeBrief` "T-009 AC-3: the ship brief reads a current tests verdict instead of starting the reviewer"
- `steps/steps_test.go` `TestTheShipStepSendsAnUnjudgedFixBack` "BUG-008 AC-3: the rendered ship step tells the session that a fix outside items_dir sends the branch back to the tests judge before factory pr, and the step may end at built"
- `internal/runner/runner_test.go` `TestASessionThatSendsTheItemBack` "BUG-008 AC-3: factory run runs the tests judge after a ship session that commits a fix and ends at built, rather than retrying the ship"
- `internal/runner/runner_test.go` `TestASessionThatSendsTheItemBack` "BUG-008 AC-3: a ship that starts at built and ends there is retried, not sent back"
- `steps/steps_test.go` `TestTheTestsJudgeCarriesTheReviewersRubric`
- `internal/state/state_test.go` `TestTestsJudge` "T-029 AC-1: a passing verdict stays verified across a clean merge of the base"
- `internal/state/state_test.go` `TestTestsJudge` "T-029 AC-2: a commit of its own or a conflict resolved after the verdict reads stale"
- `internal/state/review_test.go` `TestAnOpenPullRequest` "T-023 AC-5: with the tests judge running, an open pull request whose head no passing verdict covers reads built, next sf-judge-tests, whatever its threads"
- `internal/state/review_test.go` `TestAnOpenPullRequest` "T-023 AC-6: an open pull request whose head a passing verdict covers reads verified, next sf-ship, until its body's Tests judge section names that head, then shipped"
- `internal/state/review_test.go` `TestAnOpenPullRequest` "T-023 AC-6: with no tests judge an open pull request reads shipped as today; an unpushed code commit on its local branch reads built, next sf-ship"
- `internal/runner/runner_test.go` `TestTheJudgeOnAnOpenPullRequest` "T-023 AC-6: factory step on a built item with an open pull request runs the judge and counts it done at verified, shipped or refuted"
- `cmd/factory/ship_test.go` `TestPR` "T-023 AC-6: the body of a covered head says state.CoversHead of its code, the phrase the engine reads to leave verified"

**Not proved by a test.** The judge session itself and the ship session's choice between the verdict and the reviewer (a session's work).

## 17. The ship step's known parts run as tools

**Trigger.** A session or a person ships a built item from its worktree, or runs one of the shipping tools by hand.

**Steps.**

1. `factory gate <ID>` (`internal/tools/gate.go`) checks the item's worktree as `done` does (`itemWorktree`) and that no tracked file there is modified, and that the adapter has `commands.gate`. It fetches the base's remote and merges the base's full ref with `--no-edit`; a conflict is aborted and named, and nothing is recorded. It runs the gate command with `/bin/sh -c` in the worktree and commits `<items_dir>/<ID>/gate.md` (`tool`, `command`, `sha` the merged head, `result`, `exit`, `tree`, `host`, `log`, `log_sha256`, `signed`, the last 30 lines) and the full output as `gate.log` beside it, in one commit, exiting 1 when the command failed. `signed` is read from the commit object (a `gpgsig` header) after the commit; when it differs from what `commit.gpgsign` predicted, that commit is amended with the corrected gate.md. Before the commit, whatever the gate's result, it runs `commands.smoke` when the adapter sets it, the same way, and records `smoke_command`, `smoke_sha`, `smoke_result`, `smoke_exit`, `smoke_log`, `smoke_log_sha256` and a `## Smoke` section with the last 30 lines, the full output as `smoke.log` in the same commit; with none set, `smoke_result: none` and "No smoke command is declared (commands.smoke)." The exit is the gate command's alone (D-033).
2. `factory evidence <ID>` (`internal/tools/evidence.go`) checks the same, reads the item at the worktree's `HEAD`, finds each criterion's tests with `git grep` of `state.CriterionPattern` over `test_globs` (the names `built` counts), runs `commands.test` once per distinct line with `{paths}` or `{packages}` filled, and prints one row per `AC-n`: `file:line`s or `none`, and `pass`, `fail`, `none` or `not run (…)`. Then (`internal/tools/onbase.go`) it makes a detached scratch worktree in the temporary directory at `git merge-base HEAD <base>`, checks out over it every file at `HEAD` matching `test_globs` (listed with `git ls-files`), runs the same lines there and fills the `On base` column: `green`, `red (fails)` or `red (does not build)` (a failed line is run again as `commands.test_build` when the adapter has it), else `red (fails or does not build)`; a row the head could not run keeps its word. Under the table it lists the criteria green on the base as passing without the change, and the column's limits. It exits 1 when a row's head result is not `pass`; the base column never changes the exit.
3. `factory pr <ID>` (`internal/tools/pr.go`, `forge.go`) builds the body from the template, `ship-notes.md`, the decisions (`## Decisions`, before Evidence, `decisionsSection`: each `.md` file under the adapter's `decisions` directory that `git diff --no-renames --name-status <base>...<head>` reads as added or modified, with its first line and its `**status**:` value at the head, the proposed ones first under "Proposed, waiting for the owner", then the others, then those with no status line under "Status not read", each list sorted by path; none changed, no `decisions` in the adapter, the one-file form and a diff git cannot make each said in a fixed sentence; it never drafts, T-027, D-046), the evidence, `gate.md` (current by `OnlyItemsChangedSince`; the Gate section stops at the gate tail's closing fence), the smoke result (`## Smoke`, between Gate and Tests judge, from gate.md's `smoke_*` fields and Smoke section: a current pass of the adapter's own `commands.smoke` is green; none declared is said under Smoke and Not checked and is not a draft; a fail, a stale record, another command's or a record without `smoke_*` fields is a draft with a Not checked line, D-033 §4), the tests verdict (`## Tests judge`: its sha and whether it covers the pushed head; with the judge running and no current pass, current by `OwnWorkUnchangedSince`, so a clean base merge keeps it current; a draft whose Not checked names the branch's own commits outside `items_dir` since the verdict's sha and its merges that differ from a clean one, never the base's, D-024, D-041) and Not checked, then through `tools.Forge`: with `github` it pushes and creates or edits the branch's open pull request with `gh` (a draft while anything is not green), then posts the `factory/gate` commit status on the pushed sha with `gh api`: `success` for a current pass, `failure` for a current fail, else `pending` with the reason, the description naming the command and the gate's sha7 (at most 140 bytes), the `target_url` gate.md at that sha; with `none` it commits `shipped.md` when it changed and pushes.

**Guarantees.** The engine reads no tool output as state: `gate.md` and `shipped.md` change no route, the table is stdout, and the record's commit touches only `items_dir` (gate.md, gate.log and smoke.log), so a current tests verdict stays current. Anyone with the branch can recompute gate.log's sha256, check `tree` against `git rev-parse <sha>^{tree}`, and verify a signed record with their own allowed signers; the tools never configure signing nor refuse an unsigned commit. The Decisions section is a list for the owner: a proposed decision drafts nothing. The tools report the repository's own result; they grade nothing, and read no CI: `factory/gate` is never read by the engine (`Engine.Of` reads no status; only `gate --base` reads it, for its own printed report, scenario 25); only `pr` pushes, never forced. A test path outside the safe set is never spliced into the test command. `pr` never refuses for a red result, a failing smoke included: it opens a draft and lists it under Not checked. Anywhere but the item's registered worktree on its branch, with a clean tracked tree, they exit 1 with no commit and the merge, if any, aborted. The scratch worktree is removed (`git worktree remove --force`, then `prune`) on every path out, a failing test included; the item's worktree, branch and index are never touched.

**Tests.**

- `cmd/factory/ship_test.go` `TestGate` "T-013 AC-1: factory gate merges the base, runs the gate in the worktree and commits gate.md with the command, the sha and the last lines"
- `cmd/factory/ship_test.go` `TestGate` "a failing gate is recorded as fail with its exit, committed, and exits 1"
- `cmd/factory/ship_test.go` `TestGate` "T-018 AC-1: with commands.smoke set, factory gate runs it in the worktree after the gate and records the command, the sha, pass or fail and the last lines"
- `cmd/factory/ship_test.go` `TestGate` "T-018 AC-1: with no smoke command declared, the gate record says so"
- `cmd/factory/ship_test.go` `TestGate` "a smoke after a failing gate still runs and is recorded, and the gate exits 1"
- `cmd/factory/ship_test.go` `TestGate` "a smoke command that leaves a child holding its output does not hang the gate"
- `cmd/factory/ship_test.go` `TestGate` "T-022 AC-2: factory gate commits gate.log beside gate.md with the full output, and gate.md records its sha256, the tree and the host"
- `cmd/factory/ship_test.go` `TestGate` "a gate that prints nothing records an empty log and no lines"
- `cmd/factory/ship_test.go` `TestGate` "T-022 AC-3: with SSH signing configured, the gate record's commit passes git verify-commit and gate.md says signed: yes"
- `cmd/factory/ship_test.go` `TestGate` "T-022 AC-3: without signing, gate.md says signed: no and the gate still runs and records"
- `cmd/factory/ship_test.go` `TestEvidence` "T-013 AC-2: factory evidence prints one row per AC-n with the test by file:line, or none, and the test command's result at the head"
- `cmd/factory/ship_test.go` `TestEvidence` "a test path outside the safe set is not run"
- `cmd/factory/ship_test.go` `TestEvidence` "T-017 AC-1: factory evidence has an On base column per AC-n, red when the test fails or does not build on the base with the branch's tests laid over it, green when it passes"
- `cmd/factory/ship_test.go` `TestEvidence` "T-017 AC-2: a criterion green on the base is listed under the table as passing without the change, and evidence exits 0"
- `cmd/factory/ship_test.go` `TestEvidence` "T-017 AC-3: the scratch worktree is removed and the item's worktree, branch and index are as they were"
- `cmd/factory/ship_test.go` `TestPR` "T-013 AC-3: factory pr pushes and opens the pull request from the template with the evidence, the gate record and Not checked, or writes shipped.md with forge none; run again it updates"
- `cmd/factory/ship_test.go` `TestPR` "T-013 AC-3: with forge none, factory pr commits shipped.md with the same sections and pushes; run again it adds no commit"
- `cmd/factory/ship_test.go` `TestPR` "a stale gate record opens a draft and says so"
- `cmd/factory/ship_test.go` `TestPR` "T-018 AC-2: factory pr carries the smoke result beside the evidence table, and a failing smoke still opens the pull request"
- `cmd/factory/ship_test.go` `TestPR` "with no smoke command declared, the pull request says so under Smoke and Not checked"
- `cmd/factory/ship_test.go` `TestPR` "a gate record from before the smoke, or for another smoke command, opens a draft"
- `steps/steps_test.go` `TestTheTestsJudgeRunsTheSmokeCommand`
- `cmd/factory/ship_test.go` `TestPR` "BUG-008 AC-1: with the tests judge running, factory pr opens or updates the pull request as a draft, naming under Not checked the commits outside items_dir since the verdict's sha, when no passing verdict is current at the head"
- `cmd/factory/ship_test.go` `TestPR` "BUG-008 AC-1: a draft when the verdict is missing, a current fail, or stale through a commit of the branch's own after a base merge; not one when the adapter runs no tests judge"
- `cmd/factory/ship_test.go` `TestPR` "BUG-008 AC-2: the body names the tests verdict's sha and says whether it covers the pushed head"
- `cmd/factory/ship_test.go` `TestPR` "T-022 AC-1: factory pr posts factory/gate on the pushed sha: success for a current pass, failure for a current fail, pending saying why when none or stale; run again on a new head it posts for that head"
- `cmd/factory/ship_test.go` `TestPR` "a refused status post exits 1 with the pull request in place"
- `cmd/factory/ship_test.go` `TestPR` "T-029 AC-1: after factory gate merges a base that brought code, pr opens the pull request ready and the verdict covers the pushed head"
- `cmd/factory/ship_test.go` `TestPR` "T-029 AC-2: a commit of its own or a conflict resolution after the verdict reads stale, and pr drafts naming those and not the base's commits"
- `cmd/factory/ship_test.go` `TestPR` "T-029 AC-3: the gate and smoke records still go stale on a clean base merge"
- `cmd/factory/ship_test.go` `TestPR` "T-027 AC-1: factory pr's body has a Decisions section naming each decision file the branch adds or changes against the base, with its title and status; with forge none shipped.md carries it and a second run adds no commit"
- `cmd/factory/ship_test.go` `TestPR` "T-027 AC-2: with no decision file added or changed the Decisions section says no decision changed; with no decisions in the adapter it says the repository declares none"
- `cmd/factory/ship_test.go` `TestPR` "T-027 AC-3: a proposed decision is listed apart as waiting for the owner, and the pull request still opens ready"
- `internal/brief/brief_test.go` `TestBrief` "T-013 AC-4: the ship brief calls gate, evidence and pr as tools and keeps only the review, the fixes and the merge rule"

**Not proved by a test.** The real `gh` (the tests put a fake first on `PATH`); the ship session's review and fixes; GitHub's Verified mark on a signed record (the tests verify with `git verify-commit` and a throwaway key); a killed `evidence` leaving its scratch worktree registered (`git worktree prune` clears it once the directory is gone); the amend that corrects `signed` when git signs other than `commit.gpgsign` predicts.

## 18. The owner sees what happened to each pull request after it opened

**Trigger.** `bin/factory --fetch log --outcomes`; `--offline` to read only git; `--json` (or `bin/factory --json log --outcomes`) for a script.

**Steps.**

1. `cmd/factory` parses `log`'s flags (`parseLog`); with `--outcomes` it goes on past plain `log`'s return, loads the adapter and builds the engine like `status`.
2. With the forge online and `forge: github`, `outcome.GitHub` lists every merged pull request with one paginated `gh api graphql` call: number, opening and merge times, merge commit and each commit's date. Offline or with `forge: none` no `gh` runs; a `gh` that fails is a line on stderr.
3. `outcome.Rows` takes each item the base holds as `done`. Its merge is the first first-parent commit of the base at which its file reads `status: done`, parsed with `items`: a filing pull request never sets done, and a rework pull request named after the item comes later, so the pull request is matched by merge commit, never by branch name.
4. The pull request is the one whose merge commit is that commit, or the next first-parent commit that is one. Hours run from opening to merge; commits after opening are its commits dated after it opened.
5. Reworked are the commits in `<merge>..<base>` whose subject has type `fix` and names the id as a whole segment (`outcome.Reworks`): `T-1` is not named by `T-15` or `ST-1`. The row names the oldest and counts the rest.
6. Passed by the tests judge is the item's `judgments/tests.md` at the merge reading `verdict: pass` (`Engine.Verdict`), current at the merged head or not: the gate merges the base after the judge, so a pass was stale there before D-041 and still is after a conflict resolved outside `items_dir` (D-025 §5). The merge's tree is the merged branch's, so it is read offline too.
7. `outcome.Sum` gives the totals: merged as opened over rows with a pull request, reworked over all rows, each split by that verdict. Offline no row has a pull request and merged as opened is a dash.
8. The table is `ITEM PR HOURS AFTER TESTS REWORKED`, ordered by the merge's date then id, then the two totals lines and the note that the count is a floor. With `--json` it is `{"rows": [...], "totals": {...}, "note": "..."}`, `rows` `[]` for none and `merged_as_opened` `null` offline.

**Guarantees.** Read-only and derived on every read; nothing is stored and no gate reads it (D-001, D-019 §3). It never reads the run log. Offline it still exits 0 with rework read from git.

**Tests.**

- `internal/outcome/outcome_test.go` `TestReworks` "T-019 AC-2: a fix subject reworks the item it names as a whole segment; T-1 is not reworked by a fix naming T-15"
- `cmd/factory/outcomes_test.go` `TestOutcomes` "T-019 AC-1: factory log --outcomes lists each merged item with the hours from opening to merge and the commits after opening, from the forge; the filing pull request is no row"
- `cmd/factory/outcomes_test.go` `TestOutcomes` "T-019 AC-1: offline, with forge none, or when gh fails, the pull request columns are dashes, rework is still read and the command exits 0"
- `cmd/factory/outcomes_test.go` `TestOutcomes` "T-019 AC-2: an item is reworked by a later fix commit on the base naming it, and the row names that commit; T-1 is not reworked by a fix naming T-15, nor by its own fix before the merge"
- `internal/outcome/outcome_test.go` `TestSum` "T-019 AC-3: merged as opened counts rows with a pull request and none after it, over rows with one; reworked counts over all rows; each split by the tests verdict"
- `cmd/factory/outcomes_test.go` `TestOutcomes` "T-019 AC-3: the totals show merged as opened and reworked over merged items, each split by whether the merged branch held a passing tests verdict; offline merged as opened is a dash"
- `cmd/factory/outcomes_test.go` `TestOutcomes` "T-019 AC-4: factory log --outcomes --json prints the same rows and totals, the global --json is the same, and no done item prints an empty rows list"
- `cmd/factory/outcomes_test.go` `TestOutcomes` "log --outcomes with --raw is a usage error"

**Not proved by a test.** The real GitHub query (the tests answer with a fake `gh`; checked by hand on this repository, where T-001 and T-015 read reworked by `4713978` and `a72f944`); a pull request with more than 100 commits, which under-counts.

## 19. The owner runs the pinned benchmark

**Trigger.** `make bench B=shareshed [O=dir] [BUDGET=80] [MAX=200]`.

**Steps.**

1. The `Makefile` builds `bin/factory` with `-X main.version=$(VERSION)` (a tag or `git describe`), then runs `go run ./tools/bench`.
2. `bench` refuses an output directory inside the checkout that holds the benchmarks or inside its clone's main checkout, and one that is not empty (D-030 §2).
3. It makes `origin.git` bare with one empty commit on `main`, clones it to `repo` (so `origin/HEAD` exists for inception's base), and gives the clone a git identity when the operator's git has none.
4. It copies `benchmarks/<name>/brief.md`, and nothing else, beside the repository, and runs `factory --repo repo inception brief.md` (scenario 10).
5. It reads inception's cost from the run log and runs `factory --repo repo --offline run --max MAX --budget <BUDGET less that cost>` (scenario 11); with nothing left it runs no step. Item worktrees land in `repo-worktrees` beside the repository.
6. It clones origin's `main` to `result` and runs `benchmarks/<name>/holdout/run <result>` from the holdout directory, with `BENCH_SCRATCH=<out>/holdout-scratch` and a timeout (`-holdout-timeout`, 10m) that kills the holdout's process group. Its stdout is TAP: the plan line `1..N` is the total, a check it never reports is failed, and its exit status is recorded (D-030 §5).
7. Then the result's own tests: its adapter's `commands.gate` with `sh -c`, and `go test -json ./...` counted when it is a Go module (D-031).
8. It writes `report.json` (`benchmark`, `factory_version` from `factory version`, `started`, `finished`, `budget_usd`, `models` per step from the log, `items` and `total` from `runner.Report` and `runner.Totals`, the total's cycle time being the run's, from its first session to the end of its last `ship` that advanced (none when nothing shipped), `own_tests`, `holdout`, `error`) and prints `factory log`'s ITEM, STEPS, FIRST, RETRIES, REFUSED, COST and CYCLE per item and in total, a footnote when any step retried (BUG-009), `factory <version>`, `models: …`, and `own tests p/t  holdout p/t` on one line.

**Guarantees.** No file of `benchmarks/<name>/holdout` is in the output directory, its repository, its origin or its worktrees. Nothing in the engine reads what the tool writes (D-001). It exits 0 once the report is written, whatever the holdout and the tests say; a failed inception or result clone still writes the report with `error` and exits 1 (D-032).

**Tests.**

- `tools/bench/bench_test.go` `TestBench` "T-016 AC-1: make bench builds a fresh repository and bare origin from the brief, runs inception and factory run within the budget, and never copies the holdout"
- `tools/bench/bench_test.go` `TestBench` "the run gets the budget inception left"
- `tools/bench/bench_test.go` `TestBench` "a budget inception spends runs no step"
- `tools/bench/bench_test.go` `TestBench` "an output directory inside the factory checkout, or not empty, is refused and left alone"
- `tools/bench/bench_test.go` `TestBenchReport` "T-016 AC-2: the run writes report.json and prints per item and in total steps, first-attempt steps, retries, cost and cycle time, the factory version, each step's model and the holdout's passed and total checks"
- `tools/bench/bench_test.go` `TestBenchReport` "T-016 AC-3: a result whose own tests pass and whose holdout has a failing check shows both numbers side by side and exits 0"
- `tools/bench/bench_test.go` `TestBenchReport` "a check the holdout never reports counts as failed, with its exit status"
- `tools/bench/bench_test.go` `TestBenchReport` "an inception that fails still writes the report with its error and exits non-zero"

**Not proved by a test.** A real run (about $52 plus the judges), which the owner runs when cutting a release; the `Makefile` target itself (checked by hand with the fake `claude` and `BENCH_DIR=tools/bench/testdata`). The ShareShed benchmark and its holdout are T-016's third stage; a holdout's timeout is not tested.

## 20. A session files a work item through the factory

**Trigger.** `bin/factory --allow-cmd gh --allow-cmd factory file "tea shops want a loyalty card"`, or `/sf-item <sentence>` run by hand in Claude Code.

**Steps.**

1. `cmd/factory` loads the adapter and builds the engine, as `step` does, then finds the plugin (`withPlugin`).
2. `runner.File` fetches, builds the engine, notes every id it reads and renders the `item` step with `brief.Project`: `brief.TurnEnds`, the step with the sentence, the adapter's commands and tools, the judgment, the adapter's `read_first` for `all` and `item` read at the base, the commands.
3. One opus session at medium effort runs in the main checkout. It reads the vision and the roadmap and stops if an item covers it; takes the id from the adapter's `next_id` command, else `factory next-id <PREFIX>` (the highest id in `items_dir` plus one across the base, every branch and every worktree); adds a worktree of its own for `docs/<ID>-file` from the base, outside `<worktrees>/<ID>`; writes the item with its questions and draft decisions in Notes; commits, pushes, opens the pull request; removes the worktree.
4. `runner.File` fetches, builds a fresh engine, and succeeds only when an id it did not read before is on the base or held by a branch under `refs/remotes/origin/` named after it; `factory file` prints it. Anything else is stuck, logged, and an error. With the pull request open the item reads `filing` (scenario 5).

**Guarantees.** Filing is judged like a step: by what origin holds afterwards, not by the session's report. The filing branch holds only the item, so it is not work. The main checkout's working tree is left as it was. No question is put to someone who is not there: it waits in the item for its plan (D-005, D-035).

**Tests.**

- `internal/runner/file_test.go` `TestFileReadsANewItem` "T-003 AC-3: factory file runs the step in the main checkout and succeeds only when the engine afterwards reads a new item on the base or on a pushed branch named after it"
- `internal/runner/file_test.go` `TestFileReadsANewItem` "a new item file that does not parse is stuck with the parse error"
- `internal/runner/file_test.go` `TestFileReadsANewItem` "an item another clone pushed before the session is known, not taken for the session's filing"
- `cmd/factory/file_test.go` `TestFileCommand` "T-003 AC-3: factory file runs the step in the repository's main checkout, prints the new id, and status then reads the item on its pushed branch"
- `cmd/factory/file_test.go` `TestFileCommand` "a session that files nothing makes factory file fail"
- `cmd/factory/file_test.go` `TestFileCommand` "file takes exactly one sentence"
- `cmd/factory/plugin_test.go` `TestPluginDir` "file with no plugin fails before any session"
- `internal/brief/brief_test.go` `TestProjectBrief`
- `steps/steps_test.go` `TestTheItemStepTakesAFreeID` "T-003 AC-2: the rendered step tells the session to take the id from the adapter's next_id command when it names one, and otherwise from the highest id in items_dir plus one across the base and every branch"

**Not proved by a test.** That a real opus session finds a covering item, writes criteria a test can reach and opens the pull request; the fake session only writes and pushes one item.

## 21. An item's criteria are judged before a plan is spent on it

**Trigger.** An item with criteria, its dependencies done, reads `ready` (no branch) or `claimed` (a branch, no plan, no work), and the adapter's `judges` includes `spec` (the default).

**Steps.**

1. `Engine.Of` reaches the place it would say `ready` or `claimed` and calls `Engine.spec` with the ref the item is read from: the base, or the branch. `Engine.Verdict` reads `judgments/spec.md` there. With none, or one whose `sha` is not a prefix of the item file's blob at that ref (`Engine.current`), the state stays and its next is `sf-judge-spec`, with a note. Every kind goes there, bugs and chores included (D-036 §4).
2. `factory brief <ID>` (or `factory step`, or `/sf-judge-spec`) briefs an opus session. It claims the item (`factory claim`), checks the item against the five rubric points (testable from outside, one session's worth, scope in and out, no open call, within the vision), and writes the verdict with `sha` from `git hash-object` of the item after the claim commit, the points in a table and one `- ` line per finding. It commits only the verdict and pushes.
3. `runner.Step` reads a fresh engine. `claimed` is in the judge's `to`, but the step counts as advanced only once `sf-judge-spec` is no longer next (D-037): a judge that wrote no verdict, or a stale one, is resumed and then stuck.
4. A current `pass` keeps `ready` or `claimed` with the usual next, `sf-plan` or `sf-build`. A current `owner` is `needs-owner`. A current `fail` is `unready`, next `sf-revise-item`, its findings the notes (at most ten, then a line naming the file).
5. `sf-revise-item` (sonnet) rewrites only the item file from the findings and pushes. The edit changes the blob, so the verdict is stale and the item reads `claimed`, next `sf-judge-spec`: the judge runs again.

With `judges` leaving out `spec`, the item goes to its usual next and any spec verdict is ignored.

**Guarantees.** The engine never grades: it reads `verdict` and `sha` and compares a blob. A broken, stale or unknown verdict counts as none with a note and never fails a command. No new state: `pick` and `NextReady` take a `ready` item as before. An item with no criteria, or a file that does not parse, still goes to the owner.

**Tests.**

- `internal/state/spec_test.go` `TestSpecJudge` "T-008 AC-1: a ready item with no spec verdict at its file's sha goes to the spec judge before sf-plan or sf-build"
- `internal/state/spec_test.go` `TestSpecJudge` "T-008 AC-2: a fail at the item's sha leaves it unready with the findings in its notes and the item step next"
- `internal/state/spec_test.go` `TestSpecJudge` "T-008 AC-3: a pass at the item's sha gives the usual next step, and an edit to the item makes it stale"
- `internal/runner/spec_test.go` `TestAJudgeThatLeavesItselfNextHasNotAdvanced` "a spec judge that only claims leaves the item claimed with sf-judge-spec next: retried, then stuck"
- `internal/runner/spec_test.go` `TestAJudgeThatLeavesItselfNextHasNotAdvanced` "a spec judge that writes a current pass advances to claimed, next sf-build"
- `internal/brief/spec_test.go` `TestSpecJudgeBrief` "a ready item is briefed for the spec judge, which must reach claimed, unready or needs-owner"
- `internal/brief/spec_test.go` `TestSpecJudgeBrief` "a failed item is briefed for sf-revise-item with the judge's findings"
- `steps/steps_test.go` `TestStepsMatchTheGraph`

**Not proved by a test.** Whether a real judge's findings are right, and whether a revision answers them (a session's work). How much the judge saves is measured by two benchmark runs, with and without it, on its first release (D-038).

## 22. A repository runs a step on another model, and a judge is never below its work

**Trigger.** A repository's adapter says `models: {build: {model: sonnet, effort: low}}`, then `bin/factory brief <ID>`, `step` or `run`.

**Steps.**

1. `brief.Build` (and `brief.Project`, for `factory file`) takes the step from `steps.Get` and replaces its `model` and `effort` with the adapter's override for that step name, each field on its own (`Adapter.ModelFor`). `factory brief --json` prints the result.
2. `runner.Step`, and `runner.Run` once before its loop, call `checkModels` before the brief, the worktree or any session: a `models:` key that names no step is refused with the steps listed; every step resolved through the adapter goes to `steps.CheckOrder`, which refuses a step with `judges: <step>` whose model ranks below that step's in `steps.ModelOrder` (haiku < sonnet < opus), naming both. A model outside the order (a full id) is not compared and is logged as a note.
3. `r.claude` passes the resolved `--model` and `--effort`; every run log line records both (`Entry.Model`, `Entry.Effort`).

**Guarantees.** One place sets a step's model for the engine; `brief --json`, the session's argv and the run log agree. A judge set below the work it judges spends nothing: the command fails before a worktree or a session. A skill run by hand and inception keep the frontmatter. The adapter is read from the base, so a change takes effect when it merges (D-006, D-010, D-040).

**Tests.**

- `cmd/factory/models_test.go` `TestModelOverrides` "T-010 AC-1: an adapter's models: entry for build runs the build session on that model and effort, and brief --json reports them"
- `cmd/factory/models_test.go` `TestModelOverrides` "an override with only effort keeps the step's model"
- `cmd/factory/models_test.go` `TestJudgesAreNeverWeaker` "T-010 AC-2: an adapter that sets a judge's model below the step it judges is refused by factory step and factory run, naming both, before any session starts"
- `cmd/factory/models_test.go` `TestJudgesAreNeverWeaker` "a models: key that names no step is refused, naming the steps there are"
- `cmd/factory/models_test.go` `TestJudgesAreNeverWeaker` "a full model id skips the check with a note"
- `steps/order_test.go` `TestCheckOrder` "T-010 AC-2: a step that sets a judge below the step it judges is refused, naming both"
- `steps/order_test.go` `TestCheckOrder` "the shipped steps keep the order, and every judges: names an item step"
- `internal/runner/models_test.go` `TestTheLogRecordsModelAndEffort` "T-010 AC-3: every run log entry records the model and the effort the session ran with"

**Not proved by a test.** That a real session on the overridden model behaves as one would expect of it; the fake only records its argv.

## 23. A review thread on an open pull request sends the item back to the build

**Trigger.** The owner leaves a comment on a line of an item's open pull request, after `factory pr` has named a head the tests judge passed (scenario 16, step 6).

**Steps.**

1. `Engine.Of` reaches `Engine.openPR`, which would read `shipped`, and calls `Engine.reviewed`. With `forge: github` and online, `cmd/factory`'s `newEngine` set `LookupThreads` to `state.GitHubThreads`: one `gh api graphql` for the pull request's `reviewThreads` (every page of 100, `--paginate`; the last 100 comments of each), resolved ones dropped, and comments from authors that are not `OWNER`, `MEMBER` or `COLLABORATOR`, or from a pending review, dropped (a thread left with none is not listed, unless its last 100 are all a stranger's and it has more: then it routes with a comment saying so), so a stranger's text never reaches a brief.
2. A thread whose last comment's first non-blank line is `factory: fixed in <sha>` or `factory: no change: <reason>` is answered (`state.Answer`). Any other is unrouted: the item reads `commented`, next `sf-build`, with a note counting open and answered threads and one note per unrouted thread (`review thread <id> at <path>:<line>: <author>: <text>`, each comment since its last answer, at most ten threads). `factory status` shows them in DETAIL and `factory brief` under "Where the item stands".
3. The build session fixes each thread test-first, or decides nothing changes, and replies on each with the answer form through `gh api graphql` (`addPullRequestReviewThreadReply`); it never resolves a thread. A fix makes the item `built` (its verdict stale, read from the local branch), next `sf-judge-tests`; answers alone leave it `shipped`. `runner.Step` counts the build done at either (`to: [built, shipped]`).
4. The judge passes the new head (`verified`, the body still names the old one), and ship's `factory pr` pushes and updates the same pull request, so the item reads `shipped`, or `commented` again when a thread was written meanwhile (ship's `to` holds both).

Offline, with `forge: none`, or when the lookup fails (a note), the item reads `shipped` as before. A thread the reviewer resolves is gone on the next read; one answered and never resolved stays counted as answered.

**Guarantees.** The engine never grades a reply: it reads the first line's form, not whether the sha exists or the reason is good, and the reviewer judges that. Nothing blocks the merge; a merged pull request releases the branch as before. Only the form, not the author, tells an answer, since the owner and the sessions share one account (D-043).

**Tests.**

- `internal/state/review_test.go` `TestReviewThreads` "T-023 AC-1: an open pull request with an unrouted thread reads commented, next sf-build, and its notes count open and answered threads; with none unrouted it reads shipped; with no thread lookup it reads shipped"
- `internal/state/review_test.go` `TestReviewThreads` "T-023 AC-2: a thread whose last comment is an answer counts as answered and does not route; a comment after the answer routes it again; a resolved thread is not counted"
- `internal/state/review_test.go` `TestReviewThreads` "T-023 AC-5: an unrouted thread on a head no passing verdict covers, or that factory pr has not named, does not route"
- `cmd/factory/review_threads_test.go` `TestReviewThreadsOnTheBinary` "T-023 AC-1: factory status shows a commented item and counts its open and answered threads; with --offline, or forge none, it reads shipped"
- `cmd/factory/review_threads_test.go` `TestReviewThreadsOnTheBinary` "T-023 AC-3: factory brief for a commented item carries each unrouted thread's file and line, author and text" (a stranger's comment and a stranger's answer dropped)
- `steps/steps_test.go` `TestTheBuildAnswersReviewThreads` "T-023 AC-4: the rendered build step tells a session sent back by review to answer each thread with factory: fixed in <sha> or factory: no change: <reason>, and to leave resolving to the reviewer"
- `internal/runner/runner_test.go` `TestAReviewRound` "T-023 AC-7: a build started at commented counts done at built or shipped, and a ship started at verified counts done at shipped or commented; neither is retried"

**Not proved by a test.** The real GitHub answer's shape beyond the fake's (the query was read against GitHub's schema, not run here), the build session's fixes and replies, and that a session leaves resolving to the reviewer (prose in the step, never a check).

## 24. A branch that no longer merges into the base sends its item back to ship

**Trigger.** Another pull request merges into the base, and an item whose pull request is open no longer merges into the base's new tip.

**Steps.**

1. `Engine.Of` reaches `Engine.openPR` and `Engine.reviewed` (scenario 23). Where they say `shipped`, `Engine.conflicted` runs `git merge-tree --write-tree --name-only --no-messages -z <base> <ref>` (the full base ref and the branch the engine reads, a local one strictly ahead of its remote included). Exit 0 leaves `shipped`. Exit 1 is `conflicted`, next `sf-ship`, with a note `conflicts with <base> in <paths>` (at most ten, then a count). A conflict only in `items_dir` counts too: the pull request cannot merge either. Any other failure is a note, `could not merge-tree with <base>: …`, and the item stays `shipped`.
2. `commented`, `built`, `refuted` and `verified` keep their state when the branch also conflicts: each of those rounds ends in a ship, whose gate merges the base (D-044 §2).
3. `factory step <ID>` (or `factory run`) runs `sf-ship` from `conflicted` (its `from` names it). Step 1's gate merges the base and stops on the conflict; the session resolves it, commits and runs the gate again. Step 2 reads `factory state`: a resolution only in `items_dir`, or with no tests judge, ships again and ends `shipped` (outcome `advanced`); with the judge running, a resolution outside `items_dir` makes the tests verdict stale (D-041 §2), the item reads `built`, and the runner logs `sent back` (ship's `back: [built]`, D-024), so the judge runs next.

4. Whatever the state, an item with an open pull request and work carries how many of the base's commits its gate record has not seen: `Engine.gateBehind` reads `gate.md`'s `sha` on the branch and counts `git rev-list --count <sha>..<base>`. `factory status` shows `gate ran <n> commits behind <base>` after the pull request's URL, and `status --json` has `gate_behind`. At the base's tip, with no record, or with a sha that names no commit, neither shows. A base that moved without a conflict routes nothing; T-025 gates the base's tip.

**Guarantees.** Read from git alone: no call to the forge beyond the pull request lookup every open pull request already has, and nothing stored. It routes; it blocks nothing, and the owner can still merge, or resolve on the forge. A git error never routes.

**Tests.**

- `internal/state/conflict_test.go` `TestAConflictWithTheBase` "T-024 AC-1: an item that would read shipped whose branch conflicts with the base's tip reads conflicted, next sf-ship, with no call to the forge; a clean one reads shipped"
- `cmd/factory/gate_behind_test.go` `TestGateBehind` "T-024 AC-2: status and status --json show how many base commits an open pull request's gate record has not seen, and nothing at the base's tip, with no record, or with a sha that names no commit"
- `internal/runner/runner_test.go` `TestAShipFromAConflict` "T-024 AC-3: factory step on a conflicted item runs the ship step and counts it done at shipped, or sent back at built when the resolution changed files outside items_dir and the tests judge runs"
- `steps/steps_test.go` `TestTheShipStepStartsFromAConflict` "T-024 AC-3: the ship step starts from conflicted, and its step 1 tells the session the gate's merge meets the conflict and step 2 decides whether the resolution goes to the tests judge"

**Not proved by a test.** The ship session's own resolution of a real conflict (a session's work), and git older than 2.38 (the read fails, a note).

## 25. The base's tip is gated after a merge and carries a `factory/gate` status

**Trigger.** The owner, a routine or a hook runs `factory gate --base` in a checkout of the repository, after pull requests merged (nothing in the engine schedules it, D-019 §1).

**Steps.**

1. `factory gate --base` (`internal/tools/basegate.go`, `gateBase`; `gate`'s `Args` check takes one item id or `--base`) needs a remote-tracking base; it fetches the base's remote from the checkout `factory` runs in (`env.Here`), resolves the base's tip, and takes `commands.gate` (required) and `commands.smoke` from the adapter at the tip (`tipCommands`; the loaded one's when the tip has none).
2. It makes a detached worktree at the tip in the temporary directory (`baseTree`, `factory-gate-base-*`; the repository's `post-checkout` hook runs there), runs `commands.gate` with `/bin/sh -c` there (`runShell`), then `commands.smoke` when set, and prints each one's command, sha, result, exit and last 30 lines (`tailBlock`), or that no smoke is declared.
3. With `forge: github` it posts `factory/gate` on the tip (`github.postStatus`, the call `pr` makes): `success` or `failure`, description `<result> at <sha7>: <command>`, no `target_url`. With `forge: none` it says no status is posted and the forge is not read.
4. On a red tip with `github` it walks `tip~1` to `tip~20` on the first parent (`walkBase`, `baseWalk`), reading each one's combined status (`github.gateState`), and prints the newest with a `factory/gate` success and the merges since, or that none is green within 20 and the merges among them. A failed read ends the walk and is printed.
5. The scratch worktree is removed with `git worktree remove --force` on every path out; it exits 1 on a red gate command (the smoke never changes it) or a refused post.

**Guarantees.** No local branch, the checkout's HEAD or files, or the registered worktrees change; only the fetch moves remote-tracking refs; no global `git worktree prune` runs. Nothing is committed or pushed. The engine reads no status: what `gate --base` reads is printed and changes no item's state (D-045 §3, D-022 §2). An adapter's override of `gate` is called with `--base` too (`tools.ArgsOf`). `--offline` does not stop it calling `gh`, as for `pr`.

**Tests.**

- `cmd/factory/basegate_test.go` `TestGateBase` "T-025 AC-1: factory gate --base runs the gate at the fetched tip in a scratch worktree, prints the command, the sha, the result and the last lines, and leaves branches, the checkout and the worktrees as they were"
- `cmd/factory/basegate_test.go` `TestGateBase` "T-025 AC-1: a declared smoke runs after the gate at the same tip and is printed; a failing smoke with a passing gate exits 0"
- `cmd/factory/basegate_test.go` `TestGateBase` "T-025 AC-1: with no smoke declared, the output says so"
- `cmd/factory/basegate_test.go` `TestGateBase` "refuses with no gate command, and refuses another argument"
- `cmd/factory/basegate_test.go` `TestGateBase` "the gate and smoke commands come from the adapter at the fetched tip, not the one read before the fetch"
- `cmd/factory/basegate_test.go` `TestGateBase` "an adapter's override of gate is not run for an item the engine does not know"
- `cmd/factory/basegate_test.go` `TestGateBase` "factory gate with an unknown item still fails as the engine says"
- `cmd/factory/basegate_test.go` `TestGateBase` "T-025 AC-2: with forge github it posts factory/gate on the fetched tip, success or failure with the command in the description; with forge none it calls no gh"
- `cmd/factory/basegate_test.go` `TestGateBase` "a refused status post exits 1 after printing the result"
- `cmd/factory/basegate_test.go` `TestGateBaseWalk` "T-025 AC-3: on a red tip with forge github it walks back at most 20 first-parent commits, names the newest with a factory/gate success, and lists exactly the merges above it"
- `cmd/factory/basegate_test.go` `TestGateBaseWalk` "T-025 AC-3: with no green tip within 20 it says so and lists the merges among the tip and the 20, none deeper"
- `cmd/factory/basegate_test.go` `TestGateBaseWalk` "T-025 AC-3: a failed status read ends the walk, is printed, and the merges walked so far are listed; the exit stays 1"
- `cmd/factory/basegate_test.go` `TestGateBaseWalk` "T-025 AC-3: a history shorter than 20 says the walk reached the root"
- `cmd/factory/basegate_test.go` `TestGateBaseWalk` "T-025 AC-3: a green tip, or forge none, walks nothing"

**Not proved by a test.** The real `gh` and GitHub's combined status (the tests put a fake first on `PATH`); a killed run leaving its scratch worktree registered (`git worktree prune` clears it once the directory is gone, but also drops any other such worktree); running it after each merge, which is the operator's.

## 26. The runner runs a step's before and after tools around its session

**Trigger.** `bin/factory step T-1` on a ready feature whose next step is `sf-plan`, which lists `before: [claim]`; or any step a later item gives `after:` tools.

**Steps.**

1. `runner.Step` builds the brief once to resolve the step. Its `before:` names run in order, each through `runner.Runner.Tools` (the registry `factory <tool> <ID>` uses: the adapter's override, a `factory-tool-<name>` on `PATH`, the built-in; factory's commands shadow) with the item's id and a fresh engine, output on the progress stream.
2. When one fails, the rest do not run and no session starts: the run log gets one entry, attempt 1, `stuck`, zero turns and cost, `error` the tool's (with the last stderr line of a process that exited non-zero), `tools` the runs so far. `factory step` prints the row, then `factory: tool <name>: …`, and exits 1; `factory run` skips the item and goes on.
3. When the tools moved the item to a state the step does not start from, no session starts: `advanced` at a `to` state with another step next, else `stuck`. Otherwise a fresh engine builds the brief again for the same step: it reads ``- Branch: `feat/T-1-…` ``. The worktree is the one claim made.
4. After each attempt's session, its `after:` names run the same way, before the state is read; a failure stops the list and joins the entry's `error`. The state decides the outcome as in scenario 3; a `retry` resumes the session naming the failed tool and its error.
5. The entry's `tools` holds each run (name, seconds, result, error): the before runs on attempt 1, the after runs on their attempt. `turns` and `cost_usd` are the session's; `factory log` counts steps and retries as without tools.

**Guarantees.** Tools run in the runner, never in `Engine.Of`; the state alone decides. The step library, not the repository, names which tools run and when (`steps.CheckTools` with `tools.ItemTool` in `go test ./steps`); the adapter swaps only what a name runs. The hand-run skill still shows `factory claim $0`. Before tools run once per step, after tools once per attempt.

**Tests.**

- `steps/steps_test.go` `TestStepToolsAreKnown` "T-014 AC-7: a step listing a tool the registry does not know in before: or after: fails, naming the step and the tool"
- `internal/runner/around_test.go` `TestBeforeTools` "T-014 AC-1: a step listing before: [claim] has the runner claim first: the branch is there when the session starts, and its brief says so"
- `internal/runner/around_test.go` `TestBeforeTools` "T-014 AC-2: a failing before tool stops the list and no session starts; the step fails naming the tool, logged stuck with zero turns"
- `internal/runner/around_test.go` `TestBeforeTools` "a before tool that moves the item off the step's from states starts no session: advanced at a to state, else stuck"
- `internal/runner/around_test.go` `TestBeforeTools` "a failing before tool under factory run skips the item and the run goes on"
- `internal/runner/around_test.go` `TestAfterTools` "T-014 AC-3: after: [gate, evidence, pr] run in order after the session and before the state is read; the entry lists them in order"
- `internal/runner/around_test.go` `TestAfterTools` "T-014 AC-4: a failing after tool stops the list; the entry's error and factory step's output name it and its error"
- `internal/runner/around_test.go` `TestAfterTools` "T-014 AC-5: a failing after tool and a short state: the resumed prompt names the tool and its error; a reached state: advanced, the error kept"
- `internal/runner/around_test.go` `TestAfterTools` "T-014 AC-6: turns and cost are the session's; every tool run is on its attempt's entry; factory log counts as without tools"
- `cmd/factory/around_test.go` `TestToolsAroundTheSession` "T-014 AC-8: factory step on a ready item with no branch claims before the plan session; the hand-run skill still shows the claim"
- `cmd/factory/around_test.go` `TestToolsAroundTheSession` "T-014 AC-2: factory step whose before tool fails prints the tool and its error, exits non-zero, and logs it stuck with no session"

**Not proved by a test.** A real step with `after:` tools through the binary: no step in the library lists any yet, so AC-3 to AC-6 are proved on `runner.Step` with `stepOverride`, `r.Out` standing for `factory step`'s progress output.

## 27. A retrospective reads the run log and the outcomes and files what it finds

**Trigger.** `bin/factory --allow-cmd gh --allow-cmd factory retro` in the main checkout, or `/sf-retro` run by hand in Claude Code.

**Steps.**

1. `cmd/factory` loads the adapter and builds the engine, finds the plugin (`withPlugin`), and renders `factory log` and `factory log --outcomes` into text with the functions those commands print with (`retroReports`); offline or with `forge: none` the outcomes have no pull requests, as `log --outcomes`.
2. `runner.Retro` takes the local date, fetches, lists `docs/retros/` on `origin/docs/retro-<date>` (nothing when the branch is absent), renders the `retro` step with `brief.Project` and appends both reports fenced verbatim, with a line for each one that printed no row.
3. One opus session at medium effort runs in the main checkout. It asks the step's questions of the rows, reads a transcript under `.git/factory/sessions/` where a row needs it, files each finding that needs work with `factory file` (at most five; the rest listed with their sentence), adds a worktree for `docs/retro-<date>` from that branch or the base, writes `docs/retros/<date>.md` (or `-2`, `-3`, …) and any gotcha, commits, pushes, opens the pull request and removes the worktree.
4. `runner.Retro` fetches and lists the branch again. A path that was not there before is success: the run log reads `-` `retro` `advanced` and `factory retro` prints the path. Anything else is stuck, logged, and an error.

**Guarantees.** A retrospective is judged by what origin holds afterwards, not by its report. It pushes nothing to the base: the owner merges its branch. The engine reads no retrospective as state and gains no rule from one: each finding is an item, a gotcha, or a written reason for neither (D-001, D-050). The main checkout's working tree is left as it was.

**Tests.**

- `steps/steps_test.go` `TestSkillsInSync` "T-026 AC-1: skills/sf-retro/SKILL.md is generated from steps/retro.md, and go test ./steps fails when they differ"
- `cmd/factory/retro_test.go` `TestRetroCommand` "T-026 AC-2: the prompt factory retro gives its session holds factory log's and factory log --outcomes' output, and says which is empty"
- `internal/runner/retro_test.go` `TestRetroReadsANewFile` "T-026 AC-3: factory retro runs the step in the main checkout and succeeds only when the engine afterwards reads a new retrospective file on the docs/retro-<date> branch"
- `internal/runner/retro_test.go` `TestRetroReadsANewFile` "the prompt holds both reports verbatim and a line for each that is empty"
- `cmd/factory/retro_test.go` `TestRetroCommand` "T-026 AC-3: factory retro prints the new file and exits 0; a session that leaves none exits 1"
- `cmd/factory/retro_test.go` `TestRetroCommand` "retro takes no argument"

**Not proved by a test.** That a real opus session finds causes in the rows, files sensible items and writes a useful file; the fake session only writes and pushes one file. The nested `factory file` calls, which the fake never makes.

## Planned scenarios (not built yet)

| Scenario | Changes | Items | Decisions |
|---|---|---|---|
| A repository runs the ship step's known parts as tools, and the session only reviews and fixes | The ship step lists `after:` tools, with a design for the review between gate and pr (the runner's lists are scenario 25; the tools 12 and 17) | a later item, after T-014 | D-007, D-047 |
| `factory run` steps independent items in parallel within one budget | `runner.Run`, `pick` | T-006, parked | D-019 |
| kaze-webapp and studiolo run their process through the factory | Their adapters, with the binary and plugin installed (scenario 14) | studiolo in M1, kaze-webapp in M2 | D-014, D-019 |
| A brief names what to read for its step and its item, not every document | The adapter's `read_first` by step and by section; the plan's read list | T-021 | D-019 |
