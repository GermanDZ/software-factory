# How we work

The delivery process for this repository, on one page. It is the process the factory runs for other repositories (steps in `steps/`), applied to itself (D-004).

**The repository is the process.** Work items, decisions and design docs are plain files. `make check` and the tests enforce what matters; the factory engine reads the rest and says what each item needs next.

## 1. Work items

One file per item: `docs/work-items/<ID>.md` or `docs/work-items/<ID>-<slug>.md` (T-141, D-208), started from [`_TEMPLATE.md`](work-items/_TEMPLATE.md). A plan goes in `docs/work-items/<ID>/plan.md`.

| Field | Required | Values |
|---|---|---|
| `id` | yes | same as the file name's id, the name up to the first `-` after the number (`T-003.md` and `T-003-export-orders.md` are both `T-003`; two files for one id read `unready`, naming both): `T-003`, `BUG-001`; a file with none is read under its name, but another id makes the file not parse, so it reads `unready` and never stands in for the item of that id (BUG-042) |
| `title` | yes | one line, what changes for whom |
| `status` | yes | `pending`, `in-progress`, `done`, or `parked`; another value, or none, makes the file not parse, so it reads `unready` (BUG-042) |
| `kind` | yes | `feature`, `bug`, `chore` |
| `priority` | yes | `critical`, `high`, `medium`, `low` |
| `milestone` | yes | `M1`, `M2`, … ([vision.md](vision.md#milestones)) |
| `depends_on` | no | ids of other items; the engine holds the item until the base holds them done |
| `acceptance` | features and bugs | a list of `"AC-n <criterion>"` strings; a chore may have none |
| `issue` | no | the number of the GitHub issue the item was filed from: the inbox files an issue once, and its pull request closes it (T-034) |
| `finding` | no | the study finding the item was filed from, `<date>/F-n` (`2026-12-01/F-3`): the filing sentence's `(finding <date>/F-n)` ending, written by the item step; another form makes the file not parse, so it reads `unready`; `log --outcomes` counts the finding taken (T-081) |
| `reads` | no | paths or `path#heading` sections every step of this item reads first, for an item with no plan to name them (not a step file's `reads`, which names parts of a brief) |
| the field `item_base.field` names | no | only where the adapter sets `item_base`: the item's group, whose branch becomes the item's base (its branch starts there, its pull request goes into it, its done is read there; T-140, D-207) |

`make roadmap` prints every item with its derived state and next step. `make next-id P=T` (or `BUG`, `D`), which runs `factory next-id`, gives the next free id, reading every branch's files and every worktree; `bin/factory new item|plan|decision <ID>` writes the file from its template; `new item` names it `<ID>.md`, or `<ID>-<slug>.md` (the slug from the title) when the adapter sets `item_file: "{id}-{slug}"` (T-141, D-208). `bin/factory claim <ID>` makes the branch from the base in the item's worktree, sets `status: in-progress`, commits and pushes: a pushed branch is the claim. Run again, it names the branch that claims the item and changes nothing.

## 2. Criteria are named by tests

Each `AC-n` of a `done` item is named in the declaration of the test that proves it, id and criterion together:

```go
t.Run("T-003 AC-1: the generated skill matches the step", func(t *testing.T) { … })
```

A comment does not count, and `AC-1` is not `AC-10`. One exception, bounded (D-085, T-037): a criterion only a person can accept by trying the work (feel, visuals, hardware) is written `AC-n [tried] <how to try it>` (D-086) and needs no test name; it ships open, reads `waiting for a try` in the evidence and the pull request, and stays in the person's queue until a recorded try accepts or rejects it. A mark on a criterion a test could reach from outside is a judge's finding. `tools/process/conformance_test.go` enforces this in `make check`; the engine reads the same names to decide that an item is `built`. The test has to reach the system: a real temp git repository, the real binary, a rendered step. Asserting a value the test itself supplied proves nothing. A scenario in [`docs/architecture/scenarios/`](architecture/scenarios/) quotes the tests that prove it the same way, by file, function and `t.Run` name, and `tools/process/scenarios_test.go` fails when one does not exist.

## 3. Branches, worktrees and commits

A branch is `<type>/<ID>-<slug>` with `type` one of `feat`, `fix`, `chore`, `docs`; the id is a whole segment so `T-1` never claims `T-15`'s branch. Work in your own worktree, `../software-factory-worktrees/<ID>`, which `bin/factory claim <ID>` makes (and `bin/factory done <ID>` commits `status: done` in, at ship); never switch, reset or stash in a checkout you did not create. Start each branch from the latest `origin/main`, or from the item's group branch when the adapter's `item_base` gives the item one (T-140, D-207). Commits are `type(scope): description` and name the item.

Run `make test-fast` as the loop while working: every package but `cmd/factory`'s six command-test packages, which run whole factory commands on fixture repositories and take about a minute each (D-105). Run `make check` before pushing: lint (`gofmt`, `go vet`, staticcheck, deadcode), every test, `internal/runner` and `internal/state` under `-race`, and the build, the same command `factory gate` runs. `make test`, `make test-fast` and `make test-times` run `go test` under `nice -n 10`, with `-p` and `-parallel` from `TEST_P` and `TEST_PARALLEL`, whose low defaults keep a gate from loading the machine past `go test`'s package timeout; a person at an idle machine may override them (`make check TEST_P=8 TEST_PARALLEL=8`, D-183); a factory session never does, since it cannot tell whether the machine is idle: the operator raises them by exporting them in the shell that runs `factory` (BUG-050, D-240). `make fuzz T=<duration>` fuzzes every `func Fuzz` target for that long, one after another; the gate runs only their seeds and kept inputs, in `make test` (D-226).

## 4. Steps

A session runs one step on one item: `sf-plan`, `sf-build`, `sf-ship`, as [the design](design.md#the-graph) orders them (with `sf-acceptance` between plan and build for a feature when the adapter sets `acceptance_author`, writing its acceptance tests before the build sees anything, T-127), with judges between them where the route needs a judgment (`sf-judge-questions` on a plan's open owner questions, `sf-judge-tests` on a built branch before ship; a refuted build goes back to `sf-build` with the findings). Bugs and chores skip the plan. The brief for the next step is `bin/factory brief <ID>`; `bin/factory step <ID>` runs it headless. When you finish a step, `bin/factory state <ID>` must read the step's target state; that is the only judgment the engine makes.

Each brief names what its session reads first, as whole files or `path#heading` sections it copies in: the adapter's `read_first` for the step, the item's `reads`, and, after the plan, the plan's `## Read first` (D-027). The plan session reads [the architecture](architecture/README.md), the [scenarios](architecture/scenarios.md) and the view the change lives in, and names under `## Read first` the sections the build, the judges and ship need, a scenario as its whole file (`docs/architecture/scenarios/17.md`), since scenarios are no longer sections of `scenarios.md` (D-052); every later session reads what its brief names, and opens a document beyond it only when the work calls for it. The documents stay the reference a person reads. A plan names the invariants it keeps and the extension point it uses, both from the view's "For the next milestones". A change the views don't cover, or one that breaks an invariant, is a decision (§6) before it is code.

## 5. Ship and merge

An item whose adapter's `item_base` gives it a group ships into its group's branch: `factory claim` branches it from there (making the branch from `create_from` when the remote lacks it), `factory gate` merges it, and `factory pr` opens the pull request into it (T-140, D-207). The group's own pull request into the default branch is a person's to open and merge. GitHub closes an issue from `Closes #N` only when a pull request merges into the default branch, so a group item's issue stays open until its group merges.

The ship step runs the factory's tools for the mechanics and keeps the judgment for the session (D-021). `factory gate <ID>` merges the base and runs `make check` in the item's worktree, committing the result to `<ID>/gate.md`. The build has already run `/code-review` on the branch before the tests judge (D-039). The session reads the tests verdict and runs `/code-review` only on the branch's own commits outside the items directory since the verdict's sha, none when there are none; with no tests judge it runs the acceptance reviewer and `/code-review` on the branch. Each `/code-review`, the build's and the ship's, and the tests judge are handed the review rules their diff triggers: the entries of the adapter's `review:` file, read from the base, whose `paths:` globs match a path the reviewed commits change, under `## Review rules for this diff` in the brief; the judge writes one table row per rule in its verdict (T-045, D-118). It fixes what they found (running the gate again; with a judge, a fix outside the items directory sends the branch back to it) and adds what it left, with the reason, under `## Not checked` in `<ID>/ship-notes.md`, beside the build's lines; a finding left there sends nothing back, and the tests judge does not raise it again unless a commit since changed the file it names. Every finding carries a severity, `Important`, `Nit` or `Pre-existing`; only an `Important` one fails the tests verdict, and each review round reads the earlier rounds' findings and the fix commits since (D-079). `factory evidence <ID>` prints the evidence table (one row per `AC-n`, the test by file:line, its result at the head); `factory pr <ID>` pushes and opens or updates the pull request with that table, the gate record, the smoke result (`commands.smoke`, which `factory gate` runs after the gate: the running application, D-033) and Not checked, as a draft while anything is red, a failing smoke included, then posts the `factory/gate` commit status on the sha it pushed, from `factory gate`'s record: `success` or `failure` for a current record, `pending` with the reason when there is none or it is stale. That status, `factory/gate`, posted by `factory pr` from `factory gate`'s record, is the check a pull request carries (D-022); GitHub Actions does not run on pull requests. Under `merge: self` (this repository since T-035, D-054 §6, D-071) the ship step runs `factory done <ID>` before `factory pr <ID>` and merges the pull request with `gh pr merge --merge` only once the item's file on the branch reads `status: done` (BUG-019, D-100), it is not a draft, its head's `factory/gate` is `success` and the gate ran on the base's current tip, and the owner judge has judged every decision the branch adds; a shipped pull request it could not merge reads next `sf-ship` again, and `factory run` merges one at a time (a ship that leaves its pull request open is skipped for the rest of the run). An adapter that names a `merge_rubric` (T-087, D-155) has a merge judge (`sf-judge-merge`) read each shipped pull request against that file, read from the base, once its gate record is a current pass: its `merge` verdict lets the ship tick the verdict's risk box in the body and merge whatever box the body ticked, without running the gate again at the same base tip; its `hold` leaves the pull request open for the owner, next none. Under `merge: owner` the owner reads the status, and can check the record from the branch (`gate.log`'s sha256, the tree, the signed commit), before merging (D-004). The status informs the merge; nothing requires it. A draft is not ready: say so.

## 6. Decisions

A decision is `docs/decisions/D-NNN.md`: `# D-NNN — the call in one line`, then Date, status (`proposed` or `accepted`), Accepted by, Context, Decision, Consequences, Supersedes. Decisions are append-only: a later one supersedes an earlier one; none is edited after acceptance except to mark it superseded. A call the brief or the owner did not make is marked "(agent's choice)" and is the owner's to overrule in review. Where the adapter runs the owner judge, a proposed decision on the base is a row of its own (`factory status`, next `sf-judge-owner`): the judge accepts it, or supersedes it with a new accepted decision, on a branch `docs/D-NNN-judge`, and its verdict is `docs/decisions/judgments/D-NNN.md`; the owner can still supersede either (D-054, D-055). Draft the decision in the plan; write the file in the build.

## 7. The step library and the skills

`steps/*.md` is the only source for what a session is told. `skills/*/SKILL.md` is generated: run `go test ./steps -update` after editing a step, never edit a skill by hand. `go test ./steps` fails when they drift or when a step names a state the engine does not have (D-002).

## 8. What a session leaves behind

Everything a session learns goes into files before it ends: a trap into [`gotchas.md`](gotchas.md), a call into a decision, a stale sentence in a doc fixed in the same commit as the code that made it stale. The one exception is before the build. Before the build, a session writes what it learned into the item's plan, under `## For the build session`, and the build session moves it to [`gotchas.md`](gotchas.md) and the docs: a plan branch commits only under the items directory, because `state.hasWork` counts any change the branch leaves outside the items directory as build work, a decision it adds aside, and the item would read `building` before anything is built (D-028). A change that adds or moves a package, a state, a step, an adapter or work-item field, a runtime flow or a deployment piece updates the matching [architecture view](architecture/README.md) and its scenario in the same commit. A new scenario is its own file, `docs/architecture/scenarios/<ID>.md`, named by the item's id, never by the next number, so two items in flight add theirs without a conflict ([how](architecture/scenarios.md#adding-or-changing-a-scenario), D-052). Where a doc disagrees with the code, the code and the decision log win; fix the doc.

## 9. What enforces what

| Rule | Enforced by |
|---|---|
| Items parse; id equals file name; done items' criteria are named by tests, unless marked `[tried]` | `tools/process/conformance_test.go` (`make check`) |
| The architecture views name every package, state, step and field, quote real tests, and link to real files; scenarios are named by an item's id or a frozen number, and references to them resolve | `tools/process/architecture_test.go`, `tools/process/scenarios_test.go` (`make check`) |
| Skills match steps; steps match the graph | `steps/steps_test.go` |
| This repository's review rules (`docs/review.md`) parse, every glob matches a tracked file and every `from:` id exists; whether a rule holds is the judge's and the review's, never the engine's (D-118) | `tools/process/review_test.go` (`make check`) |
| Format, vet, tests, build | `make check`, run by `factory gate` in the item's worktree; `factory/gate`, posted by `factory pr` from that record, is the check a pull request carries (`.github/workflows/check.yml` runs only on `workflow_dispatch`, D-022) |
| The gate record's log and signature | `gate.md`'s `log_sha256`, `tree` and `signed`, checked by whoever reads the branch |
| State and next step | `bin/factory status`, read from git |
| Merge | the ship step under `merge: self` (this repository), `sf-merge` for a judged decision's pull request; the owner under `merge: owner` |

## Seeds

A seed is a repository `make stage` builds for a study's walk (T-082, D-147): the built `factory` binary in `$FACTORY_STAGE`, beside a bare origin (`origin.git`) and its clone (`repo`), with no source, test, step or `docs/` of this repository. A journey names its seed in its optional `seed`; unset or empty, `FACTORY_SEED` means `roadmap`, and a name not listed here is refused, naming the ones that are. Name only a seed listed here; a journey that needs another adds it in the item that adds the journey's capability, here and in `tools/stage/stage.sh` together (`tools/stage/stage_test.go` keeps them equal).

- `roadmap`: a small product (a greeter) on the factory with `forge: none` and every judge: items reading ready and done on `main`, and planned, building, built and needs-owner each on its own pushed branch, and one proposed decision.
