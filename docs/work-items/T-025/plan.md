# T-025 plan: After a merge the base's tip is run through the gate, and the result is a factory/gate status on that commit that anyone can read

## Owner questions

None.

## Answers taken

- **The tool reports and never gates** (D-001, D-022 §2, D-029 §3). No item's state reads a status; `Engine.Of` and `internal/state` are not touched. The status read in AC-3 feeds only the tool's printed report (the item's Notes draft it; recorded below).
- **The local gate is the CI of record; its result is posted as `factory/gate`** (D-022 §1, §2, §8). The base's tip gets the same context name, posted with the same `gh api` call `factory pr` uses.
- **`forge: none` posts nothing and prints only** (item's AC-2; D-022 §8's rule for `pr`).
- **No schedule, hook or trigger** (D-019 §1, D-029 §7): the owner, a routine or a hook runs `factory gate --base`.
- **Filing the bug is T-003's door** (D-029 §4): the output is the text; this tool files nothing.
- **The smoke runs after the gate and changes neither status nor exit** (item's Scope; D-033 for `factory gate <ID>`).
- **The flag is `--base`, as the item's AC-1 writes it** (agent's choice): the Scope left the name to the plan; keeping it means AC-1 needs no rewrite. `factory gate --base` takes no item id and no other argument.
- **N is 20 first-parent commits, a constant, printed** (agent's choice): this repository merges a handful of pull requests a day, so 20 covers several days of merges and costs at most 20 `gh api` reads. No flag: a reader who needs a deeper walk runs `git log --first-parent` themselves; a flag can come when one is asked for.
- **The window is the tip and the N first-parent commits under it** (agent's choice): the tip's own status is the one just posted (failure), so the walk reads statuses on `tip~1 … tip~N`; the merges listed are the first-parent commits with more than one parent from the tip (included) down to, not including, the newest green one, or, with none green, among the tip and the N.
- **"Green" is any `factory/gate` status whose state is `success` on that commit**, read from GitHub's combined status (`GET repos/{owner}/{repo}/commits/<sha>/status`), parsed in Go, not with `--jq` (agent's choice): the combined status keeps the latest per context, and parsing in Go lets the test's fake `gh` print JSON instead of mimicking jq.
- **The base's status has no `target_url`** (agent's choice): there is no record on the base to link (the item's Notes: nothing is committed there). `GateStatus.Path` empty already means none (`forge.go:90`).
- **Only the final result is posted, no `pending` first** (agent's choice): a killed run leaves the tip without a status rather than a `pending` that never resolves.
- **The description is `<command> at <sha7>: pass|fail`**, cut to 140 bytes with `cutBytes` (agent's choice, as D-022 §8).
- **A failed status read ends the walk, is printed, and leaves the exit at 1** (agent's choice): the result is already red; the report says what it could not read and lists the merges walked until then.
- **The repository's `post-checkout` hook runs in the scratch worktree**, as it does for `factory evidence` (agent's choice, the same as `scratchTree`); hooks are not disabled.

## Facts

- `factory gate` is a built-in tool, not one of factory's own commands: `commands` (`cmd/factory/main.go:50`) does not list it, and any other name goes to `tools.Run` (`cmd/factory/main.go:260`). The top-level flag set stops at `gate`, so `--base` reaches the tool as `rest[1:]`.
- `gate` takes the default `ItemArgs` (one known item); a built-in that takes other arguments implements `Args() Args` with a `Check` (`internal/tools/registry.go:65`, as `nextID` at `internal/tools/nextid.go:23` and `newFile` at `internal/tools/new.go:35`). With a `Check`, `run` looks the id up only when the check returns one, and silently tolerates an unknown id (`internal/tools/registry.go:187`); the default path refuses a malformed or unknown id (`internal/tools/registry.go:198`).
- `ArgsOf` gives an override or path tool standing in for a built-in the built-in's `Args` (`internal/tools/registry.go:65`), so an adapter's `tools: gate:` line would also be called with `--base`.
- `gate.Run` starts from the item's worktree (`internal/tools/gate.go:109`), requires `commands.gate`, requires the base to be a remote-tracking ref (`remoteOf`, `internal/tools/gate.go:120`, `internal/tools/git.go:43`) and fetches that remote (`internal/tools/gate.go:124`).
- `runShell` runs a line with `/bin/sh -c`, tees its output to the tool's stdout and stderr, returns output, `pass`/`fail` and the exit, with `WaitDelay` against a child holding the pipe (`internal/tools/gate.go:84`). The smoke runs after it from `a.Commands["smoke"]` (`internal/tools/gate.go:156`). `tailBlock` gives the last `gateTail` (30) lines in a fence (`internal/tools/gate.go:35`, `:238`).
- `scratchTree` makes a detached worktree in a fresh temp directory (`factory-base-*`) and its cleanup does `git worktree remove --force`, `RemoveAll`, then a global `git worktree prune` (`internal/tools/onbase.go:138`, `:149`, `:151`). It also checks out the branch's test files over it, which `--base` does not want.
- `github.postStatus` posts `factory/gate` with `gh api --method POST repos/{owner}/{repo}/statuses/<sha>` and adds `target_url` only when `Gate.Path` is set (`internal/tools/forge.go:87`). It takes a whole `Shipment` today; only `SHA` and `Gate` are used.
- `forgeFor` returns `github` for `github` or empty, `noForge` for `none` (which needs the item id to name `shipped.md`), else an error (`internal/tools/forge.go:34`, `:38`). `Forge` is `Prepare` and `Publish` (`internal/tools/forge.go:27`); D-022 §8 keeps it that way.
- `GateStatus` is `State, Description, Path` (`internal/tools/pr.go:126`); `cutBytes` cuts to `statusLimit` (140) on a rune boundary (`internal/tools/pr.go:134`).
- The fake `gh` the ship tests use logs every call and answers only `pr list`, `pr create` and `repo view`; `api` exits `$GH_API_EXIT` and prints nothing (`cmd/factory/ship_test.go:802`, `:814`). AC-3's test needs a fake that answers `commits/<sha>/status`.
- `shipRepo` leaves `refs/remotes/origin/main` behind origin's `main` so only a fetch brings `later.txt` (`cmd/factory/ship_test.go:35`); `claimRepo` makes the bare origin and the clone (`cmd/factory/claim_test.go:23`).
- Scenario 17's Guarantees say "`factory/gate` is written, never read" (`docs/architecture/scenarios.md:431`); AC-3 makes that false for the tool, true still for `Engine.Of`. The planned-scenarios row for T-025 is `docs/architecture/scenarios.md` "The base's tip is gated after a merge and carries a `factory/gate` status".
- `make next-id P=D` gives D-045 today (2026-11-12); another branch may take it before the build.

## Stages

### Stage 1: `factory gate --base` runs the gate at the fetched tip and posts the status (AC-1, AC-2)

**Files.**

- `internal/tools/gate.go`: `gate` gains `Args() Args` with a `Check` that takes exactly one argument, either `--base` (names no item) or an id matching `IDRe` (names it); `Usage` `"<ID> | --base"`. `Run` dispatches on `env.Args[0] == "--base"` to `gateBase`. For the id path, since a `Check` lets an unknown id through, `Run` calls `env.Engine.Of(id)` when `env.State.ID == ""` and returns its error, so `factory gate T-999` fails as it does today.
- `internal/tools/basegate.go` (new): `gateBase(env)`. In `env.Here`: `remoteOf(a.Base)` (refuse as `gate` does), `commands.gate` (refuse when empty), `git fetch --quiet <remote>`, `git rev-parse <base>^{commit}` → tip. A detached scratch worktree at the tip in `os.MkdirTemp("", "factory-gate-base-")` (its own helper or a `scratchTree` split that skips the test-file overlay; not `scratchTree` as is). Run `commands.gate` there with `runShell`, then `commands.smoke` when set. Print: the command, the full sha, the base's short name, `pass`/`fail` with the exit, the tail (`tailBlock`); then the smoke's line and tail, or that none is declared. Then the forge: `github` posts `GateStatus{State: success|failure, Description: cutBytes("<command> at <sha7>: <result>", statusLimit)}` on the tip and prints that it did; `none` prints that no status is posted; another value is `forgeFor`'s error. Exit (returned error) on a red gate command alone, after the post.
- `internal/tools/forge.go`: `postStatus(sha string, st GateStatus) error` instead of taking a `Shipment` (`Publish` calls it with `s.SHA, s.Gate`). A small constructor for the `github` value from `env` and a dir, so `gateBase` reuses the same code without going through `forgeFor` (whose `none` case needs an item id). `Forge` keeps `Prepare` and `Publish`.
- `cmd/factory/main.go`: the bare usage line names `gate --base`.
- Tests: `cmd/factory/basegate_test.go` (new; helpers prefixed `bgate*`, per development-view's per-file prefix rule). Docs: below.

**Leaves alone.** `factory gate <ID>`'s behaviour and record; `internal/state` (no state reads a status); `pr`'s body and its status rules; `Forge`'s interface.

**Tests, reaching the system through the built binary** (as `TestGate` does):

- `T-025 AC-1`: a repository from `shipRepo`-like setup with origin's `main` ahead of the clone's `refs/remotes/origin/main`, a gate script writing its `pwd` and `git rev-parse HEAD` to a file outside the repo, a claimed item with a worktree (so `git worktree list` has more than one entry), and a dirty untracked file in the checkout. Snapshot `git for-each-ref refs/heads`, `git rev-parse HEAD`, `git status --porcelain --untracked-files=all`, `git worktree list --porcelain` before and after `factory --offline gate --base`. Assert: the gate ran at origin's `main` sha (the fetched tip) in a directory that is none of the worktrees; stdout names the command, the full sha, `pass`, the last lines; exit 0; snapshots equal; `refs/remotes/origin/main` is the fetched tip. Then a red gate (the script fails when `red.txt` is on `main`): exit 1, `fail`, snapshots equal. A smoke declared: printed after the gate; a failing smoke with a passing gate exits 0.
- `T-025 AC-2`: with the fake `gh` (`shipGH`) and `forge: github`, the log holds `api --method POST repos/{owner}/{repo}/statuses/<tip> -f state=success -f context=factory/gate -f description=<command> at <sha7>: pass` and no `target_url`; red gives `state=failure`. With `forge: none`, the fake's log does not exist (no `gh` call) and stdout says no status is posted.

### Stage 2: a red base names the merges since the last green tip (AC-3)

**Files.**

- `internal/tools/basegate.go`: after a red result with `github`, `git log --first-parent --format=%H%x00%P%x00%s -n <N+1> <tip>` in `env.Here`; for `tip~1 … tip~N`, the `github` value's `gateState(sha) (string, error)`: `gh api repos/{owner}/{repo}/commits/<sha>/status`, JSON parsed in Go, the `state` of the `factory/gate` entry or "". Stop at the first `success`. Print "walked back N first-parent commits from <sha7>", then either "last green tip: <sha7>; merges since:" with each merge (`<sha7> <subject>`, a commit with more than one parent, the tip included), or "no green tip within N; merges among them:" with each. A read error prints and ends the walk. `const baseWalk = 20`.
- `internal/tools/forge.go`: `gateState` on `github`.
- Tests: `cmd/factory/basegate_test.go`, with a fake `gh` of its own (`bgateFakeGH`) that logs calls and, for `api repos/{owner}/{repo}/commits/<sha>/status`, prints `{"statuses":[{"context":"factory/gate","state":"success"}]}` when a file named `<sha>` exists in `$GH_GREEN`, else `{"statuses":[]}`.

**Leaves alone.** `forge: none` reads nothing and walks nothing (prints that the forge is not read); a green result walks nothing.

**Tests, through the built binary:**

- `T-025 AC-3`: origin's `main` built as first-parent history with `--no-ff` merges of short branches and plain commits, the tip a merge that brings `red.txt`. (a) A green marker on a commit 3 first-parent steps down: stdout says N is 20, names that commit as the last green tip, and lists exactly the merges above it (tip included), not the plain commits nor any merge below. (b) No marker, and more than 20 first-parent commits: stdout says no green tip within 20 and lists the merges among the tip and the 20, none deeper; the fake's log shows exactly 20 status reads. (c) `forge: none`, red: no `gh` call. Exit 1 in each.

## Decisions to record

**D-NNN** (take the id with `factory next-id D` in the build; D-045 is free on 2026-11-12) — `factory gate --base` gates the base's tip in a scratch worktree, posts `factory/gate` on it, and reads statuses only for its own report

- Date: the build's date. status: proposed. Accepted by: nobody yet.
- Context: T-025; D-022 (the local gate is the CI of record; `Engine.Of` reads no status), D-029 §3 (the base is gated after the merge, as a report).
- Decision:
  1. `factory gate --base` fetches the base's remote and runs `commands.gate`, then `commands.smoke` when set, at the fetched tip in a detached worktree under the temporary directory, removed on every path out; it changes no local branch, the checkout's HEAD or files, nor leaves a worktree registered. The exit and the status follow the gate command alone (agent's choice for the flag name, kept from the item).
  2. With `forge: github` it posts `factory/gate` on the tip: `success` or `failure`, description `<command> at <sha7>: <result>` cut to 140 bytes, no `target_url` (there is no record on the base), and no `pending` before the run (agent's choice). With `forge: none` it posts nothing.
  3. A tool may read `factory/gate` statuses to print a report; D-022 §2 stands for state: `Engine.Of` reads no status and no item's state or next step comes from the report (agent's choice, drafted in T-025's Notes).
  4. On red with `github`, it walks 20 first-parent commits under the tip, reading each one's combined status, and lists the merges from the tip down to the newest `factory/gate` success, or among the tip and the 20 when there is none; a failed read ends the walk and is printed (agent's choice). 20 is a constant and printed; no flag until one is asked for.
- Consequences: one status post per run, and up to 20 status reads on a red one. Scenario 17's "written, never read" holds for the engine, not for this tool. A routine or the owner runs it; filing the bug is T-003's step with the output as its text.
- Supersedes: nothing; extends D-022 §8 to the base's tip.

## Verification

- Stage 1: `go test -count=1 -run 'TestGateBase' ./cmd/factory` (or the name the build gives the test function), then `make check`.
- Stage 2: the same test with the AC-3 subtests, then `make check`.
- By hand, after stage 1, on this repository: `bin/factory gate --base` from the main checkout; then `git worktree list` (no `factory-gate-base-*` entry), `ls $TMPDIR | grep factory-gate-base` (nothing), `git status` unchanged, and `gh api repos/{owner}/{repo}/commits/$(git rev-parse origin/main)/status --jq '.statuses[] | select(.context=="factory/gate")'` shows the posted state. This posts a real status on `main`'s tip; that is the tool's purpose.
- `make check` keeps `tools/process/architecture_test.go` green: every test a scenario quotes exists.

## For the build session

- **`scratchTree`'s cleanup runs a global `git worktree prune`** (`internal/tools/onbase.go:149`). It would also drop another worktree whose directory is missing, so `git worktree list` would differ from before, against AC-1. In `gateBase`, prune only when `worktree remove` failed and the directory was then deleted, or not at all; and do not reuse `scratchTree` as is: it lays the branch's test files over the tree.
- **A `Check` lets an unknown id through** (`internal/tools/registry.go:187`): once `gate` has `Args()`, `factory gate T-999` would reach `itemWorktree` and say "no branch claims T-999" instead of the engine's error. Keep the old error (call `Engine.Of` in `Run`), and check `tools_test.go`/`ship_test.go` still pass unchanged.
- **An adapter override of `gate` gets `--base` too** (`ArgsOf`, `internal/tools/registry.go:65`). Say so in the logical view's `tools` row or the scenario.
- **`--offline` does not stop tools from calling `gh`**: the ship tests run `--offline pr` and the status is still posted. `gate --base` follows that; say it in the scenario.
- **Run git and `gh` from `env.Here`**, the checkout factory runs in, not an item worktree; `env.Dir` is `env.Root` when no item is named.
- **The fake `gh` in `ship_test.go` prints nothing for `api`**; the AC-3 fake must answer the status read. Name the new file's helpers `bgate*`: test files in `cmd/factory` share package `main` (development-view, Known limits).
- **Docs the build updates in the same commits** (D-008, process §8): `docs/architecture/scenarios.md` (a new built scenario for `gate --base` with its tests; remove T-025's planned row; scenario 17's "`factory/gate` is written, never read" becomes "never read by the engine"), `docs/architecture/development-view.md` "Commands and the code behind them" (a `factory gate --base` row), `docs/architecture/physical-view.md` "The pieces" (`gh` now also posts a status on the base's tip and reads statuses), `docs/architecture/logical-view.md` "The adapter" `commands` row (`gate --base` runs `gate` and `smoke` at the base's tip), `CLAUDE.md`'s command list, `docs/gotchas.md` (the prune trap, the post-checkout hook in the base's scratch tree, the real status a manual run posts), and the decision file.

## Read first

- `docs/architecture/scenarios.md#17-the-ship-steps-known-parts-run-as-tools`
- `docs/architecture/development-view.md#commands-and-the-code-behind-them`
- `docs/architecture/development-view.md#extension-points`
- `docs/architecture/development-view.md#known-limits`
- `docs/architecture/physical-view.md#the-pieces`
- `docs/architecture/process-view.md#invariants-a-change-must-not-break`
- `docs/decisions/D-022.md`
- `docs/gotchas.md#the-engine-reads-git-not-your-checkout`
