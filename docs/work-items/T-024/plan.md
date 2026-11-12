# T-024 plan: A shipped item whose branch no longer merges into the base goes back to ship, and status says how far behind the base its gate ran

## Owner questions

None.

## Answers taken

- **Git, not the forge, says whether the branch merges** (D-029 §1, the item's Scope). The forge's `mergeable` field is out of scope.
- **The behind-count routes nothing** (D-029 §1, the item's Scope): a base that moved without a conflict sends nothing back. T-025 gates the base's tip.
- **Order against T-023** (the item's Notes, agent's choice, drafted below as decision A): the conflict is read only where `Engine.Of` would otherwise say `shipped`, after T-023's `openPR` and `reviewed`. `commented`, `built`, `refuted` and `verified` with an open pull request keep their state; their rounds end in a ship whose step 1 meets the conflict anyway.
- **A clean base merge keeps the tests verdict current; a conflict resolved outside `items_dir` makes it stale** (D-041 §2). So a ship from the new state that resolves a conflict in code ends at `built`, and D-024 §3–4's `back: [built]` counts it `sent back`.
- **A new state, not a note on `shipped`** (agent's choice, decision A): `shipped`'s next is `merge`; a note cannot change the next step without a routed override, and `runner.Step` and the ship step's `from` need a state name to start from. Name: `conflicted`.
- **No gate record, no count** (the item's Notes, agent's choice): there is no sha to count from; the conflict is still read.
- **The count reads only the gate record's `sha`** (agent's choice, decision A): a record that does not parse, or whose sha is not a commit, shows no count and adds no note. It is a detail, not evidence; `factory pr` already says when a gate record is stale or broken.
- **If T-023 has not merged when the build starts** (agent's choice, not a decision: it is how to build, not what): the build merges `origin/feat/T-023-a-shipped-item-whose-pull-request-has-un` into this branch first, so the code it extends exists; the pull request shows T-023's commits until PR #50 merges. See `## For the build session`.

## Facts

Checked on 2026-11-12 against `origin/main` (42c4071) and T-023's branch (`origin/feat/T-023-a-shipped-item-whose-pull-request-has-un`, e18adc1), which `factory status` reads `shipped`, PR #50, **not merged**.

- The item's `depends_on: [T-023]` reads done only from T-023's branch overlay: `origin/main:docs/work-items/T-023.md` says `status: pending`; the branch says `done` (`git show <T-023 branch>:docs/work-items/T-023.md:4`). A claimed item skips the dependency check (gotchas, "The engine reads git, not your checkout").
- On `origin/main`, an open pull request with work is `Shipped` unconditionally: `internal/state/state.go:434-435` (`case open: s.State = Shipped`). T-023's `openPR` and `reviewed` are not on main yet.
- On T-023's branch, `Engine.Of`'s `case open:` calls `e.openPR(...)` (`internal/state/state.go:461` there); `openPR` (`:664-692`) returns `tested`'s state with the judge running, `Verified` until `namesHead`, then `reviewed`; with no judge, `Built` for an unpushed local fix, else `reviewed`. `reviewed` (`:716-765`) returns `Shipped` or `Commented`. Every `Shipped` an open pull request with work can read comes out of `reviewed`, so that is the one place to check the conflict.
- T-023 adds `Commented` (`internal/state/state.go:45`, `:59` on its branch) and `steps/ship.md`'s `to: [shipped, done, commented]` there; on main `steps/ship.md:8-10` is `from: [built, verified]`, `to: [shipped, done]`, `back: [built]`.
- `Engine.CleanMerge` (`internal/state/state.go:705-722` on main) runs `git merge-tree --write-tree --name-only --no-messages -z a b`, treats exit 1 as a conflict and any other error as failure, and returns ok only when every conflicted path is inside `items_dir`. T-024 needs any conflict, `items_dir` included (the pull request cannot merge either way), so it reuses the call, not the `items_dir` filter.
- `e.Adapter.Base` holds the full ref (`refs/remotes/origin/main`) after `state.New` (gotchas, adapter base); `adapter.Short` shows it short (`internal/state/state.go:389`).
- The gate record is `<items_dir>/<ID>/gate.md`; its frontmatter `sha` is "the head the command ran at: the base's merge, before the record's own commit" (`internal/tools/gate.go:37-38`, field `:52`). `internal/tools` imports `state` (`internal/tools/pr.go:172` calls `env.Engine.OnlyItemsChangedSince`), so `state` cannot import `tools.GateRecord`; it parses the one field itself with `items.Frontmatter` (`internal/items/items.go:157`).
- `State` (`internal/state/state.go:86-97` on main; `Of` at `:336`) has no field for a count; `factory status`'s DETAIL column is built in `print` (`cmd/factory/main.go:510` on main, `:506-531` on T-023's branch): unnamed, waits on, PR, then the notes. `--json` encodes `State` as is.
- `runner.Step` (`internal/runner/runner.go:228-240`) counts a `to` state as `advanced` when `now.Next != st.Skill`, and a `back` state as `sent back` when it differs from the start state. From `conflicted`, `shipped` (next `merge`) is advanced and `built` is sent back, with no change to the runner.
- `TestStepsMatchTheGraph` (`steps/steps_test.go:148-170`) fails on a `from` state not in `state.Names()`; `Names()` (`internal/state/state.go:69-71`) must list the new state.
- `brief.Build` warns when the item's state is not in the step's `from` (`internal/brief/brief.go:118-119`), so `ship.md`'s `from` must name `conflicted`.
- With `forge: none` no item reads `shipped`: `Of` adds "done on its branch, not yet in …" and reads on (`internal/state/state.go:386-390` on main); nothing in `internal/state` reads `shipped.md` (`grep -rn shipped.md internal/state` finds nothing). The item's note "with `forge: none`, where `shipped` means `shipped.md` exists" is wrong; the route exists only where the pull request lookup reads an open pull request.
- Test fixtures on T-023's branch: `builtRepo`, `parsedPR(yml, &body)`, `prBody`, `CoversHead` (`internal/state/review_test.go:13-45`); `reviewGH` fake `gh` for `cmd/factory` (`cmd/factory/review_threads_test.go:16-55`); `TestTheJudgeOnAnOpenPullRequest` and `TestAReviewRound` (`internal/runner/runner_test.go:480`, `:611` there) drive `runner.Step` with a fake `claude` and an open pull request.

## Stages

### Stage 1: a conflict with the base's tip reads `conflicted`, next `sf-ship`, and the ship step starts from it (AC-1, AC-3)

Invariants kept (logical view, "Invariants a change must not break"): a new state is derived, never set, from git alone; nothing is stored; the engine gates nothing (the owner can still merge, and a conflict only routes). Extension point: "A state" (logical view's table): constant, `Names()`, `nextStep`, a case in `Engine.Of` at the right precedence, the views, design.md's graph, tests.

Changes:
- `internal/state/state.go`: `Conflicted Name = "conflicted"` ("pull request open, its branch conflicts with the base's tip"), in `Names()` and `nextStep` (`sf-ship`). `Engine.conflicts(ref string) (paths []string, ok bool, err error)`: `git merge-tree --write-tree --name-only --no-messages -z <e.Adapter.Base> <ref>`; exit 0 is clean, exit 1 a conflict with its paths, anything else an error. In `Of`'s `case open:`, after `openPR`: when the state is `Shipped` and `conflicts` says so, `Conflicted`, with a note `conflicts with <short base> in <paths, at most 10, then "N more">`. A git error is a note (`could not merge-tree with <base>: …`) and `Shipped` stays: an error never routes. Share the exit-code handling with `CleanMerge` rather than copy it.
- `steps/ship.md`: `from: [built, verified, conflicted]`. Step 1 gains one sentence: an item that read `conflicted` no longer merges into the base; the gate's merge meets the conflict, which is resolved as the step already says, and step 2 decides whether the resolution goes to the judge. Then `go test ./steps -update`.
- Tests: `internal/state/conflict_test.go` (`T-024 AC-1`): a repo from `builtRepo` with `parsedPR`; the base and the branch change one line of one file two ways → `conflicted`, next `sf-ship`, the path in the note; the same with a base change that merges cleanly → `shipped`; a conflict only in `items_dir` → `conflicted` too; an item with unresolved threads (fake `LookupThreads`) and a conflict stays `commented`; a stale tests verdict with a conflict stays `built`. "No call to the forge": the fakes count calls; the conflicting and the clean case make the same calls (one PR lookup, one threads lookup), and the `PR` carries no merge field. `internal/runner/runner_test.go` (`T-024 AC-3`), as `TestAReviewRound`: an item reading `conflicted`; the fake `claude` merges the base, resolves, and (a) with the resolution inside `items_dir`, or no tests judge, pushes and leaves the pull request body naming the head → `advanced` to `shipped`; (b) with the judge running and the resolution outside `items_dir` → `sent back` to `built`, next `sf-judge-tests`, one attempt. A `steps_test.go` check that the rendered ship step names `conflicted` in its step 1.
- Docs, same commit: logical view's state table and count ("seventeen") and the `Of` order paragraph; design.md's graph (`shipped ─▶ conflicted ─▶ sf-ship`) and table; process view's "Reading the state" (one `merge-tree` per item with an open pull request); scenarios: a numbered scenario for it, its row out of "Planned scenarios", the summary's count; README's "fifteen/sixteen states"; development view only if a file is added to the package map; gotchas (see below).
- Leaves alone: the forge, `factory pr`, `factory gate`, `runner.Step`'s logic, `filing` (a pull request that only files or plans is never read for conflicts).

### Stage 2: status and `status --json` show how far behind the base the gate ran (AC-2)

Invariants kept: a detail routes nothing; the engine reads the record from git at the branch, never the checkout. Extension point: a `State` field read from a file on the item's branch (as verdicts are), printed by `cmd/factory`'s `print`.

Changes:
- `internal/state/state.go`: `State.GateBehind int `json:"gate_behind,omitempty"``. In `Of`, wherever `open` with work (every state `case open:` yields, `conflicted` included): read `<items_dir>/<ID>/gate.md` at `ref` with `e.Show`, parse `sha` with `items.Frontmatter` into a one-field struct; when the sha is 7–64 hex digits and `IsCommit`, `GateBehind = git rev-list --count <sha>..<e.Adapter.Base>`. No record, a record that does not parse, a sha that names no commit, or a count of 0: field 0, so JSON omits it.
- `cmd/factory/main.go` `print`: when `GateBehind > 0`, a detail `gate ran <n> commit(s) behind <short base>` after the PR URL.
- Tests: `cmd/factory/gate_behind_test.go` (`T-024 AC-2`), running the binary's `run` against a temp repo with the `reviewGH` fake `gh` (an open pull request, no threads): a gate record whose `sha` is the merged head, then two commits on the base → status's DETAIL says 2 behind and `--json` has `"gate_behind": 2`; the record at the base's tip → neither shows; no `gate.md` → neither shows; a `gate.md` whose sha names no commit → neither. A `state` unit test for the count itself is optional; AC-2 is proved through the CLI.
- Docs, same commit: logical view (the field, beside the state table), process view's "Reading the state" (`show gate.md`, `rev-list --count`), scenario 1 ("what is in flight") or the stage 1 scenario names the detail.
- Leaves alone: routing, `factory pr`'s Gate section, the `factory/gate` status (T-025).

## Decisions to record

### Decision A (the build takes the next free id with `make next-id P=D`; T-023's branch holds D-042 and D-043)

```markdown
# D-NNN — A shipped item whose branch conflicts with the base's tip reads conflicted, next sf-ship; status counts the base commits its gate has not seen

**Date**: <build date>

**status**: proposed

**Accepted by**: nobody yet. T-024, under D-029 §1. Points 1 to 4 are the agent's choice.

**Context**: D-029 §1 has the graph read, after the pull request opens, whether the item's branch still merges into the base's tip, from git alone. A merge can leave every other open pull request in conflict while each reads `shipped` and its `factory/gate` stays green (T-024).

**Decision**:

1. **A state, `conflicted`** (agent's choice). Where `Engine.Of` would read an open pull request with work as `shipped` (after T-023's `openPR` and `reviewed`), `git merge-tree --write-tree <base> <branch>` exiting 1 makes it `conflicted`, next `sf-ship`, the conflicted paths in a note. A conflict only inside `items_dir` counts: the pull request cannot merge either. A git error is a note and the item stays `shipped`. Reusing `shipped` with a note was rejected: its next is `merge`, and the runner and the ship step's `from` need a state to start from.
2. **Precedence** (agent's choice). `commented`, `built`, `refuted` and `verified` keep their state when the branch also conflicts: each round ends in a ship, whose gate merges the base and meets the conflict.
3. **The ship step starts from `conflicted`.** Its gate's merge is the fix. A resolution outside `items_dir` makes the tests verdict stale (D-041 §2), so with the judge running the item reads `built` and the step is `sent back` (D-024 §3); otherwise the ship ends at `shipped`.
4. **The behind-count** (agent's choice). `State.GateBehind`, shown in `status` and `status --json` as `gate_behind`, is `git rev-list --count <gate.md's sha>..<base>` for an item with an open pull request and work. No record, an unparsable one, or a sha that names no commit shows nothing. It routes nothing (T-025 gates the base's tip).

**Consequences**: one `git merge-tree` and at most one `git rev-list` per item with an open pull request on each read; offline and with any forge, since only the pull request's being open comes from the forge. A base that keeps moving can send an item through ship more than once; `factory run`'s `--max` and `--budget` bound it (D-024). A ship from `conflicted` that advances is the item's latest ship, so `factory log`'s cycle time runs to it. With `forge: none` no item reads `shipped`, so the route does not arise there. Needs git 2.38 or later, as D-041 does.

**Supersedes**: nothing.
```

## Verification

- Stage 1: `go test -count=1 ./internal/state -run 'Conflict|OpenPullRequest'`, `go test -count=1 ./internal/runner -run 'Conflict|ReviewRound|SentBack'`, `go test -count=1 ./steps`; `make check`. Manual: in a scratch clone, make a branch conflict with `origin/main`, `bin/factory --offline status` reads nothing new (offline: no open pull request), and online on this repository, after another pull request merges over a shared file, `bin/factory status` reads `conflicted → sf-ship` for the one that no longer merges; `bin/factory brief <ID>` renders the ship step with no "this step starts from" warning.
- Stage 2: `go test -count=1 ./cmd/factory -run GateBehind`; `make check`. Manual: `bin/factory status` and `bin/factory --json status` on this repository with an open pull request after `origin/main` moved: the detail and `gate_behind` show the count; `git rev-list --count <sha>..origin/main` gives the same number.
- Every stage: `grep -rn "T-024 AC-" --include='*_test.go' .` names AC-1 and AC-3 after stage 1, all three after stage 2.

## For the build session

- **T-023 is not on `origin/main` yet** (PR #50 open on 2026-11-12). Stage 1 extends its `openPR`/`reviewed`, `Commented` and `steps/ship.md`'s `to`. Before building, `git fetch` and check `git merge-base --is-ancestor origin/feat/T-023-a-shipped-item-whose-pull-request-has-un origin/main`. Merged: merge `origin/main` into this branch. Not merged: merge T-023's branch into this one and say so in the pull request; once #50 merges, merging `origin/main` removes its commits from the diff. Do not copy its code by hand.
- **The item's note on `forge: none` is wrong**: the engine never reads `shipped.md` and no item reads `shipped` with `forge: none` (see Facts). Don't write a `forge: none` case for AC-1; say so in decision A's Consequences (drafted) and, if the views claim otherwise, fix them.
- **Don't reuse `CleanMerge` as is**: it returns ok for a conflict only inside `items_dir`, which for T-024 is still a conflict. Share the merge-tree call and exit-code handling, keep the filter in `CleanMerge`.
- **Pass `e.Adapter.Base` (the full ref) and `ref` to git as they are**, never text from a file; the gate record's `sha` reaches git only after `shaRe` and `IsCommit`, as verdict shas do.
- **Gotcha to add** (`docs/gotchas.md`, "The engine reads git, not your checkout"): an open pull request reads `conflicted` from the merge of the branch's head and the base's tip as the engine reads them; a resolution committed locally but not pushed counts only while the local branch is strictly ahead of its remote, and `factory pr` is what updates the pull request. And: `gate_behind` counts from the gate record on the branch, so a gate run after the conflict's resolution resets it.
- **Views to update** (stale after this item): `docs/architecture/README.md:32` ("fifteen states"; T-023 makes it sixteen in logical-view only, check README after merging it), `docs/architecture/logical-view.md:103` and its table, `docs/design.md`'s graph and table, `docs/architecture/process-view.md` "Reading the state", `docs/architecture/scenarios.md` (the planned row "A branch that no longer merges into the base sends its item back to ship" becomes a numbered scenario).
- **`runner.Report`** counts the latest advancing ship as the item's ship; a ship from `conflicted` moves it later. No change is planned; it is in decision A's Consequences.

## Read first

- `CLAUDE.md`
- `docs/architecture/logical-view.md#states-and-the-graph`
- `docs/architecture/logical-view.md#for-the-next-milestones`
- `docs/architecture/process-view.md#reading-the-state`
- `docs/architecture/process-view.md#one-step`
- `docs/architecture/scenarios.md#16-a-built-item-is-judged-before-ship`
- `docs/architecture/scenarios.md#planned-scenarios-not-built-yet`
- `docs/design.md#the-graph`
- `docs/gotchas.md#the-engine-reads-git-not-your-checkout`
- `docs/gotchas.md#writing-tests`
- `docs/decisions/D-024.md`
- `docs/decisions/D-041.md`
