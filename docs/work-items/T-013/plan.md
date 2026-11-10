# T-013 plan: gate, evidence and pr as tools; the ship step keeps the review and the fixes

## Owner questions

None.

## Answers taken

- **`gate`, `evidence` and `pr` are built-in tools in `internal/tools`, each also `factory <name> <ID>`; the ship step calls them through `{{tool}}`** (D-007 §1, §2; the item's Scope and AC-4).
- **`gate` runs the adapter's own `gate` command** (AC-1, D-007 §1). That `commands.gate` is repository content run by `factory` is the trust D-012 §10 already set for `tools:` lines ("the same trust level as `commands:`"); a session already runs that line today. What changes is that Claude Code's permission check sees `factory gate T-13`, not `make check`; the ship step therefore prints the gate command beside the call (stage 4), and running tools with no session around them stays T-014's (D-012 §6).
- **`pr` goes through a forge interface with `github` (the `gh` CLI) and `none` (writes `shipped.md`)** (D-007 §3, the item's Scope). Merging stays out of the tool: the merge rule stays in the step for the session, and `merge: owner` holds (D-004, AC-4).
- **A tool reports, it never gates** (D-001, D-007 §1, design.md "What stays the same"). `gate` and `evidence` exit 1 when what they ran failed, which is the repository's own command reporting, not the engine grading; `pr` never refuses because of a red result, it opens a draft and says why (agent's choice, Decisions to record §4).
- **The tests judge reading the evidence is T-009's**, not this item's (the item's Scope). The ship step's review stays a numbered step of its own so T-009 can swap the reviewer for its verdict by editing one line (T-009 AC-3).
- **No CI dependency.** GitHub Actions does not run on this repository right now (billing), and D-007 makes the gate a local run anyway: `gate` runs the command in the worktree and never reads, waits for or triggers CI. The pull request's "Not checked" says CI was not read.
- **How to build is decided from the architecture views** (D-008). Extension points used: the development view's "A deterministic tool" (built-ins join `builtIns`, run through `tools.Run`), "A forge" (a forge choice from `forge`, and the ship step's template), "A step" (`steps/ship.md`, then `go test ./steps -update`). Invariants kept are listed under Stages.
- **Which owner questions to raise**: only D-005 §3's cases. Pushing a branch and opening a pull request already are the ship step's (they reach the repository's own remote and forge, as today's ship step does); none of the calls below changes scope, a measure, money, safety or privacy beyond what D-012 already accepted.

## Facts

Checked against `origin/main` at `1c3018f`.

The item's wording matches the code except in two places, so first:

1. **"`evidence` runs the adapter's `test` command with `{paths}` or `{packages}` set"**: the engine expands no placeholder in `commands:` today. `brief.Ctx` prints a command as written (`internal/brief/brief.go:192-197`), `docs/gotchas.md:33` says so, and D-012 §2 ends "`commands:` stays unexpanded". `evidence` would be the first code to expand a `commands:` line, so that needs a decision (Decisions to record §3), with D-012's fail-closed rule.
2. **"`pr` through the forge interface"**: there is no forge interface yet. The only forge code is the read side, `state.PRLookup` (`internal/state/state.go:96-97`) and `state.GitHubPR` (`state.go:553-571`, `gh pr list --state all --head <branch> --json number,state,url --limit 1`), chosen in `cmd/factory/main.go:106-109` by `--offline`, not by `forge`. `forge: none` is read only by `Engine.Of` (`state.go:299-302`) and `brief.mergeRule` (`brief.go:207-217`). This plan adds the write side in `internal/tools` and leaves the read side where it is (Decisions to record §4.6).

Tools and how they run:

- A built-in implements `tools.Tool` (`internal/tools/registry.go:37-41`: `Name`, `Source`, `Run(env Env) error`) and joins `builtIns` (`registry.go:53`, today `[]Tool{noop{}}`). `noop` (`internal/tools/noop.go:7-14`) is the model.
- `tools.Run` (`registry.go:132-164`) checks the id (`IDRe`, `tools.go:29`), asks `Engine.Of`, fills `Env.Vars{ID, Branch, Base, ItemsDir}` from `Engine.Ref` and the adapter, and sets `Env.Dir` to the item's worktree when it is a directory, else `Env.Root` (`registry.go:159-162`). Nothing checks that the worktree is on the item's branch or is a registered worktree; D-012 §10 leaves that, and "a mutating tool must refuse" in the repository root, to T-012/T-014 (`docs/decisions/D-012.md:26`).
- `Env.Vars.Base` is the full ref, `refs/remotes/origin/main` (D-010; `brief.go:184-186`, `docs/gotchas.md:35`). `Env.Vars.Branch` is the short branch name (`state.go:226-227` strips `origin/`), empty when none claims the item.
- `factory <tool> <ID>` takes exactly one argument (`cmd/factory/main.go:224-230`, D-012 §7), so `pr` cannot take notes on its command line.
- An override runs with `/bin/sh -c` and `childEnv` (`internal/tools/shell.go:17-27`, `:45-60`: the operator's environment, `PATH` cut to absolute entries, plus `FACTORY_*`). The `safe` set for shell values is `^[A-Za-z0-9._/][A-Za-z0-9._/-]*$` (`tools.go:34`); `Expand` fails closed and never quotes (`tools.go:43-73`).
- The registry knows no git (`tools.go:7-8`, the item's T-011 note); git lives in the tools themselves. `tools` imports `adapter` and `state` (`registry.go:10-11`); the development view's graph allows `tools --> ADP`, `tools --> STATE` (`docs/architecture/development-view.md:55-57`).

What the state reads, which the tools must not disturb:

- `hasWork` counts commits beyond the base that touch anything outside `items_dir` (`state.go:497-502`), so a `gate.md` or `shipped.md` committed under `<items_dir>/<ID>/` changes no state.
- `missing` greps `<ID> AC-n([^0-9]|$)` over `test_globs` at the item's ref (`state.go:504-517`, `git grep -q -E`). `evidence` must find the same names the engine counts, or the table and `built` disagree.
- A verdict is frontmatter plus body, read with `items.Frontmatter` (`state.go:398-423`, `internal/items/items.go:148-150`). A gate record has the same shape but is not a verdict: the logical view's invariant is that a tool's output enters only as a file on the branch and never as state the engine reads for a route (`docs/architecture/logical-view.md:185`; scenario 12's guarantee "reads no tool output as state", `docs/architecture/scenarios.md:238`). So `Engine.Of` does not read `gate.md`.
- With `forge: none`, `done` waits for the base (`state.go:299-302`); with `github`, an open pull request keeps an item `shipped` (`state.go:283-293`, `:347-348`).

The adapter and this repository:

- `Commands map[string]string` (`internal/adapter/adapter.go:34-36`); `Forge` defaults to `github` (`adapter.go:49-53`, `:149-151`); `TestGlobs` (`adapter.go:28-29`). No new adapter field is needed.
- This repository: `forge: github` (`.claude/factory.yml:9`), `gate: make check` (`:12`), `test: go test -count=1 {packages}` (`:14`), `test_globs: ["*_test.go"]` (`:4`). It has no pull request template: `.github/` holds only `workflows/` (`check.yml`, `release.yml`).
- Pull request titles here are `<type>(<scope>): <what> (<ID>)` (`gh pr list`: "feat(tools): tool registry, factory <tool> and factory tools (T-011)").

The step and its tests:

- `steps/ship.md:20-44` is merge, review, gate, status, then the forge-dependent evidence paragraph twice (`{{if eq .Forge "none"}}`, `:29-44`), then `{{merge}}`.
- `steps/steps_test.go:71-86` `TestRenderFillsTheRepositorysCommands` renders `sf-ship` and expects "Run `make gate`" and "git merge origin/main"; stage 4 changes both strings. `internal/brief/brief_test.go:106-114` expects the ship brief to hold "Don't merge: the owner does.", which stays.
- `steps.Ctx.Tool` renders `{{tool}}` (`steps/steps.go:122-137`); `SkillCtx.Tool` gives `` `factory <name> $0` `` (`steps.go:163`). A typo in a tool name renders without error (`docs/gotchas.md:32`).
- `cmd/factory` tests share package `main` and prefix their helpers per file (`docs/architecture/development-view.md:159`); the binary is `bin`, built by `TestMain` (`cmd/factory/main_test.go:14-21`). `tools_test.go` builds temp repositories with a bare origin (`cmd/factory/tools_test.go:45-71`).
- D-007 §5: a failing tool stops the runner's `before`/`after` list (T-014). So `gate` exiting 1 on a red gate is what will keep T-014's `after: [gate, evidence, pr]` from opening a pull request.

## Shared with parallel items

- **T-012** (claim, next-id, new, done; no branch pushed when this was written). Both items add mutating tools that need the same three helpers. **T-012 owns them**, since `claim` makes the worktree and `done`/`new` are the first mutating tools by id; the API is fixed here so either build can write it first. In `internal/tools/git.go`:
  - `gitIn(dir string, args ...string) ([]byte, error)`: `git` in `dir`, stderr in the error, as `state.git` does.
  - `checkout(env Env) error`: refuses unless `env.Dir != env.Root`, `env.Vars.Branch != ""`, `git -C env.Dir rev-parse --show-toplevel` is `env.Dir`, `git -C env.Root worktree list --porcelain` lists it, and its `HEAD` is `refs/heads/<branch>`. It fills D-012 §10's "a mutating tool must refuse" and "checking the worktree is a registered one".
  - `commitFile(env Env, rel string, body []byte, msg string) (changed bool, err error)`: writes `rel` under `env.Dir`, `git add -- rel`, commits with `msg` only when the content changed.
  If T-013's build starts before T-012 merges, its stage 1 adds `git.go` with exactly this API, and whichever of the two merges second keeps one copy. `Tool.Run`'s widening for arguments (`next-id <prefix>`) is T-012's alone; T-013's tools take only the id.
- **T-009** (tests judge). Its verdict and T-013's gate record share one problem: committing the record moves the head past the sha it names. Stage 3 adds the rule both can use, `state.Engine.OnlyItemSince(sha, ref, id string) bool`: `sha` is an ancestor of `ref` and every commit in `sha..ref` touches only `<items_dir>/<ID>/` and `<items_dir>/<ID>.md`. It is a read of git, not a read of a tool's output, so it keeps the logical view's invariant. If T-009 merges first with a rule of its own, stage 3 uses that instead. T-013 changes no route; `built`'s next step stays `sf-ship` here.
- **BUG-005** edits `steps/plan.md` and `docs/process.md` §8; T-013 edits `steps/ship.md` and §5. No overlap beyond regenerated skills, which each regenerates on merge.

## Stages

Invariants kept, from the views' "For the next milestones": a state is a pure function of git and the forge, and `Engine.Of` reads no tool output (`gate.md`, `shipped.md` and the evidence table are files and stdout, never a route); the state function runs no repository command (the tools do, when a person or a session runs them); stateless processes (every tool recomputes from git and writes only files on the branch); one session per item in its own worktree (the tools refuse anywhere else); dependencies point one way (`tools` gains `items`, a leaf); steps are the only source and skills are generated; the adapter narrows, never widens, what sessions may do (no new field, nothing added to `runner.SafeCommands`); `status --offline` and `forge: none` keep working without the forge.

Each stage adds its tool to `builtIns`, its scenario lines and tests to `docs/architecture/scenarios.md` (a new scenario 16, "The ship step's known parts run as tools", grown stage by stage; the planned-scenarios row for T-012 to T-014 narrowed to T-014), its names to the development view's `internal/tools` row and "Tools" test row, and its gotchas.

### Stage 1: `factory gate <ID>` merges the base, runs the gate, records it (AC-1)

Adds:

- `internal/tools/gate.go`, the built-in `gate`:
  1. `checkout(env)` (above); a dirty tracked tree is refused (`git status --porcelain --untracked-files=no` not empty), so the record names a commit that holds what ran.
  2. The gate command is `Engine.Adapter.Commands["gate"]`; none is an error before anything runs.
  3. `git fetch <remote>`, where `<remote>` is the second segment of the full base ref (`refs/remotes/<remote>/<branch>`), then `git merge --no-edit <base>` with the full ref. A conflict runs `git merge --abort`, names the conflicting files, writes no record and exits 1: resolving it (regenerating generated files) is the session's.
  4. `sha` is `HEAD` after the merge. The command runs with `/bin/sh -c` in the worktree, `childEnv`, stdout and stderr both to the terminal and to a buffer.
  5. `<items_dir>/<ID>/gate.md` gets frontmatter `tool: gate`, `command`, `sha` (40 hex), `result: pass|fail`, `exit`, and a body with the last 30 lines of output in a fence. `commitFile` commits it as `chore(<ID>): gate <result> at <sha7>`. Nothing is pushed (`pr` pushes; a local branch ahead of its remote is already what the engine reads, `state.go:224-225`).
  6. It prints the record's path, the sha and the result; exit 0 on pass, 1 on fail (the record is still committed).
- `internal/tools/git.go` if T-012 has not merged it yet (Shared, above).
- `cmd/factory/ship_test.go`, helpers `ship*`.
- `docs/decisions/D-NNN.md` (Decisions to record) with §1, §2; the gotcha that `factory gate` merges and commits.

Test, reaching the system: `cmd/factory/ship_test.go` `TestGate` "T-013 AC-1: factory gate merges the base, runs the gate in the worktree and commits gate.md with the command, the sha and the last lines": a bare origin and a clone; T-1 claimed by a pushed `feat/T-1-x` with a worktree at the adapter's `session.worktrees/T-1` (`git worktree add`); a later commit on `origin/main`; `commands.gate` a script that prints 40 numbered lines and exits 0. The real binary runs `factory --offline gate T-1`. Then: the branch holds the base's commit; `git show feat/T-1-x:docs/work-items/T-1/gate.md` has `command`, `sha` equal to `feat/T-1-x^` (the merge), `result: pass` and lines 11 to 40, not line 10; the script ran in the worktree (it writes `pwd` to a file). Subtests without an AC: a gate that exits 3 gives `result: fail`, `exit: 3`, a commit, and exit 1; no worktree, a worktree on another branch, a dirty tree, no `gate` command, and a merge conflict each exit 1 with no new commit and the conflict aborted.

Leaves alone: `steps/ship.md`, `Engine.Of`, `runner`, pushing, CI.

### Stage 2: `factory evidence <ID>` prints one row per AC-n with its test and result (AC-2)

Adds:

- `internal/state/state.go`: `CriterionPattern(id, ac string) string`, the `<ID> AC-n([^0-9]|$)` expression `missing` builds today (`state.go:510`), and `missing` built on it, so the table and `built` find the same names. No behaviour change.
- `internal/tools/evidence.go`, the built-in `evidence`:
  1. `checkout(env)`; a dirty tracked tree is refused. The sha is the worktree's `HEAD`.
  2. Criteria from the item as `HEAD` holds it (`items.Parse` of `git show HEAD:<items_dir>/<ID>.md`).
  3. For each AC-n, `git grep -n -E <CriterionPattern> HEAD -- <test_globs>`: every `file:line`, in git's order.
  4. The adapter's `commands.test`, with `{paths}` the test's file and `{packages}` `./<its directory>` (Decisions to record §3). A path outside the `safe` set is not spliced in: the row's result is `not run (unsafe path)`. A command with neither placeholder runs once for the whole table. Each distinct expanded line runs once, in the worktree, with `/bin/sh -c` and `childEnv`, output to stderr; its exit status is the result of every row that needs it. No `test` command: every named row is `not run (no test command)`.
  5. Stdout is the markdown table, after one line `Evidence for <ID> at <sha7> (`<test command>`):`:
     `| Criterion | Test | Result |`, `| AC-1 <criterion text> | `cmd/factory/ship_test.go:42` | pass |`, a test cell of `none` and result `none` when no test names it, several locations joined by `<br>`. Pipes in criterion text are escaped.
  6. Exit 0 when every row passed; 1 when any row is `fail`, `none` or `not run`, after the whole table is printed.
- Docs: `docs/gotchas.md`'s `commands:` line amended (evidence expands `{paths}` and `{packages}` in `commands.test`); D-NNN §3.

Test, reaching the system: `cmd/factory/ship_test.go` `TestEvidence` "T-013 AC-2: factory evidence prints one row per AC-n with the test by file:line, or none, and the test command's result at the head": an item with AC-1, AC-2, AC-3; `test_globs: ["*_test.sh"]`, `commands.test: "sh {paths}"`; on the branch `a/one_test.sh` naming `T-1 AC-1` on line 2 and exiting 0, `b/two_test.sh` naming `T-1 AC-2` and exiting 1, and a file naming `T-1 AC-30` (which must not count for AC-3). The real binary prints rows `AC-1 … | `a/one_test.sh:2` | pass`, `AC-2 … | fail`, `AC-3 … | none | none`, the head's sha, and exits 1. Subtests without an AC: `{packages}` expands to `./a`; a command with no placeholder runs once (a counter file); a test file named `c/$(touch x)_test.sh` is `not run (unsafe path)` and `x` is never created; no worktree is refused.

Leaves alone: running a single test (`-run`) or parsing test output; recording the table in a file (the table is stdout; `pr` computes it again at the sha it pushes); the tests judge (T-009).

### Stage 3: `factory pr <ID>` pushes and opens or updates the pull request, or writes shipped.md (AC-3)

Adds:

- `internal/tools/forge.go`: `Forge` with `Find(branch string) (*Change, error)` (number, URL, draft, state), `Open(c Change) (url string, err error)` (create, or update the one `Find` returned). `forgeFor(a *adapter.Adapter, env Env)`: `github` and `none`; any other value is an error naming it. `github` runs `gh` from the operator's `PATH` in the worktree: `gh pr list --head <branch> --state open --json number,url,isDraft --limit 1`; then `gh pr create --head <branch> --base <base branch> --title <t> --body-file <f> [--draft]`, or `gh pr edit <n> --body-file <f>` and `gh pr ready <n>` / `gh pr ready --undo <n>` when draft-ness changes. The body file is a temp file outside the worktree.
- `internal/state/state.go`: `Engine.OnlyItemSince(sha, ref, id string) bool` (Shared, above).
- `internal/tools/pr.go`, the built-in `pr`:
  1. `checkout(env)`; a dirty tracked tree is refused.
  2. The evidence table at `HEAD` (stage 2's code, called as a function).
  3. The gate record: `gate.md` at `HEAD`, read with `items.Frontmatter`; it is current when `result: pass` and `OnlyItemSince(sha, HEAD, id)`. Missing, failed or stale is said in the body.
  4. The body: the repository's template if it has one, read from `HEAD` at GitHub's places in order (`.github/pull_request_template.md`, `.github/PULL_REQUEST_TEMPLATE.md`, `docs/pull_request_template.md`, `pull_request_template.md`, `PULL_REQUEST_TEMPLATE.md`), then `<items_dir>/<ID>/ship-notes.md` from `HEAD` if the session wrote one (its summary, test plan and gotchas line, as written), then `## Evidence` (the table), `## Gate` (command, sha, result, the last lines; or "no gate record" / "stale: changed since <sha7>"), `## Not checked` (rows not `pass`, the gate when not a current pass, "CI on the forge: not read by the factory", then the bullets under `## Not checked` in `ship-notes.md`; "None" never appears while any of these is listed).
  5. `github`: `git push -u <remote> HEAD:refs/heads/<branch>` (never forced; a refused push is the error), then `Find` and `Open`. The title, on create only, is `<type>: <item title> (<ID>)`, `<type>` the branch's first segment; an existing pull request keeps its title and gets the new body. Draft when the gate is not a current pass or any row is not `pass`, ready otherwise. It prints the URL.
  6. `none`: the same body goes to `<items_dir>/<ID>/shipped.md` with `commitFile` (`chore(<ID>): shipped record`, only when it changed), then the same push. It prints the path.
  7. Exit 0 once the pull request or `shipped.md` is in place, whatever the evidence says; the draft and "Not checked" carry it.
- Docs: the physical view's `gh` row (now also run by `factory pr`, from the operator's `PATH`); the logical and development views' forge extension point (the write side is `tools.Forge`, the read side still `state.PRLookup`); scenario 6 "Not proved by a test" narrowed; D-NNN §4, §5.

Test, reaching the system: `cmd/factory/ship_test.go` `TestPR` "T-013 AC-3: factory pr pushes and opens the pull request from the template with the evidence, the gate record and Not checked, or writes shipped.md with forge none; run again it updates": a fake `gh` in a temp `PATH` directory that logs its arguments and body file, answers `pr list` with `[]` until `pr create` has run and with one pull request after (a state file); the branch has `.github/pull_request_template.md` with a marker line, a passing `gate.md` from `factory gate`, and one passing test. The real binary's first `factory --offline pr T-1` pushes (`git ls-remote` on the bare origin holds the branch's head), calls `gh pr create` without `--draft`, and the body holds the marker, `| AC-1`, `## Gate` with the sha, and `## Not checked` with the CI line; the second run calls `gh pr edit`, never `create` again. With `forge: none` on the base's adapter and no `gh` on `PATH`, `factory pr T-1` commits `shipped.md` with the same sections and pushes; a second run adds no commit. Subtests without an AC: a stale or failed gate record opens a draft and says so in "Not checked"; an unknown `forge` value is an error before anything is pushed.

Leaves alone: merging (the step's merge rule), `state.GitHubPR` and the `--offline` choice, labels, reviewers, CI.

### Stage 4: the ship step calls the tools and keeps the review, the fixes and the merge rule (AC-4)

Changes:

- `steps/ship.md`, body (judgment bullets kept within 3 to 8, reworded to the tools):
  1. `{{tool "gate"}}`: merges the base into the branch and runs {{cmd "gate"}} there, recording `gate.md`. On a merge conflict, merge by hand (regenerate generated files rather than hand-merging), commit, and run it again.
  2. Review the branch: start the sf-ac-reviewer agent with the item id, and run `/code-review`. (One line, so T-009 swaps the reviewer for its verdict.)
  3. Fix what the reviews and the gate found, or list what you left and why in `{{.Items}}/{{.ID}}/ship-notes.md`, under `## Not checked`, with a short summary and the test plan above it. After any fix, run `{{tool "gate"}}` again.
  4. `{{tool "evidence"}}`: read the table; a `fail` or `none` row is fixed or goes under Not checked.
  5. If the item is finished, set `status: done` in its work item and commit.
  6. `{{tool "pr"}}`: it pushes and opens or updates the pull request (with `forge: none`, `shipped.md`), with the table and the gate record. It opens a draft while the gate or a row is not green: then the item is not ready, say so.
  7. `{{merge}}` and the existing permission sentence for `github`; the `forge: none` branch keeps only `{{merge}}`.
  No paragraph lists the table's columns, the push, or the template any more.
- `skills/sf-ship/SKILL.md` regenerated (`go test ./steps -update`).
- `steps/steps_test.go` `TestRenderFillsTheRepositorysCommands`: expects `factory gate T-7` and `make gate` (named beside it), not `git merge origin/main`.
- `docs/process.md` §5, `docs/architecture/scenarios.md` scenario 6, the logical view's step paragraph if it names ship's parts.

Test, reaching the system: `internal/brief/brief_test.go` `TestBrief` "T-013 AC-4: the ship brief calls gate, evidence and pr as tools and keeps only the review, the fixes and the merge rule": `brief.Build(e, "T-2", "ship")` on the real-git fixture holds `` `factory gate T-2` ``, `` `factory evidence T-2` ``, `` `factory pr T-2` ``, "sf-ac-reviewer", "/code-review" and the merge sentence, and none of "git merge", "a table of every AC-n", "Push the branch"; the same with `Forge: "none"`; with `Tools: {gate: "bin/gate {id}"}` it holds `` `bin/gate T-2` ``; `SkillFile()` holds `` `factory gate $0` ``.

Leaves alone: `before:`/`after:` (T-014), the tests judge route (T-009), `brief.mergeRule`'s text.

## Decisions to record

The build session takes the id after checking every origin branch's `docs/decisions/` (main has up to D-015; see gotchas). One file, written in stage 1 and extended per stage, as D-012 was.

**D-NNN — gate, evidence and pr are built-in tools that run in the item's worktree, record what they saw on the branch, and exit by the repository's own result; pr opens a draft rather than refusing**

**Date**: (the build's date) · **status**: proposed · **Accepted by**: nobody yet; every point is the agent's choice in planning T-013, under D-007 and D-012.

**Context**: D-007 names `gate`, `evidence` and `pr`; design.md says "a tool reports, it never gates". The ship step has done these by hand: a session typed the evidence table from memory and the gate's sha went unrecorded. D-012 §10 left to T-012/T-014 refusing a mutating tool outside a worktree and checking that the worktree is registered; these are the first tools that mutate a branch.

**Decision**:

1. **Where they run** (agent's choice). `gate`, `evidence` and `pr` run only in the item's registered worktree, on the item's branch, with no modified tracked file; anywhere else they exit 1 before running anything. Untracked files are not checked.
2. **gate** (agent's choice). It fetches the remote the base names, merges the base's full ref with `--no-edit` (a conflict is aborted, reported, and records nothing), runs `commands.gate` with `/bin/sh -c` in the worktree, and commits `<items_dir>/<ID>/gate.md`: frontmatter `tool`, `command`, `sha` (the head after the merge, before the record's own commit), `result: pass|fail`, `exit`, and the last 30 lines of output. It pushes nothing and reads no CI. It exits 1 when the command failed, with the record committed. No timeout yet.
3. **evidence expands two placeholders in `commands.test`** (agent's choice; amends D-012 §2's "commands: stays unexpanded" for this one line). `{paths}` is a test file and `{packages}` `./<its directory>`, each found by `git grep -n` of `state.CriterionPattern` over `test_globs` at the head, the same names `built` counts. A value outside D-012's safe set is never spliced and the row reads `not run (unsafe path)`. Each distinct line runs once. The table goes to stdout and is not recorded; exit 1 when any row is not `pass`. A line with neither placeholder runs once for every row.
4. **pr** (agent's choice). The body is the repository's pull request template, from the head at GitHub's locations, then the session's `<items_dir>/<ID>/ship-notes.md`, then `## Evidence`, `## Gate`, `## Not checked`, which always says the forge's CI was not read. The gate record is current when it passed and only `<items_dir>/<ID>/` and the item file changed since its sha (`state.Engine.OnlyItemSince`). The pull request opens as a draft when the gate is not a current pass or any evidence row is not `pass`; `pr` never refuses for that, and exits 0 once it is in place. Run again, it finds the open pull request for the branch and replaces its body and draft-ness, keeping its title. Its title on create is `<branch type>: <item title> (<ID>)`. The push is never forced.
5. **forge: none** (agent's choice). `pr` writes the same body to `<items_dir>/<ID>/shipped.md`, commits it only when it changed, and pushes the branch; fast-forwarding the base stays the merge rule's, for the session.
6. **The forge interface is the write side only** (agent's choice). `tools.Forge` (`Find`, `Open`) with `github` (the `gh` on the operator's `PATH`) and `none`; an unknown `forge` is an error. The read side stays `state.PRLookup`, chosen by `--offline`; merging is not in the interface, since the merge rule is the session's and the owner's (D-004).
7. **The ship step names what gate runs** (agent's choice). It shows {{cmd "gate"}} beside `{{tool "gate"}}`, since Claude Code's permission check sees `factory gate <ID>`, not the repository's line. Running these tools with no session around them is T-014's.

**Consequences**: T-013's four stages; the ship step shrinks to the review, the fixes and the merge rule. T-009 can route on its verdict with the same `OnlyItemSince` rule and have its judge call `evidence`. T-014 can list `after: [gate, evidence, pr]`: a red gate or a failing row exits 1 and stops the list before `pr`. A session needs `factory` itself allowed to run them (`runner.SafeCommands` does not hold it).

**Supersedes**: nothing; amends D-012 §2 for `commands.test` only, and fills D-012 §10's worktree refusal for these tools.

## Verification

- Each stage: `make check` in the worktree (lint, all tests, build); `go test -count=1 ./cmd/factory -run 'TestGate|TestEvidence|TestPR'` and `go test -count=1 ./internal/brief ./steps` for the stage's own tests; `make check`'s architecture test passes with the views updated.
- Stage 1 by hand: in a scratch clone with a worktree for an item, `bin/factory --offline gate <ID>` once green and once with a failing gate; `git log -2 --stat` shows the merge and the `gate.md` commit; `cat` the record. A run from the main checkout is refused.
- Stage 2 by hand, on this repository: `bin/factory --offline evidence T-011` from T-011's worktree (or any built item's) prints one row per AC with `file:line` matching `git grep -n 'T-011 AC-'`, and `go test -count=1 ./cmd/factory` is the line it ran.
- Stage 3 by hand: with a fake `gh` first on `PATH`, `bin/factory --offline pr <ID>` twice; the log shows one `create` and one `edit`. Then `forge: none` via `--config` on a scratch repository. The real `gh` is exercised when this item itself ships through its own tool (stage 4's ship), not in a test.
- Stage 4: `bin/factory --offline brief <a built item> --step ship` shows the three tool calls and no mechanical paragraph; `go test ./steps` is green after `-update`; `git diff skills/sf-ship/SKILL.md` matches the step.
- After each push: `bin/factory --fetch --offline state T-013` reads `building`, then `built` after stage 4's AC-4 test lands.

## For the build session

- **Commit nothing outside `docs/work-items/` until the build starts** (already true for this plan). From stage 1 on, the gotchas below go into `docs/gotchas.md` in the same commit as the code.
- **The gate record's own commit moves the head.** `sha` in `gate.md` is never the branch's head after `gate` runs; currency is `OnlyItemSince`, not equality. A test that compares `sha` with the head is wrong; compare with `HEAD^`.
- **Gotchas to add**: `factory gate` merges the base and commits on the item's branch (it is not read-only); `factory evidence` and `pr` run the repository's test command (they take as long as the tests); `evidence` expands `{paths}`/`{packages}` in `commands.test` and nothing else in `commands:`; `factory pr` runs `gh` from the operator's `PATH`, and a headless session running it needs `factory` allowed by the operator (`--allow-cmd factory`), while the `gh` it starts is factory's child and needs no rule of its own; a `ship-notes.md` the session forgets leaves "Not checked" with only the tool's lines.
- **`gh pr create` in a test must never reach GitHub**: put the fake `gh` first on the binary's `PATH` (`toolsRunPath` shows how), and assert the fake was called; `childEnv` keeps absolute `PATH` entries only, so the fake's directory must be absolute (`t.TempDir()` is).
- **The base in `gate` is the full ref** (`refs/remotes/origin/main`): `git merge` accepts it; the remote to fetch is its second segment. `gh pr create --base` wants the short branch (`main`): strip `refs/remotes/<remote>/`.
- **`git worktree add` in tests**: the adapter's `session.worktrees` must point at a temp directory, or the worktree lands beside the test's temp root as `../<repo>-worktrees`; `WorktreePath` joins it with the id. The registered-worktree check compares paths after `filepath.EvalSymlinks` (macOS `t.TempDir()` lives under `/var`, which is `/private/var`).
- **`steps/ship.md` is a Go template with `missingkey=error`**: `{{cmd "gate"}}` inside a sentence is fine; a literal `{{` is not. Run `go test ./steps -update` and commit the skill.
- **Parallel items**: before stage 1, `git fetch` and look for `origin/feat/T-012-*`; if it holds `internal/tools/git.go`, merge it or match its API (Shared, above). Before stage 4, look for T-009's branch: if its ship step edit has landed, keep its line for the reviewer and change only the rest.
- **Shipping this item itself**: stage 4's own ship can use the new tools (`bin/factory gate T-013` from this worktree). CI does not run here (billing), so the gate is `make check` run locally, which is what the tool does.
