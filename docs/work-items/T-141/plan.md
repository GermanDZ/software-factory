# T-141 plan: An item's file can be named <ID>-<slug>.md as well as <ID>.md, and every command finds it by its id

## Owner questions

None.

## Answers taken

- The name forms, the id rule, the per-ref duplicate rule, `item_file`'s two values and the slug are the item's drafted decisions (agent's choice in its Notes); the spec judge passed the item with them (`judgments/spec.md`). This plan settles them as one decision, D-NNN below.
- What `new item` writes under `{id}-{slug}` with no title or a title whose slug is empty, which the spec judge left to the plan: `<ID>.md` (D-NNN §5, agent's choice). A refusal would break `factory new item <ID>` with no title, which the usage allows (`internal/tools/new.go:36`), and both names read back as the same item.
- No owner question: the change is reversible, stays inside the repository, adds no permission and touches no private data (D-005's cases). A repository with only `<ID>.md` files sees no change, which every existing test keeps.
- The item's line numbers are partly stale, since T-140 merged after it was filed. The places are still there; the current lines are under Facts. The item lists `internal/brief/brief.go:129, :306, :848`, which are now `:135`, `:137`, `:315` and `:869`, and `internal/state/state.go:504, :617, :795, :943, :1418, :1833, :1865, :2706`, which are now `:517, :630, :808, :956, :1442, :1857, :1889, :2730`.

## Facts

1. Only names matching `^[A-Z]+-\d+\.md$` are items: `items.fileRe` (`internal/items/items.go:116`) filters both `Load` (`:154-173`, the checkout, used only by `tools/process/conformance_test.go:82`) and `LoadCat` (`:185-223`, the base, `internal/state/state.go:346`). `add` (`:124-133`) takes the id from the file name with `.md` cut off, and `ParseAs` (`:138-151`) makes a frontmatter id other than that one the file's error (BUG-042).
2. The state engine has its own copy of the rule: `itemFileRe` (`internal/state/state.go:439`). `overlayBranches` (`:452-490`) reads only the file of the id the branch's name carries (`branchIDRe`, `:443`). `changedItems` (`:497-523`) and `sameItems` (`:626-643`) compare one fixed path, `dir + "/" + id + ".md"` (`:517`, `:630`), through blob infos on the engine's cat-file (T-067, T-086). The fallback with no listed merge-base (`:499-511`) uses `git diff --name-only`. A broken copy on a branch writes `e.Broken[id]` as `<branch>:<path>: <err>` (`:481`), and a parsing copy mends a broken base file (`:485`).
3. A broken item reads `unready` with the note `work item does not parse: <err>` (`internal/state/state.go:1145-1150`). The duplicate reason of AC-3 can travel on that path unchanged.
4. Other state reads that build `<items_dir>/<id>.md`:
   - `staleOf`: `git log -G^status:` on the base's path (`internal/state/state.go:808`).
   - The base's blob sha for a waiting item (`:956`).
   - `reportCurrent` (`:1442`).
   - The spec verdict's currency and its owner path (`:1857`, `:1889`).
   - `SpecCurrent`: `rev-list` history of the path (`:2730-2740`).
   - The build stop's currency (`internal/state/stop.go:74`) and its item history (`:104`).
   - `doneSince`: `git log` on the base's path (`internal/state/waiting.go:39`).
5. Outside `state`, these places build the path:
   - The brief reads the item at its ref, then at `Home` (`internal/brief/brief.go:135-137`), heads it with ``## The item (`<dir>/<id>.md` at `<ref>`)`` (`:315`), and finds cited items in the checkout with `isFile(<dir>/<other>.md)` (`:869`).
   - The runner's `pushedFor` (`internal/runner/runner.go:1658`).
   - `outcome` reads a merge's item (`internal/outcome/merges.go:129`) and finds the done commit by path history (`internal/outcome/outcome.go:200`).
   - The dashboard's `itemAtBase` (`internal/dashboard/steer.go:125`).
   - The dashboard's `itemID`, which cuts `.md` from any file directly under the items directory (`internal/dashboard/board.go:495-501`), so `T-012-x.md` would read as the id `T-012-x`.
6. The tools that build the path:
   - `claim` (`internal/tools/claim.go:166`), including T-140's copy from the default branch's `rel` (`:210`, `home.Show(homeBase, rel)`).
   - `done` (`internal/tools/done.go:31`).
   - `evidence` (`internal/tools/evidence.go:242`, through `showAt`, `internal/tools/git.go:173`).
   - `merge`'s `pushedDone` (`internal/tools/merge.go:217`).
   - `new item` (`internal/tools/new.go:86`).
   - `gate` and `pr` read no item file by path; they read the state and the `<ID>/` directory.
7. `factory next-id` already reads ids from names with anything after the number (`internal/tools/nextid.go:130`, `^<P>-(\d+)(?:\D|$)`), so it needs no change.
8. Steps tell sessions to hash or edit `{{.Items}}/{{.ID}}.md`. The commands are `git hash-object` for the spec sha (`steps/judge-spec.md:22, :86`; `steps/build.md:87`; `steps/judge-owner.md:147, :245, :298`), plus `steps/revise-item.md:23` and `steps/ship.md:175, :198`. The item step writes `{{.Items}}/<ID>.md` (`steps/item.md:57, :105`). Under a slug name every `hash-object` there would hash a missing file. `steps.Ctx` has `Items` and `ID` but no item path (`steps/steps.go:142-147`), and `SkillCtx` renders `Items` as `<items_dir>` (`:229-232`).
9. `ClaimBranch` already slugs the title: lower-case, runs of `nonSlug` become `-`, trimmed, then cut hard at 40 characters (`internal/tools/claim.go:47-51`). The branch name keeps that rule; the file's slug is a separate cut (D-NNN §4).
10. The adapter refuses values it does not know in `checkValues` (`internal/adapter/adapter.go:799-812`, with `Forges` and `Merges` at `:790-793`). Defaults are filled in `defaults()` (`:918`), and `ItemsDir` is declared at `:28-29`.
11. `TestGitCalls` pins the git processes `status` and `next` start (`cmd/factory/statustest/gitcalls_test.go:19-22`). Tree and blob reads through the engine's cat-file start no process, but a new `git` call per branch would fail it.
12. T-140's per-command test files (`cmd/factory/{statustest,claimtest,gatetest,prtest}/itembase_test.go`) and `factorytest.ShipPRRepo`, used for gate, done and pr in `cmd/factory/prtest/hooks_test.go:14-45`, are the models for this item's tests.

## Stages

The extension points used: "A work-item field" (here a file-name form, not a field) and "An adapter field" (`docs/architecture/logical-view.md#extension-points-in-the-model`, `docs/architecture/development-view.md#extension-points`).

The invariants kept:
- A state is derived from git and the forge alone.
- One branch per item, found by name.
- `items` imports no package of the module but `gitcat`.
- The engine reads the adapter and the items at the base, never the checkout (tools that write in a worktree excepted, as today).
- The git process count of `status` and `next` is unchanged.

D-106 (only top-level files are items, and a broken copy equal to the base's names the base's path) holds with the new names.

### Stage 1: the finder, the loaders and the state engine (AC-1, AC-3)

Adds or changes:
- `internal/items`:
  - `IDOf(name string) (string, bool)`: the id of a file name `<ID>.md` or `<ID>-<slug>.md`, regex `^([A-Z]+-\d+)(?:-[^/]+)?\.md$`, so `T-1-x.md` is `T-1` and `T-12.md` is `T-12`. It replaces `fileRe` and `state.itemFileRe`.
  - `FilesAt(cat, ref, dir, id) ([]string, error)`: every top-level file at ref whose `IDOf` is id, sorted.
  - `FileIn(dir, id)`: the same on disk.
  - `Duplicate(id, paths) error`: the message `<id> has <n> files, <a> and <b>: one id, one file`.
  - `Load` and `LoadCat` group entries by id. One file goes through `ParseAs` as before. Two or more go to `Broken[id]` with `Duplicate`, and no file of that id parses into the items.
- `internal/state`:
  - `Engine.ItemFiles(ref, id)` and `Engine.ItemFile(ref, id) (string, bool)`. The first is memoised per `ref:dir` tree object id, built on one `cat.Tree` per tree. The second returns false when there is none or more than one.
  - `overlayBranches`, `changedItems` and `sameItems` compare by id. Each takes the set of paths and their blobs at the branch against those at the merge-base, or at the base for `sameItems`. A branch whose items-directory tree is the base's changes nothing (one `Info` each). The no-merge-base fallback maps `git diff` names through `IDOf`. In the overlay, no file is a deletion (skipped as now), two or more are `Broken` with `<branch>:` before `Duplicate`, and one goes through `ParseAs`.
  - Every path in Fact 4 comes from `ItemFile`: at the base for `staleOf`, `:956` and `doneSince`, and at the read ref for the rest.
- Docs:
  - The logical view's "Work items": the file is `<ID>.md` or `<ID>-<slug>.md`, `id` must equal the name's id, and two files for one id read `unready`.
  - The development view's package map for `items` (`IDOf`, `FilesAt`, `FileIn`).
  - The process view's "Reading the state": the overlay compares an id's files, not one path. Its line 52 diagram text becomes `<items_dir>/<ID>[-slug].md`.
  - process.md §1's first line and `id` row.
  - A new scenario `docs/architecture/scenarios/T-141.md`.
  - The gotcha from For the build session.

Leaves alone: the brief, the runner, `outcome`, the dashboard, the steps and the tools. Each still builds `<id>.md`, so a slug item reads right in `status` but not yet in `brief` or the tools. The stage is mergeable because no repository has slug files until it adopts them.

Tests:
- `cmd/factory/statustest/itemfile_test.go`, through the real command (`factory --offline status --all --json`):
  - `T-141 AC-1`: two fixtures, identical but for the name (`T-012.md` against `T-012-export-orders-as-csv.md`), each with T-012 claimed on a pushed branch holding a plan. The rows for T-012 are equal in state, next and notes. A third fixture with `T-1-x.md` and `T-12.md` lists `T-1` and `T-12`, each with its own title.
  - `T-141 AC-3`: on the base, `T-012.md` with `T-012-x.md`, and `T-013-a.md` with `T-013-b.md`. Both rows read `unready`, and each note names both paths.
- Unit tests in `internal/items` (`IDOf`'s table, `LoadCat`'s duplicate) and in `internal/state` (a branch that renames, and a branch whose duplicate is mended or made). These name no AC.
- `TestGitCalls` must pass unchanged.

### Stage 2: the brief, the steps and the readers around the engine (AC-4)

Adds or changes:
- `brief.Build` reads the item at `e.ItemFile(ref, id)`, then at `Home` (T-140) with that ref's file. The heading names the path it read. Cited items in the checkout come from `items.FileIn` (Fact 5).
- `steps.Ctx.ItemFile`: the item's path at the brief's ref. When the item has no file yet, as in the item step, it is `<items_dir>/<ID>.md`. `SkillCtx` renders it as `<items_dir>/<ID>.md (or <ID>-<slug>.md)`; the build picks the exact words.
- Every step line in Fact 8 that names the item's file uses `{{.ItemFile}}`. The item step says "the path `new item` printed". Then `go test ./steps -update` and `make skills`.
- `runner.pushedFor`, `outcome` (both sites: `merges.go:129` at the merge commit, `outcome.go:200` the base's path), and the dashboard's `itemAtBase` and `itemID` (through `items.IDOf`).
- Docs: the logical view's "Steps, skills and briefs" (`ItemFile` in the context) and the T-141 scenario's brief step.

Leaves alone: the tools.

Test: `cmd/factory/statustest/itemfile_test.go` adds `T-141 AC-4`. The base holds `T-012-old.md`. A pushed `feat/T-012-old` branch renames it to `T-012-new.md` in the claim commit (status `in-progress`, a changed title) and adds a plan. Then:
- `factory --offline status --json` reads T-012 `planned` with the branch's title.
- The same fixture without the rename reads the same state.
- `factory --offline brief T-012` prints the heading ``## The item (`docs/work-items/T-012-new.md` at ``, the branch's title, and `git hash-object docs/work-items/T-012-new.md` in a step's text where the step names the item's file (the plan's `sf-build` brief, from `steps/build.md:87`).

A unit test in `steps` checks that `SkillCtx` renders no empty `ItemFile` (no AC).

### Stage 3: claim, gate, evidence, pr, done and merge (AC-2)

Adds or changes:
- `claim`: `rel` is `ItemFile(a.Base, id)`. When that is missing (T-140's group case), it is `ItemFile(homeBase, id)`, and the copy keeps that name.
- `done`: `rel` is `items.FileIn(<wt>/<items_dir>, id)`, the worktree's own file. Zero or two files is an error naming the paths, and nothing is committed.
- `evidence`: the path at `sha` from `ItemFile(sha, id)`.
- `merge`'s `pushedDone`: the path at the pushed branch.
- Docs: the T-141 scenario's claim to done steps.

Leaves alone: `gate` and `pr`, which need no change (Fact 6) but are run by the test. Also `next-id` (Fact 7).

Test: `cmd/factory/prtest/itemfile_test.go`, `T-141 AC-2`. A fixture like `factorytest.ShipPRRepo` with the item at `docs/work-items/T-1-ship-it.md` runs `factory --offline claim T-1` (in claimtest's way, or the fixture claims through the real command), then `gate`, `evidence`, `pr` and `done`. Each exits 0, as on the `T-1.md` fixture. Then:
- `git show --name-only HEAD` of the done commit lists only `docs/work-items/T-1-ship-it.md`, and it reads `status: done`.
- `git ls-tree` at the branch's head holds no `docs/work-items/T-1.md`.
- `claim`'s commit edits `T-1-ship-it.md`.

If one fixture across claim and the ship tools is awkward in prtest, the claim half goes to `cmd/factory/claimtest/itemfile_test.go` under the same AC name.

### Stage 4: `item_file` and `factory new item` (AC-5)

Adds or changes:
- `adapter.Adapter.ItemFile string `yaml:"item_file"``, defaulting to `{id}` in `defaults()`. `ItemFiles = []string{"{id}", "{id}-{slug}"}` is checked in `checkValues`, with the same message form as `merge:`.
- `items.Slug(title) string`: lower-case, every run of characters outside `a-z0-9` becomes one `-`, trimmed of `-`, and cut to at most 50 characters at the last `-` at or before the 50th character. A first word longer than 50 is cut hard at 50 and trimmed (D-NNN §4).
- `new item`:
  - Writes `<items_dir>/<ID>-<slug>.md` under `{id}-{slug}` when the slug is not empty, else `<items_dir>/<ID>.md`.
  - Refuses when `items.FileIn` finds any file for the id in the checkout's items directory, naming it.
- Docs:
  - The logical view's adapter table (`item_file`).
  - process.md §1 (the name forms and `item_file`).
  - `examples/*.yml`, which stay without the key (a comment line at most).
  - The inception step's adapter list if it lists fields.
  - D-NNN, written with `factory next-id D` and `factory new decision`.

Leaves alone: `ClaimBranch`'s 40-character branch slug.

Tests:
- `cmd/factory/claimtest/itemfile_test.go` (beside `new_test.go`), `T-141 AC-5`:
  - With `item_file: "{id}-{slug}"` in the base's adapter, `factory new item T-012 "Export orders as CSV"` prints and writes `docs/work-items/T-012-export-orders-as-csv.md`, which parses as T-012.
  - With no `item_file`, it writes `docs/work-items/T-012.md`.
  - `item_file: "{slug}"` makes the command fail to load the adapter.
- Unit tests in `internal/items` for `Slug` (the 50-character cut, the empty title) and in `internal/adapter` for the refusal. These name no AC.

## Decisions to record

### D-NNN — An item's file is <ID>.md or <ID>-<slug>.md, found by its id at each ref; two files for one id read unready; item_file picks the form new item writes

**status**: proposed. Accepted by: the owner judge. Origin: T-141 (issue #326); every call below is the agent's choice.

**Context**: The engine read only `<items_dir>/<ID>.md`. Repositories adopting the factory (M2) name items `<ID>-<slug>.md`, and renaming them loses readable names and breaks links.

**Decision**:
1. **Names.** An item's file is `<items_dir>/<ID>.md` or `<items_dir>/<ID>-<slug>.md`, top-level only (D-106). The id is the name up to the first `-` after the number (`^([A-Z]+-\d+)(?:-[^/]+)?\.md$`), so `T-1-x.md` is `T-1`. The frontmatter's `id`, when present, must equal it (BUG-042).
2. **One finder.** `items.FilesAt` (at a ref) and `items.FileIn` (on disk) find an id's file. Every engine, brief, tool, runner, outcome and dashboard read of an item's file goes through them or the engine's memoised `ItemFile`, and none builds `<id>.md` itself.
3. **One id, one file, per ref.** Two or more files for one id at a ref make the item `unready` there, its note naming every path; the engine never picks one. A branch claiming the item that holds exactly one file mends a base duplicate for its own reading, as a parsing branch copy mends any broken base file (D-106). A branch that renames the item's file keeps the item and its state.
4. **Slug.** `items.Slug(title)`: lower-case; every run of characters outside `a-z0-9` becomes one `-`; trimmed of `-`; cut to at most 50 characters at the last `-` within them, or hard at 50 when the first word is longer. It is used only for the file name. `ClaimBranch` keeps its 40-character branch slug.
5. **`item_file`.** The adapter's `item_file` is `{id}` (default) or `{id}-{slug}`, and any other value fails the adapter's load. It decides only what `factory new item` writes: the engine reads both forms whatever it says. Under `{id}-{slug}`, `new item` with no title, or a title whose slug is empty, writes `<ID>.md`. `new item` refuses when the checkout already holds any file for the id.
6. **History is not followed across a rename.** Reads that walk a path's history (`staleOf`, `doneSince`, `SpecCurrent`, the build stop's rounds, `outcome`'s done commit) use the file's name at the ref they read. A version under an earlier name is not seen: no `--follow`.

**Consequences**:
- A repository keeps its slug names, and `<ID>.md` repositories see no change.
- Every branch whose items directory differs from the base's costs one tree read through the cat-file, with no new git process.
- A base item renamed after it was done or parked may read a claiming branch as stale from the rename commit (§6).
- Decision files with slugs remain a separate item.

**Supersedes**: nothing. It extends D-106 §2's "only `<items_dir>/<ID>.md`" to the two forms.

## Verification

- Stage 1:
  - `go test ./internal/items ./internal/state`.
  - `go test -count=1 -run 'TestItemFile|TestGitCalls' ./cmd/factory/statustest`.
  - `make check`.
  - By hand on a scratch clone (`make stage` or a temp repository): rename an item to `T-1-x.md` and push, then `bin/factory status --all` shows it as before. Add `T-1-y.md` and push, then it reads `unready` naming both.
- Stage 2:
  - `go test ./steps ./internal/brief ./internal/dashboard ./internal/outcome ./internal/runner`.
  - `go test -count=1 -run TestItemFile ./cmd/factory/statustest`.
  - `make skills`, then `git diff --stat skills/` shows only the item-file lines.
  - `bin/factory brief T-141` on this repository still prints ``## The item (`docs/work-items/T-141.md` at ``.
  - `make check`.
- Stage 3:
  - `go test -count=1 -run TestItemFile ./cmd/factory/prtest ./cmd/factory/claimtest`.
  - `make check`.
  - By hand: claim and done on a scratch item `T-1-x.md`; `git show --stat HEAD` names only that file.
- Stage 4:
  - `go test ./internal/adapter ./internal/items`.
  - `go test -count=1 -run TestItemFile ./cmd/factory/claimtest`.
  - `make check`.
  - `bin/factory new item T-999 "Export orders as CSV"` in a scratch clone with `item_file: "{id}-{slug}"` prints `.../T-999-export-orders-as-csv.md`.
- Every stage: `make roadmap` on this repository lists the same rows as before (all `<ID>.md`).

## For the build session

- **Two copies of the name rule exist today**: `items.fileRe` (`internal/items/items.go:116`) and `state.itemFileRe` (`internal/state/state.go:439`). Delete both for `items.IDOf`, or one will drift. The dashboard has a third, implicit one in `itemID` (`internal/dashboard/board.go:495`).
- **Steps hash the item's file by a built path** (Fact 8). Under a slug name, a judge's `git hash-object {{.Items}}/{{.ID}}.md` fails or hashes nothing, and every spec verdict reads stale. Stage 2 must change those lines, in `steps/*.md` only, then run `go test ./steps -update` and `make skills`. Never edit `skills/*/SKILL.md`.
- **`TestGitCalls` counts processes.** The finder must read trees through the engine's cat-file (`cat.Tree`, as `LoadCat` does), never `git ls-tree`. Memoise per tree object id: the overlay, `reportCurrent` and the spec check ask for the same ref's files.
- **`sameItems`' shortcut must survive.** T-067 made branches whose item files equal the base's cost no diff. Compare the items directory's tree id first (`ref:dir` through `Info`). Most claimed branches differ only in their own item file, so they still need the per-id compare.
- **AC-1's check of notes**: notes that quote a path (`in docs/work-items/T-012/...`) are under the `<ID>/` directory and are equal in both fixtures. A note that names the item file itself (a broken-file note, `spec verdict is stale`) differs by the name, and the test should compare the rows of a parsing, claimed item.
- **`done` reads the worktree, not a ref.** `clean(wt, rel)` must take the same `rel` `FileIn` found, or a dirty slug file passes the check.
- **A gotcha to write** (stage 1, under "The engine reads git, not your checkout"): an item file is `<ID>.md` or `<ID>-<slug>.md`; two at one ref read `unready`; a rename on a branch keeps the item, but history reads (stale branch, done date, outcomes) start at the rename (D-NNN §6).
- **Stale doc lines the stages fix**:
  - `docs/process.md:9` ("One file per item: `docs/work-items/<ID>.md`").
  - `docs/architecture/logical-view.md`'s "Work items" opening line.
  - `docs/architecture/process-view.md:52`.
  - `internal/adapter/adapter.go:28` (the `ItemsDir` comment).
  - The overlay's comment (`internal/state/state.go:445-451`), and `changedItems`' and `sameItems`' comments.
  - `items.Load`'s and `LoadRef`'s comments ("every `<ID>.md`").
  - D-106 is not edited (append-only). D-NNN says it extends it.
- `cmd/factory/internal/factorytest/claim.go:31` writes fixtures as `<id>.md`. Add a way to name the file (a variant or a parameter) instead of copying the helper.

## Read first

- `docs/architecture/logical-view.md#work-items`
- `docs/architecture/logical-view.md#the-adapter`
- `docs/architecture/logical-view.md#for-the-next-milestones`
- `docs/architecture/development-view.md#package-map`
- `docs/architecture/development-view.md#for-the-next-milestones`
- `docs/architecture/process-view.md#reading-the-state`
- `docs/architecture/scenarios.md#adding-or-changing-a-scenario`
- `docs/process.md#1-work-items`
- `docs/decisions/D-106.md`
- `docs/gotchas.md#the-engine-reads-git-not-your-checkout`
