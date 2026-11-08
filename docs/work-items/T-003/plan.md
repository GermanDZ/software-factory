# T-003 plan: the `sf-item` step and `factory file`

The item's wording matches the code. Two things it doesn't say change the design:

1. A filing branch that commits anything outside `items_dir` counts as work, so the item reads `building`, not `filing` (Facts 9 and 10). Draft decisions therefore go into the item's Notes, not `docs/decisions/`.
2. Inception renders its step with hard-coded commands, not the adapter's (Fact 6). `factory file` needs the adapter's `next_id`, so it goes through `brief`.

Invariants this plan keeps (process view, logical view, "For the next milestones"):

- Judge after, by state: `factory file` succeeds only on what a fresh engine reads afterwards.
- Stateless processes: nothing is stored beyond the run log.
- The engine runs no repository command.
- Steps are the only source; skills are generated.
- Dependencies point one way: `brief` gains an `adapter` import, which `state` already has.

Extension points it uses:

- "A project-scope step (like inception): its own command in `cmd/factory` and a `runner` method" (development view).
- "A step: `steps/<name>.md`" (development view).

It adds no state, no `reads` key, no adapter field and no work-item field.

## Owner questions

None.

## Answers taken

- `scope: project` is the right model for a step that is not a graph node and takes free text: the item allows reuse (T-003 Scope). Reusing it changes no model; only the field's comment and the logical view's sentence widen from "runs once" to "runs in the main checkout with free text as input". Recorded in the draft decision below.
- The owner is contacted only for D-005's cases (D-005 §3). The step says so for the questions it asks while filing.
- The step's model tier is authoring: sonnet, medium (D-006 §1 lists "item" with ship and inception's documents).
- The engine never grades the filed item. Whether the criteria are good enough is the spec judge's job (T-008, D-005), not `factory file`'s (D-001).

## Facts

1. `Step.Scope` is `item` or `project`, and the comment says a project step "runs once, in the repository's main checkout": `steps/steps.go:32-34`. `parse` waives `from`/`to` only for project scope: `steps/steps.go:99`.
2. `Ctx.Input` is "a project step's input file": `steps/steps.go:120-121`. `SkillCtx.Input` is `$ARGUMENTS`: `steps/steps.go:152`. A project step's skill gets no item preamble: `steps/steps.go:171-177`.
3. `TestSkillsInSync` compares every step's `SkillFile()` with `skills/<skill>/SKILL.md`, and `-update` rewrites them: `steps/steps_test.go:18-43`. The check is inline in the loop, so no test can call it on a deliberately drifted file today. `TestStepsMatchTheGraph` skips project steps: `steps/steps_test.go:54-56`.
4. `brief.Build` renders `{{cmd}}` from the adapter, and when a command is missing it renders "the `X` command (the adapter names none: say so in your report)": `internal/brief/brief.go:56-69`. `mergeRule` gives the merge sentence for each forge and merge setting: `internal/brief/brief.go:190-200`. `Build` needs an item id (`e.Of(id)` at `internal/brief/brief.go:34`), so it cannot render a step for an item that doesn't exist yet.
5. This repository's adapter names `next_id: make next-id P={prefix}`: `.claude/factory.yml:17`. kaze names `bin/next-id {prefix} --fetch`: `examples/kaze.factory.yml:11`. studiolo names `make next-id`: `examples/studiolo.factory.yml:12`. `make next-id` reads the checkout's `docs/work-items` and `docs/decisions`, plus every branch name: `Makefile:36-40`.
6. `runner.Inception` renders its step with `Cmd: "`"+n+"`"`, not the adapter's commands: `internal/runner/runner.go:250-251`. It runs one attempt, with no resume, in `r.Root`: `internal/runner/runner.go:266`. It fetches and then checks `origin/main`, which is hard-coded (BUG-001): `internal/runner/runner.go:275-295`.
7. `runner.claude(a, dir, st, prompt, resume, tag)` runs a session in any directory under the adapter's session settings, and the permission check applies there too: `internal/runner/runner.go:308-361`. Session files are named `<time>-<tag>-<step>.json`: `internal/runner/runner.go:345`.
8. `cmd/factory` dispatches `inception` before loading an adapter: `cmd/factory/main.go:54-59`. `r.Engine` is a fresh-engine closure over the loaded adapter: `cmd/factory/main.go:92-98`. The usage line lists the commands: `cmd/factory/main.go:51`.
9. The overlay takes an item from a branch only when the branch is named after it (`(^|/)<ID>(-|$)`): `internal/state/state.go:149-182`. So an item committed on a branch not named after it is invisible to `e.Items`.
10. `hasWork` counts any commit beyond the base that touches a path outside `items_dir`: `internal/state/state.go:399-404`. With an open pull request and no work the item is `filing`; with work it is `shipped`; a branch with no PR, plan or work is `claimed`, next `sf-plan`: `internal/state/state.go:321-338`, `:31`, `:44`.
11. `openQuestions` reads only `plan.md`'s `## Owner questions`: `internal/state/state.go:421`. The item's own body is never read for questions.
12. A worktree that already exists is reused whatever branch it is on (`internal/runner/runner.go:411-414`; gotchas.md "Running sessions"). A filing worktree left at `<worktrees>/<ID>` would later capture `factory step <ID>` on the filing branch.
13. The architecture test requires every step and skill to be named in the logical view: `tools/process/architecture_test.go:97-104`. The logical view lists the steps today at `docs/architecture/logical-view.md:111` and the scope field at `:118`.
14. kaze's `sf-item` (`kaze-webapp/.claude/skills/sf-item/SKILL.md`) does five things in order: read the vision, the roadmap and overlapping items, and stop on a duplicate; take the id from `bin/next-id`; write the item from the template, with criteria reachable from outside; ask only scope, safety or privacy questions, with a draft decision; then branch `<type>/<ID>-<slug>`, commit and push. It runs on opus, medium.
15. Parallel work: BUG-002 (`origin/fix/BUG-002-malformed-item-reported`) changes `items.LoadRef` to return `(items, broken, err)`, adds `Engine.Broken`, and takes D-009. T-011 (`origin/feat/T-011-tool-registry`, claimed, no plan pushed yet) adds a `tool` function to `steps.Ctx`, and `brief` renders it. T-012 (`docs/work-items/T-012.md`) adds the `claim`, `next-id`, `new` and `done` tools.

