# T-003 plan: A session can file a work item through the factory, with a free id and criteria a test can reach

## Owner questions

None.

## Answers taken

- **Scope: no new scope, reuse `scope: project` and `Ctx.Input`.** The item allows either (T-003 Scope, second bullet). A project step is already "not a node of the graph, runs in the main checkout, takes free text" (`steps/steps.go:32-34`, `:125-126`); filing needs nothing more, so the step model does not change and no decision supersedes one. The new decision (D-035 below) records the command and the check. (agent's choice)
- **The command is `factory file "<sentence>"`.** The item leaves the name to the plan; `file` is the verb process.md and the gotchas already use ("a session that files an item"), and `factory item` would read as a sibling of the `new item` tool. (agent's choice, D-035)
- **What the session may not do is unchanged.** `factory file` runs with the adapter's `session` settings through `checkSession` (`internal/runner/runner.go:409`), as `factory step` does; `gh` and `factory` still need the operator's `--allow-cmd` (D-010). No new permission, so nothing here reaches D-005's safety cases.
- **Questions to the owner are not asked during filing.** Kaze's step asks them one at a time; under `claude -p` nobody answers (`brief.TurnEnds`, D-034). The step writes each scope, safety or privacy question, with its recommendation, under the item's `## Notes` as `Owner question:`; the plan of that item carries it into its own `## Owner questions`, where the questions judge already decides what reaches the owner (D-005, D-011). (agent's choice, D-035)
- **A decision a later session would reopen is drafted in the item's Notes, not written as a file.** process.md §6 already says decisions are drafted before the build and written in it; on a filing branch a file under `docs/decisions/` would also count as work (`state.hasWork`, `internal/state/state.go:680`) and turn `filing` into `shipped`. (agent's choice, D-035)
- **Model: opus, medium effort**, as kaze's `sf-item` declares (kaze-webapp `.claude/skills/sf-item/SKILL.md:5-6`): writing criteria a test can reach is the judgment the later steps depend on. (agent's choice)

## Facts

- A project step needs no `from`/`to` (`steps/steps.go:104`), is skipped by `TestStepsMatchTheGraph` (`steps/steps_test.go:54`), and its skill is the body plus the judgment, with no item preamble (`steps/steps.go:198-205`). `TestSkillsInSync` (`steps/steps_test.go:18-43`) already generates and checks every step's SKILL.md, so AC-1 needs only the new file and a subtest naming it.
- `SkillCtx.Input` is `$ARGUMENTS` (`steps/steps.go:167`), so `{{.Input}}` in the step is the free text in the skill and the sentence under `factory file`.
- `brief.Ctx` renders a command the adapter does not name as "the `X` command (the adapter names none: say so in your report)" (`internal/brief/brief.go:428-433`); the skill renders it as "the adapter's `X` command" (`steps/steps.go:161-163`). So AC-2's "when it names one, otherwise…" can be one sentence in the step, no template conditional and no new `Ctx` field.
- The fallback AC-2 names already exists as a tool: `factory next-id <PREFIX>` counts every ref's items dir, every branch name and every worktree (`internal/tools/nextid.go:39-49`). The step names it with `{{tool "next-id" "<PREFIX>"}}` and also says what it counts, so a session without `factory` can count by hand.
- `factory new item <ID>` writes into the current checkout, `env.Here` (`internal/tools/new.go:112`), and refuses an id the engine already knows (`new.go:81-83`). Run from the filing worktree it writes the right file.
- `runner.Inception` renders the step with its own `Ctx` and a hard-coded `Cmd` (`internal/runner/runner.go:341-344`), runs with a default adapter (`:355`), and checks only that some item exists (`:387`). `file` cannot copy that check: the repository already has items, and `e.Items` includes items overlaid from local branches (`internal/state/state.go:167-201`), so the check must be "a new id, on the base or on a remote branch".
- `cmd/factory` dispatches `inception` before loading the adapter (`cmd/factory/main.go:75-83`); `file` needs the adapter and an engine, so it goes after `loadAdapter`/`state.New` like `step`. `commands` (`main.go:50`) lists factory's own names, which win over tools (D-012), and the usage line (`main.go:66`) lists them.
- `brief.Build` refuses a project step with "run factory <step>" (`internal/brief/brief.go:80-82`): for `item` that would say `factory item`, which does not exist.
- A pushed branch named after an item with only `items_dir` commits reads `claimed → sf-plan` with no pull request (`internal/state/state.go:429`, `:48`), and `filing → merge` with one open (`:417`, `:54`). The overlay reads a branch's item only when the branch is named after it (`state.go:177-178`), so a branch `docs/T-9-file` is read and `docs/file-items` is not.
- `tools.Worktree` reuses `<worktrees>/<ID>` as it is, whatever branch it is on (`internal/tools/worktree.go:36-38`). Filing in `<worktrees>/<ID>` would leave the later plan or build session on the filing branch.
- The architecture test requires every step and skill name in the logical view (`tools/process/architecture_test.go:110-112`); the views list the steps at `docs/architecture/logical-view.md:127`, `:131`.
- `withPlugin` guards `step`, `run` and `inception` (`cmd/factory/main.go:79`, `cmd/factory/plugin_test.go:333`); `file` starts a session and needs it too.
- The fake-session fixture to copy is `fakeInception` and `newRepo` (`internal/runner/runner_test.go:254-297`).
- Kaze's step, the source (`kaze-webapp/.claude/skills/sf-item/SKILL.md`, outside this repository): read the vision, the roadmap and existing items; stop if covered; take the id; write from the template with criteria a test reaches from outside; ask scope, safety, privacy questions; draft a decision; branch `<type>/<ID>-<slug>`, commit `docs(<ID>): file work item`, push. This repository's filing branch is `docs/<ID>-file` (the item's Notes; gotchas "A filing branch left local").

## Stages

### Stage 1: the `sf-item` step and its skill (AC-1, AC-2)

Adds `steps/item.md` and the generated `skills/sf-item/SKILL.md`; changes `steps/steps_test.go`, `docs/architecture/logical-view.md` (the step and skill lists, `:127`, `:131`), `docs/architecture/scenarios.md` (scenario 9's tests, and a planned row for `factory file`), `docs/design.md` and `docs/landscape.md` where they call `sf-item` next or to come. Leaves `cmd/factory`, `runner` and `brief` alone: after this stage the skill runs by hand in Claude Code and `factory brief --step item` refuses it as a project step, as for inception.

`steps/item.md`: `step: item`, `skill: sf-item`, `scope: project`, `argument_hint: <the idea, bug or chore in a sentence or two>`, `model: opus`, `effort: medium`, `reads: [input]`, `source:` kaze's skill, 3–8 judgment bullets (no duplicate of an existing item; criteria a test reaches from outside, from the user's side; 1–5 criteria, fits one session; the id is free on the base, every branch and every worktree; the branch holds only the item file; scope, safety and privacy questions written with a recommendation, never guessed). The body, in order:

1. File a work item for: `{{.Input}}`. You are in the main checkout: don't switch, reset or stash it.
2. Read `docs/vision.md` (scope and what is out), `{{cmd "roadmap"}}`, and grep `{{.Items}}` and the decisions for an item that covers it. If one does, say which and stop; file nothing.
3. Kind and prefix: `T` for a feature or chore, `BUG` for a bug, unless `{{.Items}}` uses others. Take the id from `{{cmd "next_id"}}` with that prefix, when the adapter names one; when it names none, from `{{tool "next-id" "<PREFIX>"}}`, which takes the highest id in `{{.Items}}` plus one across `{{.Base}}`, every branch and every worktree (count them yourself the same way without `factory`).
4. Make a worktree for the filing branch from the latest base: `git fetch`, `git worktree add -b docs/<ID>-file <a directory outside the checkout> {{.Base}}`, never `<worktrees>/<ID>`, which the item's later sessions use.
5. Write `{{.Items}}/<ID>.md` there with `{{tool "new" "item" "<ID>" "<title>"}}`, or from `{{.Items}}/_TEMPLATE.md`: `status: pending`, criteria `AC-n` a test can reach from outside (a command's output, a file written, a request answered, a record persisted), the evidence in Why.
6. Questions and decisions go in the item's `## Notes`: each scope, safety or privacy question as `Owner question:` with your recommendation; each call a later session would reopen as draft decision text. Write nothing outside `{{.Items}}/<ID>.md`: any other file makes the branch read as work.
7. Commit `docs(<ID>): file work item`, push `-u origin docs/<ID>-file`, and{{if eq .Forge "github"}} open its pull request (`gh pr create`) so the item reads `filing`; if you can't, give the command in your report{{else}} name the branch for the owner to merge{{end}}. Remove the worktree (`git worktree remove`) once it is pushed. Don't write code.

Test (`steps/steps_test.go`, reaches the system through `steps.All`, `SkillFile` and `Render`, the same path `factory brief` and the plugin use):
- `TestSkillsInSync` "T-003 AC-1: skills/sf-item/SKILL.md is generated from steps/item.md, and go test ./steps fails when they differ": render `item`'s `SkillFile()`, compare to the file on disk; then compare against the file with one byte changed and assert they differ (the drift check the loop already applies is the same comparison).
- `TestTheItemStepTakesAFreeID` "T-003 AC-2: the rendered step tells the session to take the id from the adapter's next_id command when it names one, and otherwise from the highest id in items_dir plus one across the base and every branch": render with a `Ctx` whose `Cmd` returns `` `make next-id P={prefix}` `` for `next_id` and assert that text and the fallback sentence; render with `Cmd` returning the "names none" text and assert the fallback (`factory next-id`, "highest id", "every branch") is there; render `SkillCtx` and assert both.

### Stage 2: `factory file "<sentence>"` (AC-3)

Adds `runner.File` in `internal/runner/runner.go`, a project-step renderer in `internal/brief/brief.go`, the `file` case in `cmd/factory/main.go`; changes the `brief.Build` refusal so it names the right command; updates `docs/architecture/process-view.md` (runtime table `:12`, a `## Filing` section beside `## Inception`, failure table), `development-view.md` (package map `:39`, commands table `:89`, test layers `:126`), `physical-view.md:45` (the main checkout now matters to `file` too), `scenarios.md` (a new scenario 19, moving the planned row), `docs/gotchas.md` and `docs/decisions/D-035.md`. Leaves `state`, `items`, `adapter` and `factory run` alone: `run` never files.

- `brief.Project(e, stepName, input string) (string, error)` (name is the build's call): the step rendered with `brief.Ctx(e, "")` and `Input` set, after `# sf-item` and `brief.TurnEnds`, then the judgment, then the adapter's `read_first` for `all` and `item` copied in the way `Build` does (`readList`/`entryAt` at the base), then the commands. Inception keeps its own path: it has no adapter.
- `runner.File(text string) error`: an engine from `r.Engine()`; the set of ids before (`e.Items` and `e.Broken`); one session in `r.Root` with the adapter's session settings and the step's model; then `git fetch`, a fresh engine, and success only when some id not in the before set is in `BaseItems`, or is held as `<items_dir>/<ID>.md` by a branch under `refs/remotes/origin/` named after it (`(^|/)<ID>(-|$)`). A local-only branch, a pushed branch named otherwise, or a new file that does not parse (it lands in `Broken`) leaves it stuck with the reason. One line in the run log: `item` the new id or `-`, `step: item`, outcome `advanced` or `stuck`, as inception's. No retry, as inception.
- `cmd/factory`: `file` in `commands` and the usage line; after the engine is built, `withPlugin`, exactly one argument (the sentence, quoted), `r.File(rest[1])`; prints the new id on stdout.
- `brief.Build`'s project-step error says `run factory file "<sentence>"` for `item` and `factory inception <brief.md>` for inception.

Test (`internal/runner/runner_test.go`, reaches the system as `TestInceptionUsesTheRepositorysDefaultBranch` does: a real clone of a bare remote, a fake `claude` shell script that reads the prompt from stdin, and the runner's own git reads afterwards):
- `TestFileReadsANewItem` "T-003 AC-3: factory file runs the step in the main checkout and succeeds only when the engine afterwards reads a new item on the base or on a pushed branch named after it", with subtests "a branch named after the new item pushed to origin", "the item pushed to the base", "a branch left local is stuck", "a pushed branch not named after the item is stuck", "a session that files nothing is stuck". The fake writes `T-002.md` in a worktree it adds and pushes as `FAKE_MODE` says; it records `pwd` so the test asserts it ran in `r.Root`, and the prompt so the test asserts the sentence is in it.
- `cmd/factory/plugin_test.go` `TestPluginDir` "file with no plugin fails before any session", beside the inception one.

## Decisions to record

### D-035 — `factory file` runs the `sf-item` project step and is judged by a new item on the base or a pushed branch

Date: (the build's date). Status: proposed. Accepted by: —.

Context: Filing an item was the one kaze step not in the library (T-003). Inception already runs a project step in the main checkout with free text as input (`scope: project`, `Ctx.Input`), judged by what git holds afterwards.

Decision: (1) `steps/item.md` is a project step, `sf-item`, opus at medium effort; no new scope. (2) `factory file "<sentence>"` runs it once in the main checkout with the adapter's session settings, and succeeds only when a fresh engine, after a fetch, reads an id it did not before, on the base or on a branch under origin named after it; anything else is stuck, logged, no retry. (3) The session files on `docs/<ID>-file` from a worktree of its own outside `<worktrees>/<ID>`, which it removes after the push, and opens the pull request so the item reads `filing`. (4) It writes nothing outside the item's file: owner questions and draft decisions go in the item's Notes, for its plan to carry (D-005, D-011). (agent's choice, each)

Consequences: Filing is the same in every repository and the engine judges it like any step. A filed item with no pull request reads `claimed → sf-plan`, and the plan works on the filing branch. A filing session cannot ask the owner anything; a D-005 case waits in the item until its plan. `factory run` does not file.

Supersedes: none.

## Verification

- Stage 1: `go test -count=1 ./steps`; `go test ./steps -update` produces no diff; `bin/factory brief T-003 --step item` exits 1 naming a project step; `make check`. By hand: render `skills/sf-item/SKILL.md` and read steps 3–7 once as a session would.
- Stage 2: `go test -count=1 ./internal/runner ./internal/brief ./cmd/factory`; `make check`. By hand, on a scratch clone of this repository with the plugin: `bin/factory --allow-cmd gh --allow-cmd factory file "a sentence"` with a fake `claude` first on `PATH`, then `bin/factory --offline status --all` shows the new item; `bin/factory log` shows the `item` line.

## For the build session

- `factory brief --step item` will keep failing after stage 1 by design; the message names `factory item` until stage 2 fixes it (`internal/brief/brief.go:81`). Don't add a `factory item` command to make it true.
- The step's body is a Go template with `missingkey=error`: `{{if eq .Forge "github"}}` is fine, but literal braces such as `{prefix}` only arrive through `{{cmd}}`; `<ID>` and `<PREFIX>` are plain text. `{{tool "new" "item" "<ID>" "<title>"}}` passes its arguments as written (gotchas, Steps and skills).
- `brief.Ctx(e, "")` calls `e.Ref("")`; check that the empty id matches no branch (`claim`'s regex becomes `(^|/)(-|$)`), or give `brief.Project` its own id-less `Ctx`.
- The AC-3 check must not use `e.Items` alone: it holds items overlaid from local branches, and a local-only filing branch is exactly what BUG-009's gotcha says breaks `factory run`.
- The fake session must commit with an identity: `newRepo` sets `user.email` in the clone, and a worktree added from it shares that config.
- Write into `docs/gotchas.md` under "Running sessions": a filing session's worktree lives outside `<worktrees>/<ID>` and is removed after the push, or the item's next session reuses it on the filing branch (`tools.Worktree` reuses an existing directory); and `factory file` needs `--allow-cmd gh` to open the pull request, without which the item reads `claimed`, not `filing`.
- Stale docs to fix in the stage that makes them stale: `docs/design.md:83` and `docs/landscape.md:23` speak of `sf-item` as to come; `docs/architecture/development-view.md:170` says a project step gets "its own command and a runner method", which `file` follows; `physical-view.md:45` says only `inception` uses the main checkout's working tree.

## Read first

- `docs/architecture/logical-view.md#steps-skills-and-briefs`
- `docs/architecture/process-view.md#inception`
- `docs/architecture/process-view.md#for-the-next-milestones`
- `docs/architecture/development-view.md#for-the-next-milestones`
- `docs/architecture/scenarios.md#5-an-item-is-filed-through-a-pull-request`
- `docs/architecture/scenarios.md#10-a-new-repository-starts-from-a-stakeholder-brief`
- `docs/gotchas.md#steps-and-skills`
- `docs/gotchas.md#running-sessions`
- `docs/gotchas.md#the-engine-reads-git-not-your-checkout`
- `docs/decisions/D-005.md`
- `docs/decisions/D-010.md`
