# T-140 plan: An item takes its base from a front-matter field the adapter names, so a group of items ships into one short-lived integration branch

## Owner questions

None.

## Answers taken

- **Every call this item needs is in scope of D-005's agent's choice**, so none goes to the owner. Pushing a new branch to the item's own remote is what `claim` already does (`internal/tools/claim.go:184`); the spec judge said so too (`judgments/spec.md`, point 5). Nothing irreversible and nothing outside the repository (D-005, D-054 §2).
- **The adapter is trusted only from origin's default branch** (D-010 §1, §2, §5): `item_base` is read from that copy, never from the `base:` hop, a branch or the checkout. `--config` stays the operator's, as for every field (D-010 §3).
- **Done is read from the base, with the forge as a guard** (D-048, D-137): this plan keeps the rule and changes only which base: the item's own. See D-NNN §4 below.
- **A dependency counts once the base holds it done** (BUG-032): kept, with "the base" now the dependent's own base. See D-NNN §5.
- **The engine adds no check and no gate** (D-001): an item whose field is bad reads `unready` with a note, as an item that does not parse does (BUG-002, BUG-042); nothing refuses a command except what reads the item's base (`claim`, and the tools through the registry).
- **A spec verdict's notes** (`judgments/spec.md`, "Notes for the plan"): AC-4's "a ref outside `ref`'s form" is pinned below (D-NNN §3), and the `depends_on` rule is recorded (D-NNN §5).
- The item's five draft decisions (its Notes) are taken as written, with the `depends_on` one settled; they are drafted as one decision, D-NNN, below.

## Facts

Checked against the code at `1b7c473d`.

