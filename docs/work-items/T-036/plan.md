# T-036 plan: factory adopt <repo> surveys an existing repository and opens one pull request there that puts it on the factory, succeeding only when its items read and its gate passes in a worktree its own commands make

## Owner questions

None.

## Answers taken

- The two routing paths for what the session cannot decide (a proposed decision to the owner judge; an owner question in an item's Notes to the spec judge, then the owner judge, then a person where D-054 §2 requires one) are T-031's and D-054 §2's, as the item's Notes say; this item adds no route (D-054, D-055).
- What still reaches a person is only D-054 §2's list (deploying, deleting data, sending, paying, safety, privacy, legal). Every other call below is the agent's choice, written as a proposed decision for the owner judge (D-054 §1, §2).
- The engine adds no gate: `factory adopt`'s check is the runner judging its own session by what the repository holds afterwards, as `runner.Inception` does; the state function is not touched and runs no repository command (D-001 §3, §4; D-003).
- Each adopting repository records its own adoption decision; the session writes it in the target, not here (D-001 Consequences, D-004 §5).
- The plugin and the binary are not installed in the target (D-014, D-015): `factory adopt` resolves the plugin as `inception` does (`withPlugin`), and the target holds only its adapter, its scripts and its docs (physical view, "Nothing is vendored").
- The item splits into two stages along its own Size note: AC-1, AC-2, AC-5 (the command, its check, its refusals) and AC-3, AC-4 (the step's survey content and its routing).
- The adopt branch is `chore/adopt-factory`; `factory adopt` takes a path to a local clone; `factory status --base <ref>` and `factory adopt --brief` are the forms the tests reach; `commands.worktree`'s contract, privacy, safety and person-accepted criteria are as the item's Notes draft them. They become D-080 to D-083 below (agent's choice, the item's drafts).

## Facts

- `factory inception` is dispatched before any adapter is read, after `withPlugin` (`cmd/factory/main.go:91-100`); `adopt` slots in the same way, since its target has no adapter. The command list `commands` (`cmd/factory/main.go:55`) and `usages` (`cmd/factory/main.go:385-393`) both need an `adopt` entry (help for a command's only argument reads `usages`, `cmd/factory/main.go:73-81`).
- `runner.Inception` is the pattern: it renders a project step after `brief.TurnEnds` with a hand-built `steps.Ctx` (`internal/runner/runner.go:825-847`), runs one session with a default adapter of budget $10 (`:849-852`), logs one `Entry` with `Item: "-"` (`:853-861`), fetches and checks the base for an adapter and readable items (`:863-886`), and records `stuck` with the check's error, or `advanced` (`:887-894`). No retry.
- `runner.claude(a, dir, st, prompt, resume, tag)` runs the session in `dir` (`internal/runner/runner.go:1036`); the run log is `<git common dir>/factory/runs.jsonl` of `r.Root` (`internal/runner/runner.go:1177-1208`), so with `Root` the target's checkout the entry lands in the target's run log.
- `tools.Worktree` refuses any id that is not a work-item id (`internal/tools/worktree.go:25-27`), so the adopt worktree cannot be made with it; `Adapter.WorktreePath` makes no such check (`internal/adapter/adapter.go:234-254`), and a default adapter's path is `../<repo>-worktrees/<name>`.
- The base gate already makes and removes a detached scratch worktree (`baseTree`, `internal/tools/basegate.go:194-214`; `scratchTree`, `internal/tools/onbase.go:138-161`) and runs repository commands with `/bin/sh -c` through `runShell` (`internal/tools/gate.go:102-124`), with `childEnv` dropping relative `PATH` entries (`internal/tools/shell.go:48-63`).
- `Adapter.Commands` is a plain `map[string]string` (`internal/adapter/adapter.go:34-36`), so `worktree` needs no new field; the engine does not expand `Commands` (its comment, `:37-39`, contrasts them with `tools`). `{paths}` is expanded only by `expandTest` (`internal/tools/evidence.go:240-256`).
- `adapter.FromBase` returns `ErrNone` when origin's default branch holds no adapter (`internal/adapter/adapter.go:291, 322-337`); `adapter.DefaultBranch` reads `refs/remotes/origin/HEAD`, else `main` (`:295-302`). `adapter.ResolveBase` refuses a ref that is not a remote-tracking branch (`:369, 373-393`), so `--base origin/chore/adopt-factory` resolves to `refs/remotes/origin/chore/adopt-factory` and a tag or local branch cannot stand in for it.
- `state.New` resolves `a.Base`, reads items at it (`items.LoadRef`), puts unparsable files in `Broken`, overlays branches and loads decisions from the base (`internal/state/state.go:177-215`). So an engine built with `Base` set to the adopt branch reads the branch's items, its `Broken` and its decisions; no state rule changes. The branch `chore/adopt-factory` carries no item id, so it claims nothing (`overlayBranches`, `:223-260`).
- `status` reads its own flags only after the adapter and the engine are built (`cmd/factory/main.go:113-136, 293-303`), and without `--all` keeps only rows with a branch, `next` owner, or a decision/owner state (`:315-326`). A `ready` item with next `sf-judge-spec` is not among them, so AC-4's "lists … the item … with state `ready`" needs `--base` to list every item (see D-080 §6).
- A proposed decision on the base is a row with next `sf-judge-owner` where `owner` runs (`internal/state/state.go:67, 1249`); `judges` unset means every judge, `owner` included (`internal/adapter/adapter.go:269-271`, `defaults`).
- A broken item file reads `unready` with the parse error in its note (`print`, `cmd/factory/main.go:732-792`; BUG-002 gotcha); `e.Broken` is the map AC-2's "no parse note" reads.
- `state.GitHubPR` asks `gh pr list --state all --head <branch> --json number,state,url,body --limit 1` in the repository (`internal/state/state.go:1489-1506`); AC-5 and AC-1 need `--state open` and only `url`, so `factory adopt` makes its own call; the cmd tests fake `gh` on `PATH`.
- Project steps carry `scope: project` and are skipped by `TestStepsMatchTheGraph` (`steps/steps_test.go:160-182`); `steps.Get` finds them (`steps/steps.go:87`); `brief.ProjectCommand` names the command that runs each (`internal/brief/brief.go:474-482`) and is what `brief.Build` prints for a project step (`:85`). `brief.Project` needs an engine (`:489`), which a target with no adapter does not have, so adopt renders its own prompt as inception does.
- The cmd tests build the binary once (`cmd/factory/main_test.go:16-38`), run it with `--offline` (`:90-100`), and put a fake `claude` and `FACTORY_PLUGIN_DIR` in the environment (`cmd/factory/file_test.go:35-38`, `plugEnv`, `plugPlugin`). The runner tests' fake inception session and `newRepo` (`internal/runner/runner_test.go:259-302`) are the model for a fake adopt session.
- The views to change: the logical view lists the steps and skills (`docs/architecture/logical-view.md:135, 139`) and the adapter's `commands` row (`:166`); the process view has an `## Inception` section (`docs/architecture/process-view.md:149-151`) and the commands table (`:12`); the physical view's "Repositories on the factory" and "Trust boundaries" (`docs/architecture/physical-view.md:57-73`); the development view's "Commands and the code behind them" (`docs/architecture/development-view.md:82`). Scenario 10 (`docs/architecture/scenarios/10.md`) is inception's; adopt's is a new `docs/architecture/scenarios/T-036.md` (D-052).
- Invariants kept (process view "For the next milestones"): stateless processes; judge after, by state (here, by what the remote holds); the engine runs no repository command from the state function (the runner's check does, as `factory gate` does); one session in its own worktree; bounded (one session, `max_budget_usd`, no retry). Logical view: no new state, no stored state. Extension points used: "A step or judge" (`steps/adopt.md`, project scope) and "An adapter field" row's places for a new command name (the table, `examples/*.yml` comment, the inception step mentions `commands`); no new adapter field.
- Next free decision id at planning time: D-080 (`bin/factory next-id D`); the build takes its own ids with `factory next-id D`.

## Stages

### Stage 1: `factory adopt` runs one session in a worktree, checks the branch, and refuses a second adoption (AC-1, AC-2, AC-5)

Adds:

- `steps/adopt.md` (`step: adopt`, `skill: sf-adopt`, `scope: project`, `model: opus`, `effort: high`, `argument_hint: <path to a local clone>`), with the session's contract only: it is in a worktree on branch `chore/adopt-factory` made from `{{.Base}}`; it writes `.claude/factory.yml` with `base: {{.Base}}`, `items_dir: docs/work-items` and `commands` `gate`, `test`, `worktree`, `smoke` as `scripts/<name>` (`test` with `{paths}`); it commits, pushes `-u origin chore/adopt-factory`, and with GitHub opens one pull request with `gh pr create`. Then `make skills` (`skills/sf-adopt/SKILL.md`). Stage 2 adds the survey.
- `internal/runner/adopt.go`: `func (r *Runner) Adopt(o AdoptOptions) (AdoptResult, error)` with `Offline bool`, `BriefOnly bool`; `AdoptBranch = "chore/adopt-factory"`; `AdoptBrief(root string) (steps.Step, string, error)` renders the prompt (`# sf-adopt`, `brief.TurnEnds`, the body, `## What good looks like`), as `Inception` does. Order: fetch `--prune`; refuse (AC-5) when `adapter.FromBase` is not `ErrNone` ("an adapter on origin/<default>"), when `refs/remotes/origin/chore/adopt-factory` or `refs/heads/chore/adopt-factory` exists, or, unless offline, when `gh pr list --head chore/adopt-factory --state open --json url` lists one (a `gh` error refuses too, naming `--offline`); then `git worktree add --no-track -b chore/adopt-factory <WorktreePath(root, "adopt-factory")> refs/remotes/origin/<default>`; one session there; then fetch and the checks; one run-log entry (`item -`, `step adopt`, `worktree` set; `advanced`/`adopted`, or `stuck` with the failing check's name and output in `error`).
- The checks, each at `refs/remotes/origin/chore/adopt-factory` after a fetch: (1) **items**: `adapter.AtRef(root, ref)` (new: parse `.claude/factory.yml` at that full remote-tracking ref, `Base` set to it) and `state.New(root, a, nil)`: at least one item and empty `Broken`; (2) **commands**: `gate`, `test`, `worktree`, `smoke` each match `^scripts/<name>( .*)?$`, `test` contains `{paths}`, and `git cat-file -e <ref>:scripts/<name>` holds for each; (3) **gate**: `git worktree add --detach` of the ref into a temporary directory, `commands.worktree` run there by `/bin/sh -c` with `{source}` replaced by `"$FACTORY_SOURCE"` and `FACTORY_SOURCE` the checkout's absolute path, then `commands.gate`; both exit 0; the scratch worktree is removed whatever happens; (4) **pull request**, only with the branch adapter's `forge: github` and not offline: `gh pr list --head chore/adopt-factory --state open --json url` lists one, whose URL is printed. A failure stops at that check and names it with the last 40 lines of its output.
- `cmd/factory/main.go`: `adopt` in `commands` and `usages` (`usage: factory adopt [--brief] <repo>`), dispatched beside `inception`; `--brief` prints `AdoptBrief` and needs no plugin; otherwise `withPlugin`, then `Adopt`; prints `branch chore/adopt-factory` and `pull request <url>` on stdout. `status --base <ref>`: the status flags are parsed before the adapter is loaded when the command is `status`; with `--base`, the adapter is `adapter.AtRef(repo, ref)` and every item is listed (as `--all`); `--config` with `--base` is refused as a usage error.
- `brief.ProjectCommand`: `adopt` → `factory adopt <repo>`.
- Docs in the same commit: the logical view (steps and skills lists; `commands` row names `worktree` and its contract), the process view (commands table row; an `## Adoption` section after `## Inception`; the failure table row for a refused or stuck adopt), the physical view (trust boundaries: `factory adopt` runs the branch's `commands.worktree` and `gate` as the operator, the way `factory gate` runs a merged adapter's; the repositories table names bugbunny-sim as the first run, pending), the development view's commands table, `docs/architecture/scenarios/T-036.md` (and its row in `scenarios.md`), `README.md`/`CLAUDE.md` commands line, `docs/gotchas.md` entries from below. D-080 and D-081 written `proposed`.

Tests and how they reach the system:

- `internal/runner/adopt_test.go`, `TestAdopt`, on a clone of a bare origin (`newRepo`-style) with a fake `claude` that writes the adapter, the four scripts (`scripts/worktree` copies an ignored `.env` from `$1`, `scripts/gate` fails without it), one item, commits, pushes, and a fake `gh` on `PATH`:
  - `T-036 AC-1`: before/after equality of the checkout's `rev-parse --abbrev-ref HEAD`, `ls-files -s`, `status --porcelain` (with an untracked and a modified file left in it), and `stash list`; `git ls-remote origin chore/adopt-factory` holds one sha; the fake `gh` logged one `pr create`; the result names the branch and the URL; the run log has one entry with `step` `adopt`.
  - `T-036 AC-2`: one subtest per check failing (an item file that does not parse; a branch with no items; `commands.test` without `{paths}`; `scripts/smoke` missing; `scripts/gate` exiting 1; `scripts/worktree` exiting 1), each returning an error naming the check and its output, the run-log entry `stuck`, and the remote branch's sha unchanged; and the passing case's worktree command seeing `FACTORY_SOURCE` and the scratch worktree gone afterwards (`git worktree list`).
  - `T-036 AC-5`: an adapter on origin's default branch; a pushed `chore/adopt-factory`; a fake `gh` listing an open pull request: each returns an error naming what it found, the fake `claude` never ran (it writes a marker file), and nothing new is in the run log.
- `cmd/factory/adopt_test.go`, the binary with fake `claude` and `gh` and `FACTORY_PLUGIN_DIR`: `T-036 AC-1` the stdout names `chore/adopt-factory` and the URL, exit 0; `T-036 AC-2` a failing gate gives exit non-zero with the check's name on stderr, and `factory --offline status --base origin/chore/adopt-factory --json` lists the fake's item; `T-036 AC-5` exit non-zero naming the found adapter.

Leaves alone: `tools.Worktree`, `factory claim` and every item step (they do not run `commands.worktree`; a follow-up item); the state package's rules; `brief.Project`.

### Stage 2: the adopt step surveys the repository and routes what it cannot decide (AC-3, AC-4)

Changes `steps/adopt.md` (then `make skills`): the survey (stacks and their lint, typecheck and test commands and test globs; what a fresh worktree lacks among gitignored dependencies, data and secrets; a smoke command; how work and decisions are tracked today; commit-to-base or pull requests, from history and `gh api` branch protection; outside actions; criteria a person accepts by trying); what to write (the adapter with `test_globs` per stack and the four commands, each `scripts/<name>`, `test` one dispatcher taking `{paths}` across the stacks; open work as items with `AC-n`; decisions where the adapter's `decisions:` reads them; a note for the people who work there, `docs/factory.md` (agent's choice of path); the repository's own adoption decision); routing (each outside-repository action, such as a deploy, a secret to fetch or a sibling repository's contract, as an owner question in the item's `## Notes` or as a `proposed` decision, never performed; a secret the checkout lacks is such a question); "Accepted by a person:" criteria in Notes, with a question (D-082); and not to perform any action outside the repository beyond the push and the one pull request. Its `judgment:` bullets say what a good survey is.

Tests and how they reach the system:

- `cmd/factory/adopt_test.go` `TestAdoptBrief`, `T-036 AC-3`: runs `factory adopt --brief <repo>` (no plugin, no `claude` on `PATH`; a fake that writes a marker proves no session) and checks stdout for each required phrase: `test_globs`, each of `scripts/gate`, `scripts/test {paths}`, `scripts/worktree`, `scripts/smoke`, `AC-n`, `decisions:`, the note's path, "adoption decision", and the line against actions outside the repository; plus `skills/sf-adopt/SKILL.md` carries the same lines (the generated-skill check of `TestTheInceptionStepAsksForASmokeCommand`).
- `cmd/factory/adopt_test.go`, `T-036 AC-4`: a fake session that writes one item with an owner question in `## Notes`, one `proposed` decision in `docs/decisions/`, and `decisions: docs/decisions`; after `factory adopt --offline`, `factory --offline status --base origin/chore/adopt-factory --json` lists the decision `proposed`, next `sf-judge-owner`, and the item `ready`, next `sf-judge-spec`; and `factory adopt --brief` says to write a deploy, a secret to fetch and a sibling repository's contract as an owner question or a proposed decision.
- D-082 and D-083 written `proposed`; the logical view's step line and scenario T-036 gain the stage's tests.

Leaves alone: the runner and its checks (stage 1); the vision (D-083 is the owner judge's; vision.md changes when it is accepted).

## Decisions to record

### D-080 — `factory adopt <repo>` puts an existing repository on the factory with one session in a worktree, one branch `chore/adopt-factory` and one pull request, and succeeds only when the branch reads and its gate passes in a worktree its own commands make

Status: proposed. (agent's choice, from T-036's Notes)

Context: `factory inception` starts only an empty repository; every repository the vision means to run on the factory exists already, and adoption by hand finds a broken adapter only when the first item stalls.

Decision:

1. `factory adopt <path>` takes a local clone and uses its `origin`; cloning from a URL is out of scope, since worktrees need a checkout and the secrets live in it (agent's choice).
2. The session runs in `<WorktreePath(root, "adopt-factory")>` (default `../<repo>-worktrees/adopt-factory`), on a new branch `chore/adopt-factory` made from origin's default branch; never in the checkout. The branch carries no item id because the target has no items until it lands; the fixed name makes a second run findable without a store (agent's choice).
3. It refuses, before any worktree or session, when origin's default branch holds an adapter, when `chore/adopt-factory` exists on origin or locally, or (unless `--offline`) when an open pull request from it exists or `gh` cannot say; it names what it found.
4. After the session and a fetch, the runner checks the branch's tip: items (at least one, none broken), commands (`gate`, `test` with `{paths}`, `worktree`, `smoke`, each `scripts/<name>` present on the branch), the gate (in a scratch worktree, `commands.worktree` then `commands.gate`, both 0; the scratch worktree removed), and with `forge: github` online, one open pull request. A failing check makes the run-log entry `stuck`, names the check and the last 40 lines of its output, and leaves the branch and the pull request as they are. No retry, as inception.
5. This is the runner judging its own session by what the remote holds (D-003), not an engine gate: the state function is unchanged and runs no command (D-001 §3).
6. `factory status --base <ref>` reads the adapter and the items from that remote-tracking ref instead of the adapter's base, and lists every item, as `--all` does, since nothing on an unmerged adopt branch has a branch of its own yet. It is the operator's flag, like `--config`, and is refused with `--config`; it changes no state rule. `factory adopt --brief <repo>` prints the session's prompt and starts nothing.
7. The session's budget is $10 (`max_budget_usd`), its model the step's (opus, high), as inception's.

Consequences: an adoption's outcome is a run-log line in the target's run log and a pull request there; a red check leaves a branch for a person or a later session to fix by hand, and a rerun refuses until the branch is gone. `factory claim` and the steps do not yet run `commands.worktree` (D-081).

Supersedes: nothing.

### D-081 — `commands.worktree` fills a fresh worktree from the repository's own checkout, and nothing it copies leaves the machine

Status: proposed. (agent's choice, from T-036's Notes)

Decision:

1. `commands.worktree` is run in a worktree `git worktree add` just made, as its working directory, with the checkout's absolute path as `FACTORY_SOURCE`; a `{source}` in the line is replaced by `"$FACTORY_SOURCE"` (quoted by the shell, so a path with spaces or quotes cannot inject). It fills what the worktree lacks (gitignored dependencies, data, `.env`) and exits 0 when the worktree is ready, non-zero with a message otherwise. It makes no worktree itself.
2. Privacy: it copies or links gitignored files only from that checkout on the same machine; never commits them, never prints their contents, never fetches from outside. A secret the checkout lacks is an owner question for the owner judge (and a person, where D-054 §2 says so), never something the session obtains.
3. In scope now: `factory adopt`'s check runs it. Out of scope: `factory claim` and the item steps running it (a follow-up item); until then a repository's sessions run it by hand. The engine's worktree code stays unchanged (D-001).

Supersedes: nothing.

### D-082 — The adopt session acts only inside the repository and its one pull request; what it finds outside goes to the owner judge as a question or a proposed decision, and a criterion a person accepts by trying is not an AC-n

Status: proposed. (agent's choice, from T-036's Notes)

Decision:

1. The survey may read branch protection, open issues and the git history through `git` and `gh`. The session pushes one branch and opens one pull request; it writes no issue comments, labels, settings or releases, and performs no deploy, fetch of a secret or change to another repository.
2. Each outside-repository action it finds (a deploy, a secret to fetch, a sibling repository's contract) is written as an owner question in the item's `## Notes` (routed by the spec judge's `owner` verdict) or as a `proposed` decision (routed to the owner judge), per T-031; the step says which form fits which case.
3. A criterion a person accepts by trying the work goes in the item's `## Notes` under "Accepted by a person:", not as `AC-n`, since every `AC-n` of a done item is named by a test (process.md §2); the item carries a question so it waits for that person rather than reading done.

Supersedes: nothing.

### D-083 — The vision's "Repositories running on the factory" gains bugbunny-sim as the first `factory adopt` run; M2 stays T-036's milestone

Status: proposed. (agent's choice, from T-036's Notes; a success measure, so the owner judge's under D-054 §2)

Decision: bugbunny-sim is the first repository adopted with `factory adopt`, filed there as an item once T-036 ships and started by the owner or the runner, since it spends money and opens a pull request in another repository. Studiolo's M1 adoption continues by hand and does not wait on the command. `docs/vision.md` changes in the commit that accepts this decision.

Supersedes: nothing.

## Verification

- Stage 1: `go test -count=1 -run 'TestAdopt' ./internal/runner ./cmd/factory`; `make check` (the architecture test sees `adopt` and `sf-adopt` in the logical view, the scenario's tests exist, `skills/sf-adopt/SKILL.md` is in sync).
- Stage 1 by hand: in a scratch clone of a throwaway bare repository, `bin/factory --offline adopt --brief <clone>` prints the prompt; with a stub `claude` on `PATH` and `FACTORY_PLUGIN_DIR=$PWD`, `bin/factory --offline adopt <clone>` prints the branch and exits 0, a second run exits 1 naming `origin/chore/adopt-factory`, and `bin/factory --repo <clone> --offline status --base origin/chore/adopt-factory` lists the stub's item. Check `git -C <clone> status`, `stash list` and `worktree list` (no scratch worktree left).
- Stage 2: `go test -count=1 -run 'TestAdopt' ./cmd/factory`; `go test ./steps -update` then `make check`; read the rendered `factory adopt --brief` once for sense: it must read as one session's instructions, end to end.
- No real `factory adopt` run in this item: the bugbunny-sim run spends money and opens a pull request in another repository (D-083).

## For the build session

- `status` parses `--all` after `newEngine` (`cmd/factory/main.go:293-303`); `--base` must be known before `loadAdapter` (`:113`), so parse the status flags early for `status` or peel `--base` off `rest` first. `loadAdapter` falls back to the checkout's file when the remote has none (`:434-445`), and an adopt target has none at all; with `--base` never call it.
- `tools.Worktree` refuses a non-item id (`internal/tools/worktree.go:25`); make the adopt worktree with `git worktree add` directly, by full ref `refs/remotes/origin/<default>` (the gotcha on shadowing tags applies).
- Run the scratch worktree's commands with `/bin/sh -c` and an environment like `childEnv` (`internal/tools/shell.go:48`), which is unexported in `internal/tools`; copy the relative-`PATH` drop into the runner or export a helper, rather than passing `os.Environ()` as is.
- Set `cmd.WaitDelay` on the gate run as `runShell` does (`internal/tools/gate.go:107`), or a gate that leaves a server behind hangs `factory adopt`.
- A fake `gh` in the runner tests must answer `pr list --head chore/adopt-factory --state open --json url` with `[]` before the session and with one URL after; key its answer on a file the fake `claude` writes.
- The cmd tests' `GIT_CONFIG_GLOBAL` empty file (`cmd/factory/main_test.go:23-28`) means the fake session must set `user.email`/`user.name` itself or the commit fails; the runner tests' `newRepo` sets them on the clone, and a worktree inherits them.
- `AdoptBrief` must not need an engine: `brief.Project` does (`internal/brief/brief.go:489`), so render as `Inception` does, with `steps.Ctx{Base: "origin/<default>", BaseBranch: <default>, Items: "docs/work-items", Cmd: …}`; `missingkey=error` (`steps/steps.go:152`) fails on any `{{.Field}}` the Ctx lacks.
- Gotchas to add in stage 1: `factory adopt` refuses while `chore/adopt-factory` exists anywhere, so a failed run is cleared by deleting the remote and local branch and the worktree; `status --base` lists every item; a fixture adopt branch with a decisions directory and `judges` unset lists its proposed decisions (T-031's gotcha applies).
- The physical view's line "Its working tree matters only to `inception` and `file`" (`docs/architecture/physical-view.md:45`) must name `adopt` too: its `commands.worktree` reads the checkout's ignored files.
- `factory adopt`'s refusal on a `gh` error means a repository not on GitHub needs `--offline`; say so in the usage error and in the process view.

## Read first

- `docs/architecture/process-view.md#inception`
- `docs/architecture/process-view.md#for-the-next-milestones`
- `docs/architecture/logical-view.md#steps-skills-and-briefs`
- `docs/architecture/logical-view.md#the-adapter`
- `docs/architecture/physical-view.md#trust-boundaries`
- `docs/architecture/development-view.md#commands-and-the-code-behind-them`
- `docs/architecture/scenarios/10.md`
- `docs/architecture/scenarios.md#adding-or-changing-a-scenario`
- `docs/gotchas.md#planning`
- `docs/gotchas.md#the-engine-reads-git-not-your-checkout`
- `docs/decisions/D-054.md`
- `docs/decisions/D-001.md`
