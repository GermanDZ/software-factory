# T-097 plan: factory overrule <D-n> "<the owner's call>" writes an accepted decision that supersedes the proposed one and pushes it on its own branch

## Owner questions

None.

## Answers taken

- **What an overrule writes, its branch, its status edit:** the dashboard's overrule, D-065 §2 and §4: next `D` id, `accepted`, the sentence as its Decision, `Supersedes` the old one, the old one's `**status**` set to `superseded`, one commit on the base's tip, branch `docs/<new>-overrule-<D-n>`, a pull request through `tools.OpenPR`.
- **An accepted decision is no row, so the merged overrule spawns no owner-judge session:** D-055 §2 and §8. AC-2 holds this.
- **A proposed and an accepted decision are overruled the same way:** the item's Scope, as the dashboard does today (`internal/dashboard/steer.go:226` refuses only `superseded`).
- **One overrule for both doors, the `Accepted by` line, the branch name:** the item's Notes drafts them as agent's choices, and the spec judge passed the item. They are recorded as one new decision in the build (below, decision A).
- **The command's output, `--offline`, the fetch, the help text:** these are the agent's choices, recorded in the same decision A.

None of these is a D-005 / D-054 §2 case. The command pushes a branch to the repository's own origin and opens a pull request there, which the dashboard already does. Nothing is merged, deployed or sent outside the repository.

## Facts

- The CLI has no `overrule`. `Commands` lists the factory's own commands (`cmd/factory/internal/cli/cli.go:99`), and an unlisted name falls through to `unknown command` (`cli.go:583`). `Usages` holds each command's usage line (`cli.go:589-610`).
- `factory --help` prints `Usages["factory"]` and nothing else: `parseFlags` on the top-level flag set named `factory` prints `Usages[fs.Name()]` (`cli.go:618-627`). That usage is one line with no descriptions (`cli.go:590`). AC-4's "a line saying it records the owner's own call" therefore needs new text in `Usages["factory"]`.
- `factory <cmd> --help` (one argument, a help flag) prints `Usages[cmd]` for any name in `Commands`, before the adapter or engine is read (`cli.go:121-129`). Adding `overrule` to both `Commands` and `Usages` gives AC-4's second half for free.
- `TestHelpFlags` loops over every command in `cli.Commands` and expects `usage: factory <cmd>` for each help flag, with no branch pushed (`cmd/factory/help_test.go:96-111`, helpers at `help_test.go:36-67`). It covers `overrule` once the command is listed. It runs `factory -h` and checks only `usage: factory ` (`help_test.go:124`).
- The engine is built before the command switch (`cli.go:229-234`). `r.Engine` builds a fresh one after a write (`cli.go:239-252`). The dashboard's write routes fetch and then build a fresh engine (`internal/dashboard/steer.go:76-86`, with the fetch command at `cli.go:432-439`).
- The dashboard's overrule, the body to share, is at `internal/dashboard/steer.go:215-259`:
  - It refuses an empty sentence (400, `:219`), a decision missing from `e.Decisions` (404, `:222-225`), an already `superseded` one (409, `:226-228`), and a file with no `**status**` line (409, `:229-232`).
  - It takes the next id with `tools.NextID(e, "D")` (`:233`) and the title with `titleOf` (`:237`, defined at `steer.go:306-312` and also used by `request`).
  - It reads `git config user.name` with a bare `exec.Command` (`:241`), falling back to `the owner`.
  - It writes the text (`:244-251`) and both edits (`:253-256`), and calls `s.publish` with the title `docs(<new>): overrule <D> from the dashboard` and the branch `docs/<new>-overrule-<D>` (`:257-258`).