1. One base per adapter: `Base string \`yaml:"base"\`` (`internal/adapter/adapter.go:30`). `state.NewIn` resolves it to a full `refs/remotes/` name and writes it back into the adapter (`internal/state/state.go:312-320`); every git call in the engine then reads `e.Adapter.Base` (about 50 uses in `internal/state/state.go` alone: `overlayBranches` :439-441, `claim` :662-667, `merged` :715-721, `mergedBranches` :746, `Ref` :912-925, `Of` :1125-1335, `conflicted` :2106-2108, `hasWork` :2284-2285, `grepCriteria` :2377).
2. The engine's caches are per base: `mergedCache`, `aheadCache`, `staleCache`, `bases`, `named`, `mergedSet` (`internal/state/state.go:255-284`) all hold answers against `Adapter.Base`. The pull request caches (`prCache`, `listing`, `releaseCache`) are keyed by branch and do not depend on the base (`:263-269`).
3. `load` reads items at the base with `items.LoadCat(cat, a.Base, a.ItemsDir)` (`internal/state/state.go:333`), copies them into `BaseItems` (`:371-374`), then overlays each branch's own item (`overlayBranches`, `:439-479`). The engine keeps neither the refs listing nor a parent; `NewIn` hands the cat-file to `runtime.AddCleanup` (`:328`).
4. Done today: `baseDone := e.BaseItems[id].Status == "done"` (`internal/state/state.go:1217`), with the D-048/D-137 cases at `:1218-1233`. A merged pull request releases the branch (`e.releases`, `:1183-1189`) and the item is then read as `BaseItems` holds it (`:1240-1243`).
5. Dependencies are counted against `BaseItems` (`internal/state/state.go:1247-1254`).
6. `claim` (the engine's) skips a branch the base has merged (`internal/state/state.go:667`, `e.merged(b)`), so a branch merged into a group's branch claims nothing in an engine whose base is that group's branch, and still claims in one whose base is the default branch.
7. `items.Item` has fixed fields (`internal/items/items.go:25-45`); `Frontmatter` decodes with plain `yaml.Unmarshal` (`:234`), so an unknown key such as `group:` is dropped today, not refused. Nothing in `Item` can carry a field the adapter names.
8. `fromDefault` returns the hop's adapter `h` when the default branch's `base:` names another ref (`internal/adapter/adapter.go:981-992`): every field of `h` comes from the hop, so a new key would be read from the hop unless copied from the default copy.
9. `adapter.CheckRef` refuses an empty ref, one starting with `-`, and one naming no commit (`internal/adapter/adapter.go:881-890`); `remoteRef` additionally requires the resolution to land under `refs/remotes/` (`:1035-1053`). Both need the ref to exist; a group ref that claim has yet to create does not.
10. The tools get one engine from the command (`cmd/factory/internal/cli/cli.go:646`, `newEngine` at `:1235`); `tools.run` sets `env.Vars.Base` from `env.Engine.Adapter.Base` (`internal/tools/registry.go:294-295`) and every tool reads the base from there: claim's branch (`internal/tools/claim.go:139`, `:143`), worktree (`internal/tools/worktree.go:53`, `:64`), gate's merge (`internal/tools/gate.go:154`, `:165`), pr's base (`internal/tools/pr.go:172`), merge's fresh engine (`internal/tools/merge.go:54-63`, built from `e.Adapter`), evidence's base column (`internal/tools/onbase.go:64-72`, `internal/tools/evidence.go:354`).
11. The item cites `internal/tools/openpr.go:32` and `:90` as where a pull request is opened into the base. That is `open-pr`, which serves only a filing branch (`docs/<ID>-file`) and a decision's judge branch (`internal/tools/openpr.go:27-31`); an item's own pull request takes its base at `internal/tools/pr.go:172`. Filing and judge branches stay on the default branch.
12. `claim` makes the branch from `a.Base` and edits the item file in the worktree (`setStatus`, `internal/tools/claim.go:167`); a group's branch made before the item was filed holds no copy of that file, so `setStatus` would fail there. Its fetch reaches only `<type>/<ID>*` past the clone's refspec (`claimFetch`, `:211-218`), not a group's branch.
13. `brief.Build(e, id, step)` (`internal/brief/brief.go:65`) reads the base from `e.Adapter` (e.g. "Branch: none yet; branch from" at `:163`); the runner makes the item's worktree from `e.Adapter` (`internal/runner/runner.go:1997-2000`).
14. `sweep` sweeps only items whose base copy (`env.Engine.BaseItems`, the default branch) says done, and only refs matching `^(feat|fix|chore)/<ID>(-.*)?$` and `docs/<ID>-file` (`internal/tools/sweep.go:77-82`, `:97-127`): an `integration/<value>` branch never matches, and a group item is swept only after its group merges into the default branch.
15. `pr` writes `Closes #<issue>` into the body (`internal/tools/pr.go:165`). GitHub closes an issue from that line only when the pull request merges into the default branch, so an item's issue stays open until the group's pull request merges (a person's, out of scope).
16. The architecture test requires every yaml field of `adapter.Adapter` and `items.Item` to be named in the logical view (`tools/process/architecture_test.go:119-127`); `yamlFields` skips a field whose tag name is empty (`:83-93`), so an `,inline` map adds no name.
17. Key invariants 3 and 5 of the logical view (`docs/architecture/logical-view.md:247`, `:249`) speak of "the base" and of the adapter read from origin's default branch; the process view's first invariant is that an engine is a snapshot of one command (`docs/architecture/process-view.md:255`).
18. `nextStep[Unready]` is `owner` (`internal/state/state.go:77`).

## Stages

The extension points used: "An adapter field" and "A work-item field" (`docs/architecture/logical-view.md#extension-points-in-the-model`), and `Engine.Of` for the state (a rule over git and the forge, no new state). The invariants kept: a state is a pure function of git and the forge; one branch per item found by name; done only when the base says so (now the item's base); the adapter read from origin's default branch; an engine is a snapshot (sub-engines are built inside the command from its one refs listing and cat-file).

### Stage 1: the `item_base` key and the item's base, with a bad value reading `unready` (AC-4)

Adds:
- `adapter.ItemBase` (`field`, `ref`, `pattern`, `create_from`) and `Adapter.ItemBase *ItemBase \`yaml:"item_base"\``; `checkItemBase` in `Parse` (D-NNN §2); `fromDefault` sets the hop's `ItemBase` from the default copy (Fact 8).
- `items.Item.Fields map[string]any \`yaml:",inline"\`` (or `yaml.Node` values; the build picks) so the adapter-named field is read; `Item.Field(name) (string, bool, error)` gives a scalar's text, an error for a mapping or a list.
- `state.Engine.ItemBase(id) (base string, note string, err error)`: the item's base by D-NNN §3, the default base for an item with no field or a repository with no key. `Of` checks it right after the broken-file case: an error reads `unready`, next `owner`, the note `<field>: "<value>" <reason>` (D-NNN §3).
- Docs: the logical view's adapter table (`item_base`) and work-items table (the adapter-named field), process.md §1's table (one row: "the field `item_base.field` names"), `docs/work-items/_TEMPLATE.md` untouched (the field is optional and its name the adapter's), `examples/kaze.factory.yml` and `examples/studiolo.factory.yml` untouched (neither repository groups items); the decision D-NNN.

Leaves alone: every engine read of the base. A valid group value changes nothing yet: the item reads against the default base as today. The key is documented as taking effect with stage 3.

Test (reaches the system as a command): `cmd/factory/statustest/itembase_test.go` builds a fixture with a bare origin whose default branch's adapter sets `item_base` and items with `group: "Billing Export"` (fails `pattern`), `group: main` under `ref: "origin/{value}"` (the default branch), and `group: "a..b"` under a permissive pattern (fails `git check-ref-format`), runs `factory status --json` and checks each reads `unready` with a note naming `group` and the value: `T-140 AC-4`. Unit tests in `internal/adapter` for `checkItemBase`'s refusals and the hop keeping the default's key (not named by an AC).

### Stage 2: status, next and run read each item against its own base (AC-3, AC-5)

Adds:
- `Engine.For(id) (*Engine, error)`: the engine whose `Adapter.Base` is the item's base. The default base is the engine itself; a group's is a sub-engine built once per command and memoised by full ref, from a copy of the adapter with `Base` set to the group ref and `Home` (`yaml:"-"`, the default base's full ref) kept, on the parent's refs listing and cat-file (keep the listing in `Engine`), sharing the parent's pull request listing and `prCache` (one `gh` listing per command, T-122), with fresh per-base caches (Fact 2). The sub-engine registers no cleanup and is closed with its parent.
- `Of(id)` dispatches: when `For(id)` is not the engine itself, the answer is the sub-engine's `of(id)`; a sub-engine never dispatches again for an item of its own base. An item the group's branch does not hold (filed on the default branch after the group's branch was made) is copied into the sub-engine's `Items`, not its `BaseItems` (so its base copy is not done).
- A group ref that the remote does not hold: the item is read by the parent (the default base) with the note `<field> <value>: <ref> is not on the remote; read against <default>` (D-NNN §4).
- `State.Base` (`json:"base,omitempty"`), the short group ref when it is not the default base; `factory status` prints `base: <ref>` in DETAIL.
- `All`, `NextReady` and `queue` already go through `Of`; decisions and try rows stay the parent's.
- Docs: the process view's "Reading the state" (a sub-engine per group base, the same listing and cat-file), the logical view's key invariant 3 ("the item's base"), its "Known limits" (the done rule's cases, D-NNN §4), a new scenario `docs/architecture/scenarios/T-140.md`.

Leaves alone: the tools (`claim`, `gate`, `pr`, `merge`) and the brief, which still use the command's engine.

Test: `cmd/factory/statustest/itembase_test.go` adds one fixture with groups `billing-export` and `search` and one item with no field: an item whose branch (made from `origin/integration/billing-export`, with its `docs(<ID>): done` commit) is merged into that branch reads `done`; an item with work on a branch made from `origin/integration/search` reads `building` (or what its branch says against that base); the item with no field reads what the same fixture without `item_base` reads (the test runs both and compares rows), all in one `factory status --json` run, offline: `T-140 AC-3`. AC-5 in the same file: after the item merges into its group, `factory status --json` reads it `done`; the test then merges `integration/billing-export` into `main`, deletes it on the bare origin, fetches with `--prune`, and it still reads `done`, offline and with a fake `gh` that answers its pull request `MERGED`: `T-140 AC-5`.

### Stage 3: claim, gate, pr and merge use the item's base (AC-1, AC-2)

Adds:
- `tools.run` swaps `env.Engine` for `env.Engine.For(id)` before `env.Vars` is set, for an item tool (not `gate --base`, `sweep`, `open-pr`, nor a decision id), so `Vars.Base`, `{base}` in a tool override and every tool's `Adapter.Base` are the item's base (Fact 10). `brief.Build` and the runner's `worktree` take `e.For(id)` too (Fact 13).
- `claim`: before its engine, it resolves the item's base by `ItemBase`; when the group ref is missing, it resolves `create_from` (default: the adapter's `base:`) with `adapter.ResolveBase`, pushes that commit to `refs/heads/<group branch>` on the base's remote (no force; a rejected push because another clone made it is followed by a fetch and the ref it made is used), fetches it, and only then builds the engine (D-NNN §6). `claimFetch` adds the group's branch as one more refspec (Fact 12). When the item file is missing in the new worktree, claim writes the default branch's copy before `setStatus` (Fact 12).
- `merge` keeps working through `env.Engine` (built from the sub-engine's adapter, Fact 10); `mergeNoForge` fast-forwards the group's branch.
- `sweep`: no code change; a test that a sweep after the item is done keeps `integration/<value>` (the item's Note; D-NNN §7).
- Docs: the process view's "One step" (claim's group ref), the physical view's trust boundaries (claim pushes the group's branch to the base's remote), process.md §3 (an item's branch starts from its base, which `item_base` can make a group's), process.md §5 (a group item's pull request goes into its group's branch; the group's into the default branch is a person's), gotchas (Fact 15), and the T-140 scenario's steps for claim, gate and pr.

Leaves alone: `gate --base` (the default base's tip), `open-pr` (filing and judge branches stay on the default branch), the dashboard's steering branches, `factory file`, `inbox`, and the group's own pull request into the default branch (out of scope).

Tests: `cmd/factory/claimtest/itembase_test.go`: with `item_base` on the default branch and an item `group: billing-export`, `factory claim <ID>` with no `integration/billing-export` on the bare origin makes it from `create_from` and pushes it (`git ls-remote` on the origin lists it), and the item's branch's first parent is that ref's commit; a second item in the same group claims from the existing ref, which does not move: `T-140 AC-1`. `cmd/factory/gatetest/itembase_test.go`: after a commit lands on `origin/integration/billing-export` and another on `origin/main`, `factory gate <ID>` leaves the item's branch holding the first and not the second: `T-140 AC-2`. `cmd/factory/prtest/itembase_test.go`: a fake `gh` logs its arguments; `factory pr <ID>` calls `gh pr create` with `--base integration/billing-export`: `T-140 AC-2`. `cmd/factory/mergetest` or `internal/tools/sweep_test.go`: a sweep after the item is done keeps the group's branch (no AC; the item's Note).

## Decisions to record

### D-NNN — An item takes its base from a front-matter field the adapter's `item_base` names; done, dependencies and every tool read that base

(D-NNN is the next free id at build time, `make next-id P=D`; D-207 on 2026-12-16. Written in stage 1, sections 4 to 7 stated there and built in stages 2 and 3.)

**Date**: <build date>

**status**: proposed

**Accepted by**: —. Origin: T-140 (issue #325); the item's Notes drafted §3 (refusal over fallback), §4, §6 and §7, the spec judge asked for §3's concrete check and §5; every section is the agent's choice under D-005.

**Context**: An adapter has one `base:`, and every branch, gate, pull request and state reads it (`internal/adapter/adapter.go:30`, `internal/state/state.go:312-320`). A repository where every pull request into the default branch waits on a person's review wants to ship a group of items into one short-lived integration branch and review the group once; today that takes a temporary adapter passed with `--config`, one group at a time, outside D-010's rule.

**Decision**:

1. **The key.** `item_base` (optional, read only from origin's default branch's adapter; a `base:` hop's copy of it is ignored, D-010 §2) holds `field` (the item's front-matter key), `ref` (a template with `{value}` once), `pattern` (a Go regexp the value must match) and `create_from` (the ref a missing group branch is made from; default: the adapter's `base:`). Absent, nothing changes.
2. **What `Parse` refuses** (agent's choice): `field` empty, not `[a-z][a-z0-9_]*`, or one of the item's own fields (`items.Item`'s yaml names); `ref` without exactly one `{value}`, or not starting with the base's remote and a `/` (`origin/`), since claim pushes there; `pattern` empty or not compiling; `create_from` starting with `-`. A required `pattern`, because the value becomes part of a ref name.
3. **The item's base, and when it is refused** (agent's choice). No field, or an empty value: the adapter's `base:`, as today. Otherwise the value (a scalar's text; a list or mapping is refused) must match `pattern`; the filled `ref` must not start with `-` (`CheckRef`'s first test), `refs/remotes/<filled ref>` must pass `git check-ref-format`, must not be the default branch's full ref nor the adapter's base, and, when it exists, must resolve with `adapter.ResolveBase` to exactly `refs/remotes/<filled ref>` (D-010 §5: a tag or local branch of that name does not stand in). A refused value makes the item `unready`, next `owner`, with the note `<field>: "<value>" …` saying which test failed, before anything else is read about it; it never falls back to `base:`, which would ship a group item straight into the default branch, past the review the rule exists for.
4. **Done for a group item.** The item is read by an engine whose base is its group's branch (its items, its merges, its merge-bases): done when that branch's copy says done (the item's pull request merged into it), with D-048 and D-137 unchanged against that base; a merged pull request into the group's branch releases the item's branch as any merged pull request does. Once the group's branch is gone from the remote (it merged into the default branch and was deleted), the item is read against the default branch, where its copy says done since the group's merge carried it. So each of the item's Notes' three sources holds where it can: the forge's merged pull request, the group's copy, the default branch's copy. A group branch deleted without merging leaves its items read against the default branch with a note naming the missing ref.
5. **Dependencies** (agent's choice). `depends_on` counts a dependency done once the dependent's own base holds it done (BUG-032's rule, per base): a dependent in the same group waits for the group's branch; a dependent on the default branch, or in another group, waits until the group merges into the default branch. Reason: the dependent's branch starts from its own base, and BUG-032's point is that the base it starts from holds the dependency's code.
6. **Claim makes the group's branch** (agent's choice). `factory claim` on an item whose group ref the remote lacks pushes `create_from`'s commit as that branch to the base's remote (never forced; one another clone made first is used), then branches the item from it. The item's file stays filed on the default branch; claim copies it into the item's branch when the group's branch lacks it.
7. **What stays on the default branch.** Filing branches and their pull requests, decisions' judge branches, `gate --base`, `sweep`'s choice of done items (the default branch's copy, so a group item's branches are swept after its group merges), the dashboard, and the group's own pull request into the default branch, which a person opens and merges. `sweep` never removes a group's branch (it matches only an item's own branch names); a test holds it.

**Consequences**: `factory status`, `next` and `run` show every group's items in one view, each read against its own base; a group adds one engine per command (one more items read and branch overlay per group, on the same listing and cat-file). `{base}` in a tool override, `Vars.Base` and every brief name the item's base. An item's issue stays open until a pull request into the default branch closes it. Changing an item's `group:` after claim changes its base under its branch; the item then reads against the new base, so do not. A repository whose group branches outlive their merge keeps reading merged items against them, which still reads done.

**Supersedes**: nothing. It narrows "the base" in D-048, D-137 and BUG-032's rule to the item's base.

## Verification

- Stage 1: `go test ./internal/adapter ./internal/items ./internal/state` and `go test -count=1 -run ItemBase ./cmd/factory/statustest`; `make check`. By hand: a scratch clone with `item_base` on its origin's default branch and one item with `group: "Bad Value"`; `bin/factory status` lists it `unready` with the note.
- Stage 2: `go test -count=1 -run ItemBase ./cmd/factory/statustest`, `go test ./internal/state ./tools/process`; `make test-times` before and after to see the cost of a sub-engine on this repository's own `make roadmap` (no `item_base` here, so it must be unchanged); `make check`. By hand: `make roadmap` reads as before.
- Stage 3: `go test -count=1 -run ItemBase ./cmd/factory/claimtest ./cmd/factory/gatetest ./cmd/factory/prtest`, `go test ./internal/tools`; `bin/factory brief <ID>` in the fixture names `origin/integration/billing-export` as the branch's start; `make check`.
- Every stage: `factory evidence T-140` lists each AC the stage names as named and passing.

## For the build session

- **The item's `openpr.go` citations are not where an item's pull request gets its base** (Fact 11): `open-pr` serves filing and judge branches, which stay on the default branch; change `pr.go`'s, through the swapped engine.
- **A sub-engine must not share the per-base caches** (Fact 2): `merged`, `ahead`, `stale`, merge-bases and the criteria grep answer against one base. Share the cat-file, the refs listing and the pull request listing only. Do not give a sub-engine its own `runtime.AddCleanup` on the shared cat-file, or the first collected sub-engine closes the parent's stream.
- **`merge` builds a fresh engine from `e.Adapter`** (`internal/tools/merge.go:58`): after the swap that adapter's `Base` is the group's, so the fresh engine is a group engine whose `Of` must not dispatch back to the default base. Keep the default base in the adapter copy (`Home`, `yaml:"-"`) and dispatch only when the item's base differs from `e.Adapter.Base`.
- **`yaml:",inline"` on `items.Item`** captures every key no field reads; the architecture test skips it (Fact 16). An item file in this repository with an extra key still passes `TestWorkItemsAreWellFormed`, which reads fixed fields only.
- **`fromDefault`'s hop** (Fact 8): copy `ItemBase` from the default branch's parse onto `h`, and test it (`TestTheAdapterIsReadFromItsBase` is the place, `docs/architecture/logical-view.md:249`).
- **Claim on a group's branch older than the item** (Fact 12): the item's file is not in the new worktree; write the default branch's blob there, then `setStatus`. The claim commit then adds the file, and `overlayBranches` reads it as the branch's own item.
- **`claimFetch` and `dropUnmapped`** (T-107): a `--single-branch` clone lacks `origin/integration/<value>`; add it to claim's one fetch as an exact refspec only when the remote has it (an exact source it lacks fails the whole fetch, `docs/gotchas.md`, T-107's entry), or as a pattern `integration/<value>*`, and let `dropUnmapped` treat it as it treats the item's refs.
- **Issue closing** (Fact 15): GitHub ignores `Closes #N` in a pull request into a non-default branch. Say so in process.md §5 and gotchas; no code change.
- **Gotcha to write**: "A group item's base is read from the item as the engine reads it, branch overlay included: an edit of the field on a claimed branch moves the item's base under it."
- The process view's "Reading the state" sequence diagram gains the sub-engine loop; the development view's package map does not change (no new package).

## Read first

- `docs/architecture/logical-view.md#the-adapter`
- `docs/architecture/logical-view.md#work-items`
- `docs/architecture/logical-view.md#key-invariants`
- `docs/architecture/logical-view.md#extension-points-in-the-model`
- `docs/architecture/process-view.md#reading-the-state`
- `docs/architecture/process-view.md#invariants-a-change-must-not-break`
- `docs/architecture/physical-view.md#trust-boundaries`
- `docs/architecture/scenarios/6.md`
- `docs/architecture/scenarios/BUG-032.md`
- `docs/architecture/scenarios/T-088.md`
- `docs/decisions/D-010.md`
- `docs/decisions/D-048.md`
- `docs/decisions/D-137.md`
- `docs/gotchas.md#the-engine-reads-git-not-your-checkout`
- `docs/gotchas.md#writing-tests`
- `docs/gotchas.md#reading-the-forge`
