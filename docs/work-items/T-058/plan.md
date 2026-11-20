# T-058 plan: factory claim and the runner run the adapter's `commands.worktree` in each fresh item worktree, so a session starts in a tree its gate can pass in

## Owner questions

None.

## Answers taken

- **`commands.worktree` and how it runs** (D-081 §1, §2): in the worktree `git worktree add` just made, `/bin/sh -c`, `FACTORY_SOURCE` the checkout's absolute path, `{source}` replaced by `"$FACTORY_SOURCE"`; it copies or links only from the same machine's checkout, never commits or prints contents. This item changes none of that; it only adds callers.
- **D-081 §3 left claim and the steps out "for a follow-up item"**: this is that item. The new decision drafted below supersedes §3 alone; §1 and §2 hold.
- **Running a repository's command from a tool is not a check or a grade** (D-001, D-045): the claim and the runner run the command and report its exit, as `factory gate` runs the gate; nothing reads the tree afterwards. The process view's invariant "the engine runs no repository command" is about the state function, which stays untouched: the command runs in `internal/tools` (claim, `tools.Worktree`) and the runner, never in `state`.
- **The command line comes from the adapter the engine read from the base** (D-010): `env.Engine.Adapter` in claim, `e.Adapter` in the runner, never the checkout's, so an unmerged branch cannot change what runs (`--config` aside, as for every command).
- **A failing before tool stops the step with outcome stuck, and `factory run` goes on to the next item** (D-047 §2): the worktree command's failure is routed the same way (see the draft decision).
- **No timeout** (agent's choice, drafted below): the item left it to the plan.
- **No owner question**: no call here changes scope, safety beyond D-081 §2, privacy, money or anything outside the repository (D-005); every open call is an agent's choice below.

## Facts

- `tools.Worktree` makes or reuses the item's worktree: `internal/tools/worktree.go:24`; it reuses an existing path as it is at `:36`, and adds one with `git worktree add` in three shapes at `:44` (detached), `:49` (existing local branch), `:51` (`--track -b`, a new local branch tracking the remote) and `:53` (`--no-track -b`, a new branch from the base). It takes no environment today, and the main worktree it places from is `mainWorktree(root)` at `:31`.
- Its only callers outside tests: `internal/tools/claim.go:147` (`factory claim`, in the branch where no directory exists yet) and `internal/runner/runner.go:1350` (`Runner.worktree`, called once per step at `runner.go:360`). Its only test caller: `internal/tools/worktree_test.go:35`.
- claim's `undo` for a new worktree (remove it, delete the branch) is set only after `Worktree` returns (`claim.go:150`), so a `Worktree` that fails must clean up after itself; claim then returns its error with nothing left (`claim.go:147-148`). When the directory already exists, claim switches the runner's detached worktree onto the branch (`claim.go:123-136`) and never calls `Worktree`: that is a reuse, and the command must not run there.
- claim refuses a local branch no pushed claim names (`claim.go:141-143`), so a claim that left a local branch behind would block the next one: AC-4's "no local branch" is load-bearing.
- The adopt check runs the command: `internal/runner/adopt.go:248` (`adoptGate`), `{source}` replacement at `:266`, `FACTORY_SOURCE` from `filepath.Abs(r.Root)` at `:261`, the error `commands.<name> (<line>): <err>\n<tail>` at `:269`. `shellIn` at `:278` (the environment cut to PATH's absolute entries, `WaitDelay` `adoptGateDelay` = 10 s at `:41`, an `ErrWaitDelay` after exit 0 counted as success at `:298`), `lastLines` at `:305`, `adoptTail` = 40 at `:44`. Neither helper is used anywhere else, tests included.
- `internal/tools/shell.go:50` (`childEnv`) cuts PATH the same way for adapter tool overrides; `shellIn` says it copies that rule. `internal/tools` cannot import `internal/runner` (runner imports tools: `docs/architecture/development-view.md`, Package dependencies), so the shared helper must live in `internal/tools`.
- `factory gate` has no timeout either, only a `WaitDelay` (`internal/tools/gate.go:98`, `:110`); no repository command the factory runs has a timeout today.
- The runner's before tools: `runner.go:301` runs them; a failure logs one `stuck` line with `Error: terr.Error()` and returns `&ToolError{Err: terr}` (`:303-313`); `factory run` skips the item and goes on for a `ToolError` (`:782-787`), and returns (ending the run) on any other error (`:789-791`).
- A `Runner.worktree` failure today records a run-log line only when before tools ran (`runner.go:360-366`, `if before != nil`), and returns a plain error, so it ends `factory run`. A step with no before tools (ship, judge-tests, judge-questions: `steps/*.md` `before:`) whose branch has no local worktree yet (another clone, or a removed worktree) reaches `tools.Worktree` here, so AC-6 needs that line recorded on every path.
- `runTools` appends stderr's last line to an error that wraps `*exec.ExitError` (`runner.go:545-549`); a worktree error built with `%w` around the shell's exit error would get that line twice.
- Steps whose before tools include `claim`: plan, build, judge-spec, revise-item (`steps/plan.md:10`, `steps/build.md:9`, `steps/judge-spec.md:9`, `steps/revise-item.md:9`). For those, on an item with no branch, claim makes the worktree (on the new branch), and `Runner.worktree` reuses it.
- `factorytest.ClaimRepo(t, yaml, items)` writes the adapter on the base with the given YAML appended (`cmd/factory/internal/factorytest/claim.go:18-29`), and `ToolsRun` runs the command in process with the test's own environment (`factorytest/tools.go:36-43`); `cmd/factory/sessiontest/around_test.go:14` (`aroundFake`) is a fake `claude` that records where it ran, and `:55` passes an adapter with `--config`.
- The adopt check's own tests (`internal/runner/adopt_test.go:21-23`, "T-036 AC-2" at `:162`) cover `{source}`, `FACTORY_SOURCE` and a failing worktree command; they must pass unchanged after the refactor.
- Docs that say the command runs only in adopt: `docs/architecture/logical-view.md:169` ("Only `factory adopt`'s check runs it today"); `docs/architecture/process-view.md:104`, `:111` (the sequence) and the failure table (`:188` on); `docs/architecture/physical-view.md:46` (item worktrees "made by `tools.Worktree`") and `:67`; `docs/architecture/development-view.md:51-52` (tools, runner rows) and `:119` (`factory claim`'s row); `docs/architecture/scenarios/12.md` step 5 (claim makes the worktree through `tools.Worktree`).

## Stages

### Stage 1: `tools.Worktree` runs `commands.worktree` in a worktree it makes, and claim proves it

Proves **AC-1, AC-4, AC-5**.

Changes:

- `internal/tools/worktree.go`: `Worktree(root string, a *adapter.Adapter, env []string, id, branch string)`. After `git worktree add` succeeds, when `a.Commands["worktree"]` is not empty, run it through the new helper with `FACTORY_SOURCE` the absolute path of the main worktree (`mainWorktree(root)`, made absolute). On failure: `git worktree remove --force -- <path>`, and `git branch -D <branch>` when this call made the branch (the `--track -b` and `--no-track -b` shapes, never the existing-local-branch one); return the helper's error. The reuse path (`:36`) runs nothing.
- A new `internal/tools/worktreecmd.go` (name the build's choice) with the shared pieces moved from `adopt.go`: `ShellIn(env []string, dir, line string, extra ...string) (string, error)` (as `shellIn`, its 10 s `WaitDelay` kept), `LastLines(s string, n int) string`, a `TailLines = 40` constant, and `WorktreeCommand(env []string, a *adapter.Adapter, source, dir string) error`, which is a no-op for an empty line and otherwise returns `commands.worktree (<line>): <err as %v>\n<last 40 lines>`.
- `internal/runner/adopt.go`: `adoptGate` uses `tools.WorktreeCommand` for `worktree` and `tools.ShellIn`/`tools.LastLines` for `gate`, with the same messages; `shellIn`, `lastLines`, `adoptTail` and `adoptGateDelay` go. Adopt keeps `filepath.Abs(r.Root)` as its source (the item keeps adopt's behaviour).
- `internal/runner/runner.go:1350`: passes `r.Environ` (the compile fix; stage 2 adds the routing and its tests).
- `internal/tools/claim.go:147`: passes `env.Environ`; the doc comment on `Run` says a new worktree is filled by `commands.worktree`.
- `internal/tools/worktree_test.go`: the new argument.
- Tests, in `cmd/factory/claimtest/claim_test.go` (or a new `worktreecmd_test.go` there), each from outside with `ClaimRepo` and `toolsRun`:
  - "T-058 AC-1": adapter `commands: {worktree: "ln -s {source}/.venv .venv"}`; `.venv/` in the checkout (in `.gitignore` committed on the base, so the checkout stays clean for `claimCheckout`); after `factory claim T-1`, `<wt>/.venv` resolves (`filepath.EvalSymlinks`) to the checkout's `.venv`. Also a command writing `$FACTORY_SOURCE` and `pwd -P` to a file outside the tree, checked against the checkout's absolute path and the worktree.
  - "T-058 AC-4": `commands: {worktree: "echo first; echo last-line; exit 3"}`; `factory claim T-1` exits non-zero, stderr names `commands.worktree`, the line and `last-line`; afterwards no directory at the worktree path, `git worktree list` lacks it, no `refs/heads/feat/T-1-…`, nothing on origin; the adapter then changed on the base to a counting command (`echo x >> <tmp>/count`) and a second claim succeeds with `count` holding one line.
  - "T-058 AC-5": adapter with `commands: {gate: "echo x >> <tmp>/gate"}` and no `worktree`; claim, claim again: the worktree is made and reused as before and `<tmp>/gate` does not exist. The existing `TestClaim` subtests pass unchanged.
- Views in the same commit (D-008): logical-view `commands` row (claim and the runner run it in each worktree they make; adopt's check too); process-view sequence line `:111` and claim line `:104`, plus a failure-table row ("`commands.worktree` exits non-zero when a worktree is made": claim exits 1 with the line and tail, worktree and new branch removed; a step logs stuck, no session; run goes on; recovery: fix the command or the checkout, run again); physical-view `:46`; development-view `:51`, `:119`; scenario 12 step 5; and a new `docs/architecture/scenarios/T-058.md` naming these tests (and stage 2's once they exist). The decision file below and the gotcha (see For the build session).

Leaves alone: the state function, filing, judge and `gate --base` worktrees (`onbase.go`), the runner's error routing (stage 2), the adopt check's behaviour.

### Stage 2: the runner hands a session only a filled worktree, and logs a failure as stuck

Proves **AC-2, AC-3, AC-6**.

Changes:

- `internal/runner/runner.go:360-366`: a `Runner.worktree` error records one `stuck` line on every path (with the before tools' runs when they ran, none otherwise), its `Error` the worktree error, and returns `&ToolError{Err: err}` so `factory step` exits 1 and `factory run` skips the item and goes on (see the draft decision). No session starts.
- Nothing else in the runner: when a before `claim` runs, the command runs inside claim (stage 1), its error is the tool's, and the existing `:303-313` path already logs stuck and returns a `ToolError`.
- Tests in `cmd/factory/sessiontest/` (new `worktreecmd_test.go`, the `around_test.go` setup: `plugRepo`, `aroundFake`, `--config` adapter, `--offline`):
  - "T-058 AC-2": `commands.worktree` writes `pwd -P` to `<tmp>/ran` and creates `<wt>/.ready`; the fake `claude` records `test -e .ready` and its own `pwd -P`; `factory step T-1` on a ready feature (plan, claim before it): the session ran in the worktree the command ran in, and `.ready` existed when it started. A second case for the no-claim path: an item whose branch is pushed (claim, then `git worktree remove` of its worktree) and a step without claim before it (pick one the fixture can reach, e.g. ship or judge-tests from a built branch, or the plan step's own path when the worktree was removed), so `Runner.worktree` makes the tree; the build picks whichever the fixture reaches with the least setup and says which.
  - "T-058 AC-3": `commands.worktree: "echo x >> <tmp>/count"`; `factory claim T-1`, then `factory claim T-1` again, then `factory step T-1`: `<tmp>/count` has one line.
  - "T-058 AC-6": `commands.worktree: "echo noise; echo tail-line; exit 3"`; `factory step T-1` exits non-zero, stderr names `commands.worktree`, `exit status 3` and `tail-line`; the fake `claude` never ran (no `prompt` file); the run log (`<git-common-dir>/factory/runs.jsonl`, read as the other sessiontests do) has one line for the step with `outcome: stuck` and an `error` holding the line, `exit status 3` and `tail-line`; no worktree directory left; then with the command changed to the counting one, the next `factory step T-1` runs it once in a new worktree and starts the session.
- process-view: the sequence's `tools.Worktree` line names the stuck path; the T-058 scenario lists these tests.

Leaves alone: retries, after tools, and the other `noSession` paths.

## Decisions to record

Take the next free id with `make next-id P=D` when writing it; the build writes one file, status `proposed` (under `merge: self` the owner judge judges it on the branch).

**D-NNN — `factory claim` and the runner run `commands.worktree` once in each item worktree they make, never in one they reuse, and a failure removes what they made**

- Origin: T-058; the agent's choice in each part.
- Context: D-081 §3 left claim and the item steps out of `commands.worktree`, to be run by hand; `factory run` has nobody to run it, so its sessions start in a tree whose gate cannot pass (bugbunny-sim's adoption, T-057).
- Decision:
  1. `tools.Worktree`, which `factory claim` and the runner both call, runs `commands.worktree` right after `git worktree add` makes the item's worktree, as D-081 §1 says (in it, `/bin/sh -c`, `FACTORY_SOURCE` the main worktree's absolute path, `{source}` read as `"$FACTORY_SOURCE"`, the environment cut as for a tool). A worktree that exists is reused as it is and the command does not run, so nothing a person or a session changed in it is overwritten (agent's choice).
  2. When the command exits non-zero, `tools.Worktree` force-removes the worktree it made and deletes a branch it made for it (never one that existed), so the next attempt makes the tree again and runs the command again; a half-filled tree never reads as one to reuse (agent's choice).
  3. The error is `commands.worktree (<line>): <exit>` and the output's last 40 lines, nothing more; it is what claim prints and what the runner logs as the stuck line's `error`. A command that prints a secret is the repository's bug; the tail bounds what reaches the run log (D-081 §2 holds) (agent's choice).
  4. In the runner, a worktree failure is a before tool's failure (D-047 §2): one `stuck` line, no session, `factory step` exits 1, `factory run` skips the item and goes on, on every path, before tools or none (agent's choice).
  5. No timeout: a command that hangs holds the claim or step as a hanging gate does (`factory gate` has none); only the 10 s `WaitDelay` after the shell exits is kept, as adopt's check had. A timeout is a later item if a repository needs one (agent's choice).
  6. The filing, judge and `factory gate --base` worktrees do not run it (T-058's scope).
  7. Adopt's check and this share one helper in `internal/tools` (`WorktreeCommand`, `ShellIn`); adopt's behaviour is unchanged.
- Consequences: an adopted repository's sessions start in a filled tree; the by-hand step D-081 §3 named goes away. A slow command slows every first step on an item. A repository that wants a fresh fill deletes the worktree.
- Supersedes: D-081 §3 (claim and the item steps are no longer out of scope, and "the engine's worktree code stays unchanged" no longer holds); D-081 §1 and §2 stand.

## Verification

- `make test-fast` while working; `go test -count=1 ./internal/tools ./internal/runner` (stage 1: the adopt tests, `TestWorktreePlacesFromTheMainWorktree`).
- Stage 1: `go test -count=1 ./cmd/factory/claimtest -run 'TestClaim|T-058'` (about a minute); the T-058 AC-1, AC-4, AC-5 subtests pass, existing `TestClaim` and `internal/runner` `TestAdopt` pass unchanged.
- Stage 2: `go test -count=1 ./cmd/factory/sessiontest -run 'T-058|TestToolsAroundTheSession'`; AC-2, AC-3, AC-6 pass, `TestToolsAroundTheSession` unchanged.
- Both: `grep -rn 'T-058 AC-' --include='*_test.go' .` names AC-1 to AC-6, each once in a declaration; `make check` green (lint, every test, the architecture test for the new scenario file and the views).
- Manual (optional, no money): in a scratch clone with `commands: {worktree: "ln -s {source}/.venv .venv"}`, `bin/factory claim T-1`, then `ls -l ../<repo>-worktrees/T-1/.venv`.

## For the build session

- **`factory step` and `factory run` take `claim` as a before tool on plan, build, judge-spec and revise-item**, so on those steps the command runs inside claim, not in `Runner.worktree`; AC-6's run-log line on that path comes from the existing before-tool branch (`runner.go:303-313`). The path through `Runner.worktree` is only for steps with no claim before them on an item with no local worktree. Test both if the fixture allows; AC-6's subtest needs only one, but the `before != nil` guard at `runner.go:362` must go either way.
- **Build the error with `%v`, not `%w`, around the shell's `*exec.ExitError`**: `runTools` appends stderr's last line to any error wrapping one (`runner.go:545-549`), which would print the tail's last line twice.
- **Claim's `undo` is not set when `Worktree` fails** (`claim.go:147-150`): the cleanup must be inside `Worktree`, and must delete only a branch that call made (the `-b` shapes), never `refs/heads/<branch>` that existed before (`worktree.go:49`).
- **`ClaimRepo`'s checkout must stay clean** for `claimCheckout`: commit a `.gitignore` with `.venv/` on the base before making `.venv`, or the AC-1 test fails on the checkout's `status --porcelain`.
- **Put temporary paths in the adapter line, not the environment**: `toolsRun` runs in process and the shell sees the test's environment cut to absolute PATH entries; a variable the test sets is not passed unless it is in the process environment. Quote the paths (`t.TempDir()` on macOS is under `/var/folders/…`, no spaces, but quote anyway).
- **`FACTORY_SOURCE` is the main worktree** (`mainWorktree`), not the directory `factory` runs in: from a linked worktree, `.venv` is linked from the main checkout. Adopt keeps `filepath.Abs(r.Root)`. Say this in the decision and the logical view.
- **New gotcha for `docs/gotchas.md`** (the build writes it): "A worktree that exists is never filled again. `commands.worktree` runs only when `tools.Worktree` makes the tree; a worktree made before T-058, or by hand, or one whose checkout's `.venv` moved, is reused as it is. To refill, `git worktree remove` it (after saving its work) and run the step again."
- **Stale docs to fix in stage 1**: `docs/architecture/logical-view.md:169` "Only `factory adopt`'s check runs it today"; the others listed under Facts. D-081 itself is not edited (append-only); the new decision's Supersedes names its §3.
- **T-057 should carry `depends_on: [T-058]`** for its AC-16 (the item's Notes); that is an edit to T-057's own branch, not this item's: leave it to T-057's session, and say so in ship-notes.

## Read first

- `docs/architecture/process-view.md#one-step`
- `docs/architecture/process-view.md#failure-and-recovery`
- `docs/architecture/process-view.md#for-the-next-milestones`
- `docs/architecture/development-view.md#package-dependencies`
- `docs/architecture/development-view.md#commands-and-the-code-behind-them`
- `docs/architecture/logical-view.md#the-adapter`
- `docs/architecture/scenarios/12.md`
- `docs/architecture/scenarios/T-036.md`
- `docs/decisions/D-081.md`
- `docs/decisions/D-047.md`
- `docs/gotchas.md#writing-tests`