- `publish` covers the rest (`internal/dashboard/steer.go:163-176`): `tools.BaseRemote`, `tools.CommitOnRef`, `tools.PushSHA`, then `tools.OpenPR`, whose body ends with "Opened from `factory dashboard` (T-033, D-065)".
- The tools the move needs are already exported. `CommitOnRef` (`internal/tools/steer.go:24`), `BaseRemote` (`:78`) and `PushSHA` (`:88`) are there. `PushSHA` pushes, then fetches. `OpenPR` (`:102`) maps forge `github` and `""` to `gh`, and `none` to the branch itself (`:104-107`). `NextID` (`:115`) runs `next-id`, which fetches.
- `e.Decisions` is read from the base only (`internal/state/decisions.go:49-86`, the tree at `e.Adapter.Base`). Its status is the **first** `**status**:` line, matched case-insensitively (`state.DecisionStatus`, `decisions.go:24`, `:78-80`). The dashboard's own `decStatus` (`steer.go:113`) is case-sensitive and `ReplaceAll` replaces **every** such line (`steer.go:255`). These two differ: see For the build session.
- `DecisionsDir()` returns "" when the adapter's `decisions` is unset or names one file (`decisions.go:37-45`). In that case `e.Decisions` is empty and every overrule reads "no decision".
- The existing dashboard tests: `TestSteer`'s overrule subtest posts an empty sentence (400), then a real one. It checks the branch `docs/D-3-overrule-D-2`, merges it, checks the new file's lines and that D-2 is superseded, and then expects 409 on a second overrule (`internal/dashboard/steer_test.go:135-163`). `TestOverruleTitle` checks the 80-character title (`steer_test.go:166-180`). These tests must still pass unchanged after the move, which proves the move kept the dashboard's behaviour.
- A branch `docs/D-2-overrule-D-1` claims neither D-1 nor an item: `D-1` there follows `-`, not `/` (`state.claim`'s `(^|/)<ID>(-|$)`, gotchas). A decision's verdict is read only on the branch named exactly `docs/D-NNN-judge` (`Engine.judgeBranch`, `decisions.go:88-`).
- The command tests' fixtures set `user.name` in their clones (`cmd/factory/internal/factorytest/claim.go:27`, `:38`). `claimtest` holds the tools, `claim`, `new` and `next-id` (`docs/architecture/development-view.md:52`).
- The architecture names the overrule today only as the dashboard's: the process view's dashboard paragraph (`docs/architecture/process-view.md:183`), the physical view (`physical-view.md:66`), scenario T-033 (`scenarios/T-033.md:10`), and the development view's `internal/tools` steering helpers (`development-view.md:60`) and `internal/dashboard` row (`:62`). The development view's command table (`development-view.md:121-158`, e.g. `factory decisions` at `:140`) has no row for the new command yet.

## Stages

### Stage 1: `factory overrule` and one shared overrule (AC-1, AC-2, AC-3, AC-4)

The whole item is one stage. The shared function, the command and its help are small, and none of them can merge alone without leaving a criterion unproved or a door duplicated.

**Changes:**

- `internal/tools/overrule.go` (new):
  - `func Overrule(e *state.Engine, env []string, o OverruleReq) (branch, where string, err error)`, or an equivalent shape. `OverruleReq` holds the decision id, the sentence, the time, and the door: `Via` (`factory dashboard` / `factory overrule`) and `From` (the dashboard's "from the dashboard" / the command's "through `factory overrule`") for the title, Context and pull request body. `PR bool` opens the pull request; false pushes only.
  - The body moves here from `steer.go:217-258` with `publish`'s four calls (`steer.go:163-176`).
  - It returns sentinel-wrapped errors, `ErrNoSentence`, `ErrNoDecision`, `ErrSuperseded` and `ErrNoStatusLine` (via `fmt.Errorf("%w: …")`), so each door words and codes them itself.
  - `TitleOf` moves here, exported, from `steer.go:306`.
  - `git config user.name` runs with `env` (`cmd.Env = env` when non-nil), never a bare `exec.Command` in the CLI's path (the extension point's rule, development view).
- `internal/dashboard/steer.go`:
  - `overrule` becomes a call to `tools.Overrule` with `Via: "factory dashboard"` and the errors mapped to 400/404/409 with `errors.Is`.
  - Its title, Context, `Accepted by` line and pull request body stay byte for byte what they are today.
  - `request` uses `tools.TitleOf`. `publish` stays for park, priority and the try routes.
- `cmd/factory/internal/cli/cli.go`:
  - `"overrule"` goes into `Commands`. `Usages["overrule"]` reads `usage: factory overrule <D-n> "<the owner's call>"`.
  - `Usages["factory"]` gains `| overrule <D-n> "<the owner's call>"` in its list, plus a second line: `overrule records the owner's own call in place of a decision: a new accepted decision that supersedes it, pushed on a branch of its own`.
  - A `case "overrule"`, following the extension point "A CLI command":
    - Exactly two arguments, and the second must be non-blank after `TrimSpace`. Otherwise it fails with `overrule takes the owner's call as a sentence after the decision id` plus the usage, exit 1, before any fetch or push.
    - It fetches origin with `environ.Command(p.env, "git", "fetch", "--quiet", "--prune", "origin")`, as the dashboard's `Fetch` does, then builds a fresh engine with `r.Engine()`.
    - It calls `tools.Overrule` with `PR: !*offline`.
    - It prints the branch on `p.stdout`, then the pull request's URL on a second line when one was opened and differs from the branch. Exit 0.
    - Errors print as `factory: no decision D-9 on origin/main`, `factory: D-1 is already superseded`, and `factory: <path> has no **status** line`, exit 1.
