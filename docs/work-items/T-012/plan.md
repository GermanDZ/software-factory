# T-012 plan: `claim`, `next-id`, `new` and `done` as tools

The item's wording matches the code, with four differences that shape the plan:

1. **A tool takes exactly one argument, and it must be a known item** (Facts 1, 2). `next-id <prefix>` takes no item, and `new item <ID>` names one that does not exist yet. D-012 §7 said T-012 would widen `Tool.Run`; stage 1 does that once, for T-013 too.
2. **A session that runs `factory` from its worktree gets the wrong worktree path** (Fact 4). `tools.Run` uses `--repo` (the worktree) as `Root`, and `WorktreePath` puts worktrees beside `Root`, so `factory claim T-7` run inside `<worktrees>/T-7` would look for `<worktrees>/T-7-worktrees/T-7`. Every session runs its tools from its worktree, so stage 1 fixes this before any tool depends on it.
3. **The runner already makes a detached worktree at the base for an unclaimed item** (Fact 5). The plan session then runs `claim` inside it, so `claim` has to put the branch into that worktree rather than make a second one.
4. **An override that reads `$FACTORY_*` breaks when a session runs it from the brief** (Fact 9). The brief shows the override's own line (D-012 §5), but only `factory <tool>` sets those variables. kaze's `claim` needs the branch name (`bin/worktree <ID> <branch>`, Fact 14), and no branch exists before the claim, so `{branch}` is refused there. Stage 4 changes the rendering for such overrides.

