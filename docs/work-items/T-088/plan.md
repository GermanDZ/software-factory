# T-088 plan: factory run runs the adapter's sweep command at the start of each round, so a merged item's worktree and branches are removed even in a run that claims nothing

## Owner questions

None.

## Answers taken

- **The sweep deletes merged item and filing branches on the origin**, only when the item reads `done` on the base, the branch's tip is an ancestor of the base, and the adapter names `commands.sweep`: answered by the owner judge on 2026-12-01 (`docs/work-items/T-088/judgments/owner.md`, `verdict: answered`), as not one of D-054 §2's cases. The build writes it as a point of the new decision below.
- **No other call reaches the owner.** Every remaining call is a default with no data loss and no reach outside the repository (D-054 §2): a branch is deleted only when every commit it held is in the base, the push is guarded by a lease on the sha checked (below), a worktree is removed only when `git status` says it is clean and never with `--force`, and the whole of it is opt-in through the adapter. Each is drafted under `## Decisions to record` as the agent's choice.
- **Where the cleanup lives**: a command the adapter names, which `factory run` runs; the built-in is a tool (D-007, D-018's shape, `Args` with its own `Check`), not a tool override that would sweep every repository by default (the item's Notes, agent's choice, kept).
- **The engine still runs no repository command**: the runner runs `commands.sweep`, as it runs `budget.usage_command` (`internal/runner/pace.go:409-438`) and `tools.Worktree` runs `commands.worktree` (`internal/tools/worktree.go:71-80`); the state function reads nothing new (process view, "Invariants a change must not break": "The engine runs no repository command").

## Facts

The item's line citations were checked; where the code moved, the line here is the current one.

**The run's loop**

- `Runner.Run` is `internal/runner/runner.go:661`; its once-per-run flags are `fetchNoted` and `inboxNoted` (`:670-671`); the loop is `for steps < max` (`:673`).
- Each pass fetches and builds a fresh engine in `r.unpaused` (`:681`, `internal/runner/pace.go:58`); a failed fetch is noted once per run (`pace.go:61-62`). The fetch is `git fetch -q origin`, **without `--prune`** (`pace.go:61`), so `refs/remotes/origin/*` can name branches the forge already deleted.
- Before the first pick it runs `checkModels` (`runner.go:685-689`); then the inbox, only when `again == ""` and the inbox is on (`:690`), a filing ending the pass with `continue` (`:702-704`); then `pick` (`:706-711`) and the break on `no item needs a session` (`:712-714`). A budget or usage wait also ends the pass with `continue` (`:730`, `:750`). So a "round" is one pass of this loop, and a sweep placed right after `checkModels` runs on every pass, the final `no item needs a session` one included.
- The inbox's once-per-run note and stuck entry are the shape to copy: `r.logf("inbox: issues not read (%s)", firstLine(...))` and `r.record(Entry{Time: r.now(), Item: "-", Step: "inbox", Outcome: "stuck", Error: ...})` (`runner.go:1566-1569`). `logf` is `runner.go:274`, `record` `runner.go:1488`.
- `pick` (`runner.go:854-870`) takes an item with a branch whose next is `sf-*`, then a ready item, a proposed decision or a judged one; never a `done` item, so removing a done item's refs cannot change what is picked except through the engine snapshot (next fact).
- An engine is a snapshot of the refs (process view, "Invariants": "A command that commits, fetches or pushes builds a new engine before it reads again"). The sweep pushes and deletes refs, so the runner builds a fresh engine (`r.Engine()`) after running it.

**Running a repository command**

- `adapter.Commands` is the repository's own commands map (`internal/adapter/adapter.go:35-37`); the comment says they are "run by the skills, never by the engine's state function". `commands.worktree` is already run by the engine's tools (`internal/tools/worktree.go:71-80`).
- `tools.ShellIn(given, dir, line, extra...)` (`internal/tools/worktreecmd.go:31`) runs `/bin/sh -c line` in `dir` with the operator's environment, `PATH` cut to its absolute entries, combined output, `WaitDelay` `ShellDelay`; it takes no context and no timeout. `tools.RunCommand` (`:81`) wraps it but formats its error as `commands.<name> (<line>): <exit>`, not AC-4's `sweep: failed (exit <N>): …`, so the runner calls `ShellIn` and reads the code from `*exec.ExitError`.
- `bin/factory sweep` resolves as a relative file path, not through `PATH`, so cutting `PATH` to absolute entries does not stop it; it runs from `r.Root`, the main worktree.
- The runner's `Environ` carries the operator's credentials (sessions hold none, T-041, D-096; the runner's tools push), so a `git push` from the sweep command works under `factory run`.

**Tools**

- The built-ins are `builtIns` (`internal/tools/registry.go:128`); a built-in with arguments other than one item implements `Args()` with a `Check` (`nextID`, `internal/tools/nextid.go:21-39`). `tools.Run` (`registry.go:208`) calls `Check`, and with an id of `""` derives no state.
- `factory <name> …` reaches a tool through `reg.Get(rest[0])` and `tools.Run` (`cmd/factory/internal/cli/cli.go:548-553`); a returned error is exit 1. `Usages["factory"]` lists `gate --base | next-id <PREFIX>` (`cli.go:561`); `sweep` belongs there.
- `Env.Root` is the main worktree; `Env.Here` the checkout `factory` runs in (`registry.go:24-50`, the fields at `:47`).
- `next-id` and `claim` fetch the base's remote with `--prune` and treat a failure as a warning (`nextid.go:51-56`, `claim.go:69`); `remoteOf` (`internal/tools/git.go:43`) names the remote from the full base ref, "" when there is none.
- `git worktree list --porcelain` is read by `worktrees` and `listWorktrees` (`git.go:58`, `:91`).
- `Adapter.WorktreePath(root, id)` is `internal/adapter/adapter.go:566` (the item cites `:526`).
- The claim's branch types are `branchTypes` (`internal/tools/claim.go:26`: feature `feat`, bug `fix`, chore `chore`); the filing branch is `docs/<ID>-file` (`internal/runner/runner.go:1103`, `internal/tools/openpr.go:24`).
- `Engine.BaseItems` holds each item as the base holds it (`internal/state/state.go:193-194`). `Engine.claim` skips a branch the base has merged (`state.go:604-612`), so for a merged item `Engine.Ref` returns the base and no branch: the sweep finds the item's branches itself, by name.

**What removes worktrees and branches today** (the item's list, rechecked)

- Only failure paths and scratch trees: `claim.go:134-135` and `:151-152` (the item says `:135`), `worktree.go:91` and `:98`, `evidence.go:302`, `onbase.go:153` (the item says `:145`), `basegate.go:205`, `runner/adopt.go:248`. The merge tool merges with `gh pr merge <n> --merge` at `internal/tools/merge.go:147` (the item says `:133`) and stops there.

**This repository today** (2026-12-01, read in the main checkout)

- `git worktree list` holds `../software-factory-worktrees/BUG-024`, `BUG-025`, `T-084`, `T-085`, and also `T-086` and `T-087`, both `done` on `origin/main`; T-057 (parked) holds `chore/T-057-…`.
- `fix/BUG-024-…`, `fix/BUG-025-…`, `fix/T-084-…`, `feat/T-085-…`, `docs/BUG-025-file`, `docs/T-084-file`, `docs/T-085-file`, `origin/docs/BUG-024-file` and `origin/docs/T-085-file` are each an ancestor of `origin/main` (`git merge-base --is-ancestor`), and the four worktrees have no uncommitted change: AC-5 can be met.
- The main checkout holds many older local branches (`docs/BUG-010-file` … `docs/T-041-file`, `chore/T-052-…`, `docs/T-018-done`, `docs/D-054-owner-out`, …). The first sweep removes the item and filing branches among them that are ancestors; `docs/T-018-done` and `docs/D-…` names are neither an item branch nor a filing branch and stay.
- `.claude/factory.yml` is in this repository's `checks:` (`.claude/factory.yml`, the `checks:` line), so the branch's edit of it is reported under `## Checks changed` and needs a decision the branch adds that names the path.

## Stages

### Stage 1: `factory sweep`, the built-in (AC-1, AC-2)

Adds `internal/tools/sweep.go` (a built-in `sweep{}` in `builtIns`, `Args{Check: no arguments, Usage: ""}`), `internal/tools/sweep_test.go`, `sweep` in `Usages["factory"]` (`cmd/factory/internal/cli/cli.go`), the decision file, the development view's command row, the process view's `factory <tool> <args>` row, and `docs/architecture/scenarios/T-088.md` (its first half). Leaves the runner and the adapter alone; nothing calls the tool yet, so it merges on its own.

What it does, in order:

1. Fetch the base's remote with `--prune` (`remoteOf`); a failure is a warning on stderr, `factory: sweep: <err>; sweeping what this clone has`, and it goes on. Run `git worktree prune` in `Env.Root`, so a registered worktree whose directory is gone holds no branch.
2. Read one `for-each-ref refs/heads refs/remotes/<remote>` listing and one `git worktree list --porcelain`.
3. For each item whose `Engine.BaseItems[id].Status == "done"`, in id order (the same sort `items` uses), collect its parts:
   - **worktree**: `a.WorktreePath(Env.Root, id)` when `git worktree list` registers it (a directory git does not register is not touched and not named);
   - **branch**: every local branch `<feat|fix|chore>/<ID>` or `<feat|fix|chore>/<ID>-…` (the id a whole segment, `branchTypes`' values);
   - **origin branch**: the same names under `refs/remotes/<remote>/`;
   - **filing branch**: local `docs/<ID>-file`;
   - **origin filing branch**: `refs/remotes/<remote>/docs/<ID>-file`.
   An item with none prints nothing.
4. Check, before removing anything, stopping at the first that fails:
   - the worktree is the checkout `factory` runs in (`Env.Here`): `kept T-1: factory runs in it`;
   - the worktree has an uncommitted change (`git -C <wt> status --porcelain` non-empty, untracked files included, ignored ones not): `kept T-1: uncommitted changes`;
   - the worktree's `HEAD`, or any branch's tip, is not an ancestor of the base (`merge-base --is-ancestor <tip> <base>`): `kept T-1: branch not merged (<ref>)`;
   - a local branch is checked out in a worktree other than the item's: `kept T-1: branch checked out in <path>`.
5. Remove in the order of the `swept` line: `git worktree remove -- <path>` (never `--force`; git refuses a dirty tree on its own), `git branch -D <b>` for each local branch, `git push --force-with-lease=refs/heads/<b>:<sha> <remote> :refs/heads/<b>` for each origin branch (the lease is the tip checked in step 4, so a commit pushed meanwhile is never deleted), then the filing branch and the origin filing branch the same ways. Print `swept T-1: <parts removed, comma-separated, in that order>`.
6. A git command that fails in step 5 stops that item: print `kept T-1: <git's first line> (removed: <parts removed so far>)`, go on to the next item, and return an error at the end (`sweep: <n> item(s) not swept whole`), so `factory sweep` exits 1. A kept item from step 4 is not an error: exit 0.

Its test, `internal/tools/sweep_test.go`, reaches the system through `tools.Run(tools.New(a, "", nil), tools.Env{Engine: state.New(...), Stdout, Stderr}, "sweep", nil)`, the call `factory sweep` makes (`cli.go:551-552`), on a fixture: a bare origin and a clone (`internal/gitfixture`), T-1 `done` on the base, `feat/T-1-x` merged into `main` with `git merge --no-ff` and pushed, `docs/T-1-file` merged the same way, both branches present locally and on the origin, T-1's worktree added at `WorktreePath` on `feat/T-1-x`; T-2 `in-progress` on `feat/T-2-y` with its worktree. Subtests, each named `T-088 AC-n: …`:

- AC-1: one line `swept T-1: worktree, branch, origin branch, filing branch, origin filing branch`; the worktree directory gone and unregistered, `show-ref` finds none of the four refs locally, `git ls-remote origin` lists neither branch; T-2's worktree, branch and origin branch still there and no line names T-2. A second fixture with the local filing branch and the origin branch already deleted prints `swept T-1: worktree, branch, origin filing branch`.
- AC-2: an untracked file in T-1's worktree prints `kept T-1: uncommitted changes`, no `swept T-1`, returns nil, and all five parts remain; a commit on the local filing branch that the base lacks prints `kept T-1: branch not merged (…)` and keeps all five; a commit on `origin/feat/T-1-x` only, likewise; after a clean sweep a second `sweep` prints nothing and returns nil.
- The lease (no AC; decision point 6): a unit test of the function that builds the push arguments asserts `--force-with-lease=refs/heads/<b>:<sha>` with the sha the check read. A race between the check and the push is not reached from outside; ship-notes names it under `## Not checked`.

### Stage 2: `commands.sweep` in `factory run`, and this repository's adapter (AC-3, AC-4, AC-5)

Changes `internal/runner/runner.go` (a `Runner.sweep` method and its call in `Run`), adds `internal/runner/sweep_test.go`, adds `sweep: bin/factory sweep` under `commands:` in `.claude/factory.yml`, a test in `tools/process` that reads that file, the process view's "A run" paragraph and failure table, the logical view's `commands` row, the "Invariants" bullet that says the tools run no other command, and the scenario's second half. Leaves `factory step`, the inbox and the pick alone.

`Runner.sweep(e)`:

- `line := e.Adapter.Commands["sweep"]`; empty runs nothing, prints nothing, and returns the same engine.
- `out, err := tools.ShellIn(r.Environ, r.Root, line)`. On success print each distinct non-empty line of `out` as `sweep: <line>` the first time this run sees it (a `map[string]bool` beside `fetchNoted`), so a `kept` line repeated every round is printed once. Write no run-log entry.
- On failure, the first time this run: `sweep: failed (exit <N>): <first non-empty line of out>` (`N` from `*exec.ExitError`'s `ExitCode()`; another error prints `sweep: failed (<err>)`), and one entry `Item: "-", Step: "sweep", Outcome: "stuck", Error: "commands.sweep (<line>): exit <N>\n" + tools.LastLines(out, tools.TailLines)`. Later failures in the run print and record nothing.
- Then `r.Engine()` again, returned to `Run` as the round's engine; an engine error is `Run`'s error, as `unpaused`'s is.

Called in `Run` right after the `checkModels` block (`runner.go:685-689`), before the inbox, on every pass, `again` or not. Not a step: no `steps++`, no cost.

Tests (`internal/runner/sweep_test.go`, the `newPaced` fixture of `internal/runner/pace_test.go:51` with `a.Commands = map[string]string{"sweep": …}`), each named `T-088 AC-n: …`, reaching the system through `Runner.Run`, what `factory run` calls:

- AC-3: a sweep script `echo x >> "$SWEEP_LOG"` (the path through `Environ`); with BUG-1 and BUG-2 parked or done so nothing is ready, `Run(ctx, 2, 0)` leaves one line and the output holds `no item needs a session`; with BUG-1 and BUG-2 ready and the fake leaving each stuck (no retries, so each is skipped after one step), `Run(ctx, 3, 0)` takes two steps and leaves three lines, and the output holds `no item needs a session`. Assert also that the first line was written after the fetch: the script records `git rev-parse origin/main` and the test pushes a commit to the origin before `Run`.
- AC-4: a script that prints `boom` and exits 3: the output holds `sweep: failed (exit 3): boom` exactly once across a run of two rounds, the run log holds one entry with step `sweep` and outcome `stuck`, and the run picks and runs the ready item as it would without a sweep (same sessions count as a control run); an adapter with no `sweep` prints no line starting `sweep:`.
- AC-4's last sentence: `tools/process` (beside `readfirst_test.go`, which already reads `.claude/factory.yml`) loads the adapter with `adapter.Load("../../.claude/factory.yml")` and asserts `Commands["sweep"] == "bin/factory sweep"`.
- AC-5 is `[tried]`: no test; `factory evidence` reads it as waiting for a try. The ship notes say how to try it (below, Verification).

## Decisions to record

One decision, written in stage 1 with every point; stage 2 adds nothing to it but is what makes points 2, 8 and 9 true. Take its id with `factory next-id D`. It must name `.claude/factory.yml` (the `checks:` entry the branch changes).

> **D-NNN — `factory run` runs the adapter's `commands.sweep` at the start of each round, and the built-in `factory sweep` removes a merged item's worktree and branches whole or not at all**
>
> **Date**: 2026-12-0x. **status**: proposed. **Accepted by**: —. Origin: T-088; point 1 is the owner judge's answer of 2026-12-01 (`docs/work-items/T-088/judgments/owner.md`); every other point is the agent's choice.
>
> **Context**: nothing removed a merged item's worktree or branches (T-088's Why). kaze runs its own `bin/sweep-merged` only from its `claim` override, so a run that claims nothing never sweeps.
>
> **Decision**:
> 1. `factory sweep` deletes a done item's branch and its `docs/<ID>-file` branch on the origin, only when the item reads `done` on the base, the branch's tip is an ancestor of the base, and the adapter names `commands.sweep` (the owner judge's answer: no commit is lost and the origin is the repository's own remote, not one of D-054 §2's cases).
> 2. The sweep is a command the adapter names (`commands.sweep`), not a tool override: with none named, `factory run` runs nothing (agent's choice). This repository names `sweep: bin/factory sweep` in `.claude/factory.yml`.
> 3. An item is swept whole or kept whole: every check runs before anything is removed; one `swept <ID>: <parts>` line or one `kept <ID>: <reason>` line, the first reason in the order: the checkout `factory` runs in, uncommitted changes (untracked files count), a tip not an ancestor of the base, a branch checked out in another worktree. A part already gone is not a reason to keep (agent's choice).
> 4. An item's parts are its worktree at `WorktreePath` when git registers it, its local and origin `<feat|fix|chore>/<ID>[-…]` branches, and its local and origin `docs/<ID>-file` branches. A directory git does not register, any other branch name, and every scratch tree are left alone (agent's choice).
> 5. "Merged" is the base reading `done` plus every tip an ancestor of the base; no forge is asked, so it works offline and under `forge: none` (agent's choice).
> 6. It never forces: `git worktree remove` without `--force`, and an origin branch is deleted with `--force-with-lease=refs/heads/<b>:<the sha checked>`, so a commit pushed after the check is never deleted. It fetches with `--prune` first (a failure is a warning) and runs `git worktree prune` (agent's choice).
> 7. A git command that fails after the checks passed stops that item: `kept <ID>: <git's first line> (removed: …)`, the next item goes on, and `factory sweep` exits 1 at the end. A kept item from the checks exits 0 (agent's choice).
> 8. `factory run` runs `commands.sweep` with `/bin/sh -c` in the main worktree, with the operator's environment (`tools.ShellIn`) and no timeout of its own, as `commands.gate` has none (the repository's command bounds itself), once per pass of its loop: after the fetch and the model check, before the inbox and the pick, the last pass (`no item needs a session`) included; then it builds a fresh engine. `factory step` never sweeps (agent's choice).
> 9. A sweep never stops the run: a non-zero exit prints `sweep: failed (exit <N>): <first line>` and records one run-log entry (`item` `-`, `step` `sweep`, `stuck`) once per run; a successful sweep's lines are printed as `sweep: <line>`, each distinct line once per run, and logged nowhere. It is not a step toward `--max` and costs nothing (agent's choice).
>
> **Consequences**: a repository that names `commands.sweep` loses merged worktrees and branches each round; a person's uncommitted work in a `try` worktree keeps the whole item. kaze can name `bin/sweep-merged` as its `sweep:` (kaze's own item). `factory run` builds one more engine per round where a sweep is named. A repository whose claim names branches otherwise (an override) gets nothing from the built-in and names its own command.
>
> **Supersedes**: nothing.

## Verification

- Stage 1: `go test -count=1 -run 'TestSweep' ./internal/tools`, then `make test-fast`, `make check`.
- Stage 2: `go test -count=1 -run 'Sweep' ./internal/runner ./tools/process`, then `make test-fast`, `make check`.
- `bin/factory tools` lists `sweep` as `built-in`; `bin/factory sweep -h` or a wrong argument prints `usage: factory sweep`.
- Manual, before the merge: never run `factory sweep` in this repository's main checkout (it deletes real origin branches; that is AC-5's try, after the merge). To watch it by hand, copy the AC-1 fixture: a bare origin and a clone in a temporary directory, then `bin/factory --repo <clone> --config <its adapter> sweep`.
- AC-5's try, after the merge, for the owner or the ship notes: rebuild `bin/factory` in the main checkout (`make build`, or the `mv` the kaze session expects), then `bin/factory run --max 1`; check `git worktree list` (no BUG-024, BUG-025, T-084, T-085), `git branch` (none of their `fix/`, `feat/`, `docs/<ID>-file`), `git ls-remote origin` (no `docs/BUG-024-file`, `docs/T-085-file`), and T-057's worktree and `chore/T-057-…` still there.

## For the build session

- **`bin/factory` in the main checkout must be rebuilt before AC-5's try.** The adapter names `bin/factory sweep`; an old binary prints `unknown command "sweep"` and every round notes `sweep: failed (exit 1): …` once. The main checkout's `bin/factory` is also used by the kaze-dev session: rebuild it by building to a temporary name and `mv`-ing it in place, never by writing over the running file.
- **`.claude/factory.yml` is a `checks:` path.** The adapter edit shows under `## Checks changed`; the decision must name `.claude/factory.yml` as a whole path or the tests judge has a finding. Write the decision before `factory gate` (a decision added after makes the gate record stale).
- **The adapter is read from `origin/main`**, so this branch's own `factory run` never sweeps; the line takes effect on merge.
- **`fetch` in `unpaused` does not prune.** The sweep's own `--prune` is what keeps an origin branch the forge already deleted from reading as one to delete; the lease then fails cleanly if the ref moved.
- **Git refuses to delete a branch checked out in any worktree, a prunable one included.** That is why the sweep runs `git worktree prune` and checks "checked out in another worktree" before removing anything; without it the failure lands in step 5 and the item exits 1 every round.
- **`factory sweep` run from inside a done item's worktree would remove its own working directory**: hence the `Env.Here` check (decision point 3).
- **Stale citations in the item** (not to fix in the item; worth knowing): `onbase.go:145` is `:153`, `merge.go:133` is `:147`, `adapter.go:526` is `:566`.
- **The logical view's `commands` row says "the engine itself runs none, and the tools run no other"** (`docs/architecture/logical-view.md:178`): it becomes stale in stage 2 (the runner runs `sweep`); fix it in the same commit. The process view's "A run" paragraph (`docs/architecture/process-view.md:153`) and its failure table get the sweep; the runtime table's `factory <tool> <args>` row (`:22`) gets the built-in `sweep`; the development view's commands table gets `factory sweep`.
- **Run-log readers and a step named `sweep`.** `factory log`, the medians and the dashboard already meet `inbox`'s `item -` stuck entries; check `runner.Report` and `NewMedians` treat `step: sweep` the same (no item kind, no session cost) and add the step to the logical view's run-log paragraph where `inbox` is named.
- **The repository holds dozens of old local filing and item branches** (Facts): the first sweep after the merge removes many at once and prints a line for each; any not an ancestor print `kept` once per run. Nothing to do, but say so in the ship notes so the owner is not surprised.
- **`newPaced`'s fake leaves an item stuck with `retries: 0`**; AC-3's `--max 3` case depends on each of BUG-1 and BUG-2 being skipped after one step. If the fake advances them instead, the third pass picks a next step; pick the fixture's states so exactly two steps run, and count lines, not steps.

## Read first

- `docs/architecture/process-view.md#a-run`
- `docs/architecture/process-view.md#for-the-next-milestones`
- `docs/architecture/logical-view.md#the-adapter`
- `docs/architecture/development-view.md#commands-and-the-code-behind-them`
- `docs/architecture/scenarios.md#adding-or-changing-a-scenario`
- `docs/gotchas.md#the-engine-reads-git-not-your-checkout`
- `docs/gotchas.md#writing-tests`
- `docs/decisions/D-018.md`
- `docs/decisions/D-054.md`