- The decision file for decision A (below), `proposed`, with the next free id (`make next-id P=D`).
- Docs in the same commit (D-008):
  - The development view: a command-table row for `factory overrule`. The `internal/tools` row's steering helpers gain `Overrule`, `OverruleReq`, `TitleOf` and the errors (`overrule.go`). The `internal/dashboard` row says its overrule calls `tools.Overrule`.
  - The process view's dashboard paragraph (`process-view.md:183`) says the same route is `factory overrule` from the command line.
  - The physical view's dashboard line (`:66`) is unchanged, except that the overrule is no longer the dashboard's alone, if it says so.
  - A new scenario file `docs/architecture/scenarios/T-097.md` with its tests.
  - Every trap below goes into `docs/gotchas.md`.

**Tests:** new file `cmd/factory/claimtest/overrule_test.go`. It runs the binary in-process through the package's helpers on a temp clone with a bare `origin` whose `main` holds:

- `.claude/factory.yml` with `decisions: docs/decisions`, `forge: none`, and `judges:` unset, so the owner judge runs and D-1 is a row
- one item
- `docs/decisions/D-1.md` reading `**status**: proposed`

Each criterion goes through the real command, git and the origin, never a function called directly.

- `TestOverrule`, subtest `T-097 AC-1 …`:
  - Run `factory --repo <clone> --offline overrule D-1 "Use Postgres, not SQLite."`. Expect exit 0 and `docs/D-2-overrule-D-1` on stdout.
  - `git ls-remote origin` shows that branch.
  - `git rev-list --count origin/main..origin/docs/D-2-overrule-D-1` is 1, and its parent is `origin/main`'s tip.
  - `git diff --name-status` lists exactly A `docs/decisions/D-2.md` and M `docs/decisions/D-1.md`.
  - D-2 contains `**status**: accepted`, `**Accepted by**: t (owner), `, `via factory overrule`, `**Decision**: Use Postgres, not SQLite.` and `**Supersedes**: D-1.`.
  - `git diff -U0` of D-1 shows one removed line `**status**: proposed` and one added line `**status**: superseded`, nothing else.
- Subtest `T-097 AC-2 …`:
  - Before the merge, `status --all --offline` lists a row `D-1` (state `proposed`).
  - Merge the branch into the bare origin's `main` (a merge in a second clone, pushed), then fetch.
  - `status --all --offline` lists no line starting `D-1` and none starting `D-2`.
- Subtest `T-097 AC-3 …`, on fresh fixtures:
  - `overrule D-1` with no sentence (and `overrule D-1 "   "`): exit 1, stderr names the missing sentence.
  - `overrule D-9 "x"`: exit 1, stderr `no decision D-9`.
  - On a fixture whose `main` has D-1 reading `**status**: superseded`, `overrule D-1 "x"`: exit 1, stderr `already superseded`.
  - After each, `git ls-remote --heads origin` lists `main` only.
- Subtest `T-097 AC-4 …`:
  - `factory --help`: exit 0, stdout has a line containing `overrule` and `records the owner's own call in place of a decision`.
  - `factory overrule --help`: exit 0, stdout is `usage: factory overrule <D-n> "<the owner's call>"`.
- `internal/dashboard/steer_test.go`: unchanged, and it must still pass. Add one subtest there or in `internal/tools`: a decision whose body quotes a second `**status**:` line keeps that line after an overrule (the first-match fix below). Name it after T-097 without an AC.

**Leaves alone:** park, priority, pause, resume, the try routes and `publish`; the owner judge and its step; `state`'s decision rows; merging the branch.

## Decisions to record

**Decision A (one new file, `D-NNN` from `make next-id P=D`, status `proposed`):**