Invariants kept (from each view's "For the next milestones"):

- The engine adds no rule and reads no tool output as state (logical view; D-001, D-007). `claim` and `done` commit and push. The state still comes from what a fresh engine reads.
- Dependencies point one way (development view). `tools` gains an import of `items`, which `state` already imports. `runner` gains an import of `tools`, and the view already places `runner` above everything.
- One session per item, in its own worktree (process view). `claim` never switches, resets or commits in the main checkout. `done` refuses to run anywhere except the item's registered worktree on the item's branch (D-012 §10).
- Steps are the only source; skills are generated (`TestSkillsInSync`).
- The adapter narrows, never widens (logical view). No new adapter field. Overrides keep D-012's safe-value expansion.

Extension point used: "A deterministic tool" (development view, Extension points): a built-in in `internal/tools`, added to `builtIns`, run through `tools.Run`, listed by `factory tools`, swapped with `tools:`.

## Owner questions

None.

## Answers taken

- Tools are named, deterministic, built in, each also a `factory` subcommand. They report and never grade (D-007 §1, D-001).
- Overrides expand only `{id}`, `{branch}`, `{base}`, `{items_dir}` to safe values and get `FACTORY_*` in their environment. Resolution order is adapter, then path, then built-in. factory's own commands shadow all three (D-012 §2–4).
- A mutating tool must refuse in the repository root when no worktree exists, and must check that the worktree is a registered one. D-012 §10 left both to T-012.
- `next-id` must read the files every branch holds, not only branch names. BUG-004 says whichever of BUG-004 and T-012 lands second carries the fix (BUG-004 Notes). This plan carries it in stage 1.
- `claim`'s slug comes from the title: lowercase, hyphens, at most 40 characters. The branch type comes from the kind: feature → feat, bug → fix, chore → chore (T-012 Notes).
- `gate`, `evidence` and `pr` belong to T-013 and are not built here (T-012 Scope).
- A plan branch commits nothing outside `items_dir` (gotchas.md "Planning"; BUG-005).

## Facts

1. `tools.Run` refuses any id outside `^[A-Z]+-\d+$`, then asks `Engine.Of`, so it fails for an id the engine doesn't know: `internal/tools/registry.go:144-150`. `Tool.Run(env Env)` gets only `Env`, with `Vars.ID` the one id: `internal/tools/registry.go:37-41`, `:154`.
2. `factory <tool>` takes exactly one argument (`len(rest) != 2` → `usage: factory %s <ID>`): `cmd/factory/main.go:224-230`. D-012 §7 says so and expects T-012 to widen it (D-012 Consequences).
3. `Env.Root` is `filepath.Abs(Engine.Root)`, which is `--repo` (default `.`). `Env.Dir` is the item's worktree when `isDir(WorktreePath(Root, id))`, else `Root`: `internal/tools/registry.go:155-162`. `FACTORY_REPO` is `Env.Root`: `internal/tools/shell.go:38`.
4. `WorktreePath` defaults to `../<base name of root>-worktrees/<ID>`, relative to `root`: `internal/adapter/adapter.go:115-127`. With `root` = `/x/software-factory-worktrees/T-7` it gives `/x/software-factory-worktrees/T-7-worktrees/T-7`.
5. `runner.worktree` reuses an existing worktree. Otherwise it adds one on the item's branch (local, or tracking `origin/<branch>`), or detached at the base when no branch claims the item: `internal/runner/runner.go:404-427`. `Runner.Step` calls it before the session: `internal/runner/runner.go:102`.
6. A branch claims an item when the id is a whole segment of its name, `(^|/)<ID>(-|$)`. The remote branch wins unless the local one of the same name is strictly ahead: `internal/state/state.go:203-232`. `Engine.Ref` returns the base and `""` when no branch claims: `internal/state/state.go:245-251`. The branch list is `refs/heads` and `refs/remotes/origin`: `internal/state/state.go:131`.
7. `state.New` resolves `Adapter.Base` to the full ref in place, and `ResolveBase` accepts an already full ref: `internal/state/state.go:118-125`, `internal/adapter/adapter.go:239-263`. A tool can build a fresh engine after a fetch from the same adapter.
8. `hasWork` counts any commit beyond the base outside `items_dir`: `internal/state/state.go:499-503`. A claim commit that touches only the item leaves the item `claimed` (`internal/state/state.go:32`, `:356`). The plan step starts from `ready` or `claimed`: `steps/plan.md:8`.
9. `tools.Render` shows an override's line expanded, else `` `factory <name> <ID>` ``: `internal/tools/tools.go:91-100`. An override runs as `/bin/sh -c <line>` with no positional parameters: `internal/tools/shell.go:22`. A path tool runs as `<file> <ID>`: `internal/tools/path.go:26`. Only the runner's child gets `FACTORY_*` (`internal/tools/shell.go:32-40`, `:45-60`). A session that runs the rendered line itself gets none of them.
10. `steps.Ctx.Tool` is `func(name string) string`; `{{tool}}` takes one argument: `steps/steps.go:122-137`. The skill renders `` `factory <name> $0` ``: `steps/steps.go:163`. The brief's `Tool` calls `tools.Render(a, name, v)`: `internal/brief/brief.go:201-203`.
11. The plan step spells out the claim (branch shape, worktree, `status: in-progress`, push): `steps/plan.md:23-25`. The build step does the same: `steps/build.md:23-25`. The ship step says "set `status: done` in its work item": `steps/ship.md:28`.
12. `make next-id` lists the checkout's `docs/work-items` and `docs/decisions` and every branch name, pads to three digits and prints `P-NNN`: `Makefile:40-45`. The adapter names it as `next_id: make next-id P={prefix}`: `.claude/factory.yml:17`.
13. The item template's frontmatter is `id: T-000`, `title`, `status: pending`, `kind`, `priority`, `milestone`, `depends_on`, `acceptance`, followed by a `# T-000: title` heading: `docs/work-items/_TEMPLATE.md:1-21`. No plan or decision template exists. The decision format is in `docs/process.md` §6.
14. kaze's `bin/worktree <ID> <branch>` creates the branch from `origin/main` (or tracks `origin/<branch>`) and makes the worktree. It does not set the status, commit or push: `kaze-webapp/bin/worktree:4-12`, `:76-89`. kaze's `bin/next-id <prefix> [--fetch]` counts ids in every local and remote ref's items directory, and in every worktree's directory, committed or not. For `D` it reads `## D-NNN` headings in `docs/decisions.md`: `kaze-webapp/bin/next-id:8-43`. The example adapter maps `next_id` and `worktree` as commands: `examples/kaze.factory.yml:11`, `:14`.
15. The T-011 listing test expects `claim` (an adapter override in its fixture) to hide nothing: `cmd/factory/tools_test.go:364-369`. Once `claim` is a built-in, the override hides it, so that expectation changes. The fixture's adapter overrides `claim` with `bin/claim {id}`: `cmd/factory/tools_test.go:52-62`.
16. `cmd/factory` test files share package `main` and each names its own helpers: `docs/architecture/development-view.md` (Known limits). The `tools*` helpers (`toolsRepo`, `toolsRun`, `toolsEngine`, `toolsGit`, `toolsWrite`) are in `cmd/factory/tools_test.go:21-160`.
17. T-003's plan (`origin/feat/T-003-file-item`, not merged) recommends that `steps/item.md` call `{{tool "next-id"}}` and `{{tool "new"}}`. It also says `claim` does not fit filing: filing keeps `pending`, uses `docs/<ID>-file`, and leaves no `<worktrees>/<ID>`. No T-013 branch is pushed yet.

## Stages

Each stage is one session and merges on its own. Each AC-n lands in exactly one stage. All tests run the real binary (`TestMain`'s build) against a temp clone of a bare origin, made with the `tools*` helpers. They live in new files, `cmd/factory/nextid_test.go`, `new_test.go` and `claim_test.go`, so parallel branches don't fight over `tools_test.go` (Fact 16).

### Stage 1: tool arguments, the main worktree, and `next-id` (AC-2)

Plumbing, written once for T-012 and T-013:

- `internal/tools/registry.go`:
  - Each built-in name has an `Args` spec: `Item bool` (the one argument is a known item, as today) or a `Check func(args []string) (id string, err error)` and a `Usage string`. An override or path tool with a built-in's name uses that built-in's spec. Any other name uses the default (one known item), so D-012 §7 holds for them.
  - `Run(r, env, name string, args []string)`. For an `Item` spec it checks as today. For a `Check` spec it calls `Check`, and `Vars.ID` is the id it returns (empty for `next-id`). When that id is an item the engine knows, it fills `Branch` from `Engine.Ref`. `Env.Args` carries the arguments.
  - `Env.Root` becomes the **main worktree**: the first `worktree` line of `git -C <Engine.Root> worktree list --porcelain`. `Env.Here` is the toplevel of `--repo`. `WorktreePath` and `FACTORY_REPO` use `Root` (Fact 4).
- `shell.go`: `exec.Command("/bin/sh", "-c", line, name, args...)`, so `$1…` hold the arguments as data. `path.go`: `exec.Command(file, args...)`; for the default spec that is `<file> <ID>`, as today.
- `internal/tools/git.go`: `git(dir, args...)` for the built-ins, plus `remoteOf(base)` (`refs/remotes/<remote>/…` → `<remote>`). The registry itself still runs no git.
- `cmd/factory/main.go:224-230`: pass `rest[1:]`. A wrong count prints the spec's usage.

The tool, `internal/tools/nextid.go`, `factory next-id <PREFIX>`:

- `PREFIX` must match `^[A-Z]+$`.
- First `git fetch --quiet --prune <remote>`. A failure is a warning on stderr, and it goes on with what it has.
- It counts an id as taken when any of these holds it:
  - every ref under `refs/heads` and `refs/remotes`: the names in `git ls-tree --name-only <ref> -- <items_dir>/` and in the decisions directory, or the `^#+ PREFIX-NNN` headings when `decisions` is one file;
  - every branch name, where the id is a whole segment;
  - every worktree from `git worktree list --porcelain`, by reading its items and decisions directories on disk, committed or not, as kaze does (Fact 14).
- It prints `PREFIX-<max+1>`, padded to the widest number seen for that prefix, at least three digits.
- `Makefile` `next-id`: `@$(GO) build -o $(BIN) ./cmd/factory && $(BIN) next-id $(P)`. It stays silent, so `$(make next-id P=D)` captures only the id.

Test, `cmd/factory/nextid_test.go`, `t.Run("T-012 AC-2: next-id counts the base, every local and remote branch's files and the worktrees, and two clones asking after one pushes get different ids", …)`:

- Setup: a bare origin with `T-001` on main. A pushed branch `docs/misc` holds `docs/work-items/T-004.md`, whose name does not hold the id. A local unpushed branch `feat/T-006-x`. An uncommitted `docs/work-items/T-007.md` in a second worktree of clone A. A pushed `docs/decisions/D-009.md` on another branch.
- Clone A: `next-id T` prints `T-008` and `next-id D` prints `D-010`.
- Clone B (fresh, so it has none of A's local state): `next-id T` prints `T-005`. A then commits `T-008.md` on a branch and pushes it. B asks again and prints `T-009`, which differs from what A took.
- Bad input: `next-id t` and `next-id` with no prefix exit 1 and print nothing on stdout.

Docs and the rest:

- Development view: the package map row for `tools` (it runs git for built-ins and imports `items`), the dependency graph, the commands table (`factory next-id`, `factory <tool> <args>`), and the Tooling row for `make next-id`.
- Logical view: the tool-call paragraph.
- Process view `:19` and `:114`: `factory next-id`.
- `docs/process.md:22`.
- Scenario 12: the test, and a sentence on arguments.
- `docs/gotchas.md`: replace the `make next-id` trap (it is fixed), and add the main-worktree one.
- Write the decision drafted below.

**Reaches the system:** the real binary, real clones and pushes, and a real second worktree.

**Leaves alone:** `claim`, `new`, `done`, the steps, `Render`, and `runner`.

### Stage 2: `new item|plan|decision <ID>` (AC-3)

- `internal/tools/new.go`, with templates embedded from `internal/tools/templates/{item,plan,decision}.md`.
- Its `Check` spec takes `<kind> <ID> [<title>]`:
  - `item`: an id the engine does not know, matching `^[A-Z]+-\d+$`.
  - `plan`: an id the engine knows.
  - `decision`: `^D-\d+$`. It is refused when the adapter's `decisions` is unset or is one file ("append a `## D-NNN` heading by hand").
- It writes into `Env.Here`, the checkout `factory` was run in: a session runs it in its own worktree. It never commits. It prints the path it wrote.
- It refuses, with exit 1 and the file left unchanged, when the target exists in that checkout.
- **item** → `<items_dir>/<ID>.md`. The template is `<items_dir>/_TEMPLATE.md` as the base holds it, else the built-in copy of this repository's template. Every whole-word occurrence of the template's own `id:` value (`T-000`) becomes `<ID>`. Inside the frontmatter, `status:` becomes `pending`, and `title:` takes the title when one is given. The result must parse with `items.Parse` and carry the id, or nothing is written.
- **plan** → `<items_dir>/<ID>/plan.md`: `# <ID> plan: <title or the item's title>`, then the six sections `steps/plan.md` names, each empty, then `## For the build session`.
- **decision** → `<decisions>/<ID>.md` in the `docs/process.md` §6 format: `# <ID> — <title or "the call in one line">`, today's date, `**status**: proposed`, `**Accepted by**: nobody yet.`, and the Context, Decision, Consequences and Supersedes paragraphs.
- Tests, `cmd/factory/new_test.go`, `t.Run("T-012 AC-3: new writes an item, a plan and a decision from their templates with the id and frontmatter filled, and refuses to overwrite", …)`:
  - In a temp clone: `new item T-9 "A thing"`, `new plan T-1`, `new decision D-3`. Each file is read back. The item parses with `id: T-9`, `title: A thing`, `status: pending` and the `# T-9:` heading. The plan has every section. The decision has its heading, date and `proposed`.
  - Each command run a second time exits 1, and the file's bytes are unchanged.
  - Also: `new item T-1` (a known item), `new plan T-99` (unknown), and `new decision` when `decisions` is a file all exit 1 and write nothing.
- `internal/tools/new_test.go` (unit) checks that every `` `## …` `` heading in `steps/plan.md`'s body is in the plan template, so the two can't drift. It is a test-only import of `steps`.
- Docs: the development view's commands table, and scenario 12's tests.
- **Reaches the system:** the real binary writing real files in a clone. The item's template is read from git.
- **Leaves alone:** `claim`, `done`, the steps, and `Render`.

### Stage 3: `claim <ID>` (AC-1)

`internal/tools/claim.go`, default spec (one known item). In order:

1. `git fetch --quiet <remote>`, then a fresh `state.New(Root, adapter, nil)` (Fact 7). A failure is an error.
2. **When a branch already claims the item** (`Engine.Ref`), it prints `claimed: <branch> (<state>), worktree <path or "none">`.
   - If the branch exists only locally, it pushes it with `-u` to finish an interrupted claim, and says so.
   - If the branch is on the remote, it changes nothing: no commit, push or worktree.
3. **It refuses** an item whose state is `done` or `parked`, and a kind outside `feature`, `bug`, `chore`. The error gives the mapping. A repository with other kinds overrides `claim`.
4. **The branch name** is `<feat|fix|chore>/<ID>-<slug>`. The slug is the title lowercased, each run of characters outside `[a-z0-9]` turned into one `-`, cut to 40 characters, with `-` trimmed from both ends. An empty slug gives `<type>/<ID>`.
5. **The worktree** is `WorktreePath(Root, ID)`, from the main worktree (stage 1).
   - When it does not exist: `git -C <Root> worktree add --no-track -b <branch> <path> <base>`. `--no-track` keeps the upstream off `origin/main` (gotchas.md).
   - When it exists, it must be registered (`git worktree list --porcelain`). If it is detached, as the runner leaves it (Fact 5), `git -C <path> switch --no-track -c <branch> <base>`. If it is on any other branch, claim refuses.
6. **The status:** it sets `status: in-progress` in `<items_dir>/<ID>.md` in the worktree. Only the frontmatter line changes, and the result must parse. It commits that one path as `docs(<ID>): claim`. When the status already reads `in-progress` there is no commit.
7. `git -C <path> push -u <remote> <branch>`. If the push is refused because another clone pushed the same name first, the error says so. The deterministic name makes the push the lock.
8. It prints the branch, the worktree and `factory state`'s new reading.

Shared code and the environment:

- `setStatus(path, value)` goes in `internal/tools/frontmatter.go`, shared with `done` and `new`.
- `runner.worktree` keeps its behaviour but moves into `tools.Worktree(root, a, id, branch)`, which the runner calls. That leaves one implementation of "make the item's worktree".
- `Environ` gains `FACTORY_CLAIM_BRANCH`: the branch that claims the item, else the one `claim` would make (empty when the kind doesn't map). It is environment only, not a placeholder (D-012 §2 unchanged), so an override like kaze's can create the same name.

Tests, `cmd/factory/claim_test.go`, `t.Run("T-012 AC-1: claim makes the branch from the base with the kind's type, sets in-progress, commits, pushes and adds the worktree; run again it changes nothing", …)`:

- A feature `T-1` titled `Add a Thing, now!`. Afterwards:
  - origin has `feat/T-1-add-a-thing-now`, and its one commit beyond main touches only the item, which reads `in-progress`;
  - the worktree exists at `WorktreePath`, is registered, and is on that branch;
  - `factory state T-1` reads `claimed`;
  - the main checkout's `HEAD`, branch and `git status` are unchanged.
- Run again: the output names the branch, the remote sha is unchanged, the commit count is the same, and no new worktree appears.
- A `bug` item gets `fix/`.
- Run from inside a detached worktree at `WorktreePath` (the runner's), and from that worktree as the working directory (Fact 4): the branch lands in it, and there is no `-worktrees/` nesting.
- A `done` item and an unknown kind exit 1 with no ref and no worktree.

Also in this stage:

- Update `cmd/factory/tools_test.go:364-369` so the adapter's `claim` lists `overrides built-in` (Fact 15).
- `internal/runner` tests stay green on `tools.Worktree`.
- Docs: process view (one step: the runner's worktree, which `claim` puts on the branch), physical view (worktrees), scenario 12, and the development view's package map (`runner → tools`).

**Reaches the system:** the real binary, a real bare origin, a real `git worktree`, and a fresh engine reading the pushed ref.

**Leaves alone:** the steps, `done`, and `Render`.

### Stage 4: `done`, the steps call the tools, and the kaze example (AC-4)

- `internal/tools/done.go`, default spec. It runs only in the item's worktree, which must exist, be registered, and be on the branch `Engine.Ref` names. Otherwise it exits 1 and changes nothing. It also refuses when the item file has uncommitted changes. Then it calls `setStatus(…, "done")` and commits that path as `docs(<ID>): done`. It does not push (the ship step pushes). When the status already reads `done` it prints that and commits nothing.
- `{{tool}}` takes arguments. `steps.Ctx.Tool` becomes `func(name string, args ...string) string`:
  - With no arguments it renders as today: `factory <name> <ID>`, or the override's expanded line.
  - With arguments it renders `factory <name> <args>`.
  - `tools.Render` renders `` `factory <name> …` `` followed by ``(the adapter's override: `<line>`)`` when the call has arguments or the line reads `$FACTORY_` or `$1`. Only factory sets those (Fact 9). `SkillCtx` follows the same rule, with `$0`.
- The steps:
  - `steps/plan.md:23-25` becomes: "Claim it: {{tool "claim"}}. It makes the branch, the worktree and the pushed claim, or says which branch already claims it and changes nothing. Work in the worktree it names." In the plan paragraph, add "Start it with {{tool "new" "plan" .ID}}."
  - `steps/build.md:21-25` gets the same claim sentence, and "Take a decision's id with {{tool "next-id" "D"}} right before writing it."
  - `steps/ship.md:28` becomes "If the item is finished, {{tool "done"}}." It is one line; T-013's rewrite of the ship step keeps it.
  - Then run `go test ./steps -update`.
- `examples/kaze.factory.yml` gets `tools: {claim: 'bin/worktree "$FACTORY_ID" "$FACTORY_CLAIM_BRANCH"', next-id: 'bin/next-id "$1" --fetch'}`, with a comment. kaze's `claim` makes only the worktree and branch (Fact 14), so a full claim there is that override plus the status commit. Writing that is kaze's choice.
- Tests:
  - `cmd/factory/claim_test.go`, `t.Run("T-012 AC-4: done sets status done on the item's branch and commits, and refuses outside the item's worktree", …)`: after `claim`, `done T-1` commits `status: done` on the branch, and `git show <branch>:<item>` reads `done`. In a fixture where the worktree was removed, or switched to another branch, it exits 1, and neither the main checkout nor the branch moves.
  - `internal/brief/brief_test.go`, `t.Run("T-012 AC-4: the plan and build briefs call claim through the tool and no longer spell out the branch, status, commit and push", …)`: `brief.Build` on a temp repository. The plan and build texts contain `` `factory claim T-1` ``. Neither contains `status: in-progress`, `<type>/T-1-<slug>` or "pushed. A pushed branch is the claim". The plan text contains `` `factory new plan T-1` ``. With the kaze-shaped adapter, the claim renders as `` `factory claim T-1` (the adapter's override: …) ``.
  - `internal/tools/tools_test.go` `TestRender`: a case each for arguments and for `$FACTORY_`.
- Docs:
  - logical view: steps, skills and briefs, and the tool call with arguments;
  - scenario 2 (the brief) and scenario 12;
  - the development view's commands table (`claim`, `new`, `done`);
  - `docs/process.md` §1 and §3: `factory claim` and `factory next-id` replace the hand steps;
  - `CLAUDE.md`'s commands line.
- **Reaches the system:** the real binary committing on a real branch, the real embedded steps rendered by `brief.Build` from a real repository, and the regenerated skills, which `TestSkillsInSync` checks.
- **Leaves alone:** the rest of `ship.md` (T-013), `steps/item.md` (T-003, see below), `runner.Step`'s `before`/`after` (T-014), and `.claude/factory.yml`, whose `next_id` command keeps working through the Makefile.

### How this relates to the parallel items

- **T-013** builds `gate`, `evidence` and `pr` on stage 1's plumbing: the default spec, `Env.Root` as the main worktree, `git.go`, and `done`'s "registered worktree on the item's branch" check, which stage 4 should export as `itemWorktree(env)` for T-013's `gate`. If T-013 merges first with its own plumbing, the second to merge keeps one copy.
- **BUG-004** is carried by stage 1, since `make next-id` runs the tool. BUG-004's build then only adds its AC tests through `make next-id`. If BUG-004 merges first, stage 1 replaces its Makefile recipe and keeps its tests green.
- **T-003**, once merged, should switch `steps/item.md` to `{{tool "next-id" "T"}}` and `{{tool "new" "item" "<ID>"}}`. `claim` stays out of filing (Fact 17). If T-003 has merged when stage 4 starts, stage 4 does that switch. If not, T-003's build does it.
- **BUG-005** edits `steps/plan.md` too, with a single sentence. Whichever merges second rebases the text by hand.

## Decisions to record

Write as `docs/decisions/D-NNN.md` in stage 1, with status `proposed`. Take the number right before writing, above every `docs/decisions/D-*.md` on every origin branch (main has up to D-015; T-008, T-009 and T-013 may take more). With stage 1 merged, `factory next-id D` does that count.

> **D-NNN — Tools take their own arguments, run from the main worktree, and the four built-ins claim, file and finish an item the same way everywhere**
>
> **Context**: D-007 names `claim`, `next-id`, `new` and `done`, and D-012 §7 gave every tool exactly one argument, a known item. `next-id <prefix>` and `new <kind> <ID>` don't fit that. Sessions run tools from their worktree, where `--repo .` made `WorktreePath` nest worktrees. An override that reads `$FACTORY_*` was shown in the brief as a line that, run by a session, gets none of those variables.
>
> **Decision** (all agent's choice):
> 1. A built-in declares its arguments: one known item (the default, and D-012 §7 for every other name), or its own check. An override or path tool with a built-in's name takes that built-in's arguments. An override gets them as `$1…` (`sh -c <line> <name> <args>`), and a path tool as its argv. Placeholders stay D-012's four.
> 2. `Env.Root` and `FACTORY_REPO` are the main worktree (the first entry of `git worktree list`), whichever checkout `factory` runs in. `new` writes into the checkout it runs in.
> 3. `next-id <PREFIX>` fetches (a failure is a warning). It counts an id as taken when any ref under `refs/heads` or `refs/remotes` holds it as a file name in the items or decisions directory (or a `## PREFIX-NNN` heading when decisions is one file), when a branch name holds it as a segment, or when any worktree holds it on disk. It prints the next one, padded to the widest seen, at least three digits. `make next-id` runs it (closes BUG-004's cause).
> 4. `claim <ID>` fetches and re-derives. When a branch claims the item, it reports it and changes nothing, except pushing a branch that exists only locally. Otherwise it makes `<feat|fix|chore>/<ID>-<slug>` from the base with no upstream, in `WorktreePath` (a detached worktree there is switched onto it, and one on another branch is refused), sets `status: in-progress`, commits `docs(<ID>): claim`, and pushes with `-u`. It refuses `done` and `parked` items and kinds outside feature, bug, chore. The slug is the title lowercased, non-alphanumerics as single hyphens, at most 40 characters.
> 5. `new item|plan|decision <ID> [<title>]` writes from a template (the item's from `<items_dir>/_TEMPLATE.md` on the base, else built-in; plan and decision built in). It fills the id, `status: pending` or `proposed`, the date and the title. It never overwrites and never commits.
> 6. `done <ID>` sets `status: done` and commits `docs(<ID>): done` only in the item's registered worktree on its branch. It does not push.
> 7. `{{tool "name" args…}}` renders `factory <name> <args>`. An override is rendered as its own line only when the call has no arguments and the line reads no `$FACTORY_` or `$1`. Otherwise the brief shows `factory <name> …` with the override's line beside it, so the line runs with what it needs. This amends D-012 §5.
> 8. Every tool's environment gains `FACTORY_CLAIM_BRANCH`: the branch that claims the item, or the one `claim` would make.
>
> **Consequences**: plan and build briefs show `factory claim <ID>` where they showed the claim's mechanics. The ship step's `status: done` becomes `factory done <ID>`. `make next-id` needs a build. A repository whose kinds differ, or whose claim does more (kaze's worktree database), overrides `claim`. Filing (T-003) uses `next-id` and `new`, not `claim`. T-013's tools reuse the argument spec, the main-worktree root and the worktree check.
>
> **Supersedes**: nothing; amends D-012 §3 (`FACTORY_REPO`), §5 (rendering) and §7 (one argument).

## Verification

- Stage 1: `go test -count=1 ./cmd/factory ./internal/tools`. Then `make check`. Then by hand: `make next-id P=D` in the main checkout prints the next D above every branch's files, using the `for b in …; do git ls-tree …` loop from gotchas.md as the oracle. `bin/factory --offline next-id BUG` prints the same as `make next-id P=BUG`.
- Stage 2: `go test -count=1 ./cmd/factory ./internal/tools`, then `make check`. Then in a scratch worktree: `bin/factory new item <next id> "x"` followed by `bin/factory --offline state <id>`, which reads nothing until the file is pushed. Remove the scratch worktree afterwards.
- Stage 3: `go test -count=1 ./cmd/factory ./internal/runner ./internal/tools`, then `make check`. Then by hand on a throwaway clone of a bare origin (never this repository's origin): `bin/factory --offline claim T-1` twice, then `git -C <clone> worktree list` and `git ls-remote`.
- Stage 4:
  - `go test -count=1 ./cmd/factory ./internal/brief ./internal/tools ./steps`, then `make skills` and `make check`.
  - `bin/factory --offline brief <a ready item>` shows `factory claim <ID>`, and `skills/sf-plan/SKILL.md` shows `factory claim $0`.
  - `bin/factory --config examples/kaze.factory.yml --offline brief <ID>` shows the override beside `factory claim`.
- Every stage: `bin/factory --fetch --offline state T-012` reads `building` after the first code commit, and `built` once AC-1 to AC-4 are named.

## For the build session

Traps, and notes to move into `docs/gotchas.md` in the stage that makes them true:

- **Stage 1: `factory` run from a worktree must resolve the main worktree** (Fact 4). Add a gotcha: "`Env.Root` is the main worktree; `--repo` is only where `factory` reads from and where `new` writes."
- **Stage 1: replace the `make next-id` gotcha** ("sees the checkout's own directories and branch names") with one saying `make next-id` builds and runs `factory next-id`, which reads every ref's files and every worktree.
- **Stage 3: the T-011 listing test breaks once `claim` is a built-in** (`cmd/factory/tools_test.go:364-369`). The adapter's `claim` now `overrides built-in`. Update the expectation; don't rename the fixture's tool.
- **`git worktree add -b <b> <path> origin/main` tracks `origin/main`.** Use `--no-track` and push with `-u`. The same applies to `switch -c` in a detached worktree.
- **Never touch the main checkout from a tool.** `claim` uses only `git -C <Root> worktree add` and `fetch` there, and `git -C <worktree>` for the rest. A test asserts the main checkout's `HEAD` and status are unchanged.
- **A fresh engine after the fetch.** `tools.Run` builds the engine before `claim` fetches. Re-derive with `state.New(Root, adapter, nil)` (Fact 7), or a branch pushed seconds ago by another clone is missed.
- **`{{tool}}` with arguments:** `text/template` passes variadic arguments, so `{{tool "new" "plan" .ID}}` works. With `missingkey=error`, `.ID` must exist in both `Ctx` and `SkillCtx` (it does). A tool-name typo still renders silently (gotchas.md).
- **Test helpers:** new test files reuse the `tools*` helpers and define their own only under their own prefix (`nextid*`, `new*`, `claim*`), so parallel branches compile together.
- **Commit only under `docs/work-items/` until stage 1's code is written**, or the state jumps (gotchas.md "Planning"). The decision file goes in with stage 1's code.
- **BUG-004 and T-013 may land first.** Rebase on `origin/main` before each stage, and keep one copy of any plumbing they added (argument spec, `git.go`, worktree check).