## Stages

Each stage is one session and merges on its own. Every AC-n lands in exactly one stage.

### Stage 1: `steps/item.md` and the generated `sf-item` (AC-1)

After this stage, `/sf-item <sentence>` works by hand in Claude Code.

- Add `steps/item.md`:
  - frontmatter: `step: item`, `skill: sf-item`, `scope: project`, `model: sonnet`, `effort: medium` (D-006), `argument_hint: <the idea, bug or chore in a sentence or two>`, `reads: [input, read_first]`, `source:` kaze-webapp `.claude/skills/sf-item` (2026-11-08), and 3 to 8 judgment bullets: no duplicate of an existing item; criteria a test reaches from outside; only D-005 questions asked; a draft decision for each call a later session would reopen; nothing outside `items_dir` on the branch; the pushed branch is named after the id.
  - body, in kaze's order:
    1. Read the vision, `{{cmd "roadmap"}}`, and the items and decisions in the area. If an item already covers it, name it and stop without filing.
    2. Take the id. The body says: "Take the id from {{cmd "next_id"}} with the prefix (T for a feature or chore, BUG for a bug). If the adapter names no `next_id` command, take the highest id with that prefix in `{{.Items}}` on `{{.Base}}` and on every local and remote branch, plus one." Both clauses always render (agent's choice: no new `Ctx` function, so no conflict with T-011's `Ctx` change).
    3. Write `{{.Items}}/<ID>.md` from `{{.Items}}/_TEMPLATE.md` with `status: pending`. Each AC-n is reachable by a test from outside. The evidence goes in Why.
    4. Questions. Every other call is "(agent's choice)" with its draft decision text in the item's Notes, not in the decisions directory (Fact 10: that would be work). Ask the owner only D-005's cases. A session run by hand asks them one at a time, each with a recommendation. A headless session writes them under `## Owner questions` in the item's Notes, with a recommendation; the plan step carries them into `plan.md`, where the engine reads them (Fact 11). If no criterion can be written without the answer, leave `acceptance` empty, so the item reads `unready`, next owner.
    5. In a worktree `../<repo>-worktrees/<ID>-file`, make a branch `docs/<ID>-file` from `{{.Base}}`. Commit only the item as `docs(<ID>): file work item` and push with `-u`. Then `{{if eq .Forge "none"}}`: follow `{{merge}}` for the branch. `{{else}}`: open a pull request carrying only the item, then follow `{{merge}}`. `{{end}}`. Then remove the worktree (Fact 12).
    6. Don't write code.