> # D-NNN — `factory overrule` records the owner's own call in place of a decision, through the one overrule the dashboard also calls
>
> **Date**: <build date>
>
> **status**: proposed
>
> **Context**: The 2026-12-06 study's F-4 (J-10): an owner who disagrees with a call made in their place has no command for it, only the dashboard's overrule (D-065 §4). T-097 adds `factory overrule <D-n> "<the owner's call>"`.
>
> **Decision**:
>
> 1. One overrule for both doors (agent's choice). The dashboard's overrule body moves into `tools.Overrule`, and the dashboard and the command both call it, so the two cannot drift. Each door names itself: `Accepted by` `<git user.name> (owner), <date>, via factory overrule` (or `via factory dashboard`, unchanged). This keeps the owner's acceptance apart from the owner judge's (D-055 §8) and one door apart from the other.
> 2. The branch is `docs/<new>-overrule-<D-n>`, the dashboard's (D-065 §2). It claims neither the old decision nor an item.
> 3. The overruled decision's **first** `**status**:` line, the one `state.DecisionStatus` reads, becomes `**status**: superseded`. Any later line, such as a quoted template, is left alone. This changes the dashboard too, which replaced every such line (agent's choice).
> 4. The command fetches origin before it reads the base, as the dashboard's writes do. It prints the branch, and on a second line the pull request's URL when the forge is `github`. Under `--offline` it pushes the branch and opens no pull request, since `--offline` means "don't ask GitHub" (agent's choice).
> 5. It refuses, before any push: a missing or blank sentence (usage error), a decision the base does not hold, one already `superseded`, and one with no `**status**` line. Each message names which. An `accepted` decision is overruled like a `proposed` one (T-097's scope).
> 6. `factory --help` names it on a line of its own ("records the owner's own call in place of a decision"). That is the only command `factory --help` describes beyond the usage list, because the owner walks looked there for it (agent's choice; a full command list is a later item if asked for).
>
> **Consequences**: an owner without the dashboard can overrule. The merged overrule is no row, so no owner-judge session runs for it (D-055 §8). Under `merge: self` no step merges the branch, since no item claims it; the owner merges it, as with every dashboard steering pull request (D-065's Consequences).
>
> **Supersedes**: nothing. It refines D-065 §4 for a second door.

## Verification

- `go test -count=1 ./internal/tools ./internal/dashboard`: the shared overrule and the dashboard's unchanged behaviour.
- `go test -count=1 -run 'TestOverrule' ./cmd/factory/claimtest`: AC-1 to AC-4.
- `go test -count=1 -run TestHelpFlags ./cmd/factory`: `overrule` is in `Commands` with a usage line, and `--help` pushes nothing.
- `make check`: lint, every test, `tools/process`'s architecture test that names the code, and the build.
- By hand, in a scratch clone of a temp bare repository with `decisions: docs/decisions` and `forge: none`:
  - Run `bin/factory overrule D-1 "Use Postgres, not SQLite."`, then `git show origin/docs/D-2-overrule-D-1 --stat` and `git diff origin/main origin/docs/D-2-overrule-D-1`.
  - Run `bin/factory --help | grep overrule`.
  - Never run it on this repository's own origin: it would push a real branch.

## For the build session

- **`decStatus` in the dashboard is not the regex the engine reads.** `steer.go:113` is case-sensitive and `ReplaceAll`s every `**status**:` line. `state.DecisionStatus` (`internal/state/decisions.go:24`) is `(?im)` and reads the first. A decision whose body quotes the template's status line would get both lines rewritten, and AC-1 says "differs only in its status line". Use `state.DecisionStatus`: refuse when it finds nothing, and replace only its first match's span. Write this into `gotchas.md`.
- **`TestHelpFlags` skips `version`, `file` and `inception` for "did the command's work" checks** (`help_test.go:96`). `overrule` will be checked too, which is right: `overrule --help` must push nothing. Do not add it to the skip list.
- **The global `--offline` is parsed before the command.** Read `*offline` in the case, don't add a command flag.
- **`TrimSpace` the sentence before the empty check** (the dashboard does, `steer.go:218`), so `overrule D-1 "  "` is AC-3's "no sentence", not a decision whose Decision is blank.
- **A test fixture with `judges:` unset and a decisions directory lists the proposed decision as a row** (gotchas: "A decision is a row only where `decisions` is a directory and `owner` runs"). AC-2's "before the merge it listed D-1" depends on that, so keep `judges:` unset or name `owner`.
- **`next-id` pads to the widest id** (BUG-031, D-176). A fixture with only `D-1` writes `D-2`, as AC-1 expects. Add no `D-10` to it.
- **`NextID` fetches and counts every branch.** A fixture that ran an overrule once and runs it again gets `D-3`. Use a fresh fixture per AC-3 case, or check `ls-remote` against the set before each run.
- **The dashboard's `TestSteer` checks only some lines of the new decision** (`steer_test.go:145`). After the move, diff the dashboard's whole output against today's by hand, or add the Context line to that test, so "byte for byte" holds for title, Context and body.
- **Write the decision file before `factory gate`** (gotchas: a decision added after the gate makes its record stale). Under `merge: self` the owner judge judges it on this branch (D-071 §3), before the tests judge.

## Read first

- `docs/architecture/development-view.md#package-map`
- `docs/architecture/development-view.md#commands-and-the-code-behind-them`
- `docs/architecture/development-view.md#extension-points`
- `docs/architecture/process-view.md#the-dashboard`
- `docs/architecture/scenarios/T-033.md`
- `docs/architecture/scenarios.md#adding-or-changing-a-scenario`
- `docs/gotchas.md#the-engine-reads-git-not-your-checkout`
