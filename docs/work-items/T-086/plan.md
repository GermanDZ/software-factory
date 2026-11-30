# T-086 plan: make test finishes in under 60s by copying built fixtures and starting fewer git processes per command

## Owner questions

None.

## Answers taken

- **Engine and tools first, fixtures last** (the item's Notes allow it, agent's choice). AC-1 and AC-2 are the tests the gate runs. The fewer starts per command they hold also cut every runner and prtest test that runs a command. So stages 1 and 2 come before the fixture stage, and the fixture stage carries AC-3's try.
- **Half is reachable for all five commands without breaking "An engine is a snapshot"** (`docs/architecture/process-view.md:239`). The budgets under Facts show it, measured at 9d4a66f. No criterion needs rewriting before the build, so the spec judge's "Notes for the plan" case does not arise. If the build lands a command above half anyway, it writes a build stop naming the count it reached and why (D-116), and does not loosen the constant.
- **The counting fixtures are the ones the command tests already build** (agent's choice). For AC-1 that is `gcRepo` (`cmd/factory/statustest/gitcalls_test.go:34`): items of every early state, a plan, a proposed decision, a pushed claimed branch and an unpushed one in a worktree. For AC-2 it is `shipPRRepo(t, "forge: github\n")` with `shipGH`'s fake `gh` (`cmd/factory/internal/factorytest/ship.go:48`, `:125`). The baselines below were measured on those exact fixtures.
- **The counting test runs the built binary, not `cli.Run` in-process** (agent's choice, the item's Notes). A git started in-process is found on the test process's `PATH`, not on the env the test hands `Run`, so the wrapper would see nothing (For the build session).
- **The baselines are constants in the tests, beside the commit they were read at** (the item's Notes). T-062's `gcBaseline` (`cmd/factory/statustest/gitcalls_test.go:19-22`) holds its own 46 and 28 at 6937635 and stays as it is. T-062 AC-1's half of those still holds.
- **The registry derives an item's state only for tools that read it** (agent's choice, drafted below). `gate`, `evidence` and `pr` never read `env.State`. Each still refuses an id the engine does not know, as now.
- **`make test`, `make check` and the gate keep every package** (D-105 §3). No test fails on elapsed time (D-152 §2).

## Facts

### Git starts per command, measured 2026-11-30 on this Mac

The wrapper was `#!/bin/sh` / `echo "$*" >> log` / `exec <real git>`, put first on `PATH`, and the binary was run as `gcExec` runs it. The counts were the same at 9d4a66f and at 589952a, this branch's base: T-087's changes (`internal/tools/gate.go` `mergeJudgedPass`, `internal/state/merge.go`) start nothing on these fixtures, since neither sets a merge rubric.

| command | fixture | at 9d4a66f | at most (half) | budget below |
|---|---|---|---|---|
| `status --offline` | `gcRepo` | 17 | 8 | 7 |
| `next --offline` | `gcRepo` | 10 | 5 | 3 |
| `gate T-1` | `shipPRRepo(t, "forge: github\n")`, run from the worktree | 26 | 13 | 13 |
| `evidence T-1` | same, after the gate | 26 | 13 | 11 |
| `pr T-1` | same, after evidence, `shipGH` env | 34 | 17 | 15 |

What `status` starts at 9d4a66f, in order:

- `symbolic-ref refs/remotes/origin/HEAD`
- `show …:.claude/factory.yml`
- `rev-parse --symbolic-full-name … base base^{commit}`
- `cat-file --batch-command`
- `for-each-ref` (refs)
- `diff --name-only base...feat/T-4-thing -- docs/work-items`
- `for-each-ref --merged=base`
- `rev-list --left-right --count origin/feat/T-4-thing...feat/T-4-thing`
- `diff --name-only base...feat/T-5-other -- docs/work-items`
- `diff --name-only base...origin/feat/T-4-thing -- docs/work-items`
- `diff --name-status` (hasWork) for each of 2 refs
- `grep -q` for each of 4 criteria
- `rev-parse --git-common-dir`

`next` starts the first ten of these. `gate`, `evidence` and `pr` start the same first twelve: the adapter and engine reads, then the registry's `Of(id)`, which adds hasWork, one grep and the tests-verdict staleness `diff --name-only <verdict sha> <branch> -- . :(exclude)docs/work-items`. Then each tool adds its own:

- **gate**: `rev-parse --show-toplevel`, `worktree list` twice, `symbolic-ref HEAD`, `status --porcelain --untracked-files=no`, `fetch`, `merge`, `rev-parse HEAD`, `rev-parse <sha>^{tree}`, `config --bool commit.gpgsign`, `status --porcelain -- gate.log`, `add`, `commit`, `cat-file commit HEAD`.
- **evidence**: the same first five, then `rev-parse HEAD`, `show <sha>:docs/work-items/T-1.md`, `grep -n`, `merge-base HEAD base`, `worktree add`, `ls-files`, `checkout --pathspec-from-file`, `worktree remove`, `worktree prune`.
- **pr**: evidence's run, then `rev-list -1 <head> -- . :(exclude)…`, `show …gate.md` twice, `diff --name-only <gate sha> <head>`, `diff --name-only <verdict sha> <head>`, `show …ship-notes.md`, `show …pull_request_template.md`, `push`.

### The budgets: where each start goes

- **Adapter and refs: 4 starts become 1.** `adapter.FromBase` (`internal/adapter/adapter.go:665`) starts `symbolic-ref` (`:639`) and `show`. `adapter.ResolveBase` (`:738`, `:756`) starts `rev-parse`. `state.load` (`internal/state/state.go:255`) starts the refs `for-each-ref`. Instead, one `for-each-ref --format=%(objectname) %(objecttype) %(refname) %(symref) %(upstream) %(upstream:track)` over `refs/heads refs/remotes/origin refs/tags` gives:
  - origin's default branch: `refs/remotes/origin/HEAD`'s `%(symref)`;
  - the base's full ref and whether a tag or local branch shadows it, so `adapter.CheckRef`'s refusal stays;
  - every branch tip.
  The adapter is read through the engine's `gitcat.Reader`, which is already open for the items (`internal/state/state.go:236`). The CLI makes the listing and the reader once and hands both to `FromBase` and `state.New` (`cmd/factory/internal/cli/cli.go:602`, `:1034`). Nothing writes between those two reads.
- **`ahead` costs no start when the local branch's upstream is `origin/<same name>`.** `%(upstream:track)` counts the same commits as `rev-list --left-right --count` (`internal/state/state.go:663`). A branch with another upstream, or none, still starts the `rev-list`.
- **Overlay and merged: one start for every branch.** Today the overlay runs `diff --name-only base...b -- items_dir` for each branch whose item blob differs from the base's (`internal/state/state.go:375`; `sameItems` already skips the rest). `mergedBranches` runs a `for-each-ref --merged` (`:543`). Instead, one `git rev-parse --end-of-options base...b1 base...b2 …` prints each pair's merge-base(s) as `^<sha>` lines. Checked here: `git rev-parse origin/main...HEAD` printed HEAD, origin/main and `^<merge-base>`.
  - The overlay then compares `<merge-base>:<dir>/<ID>.md` with the branch's blob through `gitcat`. That is `git diff A...B`'s three-dot meaning, without a diff process.
  - A branch whose merge-base is its own tip is merged, which is what `--merged` means.
  - Only branches `branchFor` would choose need the overlay. Today `origin/feat/T-4-thing` is diffed though `feat/T-4-thing` is the ref chosen (`:383-385` skips it only after the diff).
- **Criteria grep: one start per command, not one per criterion.** `missing` (`internal/state/state.go:1832-1842`) starts one `git grep -q` per criterion. One `git grep -E -e <p1> -e <p2> … <ref1> <ref2> … -- <test_globs>` prints `ref:path:line` for every match. On the first call, each criterion is matched in Go against its ref's lines with `CriterionPattern`. A ref name cannot hold `:`, so the prefix splits at the first one.
- **status: 7.** `for-each-ref`, `cat-file`, the merge-base `rev-parse`, 2 hasWork diffs, 1 grep, and `rev-parse --git-common-dir` (`internal/runner/runner.go:1471`, the run log's directory, left as it is). That is 7 against 8. Grepping per ref instead of per command makes it 8, still within.
- **next: 3.** `for-each-ref`, `cat-file`, the merge-base `rev-parse`.
- **The registry derives state only for tools that read it.** `tools.run` calls `env.Engine.Of(id)` for every tool given an id (`internal/tools/registry.go:223`, `:238`). Only `new` (`internal/tools/new.go:76`, `:92`) and `noop` (`internal/tools/noop.go:12`) read `env.State`; `claim` (`internal/tools/claim.go:76`) and `merge` (`internal/tools/merge.go:46`) call `Of` themselves, and `gate`, `evidence` and `pr` read none of it. For the others the registry checks only that the id is a known item, a broken one or a decision, with `Of`'s same error. That saves hasWork, the grep and the staleness diff: 3 starts in each of gate, evidence and pr.
- **The registry and `itemWorktree`: 4 starts become 1.** Today these are `toplevel` and `mainWorktree` (`internal/tools/registry.go:255-260`, `internal/tools/git.go:85-104`), and in `itemWorktree` (`internal/tools/done.go:50-72`) `registered`'s `worktree list` and `symbolic-ref HEAD`. Instead, one `worktree list --porcelain` per command gives the main worktree (its first entry), the item's worktree's registration and its `branch refs/heads/…` line. `env.Here` (`rev-parse --show-toplevel`) is read only by `gate --base` (`internal/tools/basegate.go:40-139`), so it is computed when that tool asks.
- **gate: 13.** 3 engine starts and 1 worktree list, then `status`, `fetch`, `merge`, one `rev-parse HEAD HEAD^{tree}` (now two, `internal/tools/gate.go:166-175`), `config --bool commit.gpgsign` (`:192`, `gitBool`), `status -- gate.log` (from `commitFiles`, `internal/tools/git.go:131-133`, only when a file's bytes are unchanged), `add`, `commit` and `cat-file commit HEAD` (`signedCommit`). The writes and the reads after them stay (D-001 §2; the snapshot invariant). This is exactly half, with no slack (For the build session).
- **evidence: 11.** 3 engine starts and 1 worktree list, then `status`, `rev-parse HEAD`, `grep -n`, `worktree add`, `ls-files`, `checkout` and `worktree remove`.
  - `show <sha>:<item>` is read through the engine's `gitcat` (`Engine.Show`), since an object named by its sha never changes.
  - `merge-base HEAD base` is the engine's merge-base for the branch when `HEAD` is the tip the engine read; nothing writes between.
  - `worktree prune` runs only when `remove` fails.
- **pr: 15.** Evidence's 11, then `rev-list -1`, the two `diff --name-only` and `push`. The four `show <sha>:…` reads go through `gitcat`. The verdict's staleness diff is no longer run by the registry, so pr's own copy (`internal/tools/pr.go`) is the only one.

### The rest

- **`gitcat` stops after 2 s idle** (`docs/architecture/development-view.md:55`) and starts again on the next read. A tool whose gate command runs longer than that starts a second `cat-file` if it reads through the engine after. On the counting fixtures the gate command is `true`.
- **The fixture builders are rebuilt in every test.**
  - `factorytest.ClaimRepo` (`cmd/factory/internal/factorytest/claim.go:18-41`) starts 11 git processes. It is called 21 times directly and under every `Ship*` call.
  - `ShipPRRepoFiles` (`ship.go:64-99`) adds a factory `claim`, two commits, a verdict commit and a full `gate` (26 starts, above). That is about 60 git starts per call: 57 calls across the command-test packages (`shipPRRepo` 29, `shipPRRepoGate` 2, `shipPRRepoFiles` 26).
  - `ReviewRepo` and `OwnerRepo` are called 7 times each, `NewMergeJudge` 8.
  - `internal/state`'s `newRepo` (`internal/state/state_test.go:23-31`) copies the empty base but then starts `add`, `commit` and `push` for a README in each of its 17 direct callers.
- **`gitfixture.Copy` copies only an empty-commit base** (`internal/gitfixture/gitfixture.go:45-61`). It rewrites the clone's remote URL with no process (`setURL`). It knows no linked worktree, whose `.git` file and `.git/worktrees/<name>/gitdir` hold absolute paths.
- **`os.CopyFS` refuses symlinks** (Go's documentation: `ErrInvalid` on a symbolic link). It keeps the execute bits but not mtimes or inodes, so a copied checkout's index is stale-stat everywhere. `git status` refreshes it. Plumbing `diff-files` does not.
- **T-062's count test already holds the wrapper pattern** (`cmd/factory/statustest/gitcalls_test.go:105-133`, `gcExec`), and its golden output (`testdata/gitcalls/*.golden`) is what `status` and `next` must still print.
- **The process view's sequence diagram names each of these git calls** (`docs/architecture/process-view.md:38-65`), and its runtime table names the engine's git use (`:9`). The development view's `gitfixture` row names `Copy` and `Cleanup` (`docs/architecture/development-view.md:64`).

## Stages

Each stage is a commit series on this branch. Each leaves `make check` green and every top-level test name and `<ID> AC-n` of the merge-base in place, so the branch can merge after any of them.

### Stage 1: the engine reads refs, merge-bases and criteria once per command (AC-1)

- Changes `internal/adapter`: `FromBase` and `ResolveBase` take the refs listing and a `gitcat.Reader` the caller made, rather than starting `symbolic-ref`, `show` and `rev-parse`. They keep:
  - the refusal of a base that a tag or local branch shadows (D-010 §5, `CheckRef`);
  - `ErrNone` when the default branch has no adapter;
  - the reading of the adapter a second time when its `base` names another ref.
  `adapter.FromBase(repo)` stays as a wrapper for its other callers (`factory journeys`, `outcome`), so they change no behaviour.
- Changes `internal/state`:
  - `New` takes them too.
  - `ahead` reads `%(upstream:track)` where the upstream is `origin/<same>`.
  - One merge-base `rev-parse` replaces the overlay diffs and `--merged`, with the blob comparison through `gitcat`.
  - The overlay runs only for the ref `branchFor` chooses.
  - `missing` greps once per engine.
  Each memo lives in the `Engine`, as `mergedCache` and the rest do (`internal/state/state.go:210-215`). Where the batched call fails, the code falls back to today's per-branch call, so a ref git cannot compare reads as now.
- Changes `cmd/factory/internal/cli`: `loadAdapter` and `newEngine` share one listing and one reader per command. A command that writes (claim, the runner after a tool) still builds a new engine, and so a new listing and reader.
- **AC-1 test**: `cmd/factory/statustest/gitcalls_test.go`, a new top-level `TestGitStartsHalved` (or a subtest beside T-062's), named `T-086 AC-1: …`.
  - It runs the built binary `bin` through `gcExec` on `gcRepo`, once each for `status` and `next`, offline.
  - It asserts at most half of `t086Baseline = {"status": 17, "next": 10}` (the constant is commented "at 9d4a66f, measured with gcExec on gcRepo").
  - It asserts the output still equals T-062's golden files.
  - It `t.Logf`s `factory <cmd>: <n> git processes (<baseline> at 9d4a66f)` with the list.
  It reaches the system as a person does: the binary on a real repository, with only `PATH` changed.
- Engine tests in `internal/state` cover the paths the fixture does not exercise. Each names what it proves, not a count:
  - a branch with no upstream, and one whose upstream is another branch (the `rev-list` fallback);
  - a branch whose merge-base is its tip (merged);
  - an unrelated-history branch (no `^` line: reads as today's failed diff);
  - two merge-bases;
  - a base change to an item after the branch forked, which the branch did not touch (the base's copy stays);
  - criteria matched across two refs, with `AC-1` not matching `AC-10`.
- Updates `docs/architecture/process-view.md`: the "Reading the state" sequence (`:38-65`), the runtime table row (`:9`) and the snapshot invariant's sentence naming the memos (`:239`), which gains the listing, merge-bases and grep. Updates `docs/architecture/development-view.md`'s `internal/adapter` and `internal/state` rows if their exported signatures change.
- Writes the decision drafted below as "one refs listing…".
- Leaves alone: what any command prints, the state any item derives, and every tool's own git calls.

### Stage 2: tools share the worktree list and the engine's reads (AC-2)

- Changes `internal/tools`:
  - `Args` gains a field saying the tool reads the item's state. `new` and `noop` take it (`claim` and `merge` keep their own `Of`). The registry calls `Of` only for those, and for the rest checks only that the id is known, with `Of`'s error.
  - One `worktree list --porcelain` per `run`, shared by `mainWorktree`, `registered` and `itemWorktree`'s branch check. Its `branch` line replaces `symbolic-ref HEAD`.
  - `env.Here` is resolved when `gate --base` reads it.
  - gate starts one `rev-parse HEAD HEAD^{tree}`.
  - evidence and pr read `<sha>:<path>` through `Engine.Show`, take the engine's merge-base when `HEAD` is the branch's tip as the engine read it, and prune only when `worktree remove` fails.
  - pr reuses the staleness answer where the engine already computed it for the same pair of shas.
- **AC-2 test**: `cmd/factory/prtest`, a new top-level `TestToolGitStarts`, named `T-086 AC-2: …`.
  - It builds `shipPRRepo(t, "forge: github\n")` and `shipGH(t)`. Then, from the worktree, it runs the built binary `bin` (`--repo w`, online, the fake `gh` and the logging git first on `PATH`) once each for `gate T-1`, `evidence T-1` and `pr T-1`, in that order, on the one fixture.
  - It asserts each count is at most half of `t086ToolBaseline = {"gate": 26, "evidence": 26, "pr": 34}` (at 9d4a66f) and that each command exits 0.
  - It logs both counts, the command and its git list.
  The wrapper and `gcExec`-style helper go in `factorytest` (say `GitStarts(t, bin, dir string, env []string, args ...string) (stdout string, calls []string)`), since two packages use it; `gcExec` may call it.
- Existing tests hold what each tool prints and records: `prtest`, `gatetest`, the tools unit tests, and the in-process parity test `TestInProcess` (T-064 AC-1).
- Updates the development view's `internal/tools` row (`Args`, the shared worktree list) and the process view's "One step" or tools text where it names a tool's git calls. Writes the decision drafted below as "the registry derives…".
- Leaves alone: the gate's fetch, merge, commit and signature read; every write; what any tool prints, records or pushes.

### Stage 3: fixtures built once per package and copied, and the try (AC-3)

- Adds to `internal/gitfixture` a builder-keyed copy, say `Built(t, key string, build func(dir string) error) string`.
  - It runs `build` once per key per process, in a directory under the package's fixture root, under a `sync.Once` as `baseFor` does. A build error is returned to every caller of the key.
  - It copies the whole directory into `t.TempDir()` with `os.CopyFS`, then rewrites, with no process, every absolute path of the build directory: the remote URLs in each `.git/config`, each linked worktree's `.git` file, and each `.git/worktrees/<name>/gitdir`.
  - It returns the copy's root.
  `Copy` stays as it is.
- Moves onto `Built`, keyed by every argument that shapes the fixture:
  - `factorytest.ClaimRepo` (toolsYAML and items);
  - `ShipPRRepoFiles` (gate, extra, onMain, onBranch, serialised in sorted order);
  - `ReviewRepo`, `OwnerRepo` and `NewMergeJudge` where their setup is the same per key;
  - `internal/state`'s `newRepo` (the README commit becomes part of a `main` base built once);
  - `internal/runner`'s fixture builders that repeat the same sequence.
  A builder whose callers then change their copy keeps doing so on its own copy. A fixture that holds a symlink, or whose test reads its own build's timing or sha uniqueness, stays built per test (the item's Scope: "a fixture that differs is not forced onto a shared base").
- Its tests:
  - `internal/gitfixture` gains a test that two `Built` copies of one key share their commits;
  - a commit, push or worktree change in one copy is not seen in the other;
  - a copied linked worktree reads `git status` clean and is on its branch, with `git worktree list` from the copy naming only paths inside the copy.
  Every test that moved keeps its name and assertions. `tools/process/testnames_test.go` and the "no test asserts less" check (Verification) show none was lost.
- Measures each changed package's git starts with the wrapper, before and after, and writes them into `ship-notes.md`.
- **AC-3** reaches the system through the owner's try. The build writes into `ship-notes.md`:
  - `make test-times` at `origin/main` (before the merge) and at the tip;
  - `/usr/bin/time -l make test`'s real, user and sys at the tip;
  - `uptime` beside each;
  - how far the tip is from under 60s, `internal/runner` under 30s and every `cmd/factory/...` package under 30s.
  It does not claim the target. The same quiet run can accept T-085 AC-2, T-060 AC-5, T-061 AC-5 and T-064 AC-5.
- Updates the development view's `internal/gitfixture` row (`Built`; who starts from it) and the "Engine against real git" test layer (`docs/architecture/development-view.md:172`). Writes the decision drafted below as "fixtures built once per key…".
- Leaves alone: what each fixture holds, the engine and the tools.

## Decisions to record

### D-NNN — One refs listing, one cat-file, one merge-base call and one criteria grep per engine; the adapter is read through them (agent's choice)

**Context**: T-086 counted 17 git starts for `factory status` and 10 for `factory next` at 9d4a66f on T-062's fixture. 4 of them read the default branch, the adapter and the base, before the engine lists the same refs again. The rest of the repeats are one diff per branch per question (overlay, merged, ahead) and one `git grep` per criterion. Every runner loop and every tool builds such an engine.

**Decision**:
1. A command lists refs once: `for-each-ref` with each ref's sha, type, symref, upstream and upstream track, over `refs/heads refs/remotes/origin refs/tags`. `adapter.FromBase` reads origin's default branch and the base from it, and the adapter through the engine's `gitcat.Reader`, and keeps every refusal it has (D-010 §5).
2. The overlay and `merged` take every branch's merge-base from one `git rev-parse base...<branch> …`. The overlay compares the item's blob at the merge-base with the branch's, which is what `git diff base...branch` compares. A branch whose merge-base is its tip is merged. Only the ref `branchFor` chooses is overlaid.
3. `ahead` reads the upstream track when the upstream is `origin/<same name>`, and otherwise starts `rev-list` as before.
4. Criteria are grepped once per engine across every ref asked about, and matched with `CriterionPattern` in Go.
5. Where a batched call fails, the engine falls back to the per-branch call it made before.
6. All of it is memoised in the `Engine`. "An engine is a snapshot" holds: nothing is shared across a write or across commands.

**Consequences**: `status` starts 7 and `next` 3 on that fixture (T-086 AC-1 holds them to at most half of 17 and 10). A branch's cost to every engine is one argument of one `rev-parse`, and a blob read when its item differs. The adapter package now reads through a reader its caller hands it.

**Supersedes**: nothing.

### D-NNN — The tool registry derives an item's state only for a tool that reads it, and one command lists worktrees once (agent's choice)

**Context**: `tools.run` called `Engine.Of(id)` for every tool given an id, though `gate`, `evidence` and `pr` never read the state it gave. That costs a hasWork diff, a grep and a staleness diff in each. It also listed worktrees twice and asked each worktree's branch with `symbolic-ref`.

**Decision**: a tool's `Args` say whether it reads the state. The registry calls `Of` only for those, and for the rest refuses an unknown id with `Of`'s error. One `worktree list --porcelain` per run serves the main worktree, the item's worktree's registration and its branch. `env.Here` is read when a tool asks for it. Objects named by sha are read through the engine's `gitcat`.

**Consequences**: `gate` starts 13, `evidence` 11 and `pr` 15 on `shipPRRepo`'s fixture, against 26, 26 and 34 (T-086 AC-2). A new built-in tool that reads `env.State` says so in its `Args`, or reads a zero state.

**Supersedes**: nothing.

### D-NNN — Test fixtures with the same setup are built once per package and key and copied, linked worktrees included (agent's choice)

**Context**: `ShipPRRepoFiles` starts about 60 git processes and runs a factory `claim` and `gate` for each of its 57 calls. `ClaimRepo` and the state package's `newRepo` repeat the same `add`, `commit` and `push` per test. `gitfixture.Copy` (T-060, D-099) copies only an empty-commit base.

**Decision**: `gitfixture.Built` runs a builder once per key per test process and copies its whole directory into each caller's temp directory. It rewrites the build directory's absolute paths in remote URLs and linked worktrees' `gitdir` files with no process. A builder is keyed by every argument that shapes its fixture. A fixture with a symlink, or one a test needs fresh, stays built per test.

**Consequences**: copies share shas and dates, and a copied index is stale-stat until `git status` refreshes it. Each package's `TestMain` still calls `Cleanup`.

**Supersedes**: nothing.

## Verification

- Stage 1:
  - `go test -count=1 -run 'TestGitCalls|TestGitStartsHalved' -v ./cmd/factory/statustest` passes and logs 7 or 8 starts for `status` and 3 for `next`, with T-062's goldens unchanged.
  - `go test -count=1 ./internal/state ./internal/adapter ./cmd/factory/...`;
  - `go test ./tools/process` (architecture and test names).
- Stage 2:
  - `go test -count=1 -run TestToolGitStarts -v ./cmd/factory/prtest` logs gate ≤ 13, evidence ≤ 13 and pr ≤ 17;
  - `go test -count=1 ./internal/tools ./cmd/factory/...`.
- Stage 3:
  - `go test -count=1 -race ./internal/gitfixture ./internal/state ./internal/runner ./cmd/factory/...`;
  - the wrapper's counts per changed package, before and after, in `ship-notes.md` (`T086_LOG=/tmp/x.log PATH=<wrapper dir>:$PATH go test -count=1 ./<pkg>; wc -l /tmp/x.log`).
- Every stage:
  - `make check`.
  - No test lost, against `B=$(git merge-base origin/main HEAD)`: `go test -list '.*' ./...` at a worktree of `$B` and at the tip, each `grep -v '^ok' | sort`, and `comm -23 base tip` is empty.
  - `grep -rhoE '[A-Z]+-[0-9]+ AC-[0-9]+' --include='*_test.go' .` at `$B`, sorted unique, is a subset of the tip's.
- AC-3 (the owner's try): on a quiet 8-core Mac with a warm cache, run `make test-times` at `origin/main` before the merge and at the tip, and `time make test` at the tip. `make test` is under 60s, `internal/runner` under 30s, and no `cmd/factory/...` package is over 30s.

## For the build session

- **The counting test must run the binary, not `cli.Run`.**
  - `factorytest.Run` passes its env to the command, but `internal/tools/git.go:23` and `internal/state`'s `git` call `exec.Command("git")`, which looks git up on the test process's `PATH`. In-process, the wrapper on the env's `PATH` is never reached.
  - Use the package's `bin` (`factorytest.Main` builds it), as `gcExec` does.
  - `testgit` sets `GIT_CONFIG_GLOBAL` in the process, which the binary inherits, so the counts are the same as on the bench.
- **Measure the 9d4a66f baseline yourself before changing code**, as the item says. Use a worktree at 9d4a66f with the new test file copied in, or the test with the constant unset printing its count. This plan read 17, 10, 26, 26 and 34 there on 2026-11-30.
  - The gate fixture's adapter line was `forge: github\n` through `shipPRRepo`'s extra.
  - The commands ran from the item's worktree with `--repo <w>`: `gate T-1`, then `evidence T-1`, then `pr T-1` with `shipGH`'s env (online, no `--offline`).
  - A different order or fixture gives different numbers.
- **gate's budget is exactly 13 with no slack.** If one of its folds does not hold, the starts left to look at are:
  - the `config --bool commit.gpgsign` prediction: predicting "no" and correcting by amend only for signers adds two starts for them;
  - `commitFiles`' `status -- <file>` for each unchanged file, which can be one call for all files.
  If 13 cannot be reached, write a build stop naming the count and the call that blocks it (D-116). Do not raise the constant.
- **`git rev-parse A...B` prints B, A, then `^<merge-base>` lines** (checked: `git rev-parse origin/main...HEAD` printed HEAD's sha first). With two merge-bases there are two `^` lines. With unrelated histories there are none. Parse per argument as two positive lines and then the negative lines until the next positive, and match the positives to the tips you asked about. Pass `--end-of-options` first: refs come from `for-each-ref`, but the base comes from the adapter.
- **`git diff A...B` with several merge-bases**: check which one git's diff uses at the git this repository requires (2.38, `git merge-tree --write-tree`). Make the blob comparison use the same one, and cover it in the two-merge-base test.
- **`%(upstream:track)` is empty when in sync, `[gone]` when the upstream ref is missing**, and `[ahead N]`, `[behind M]` or `[ahead N, behind M]` otherwise. Use `%(upstream:track,nobracket)`, and fall back to `rev-list` for anything else.
- **`gitcat` stops after 2 s idle and starts again on the next read.** A test whose command waits longer than that between reads counts one more `cat-file`. The fixtures' gate is `true`.
- **Copying a checkout leaves its index stale-stat.** `git status` and porcelain `diff` refresh it. Plumbing `diff-files` or `diff-index` without `update-index --refresh` reads every file as modified. `dirtyTracked` uses `status`, so it is fine. Look for plumbing in any test that moves onto `Built`.
- **`os.CopyFS` fails on a symlink.** `noSymlinkBelow`'s tests and any fixture that commits a symlink stay built per test.
- **A built fixture's builder runs once with the first caller's `t`.** Return an error from `build` rather than calling `t.Fatal` in it, or a later caller hangs on the `sync.Once`, or reads a half-built base. `ShipPRRepoFiles` runs `factory claim` and `factory gate` in-process (`ToolsRun(Bin, …)`, `ShipRun`), so give it a builder form that returns errors.
- **The development view names each exported identifier of a test-helper package** (`docs/architecture/development-view.md:53`, `:64`). `tools/process/architecture_test.go` fails without `Built` and any new `factorytest` helper (`GitStarts`).
- **`tools/process/testgit_test.go` holds that no file but `testgit` isolates git.** The wrapper must not set `GIT_CONFIG_*` itself.
- **T-062's `gcBaseline` and its golden files stay.** T-086's constants are new names beside it, so T-062 AC-1 keeps testing what it tested.

## Read first

- `docs/architecture/process-view.md#reading-the-state`
- `docs/architecture/process-view.md#for-the-next-milestones`
- `docs/architecture/development-view.md#package-map`
- `docs/architecture/development-view.md#test-layers`
- `docs/architecture/development-view.md#for-the-next-milestones`
- `docs/work-items/T-085/plan.md`
- `docs/decisions/D-105.md`
- `docs/decisions/D-152.md`
- `docs/gotchas.md#the-engine-reads-git-not-your-checkout`
- `docs/gotchas.md#writing-tests`