- `go test ./steps -update` writes `skills/sf-item/SKILL.md`.
- `steps/steps_test.go`: pull `TestSkillsInSync`'s comparison into `func skillDrift(s Step, path string) error`, which `TestSkillsInSync` keeps using. Add a test with `t.Run("T-003 AC-1: sf-item is generated from steps/item.md and drift fails the check", …)`. It gets `sf-item`, asserts `skillDrift` against `../skills/sf-item/SKILL.md` is nil and that the file holds the `Generated from steps/item.md` line, then copies the skill to `t.TempDir()`, changes one line, and asserts `skillDrift` reports it.
- `steps/steps.go:32-34`: change the comment to "a project step is not a node of the item graph; it runs in the repository's main checkout with free text (`Input`) as its input". `:120`: Input is "a project step's input: a file name or a sentence".
- Docs in the same commit:
  - logical view `:111` and `:118`: the steps list gains `item` (project scope), and the scope sentence is the one above.
  - development view package map: unchanged.
  - scenarios: a new scenario 12, "A session files an item by hand (`/sf-item`)", with the stage 1 test.
- **Reaches the system:** the real embedded step file, the real generator, and the real `skills/` file on disk.
- **Leaves alone:** `brief`, `runner`, `cmd/factory`, `state`, `steps.Ctx`, and `inception.md`.

### Stage 2: the item step rendered with the repository's commands (AC-2)

After this stage, `factory file --brief "<sentence>"` prints exactly what a headless filing session will get.

- `internal/brief/brief.go`:
  - Move the `steps.Ctx` built at `:56-69` into `func stepCtx(a *adapter.Adapter, id string) steps.Ctx`, which `Build` keeps using.
  - Add `func Project(a *adapter.Adapter, stepName, input string) (*Brief, error)`. It refuses a step whose scope is not `project`, and renders the body with `stepCtx(a, "")` and `Input: input`. It writes the title `# <skill>`, the line "You are in the repository's main checkout; `factory file` succeeds only when the engine reads a new item afterwards", the step, the judgment, read_first (when `reads` asks) and the commands block, the same as `Build`. `State` stays zero.
- `cmd/factory/main.go`: add `file` after the engine is built. `factory file --brief "<sentence>"` prints `Project(a, "item", sentence).Text`. Without `--brief`, it says "not yet: stage 3" (or stage 2 lands only `--brief`; the build's choice). Update the usage line (`:51`) and the header comment.
- `internal/brief/brief_test.go`: add `t.Run("T-003 AC-2: the item step takes the id from next_id when the adapter names one, else the highest id plus one across the base and every branch", …)`. It builds a real temp repository the way the other brief tests do and calls `Project` twice:
  - with an adapter whose `commands.next_id` is `make next-id P={prefix}`: the text contains `` `make next-id P={prefix}` ``;
  - with an adapter that names no `next_id`: the text says the adapter names none and contains the fallback, "highest id", `docs/work-items`, "every local and remote branch".
  Both texts contain the sentence passed as input. A third call with a step of item scope (`plan`) returns an error.
- Docs: development view "Commands and the code behind them" gains `factory file`. The process view's runtime table gains `factory file` next to `inception`.
- **Reaches the system:** `brief.Project` over the real embedded step and a parsed adapter, the same path `factory file` uses.
- **Leaves alone:** `Build`'s output, which must not change; `TestBrief` stays green. Also leaves `runner`, and `Inception`, which keeps its own rendering (BUG-001 is changing it).

### Stage 3: `factory file "<sentence>"` judged by a new item (AC-3)

- `internal/runner/runner.go`: add `func (r *Runner) File(sentence string) ([]string, error)`:
  1. `e := r.Engine()`. `before` is the set of ids in `e.Items`, plus `e.Broken` if BUG-002 has merged.
  2. `b := brief.Project(e.Adapter, "item", sentence)`.
  3. `sess, runErr := r.claude(e.Adapter, r.Root, b.Step, b.Text, "", "file")`: one attempt in the main checkout, as inception does (agent's choice; see the decision).
  4. `git fetch -q origin`, then `e2 := r.Engine()`. `filed` is the ids in `e2.Items` that are not in `before`. Items come from the base and from branches named after them only (Fact 9), so this is exactly "a new item on the base or on a pushed branch named after it".
  5. Record one run-log `Entry`: `Item` is the filed id, or `-`; `Step: "item"`; `Reached` is the filed item's state, or `none`; `Outcome` is `advanced` or `stuck`.
  6. With none filed, return an error: "no new item on <base> or on a branch named after one; the session said: <first line>". A new id in `e2.Broken` is named in that error as filed but unreadable.
  7. Return the filed ids, sorted.
- `cmd/factory/main.go`: `factory file "<sentence>"` (the sentence is the remaining args joined) prints each filed id on its own line, bare like `next`, and exits 1 on the error.
- `internal/runner/runner_test.go`: add `TestFile` with `t.Run("T-003 AC-3: factory file runs the item step in the main checkout and succeeds only when the engine reads a new item", …)`. Use the same temp `origin.git` and clone setup as `TestStepResumesUntilTheStateIsReached`, and two fake `claude` scripts:
  - **filer:** saves its stdin and `pwd` beside the repository. It then runs `git worktree add -b docs/T-2-file ../wt origin/main`, writes `docs/work-items/T-2.md` there, commits and pushes. Assert that `File` returns `[T-2]`, that the saved `pwd` is the main checkout, that the saved prompt holds the sentence, and that the run log's last line is `advanced`.
  - **fails, three sub-cases, each asserting an error and a `stuck` log line:** the fake writes the item but never commits it; it commits it on a pushed branch named `docs/misc` (not after the id); it prints JSON and does nothing.
- Docs: process view gains a "Filing" paragraph beside "Inception". Scenario 12 gains the headless path with the stage 3 test. Logical view: the run log's `item` may be `-` for a project step.
- **Reaches the system:** a real bare origin and clone, a real session process (the fake binary), real pushes, and a fresh `state.Engine` reading refs, as for `step`.
- **Leaves alone:** `Step`, `Run` and `pick`. `factory run` never files.

### How this relates to T-011 and T-012

T-003 builds no parallel path for what T-012 makes into tools. It adds no Go id allocator, no template writer and no branch maker: the step tells the session to use the adapter's `next_id` (today's mechanism, Fact 5) and to write and push the item itself.

When T-012 lands, `steps/item.md` should change in three places, as `plan.md` and `build.md` do:

- the id line becomes `{{tool "next-id"}}`, which an adapter's override or `factory-tool-next-id` can swap (T-011 AC-2/AC-3), and the fallback prose goes away;
- writing from the template becomes `{{tool "new"}} item <ID>`;
- the branch, commit and push could become a tool. T-012's `claim` does not fit filing as written: it sets `in-progress`, uses `<type>/` and adds `<worktrees>/<ID>`, while filing keeps `pending` on `docs/<ID>-file` and leaves no worktree at `<ID>` (Fact 12). That is a `claim --file` mode or a `file` tool for T-012/T-013 to decide.

Recommendation, for the T-012 session rather than this branch: add `steps/item.md` to T-012 AC-4's list of steps that call tools. T-003 doesn't edit T-012.md, since a session is working on it.

T-003's `factory file` remains the command that runs the session and judges it by state. A tool is a step's hand, not a runner (D-007 §1–2), so the two don't overlap. T-003 adds no `Ctx` field and no template function, so it doesn't conflict with T-011's `tool` function. The one shared file is `internal/brief/brief.go`: T-011 adds `Tool` to the `Ctx` literal that stage 2 moves into `stepCtx`. Whichever merges second moves that one line.

## Decisions to record

Write as `docs/decisions/D-NNN.md` in stage 3. Take the id with `make next-id P=D` right before writing: BUG-002 already took D-009 on its branch. Status `proposed`.

> **D-NNN — Filing is a project-scope step run by `factory file`, judged by a new item the engine reads, on a `docs/<ID>-file` branch that holds only the item**
>
> **Context**: T-003 ports kaze's `sf-item`. Filing is not a node of the item graph: there is no item until it is done, and its input is a sentence. The step needs the repository's `next_id` command. A filing branch that touches anything outside `items_dir` is read as work (`state.hasWork`), so it would no longer read `filing`.
>
> **Decision** (all agent's choice):
> 1. `scope: project` covers any step that is not a graph node and takes free text, not only inception. No third scope.
> 2. The command is `factory file "<sentence>"`. `--brief` prints the rendered step without running it.
> 3. It runs one session in the main checkout, with no resume, like inception. A session that finds a duplicate and stops is a legitimate end, and a resume would only push it to file anyway. `factory file` succeeds only when a fresh engine, after a fetch, reads an id that was not there before, on the base or on a branch named after it. It prints that id.
> 4. The filing session branches `docs/<ID>-file` in a worktree `<worktrees>/<ID>-file`, which it removes after pushing. It commits only the item, with `status: pending`, and opens a pull request carrying only the item (with no forge, it follows the merge rule). The item reads `filing` while the PR is open and `ready` once merged. Draft decisions and questions go in the item's Notes, never in the decisions directory.
> 5. Questions only the owner can answer (D-005 §3) are written under `## Owner questions` in the item's Notes. The plan step carries them into `plan.md`, where the engine reads them. When no criterion can be written without the answer, `acceptance` stays empty and the item is `unready`.
> 6. Model: sonnet, medium (D-006 §1).
>
> **Consequences**: once T-012 lands, the id and template lines become `{{tool "next-id"}}` and `{{tool "new"}}`. With no pull request (gh missing or `forge: none` with `merge: owner`), a filed item reads `claimed` on its `docs/` branch, and its plan and build continue on that branch. Two items filed at the same moment by different processes are both reported as new by whichever `factory file` checks second.
>
> **Supersedes**: nothing.

## Verification

- Stage 1:
  - `go test -count=1 ./steps` (the AC-1 subtest and `TestSkillsInSync`) and `make check`, which includes the architecture test naming `item` and `sf-item`.
  - Manual: `/sf-item <sentence>` in Claude Code with the plugin loaded shows the step.
- Stage 2:
  - `go test -count=1 ./internal/brief` (the AC-2 subtest; `TestBrief` unchanged) and `make check`.
  - Manual: `make build && bin/factory --offline file --brief "Sessions can see the run log as a table"` shows `make next-id P={prefix}`, and with `--config` pointing at an adapter without `next_id`, shows the fallback.
- Stage 3:
  - `go test -count=1 ./internal/runner` (the AC-3 subtests) and `make check`.
  - Manual, optional and costs one session: `bin/factory file "<a real small idea>"` prints a new id. `bin/factory --fetch state <ID>` reads `filing` (PR open) or `claimed`. The `docs/<ID>-file` branch holds one commit touching only `docs/work-items/<ID>.md`. `bin/factory log` has an `item` line.
- Every stage: `bin/factory --fetch --offline state T-003` reads `building` after the first stage's commit, and `built` once all three ACs are named.

## For the build session

Traps:

- **Plan-only commits stay inside `docs/work-items/`.** Anything else on this branch is work (`internal/state/state.go:401`). That is fine in the build, but don't add a decision file before code exists if you want the state to read correctly.
- **Upstream after `git worktree add -b <b> origin/main`.** The new branch tracks `origin/main`; push with `git push -u origin <b>`.
- **Steps are Go templates with `missingkey=error`.** In `item.md`, `<ID>` is literal text, not `{{.ID}}`: a project step renders with `ID: ""`.
- **Never hand-edit `skills/sf-item/SKILL.md`.** Run `go test ./steps -update`.
- **The judgment needs 3 to 8 bullets.** Project scope needs no `from`/`to`.
- **The architecture test fails until the logical view names `item` and `sf-item`** in the same commit as the step.
- **BUG-002 changes `items.LoadRef`'s signature and adds `Engine.Broken`.** If it has merged when stage 3 starts, include `Broken` in `before`/`after`; if not, a malformed filed item makes `state.New` fail, and `File` returns that error. BUG-002 also adds `cmd/factory/main_test.go`, a home for a CLI test of `file` if wanted.
- **T-011 touches `steps.Ctx` and `brief.go`'s `Ctx` literal.** Rebase on `origin/main` before stage 2 and keep `stepCtx` the single place both use.
- **The D-005 cases list belongs to T-007.** T-007's plan makes `steps/judge-questions.md` "the only place this text lives". In `item.md`, cite D-005 §3 rather than copying the list, or copy it and note the duplication in gotchas.md.
