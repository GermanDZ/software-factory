# T-127 plan: A feature's acceptance tests are written before the build by a session that never sees it, on paths whose change by the build is reported

## Owner questions

None.

## Answers taken

- **Off unless the adapter turns it on** (the item's Notes, agent's choice, judged with the spec): the new field `acceptance_author` defaults to false, and with it unset `Engine.Of` and `Engine.next` route as today. Drafted below as decision A.
- **Features only** (the item's Scope): the route applies when `kind: feature`, not to bugs, chores or any kind in `skip_plan_kinds`.
- **The engine gates nothing** (D-001, D-005, D-117): a build that changes an acceptance test is reported, as a changed check is, never refused; the tests judge's rubric makes an unexplained change a finding.
- **Work is the tree against the merge-base outside `items_dir`** (D-028, D-109): the acceptance session's test files are kept out of work by the same rule, in `hasWork` only (decision B), so the item reads `planned` after the acceptance commit (AC-4) and invariant 3 of the logical view ("built means named") still holds as written: built needs work, and the acceptance tests alone are none.
- **How the record is kept, the route's name and where the report goes** are design calls the spec judge left to the plan (its point 4); each is drafted below as the agent's choice (decisions B and C).
- **Turning it on for this repository**, to try it on ten features (the item's Notes), is the last stage's adapter edit, reported under `## Checks changed` since `.claude/factory.yml` is a check, and named by decision A. It costs one opus session per feature; the owner removed this repository's budget on 2026-12-07 (`.claude/factory.yml`'s comment), so it is not a spending call for the owner. The owner judge reads decision A like any other.

## Facts

- `built` is "work, and every criterion named": `case work && len(s.Missing) == 0 && …` then `e.tested` (`internal/state/state.go:1358`); `planned` is `case plan:` after it (`internal/state/state.go:1362`), and with no branch `case e.exists(e.Adapter.Base, planPath)` (`internal/state/state.go:1304`). The item's Notes point at `state.go:44`, the `Built` constant's comment; the rule itself is at 1358.
- `work := e.hasWork(ref)` (`internal/state/state.go:1320`); `hasWork` diffs `<base>...<ref>` with `Adapter.WorkPathspec()` and skips files added under the decisions directory (`internal/state/state.go:2316-2337`). `hasWork` is also called by `preferWork` with no item id (`internal/state/state.go:731`).
- `WorkPathspec` (`internal/adapter/adapter.go:507`) is shared with the tests verdict's currency (`OwnWorkUnchangedSince`) and `pr`'s unjudged commits (gotchas, "A tests verdict stays current…"): widening it would let a build that edits only an acceptance test keep a stale tests `pass` current. The exclusion must live in `hasWork` alone.
- An open pull request with no work reads `filing` (`internal/state/state.go:1344`); with the acceptance paths out of work, a pull request opened on an acceptance-only branch reads `filing`, as one on a plan-only branch does.
- `missing` greps `<ID> AC-n` in `test_globs` on the branch (`internal/state/state.go:2350`): after the acceptance commit every criterion is named, so `State.Missing` is empty while the item is `planned`.
- `nextStep[Planned]` is `sf-build` (`internal/state/state.go:58`); skills only `Engine.next`/`Of` route are listed in `routed` (`internal/state/state.go:83`), and `TestStepsMatchTheGraph` (`steps/steps_test.go:171`) needs a step file for each skill `state.Skills()` names, so the step file lands in the stage that adds the route.
- `Engine.next` already special-cases kinds and adapter fields (`internal/state/state.go:2188-2203`) but receives no ref; the acceptance route needs the branch (has the record been written?), so it is set as `routedNext` in `of` beside `e.spec`'s, as the spec judge's route is.
- The runner counts a step done when the state is in its `to` and `now.Next != st.Skill` (`internal/runner/runner.go:417`, `:556`): a step `from: [planned]`, `to: [planned]` whose next becomes `sf-build` reads as moved.
- A step's frontmatter: `from`, `to`, `back`, `before`, `after`, `reads`, `model`, `effort`, `judgment` 3–8 bullets (`steps/steps.go:28-66`, `parse` at `:113-137`). The plan step runs `before: [claim]`, `after: [push]` (`steps/plan.md:10-11`); a runner session holds no push credentials.
- The brief adds a part per `reads` key through `wants` and `mark` (`internal/brief/brief.go:742`, `:315-326`); the changed checks are computed at `internal/brief/brief.go:107` and written at `:229-237` for steps whose `reads` hold `checks` (judge-tests, `steps/judge-tests.md:12`). `readList` appends the plan's `## Read first` for every step but `plan` (`internal/brief/brief.go:420-433`).
- The tests judge's rule on changed checks is a template branch `{{if .Checks}}` (`steps/judge-tests.md:111-117`) fed by `Ctx.Checks` (`steps/steps.go:181-184`, set at `internal/brief/brief.go:127`; true in skills, `steps/steps.go:256`).
- The build step builds "each stage whose criteria no test names yet" (`steps/build.md`, body's second paragraph): with acceptance tests naming every criterion it would find nothing left. Its text must change when acceptance tests exist.
- The changed-checks report: `Engine.ChecksChanged` (`internal/state/checks.go:36`), `tools.ChecksLines`, `checksSection`, `checksNamed` (`internal/tools/checks.go:27`, `:48`, `:70`), called by evidence (`internal/tools/evidence.go:86`, `:104`) and pr (`internal/tools/pr.go:72`). T-044's tests reach it as commands: `cmd/factory/mergetest/checks_test.go:34` (evidence), `cmd/factory/prtest/checks_test.go:63` (pr), `:125` (the tests judge's brief).
- Adapter fields default in `defaults()` (`internal/adapter/adapter.go:960-975`); the logical view's extension point "An adapter field" names `adapter.Adapter`, `defaults()`, the view's table, `examples/*.yml`, the inception step (`docs/architecture/logical-view.md`, "Extension points in the model").
- `.claude/factory.yml`'s `checks:` holds `steps/judge-*.md`, not other steps; `.claude/factory.yml` itself is a check.

## Stages

The record every stage reads: `<items_dir>/<ID>/acceptance.md`, written by the acceptance session, frontmatter `tests:` a list of repository-relative paths (files or directories, test files and their fixtures), body free prose. It lives in `items_dir`, so it is not work. The engine reads its paths **at the oldest commit on the branch that added it** (`git log --format=%H --diff-filter=A <ref> --not <base> -- <path>`, last line): that commit is the acceptance commit, and a later edit of the record (by the build) cannot shrink the list. A record with no such commit (on the base only, or one that does not parse) counts as none, with a note, never an error.

### Stage 1: the route (AC-1, AC-4)

- `internal/adapter/adapter.go`: `AcceptanceAuthor bool \`yaml:"acceptance_author"\``, default false (no `defaults()` change needed beyond the doc comment); `internal/adapter` test that it parses and defaults off.
- `internal/state`: `Engine.Acceptance(ref, id) (paths []string, commit string, ok bool)` reading the record as above (new file `internal/state/acceptance.go`); `hasWork(ref, id)` takes the id and excludes the record's paths (`:(exclude,literal)<path>`) from its diff, `preferWork` passing `""` (no exclusion; see For the build session). In `of`: where the state comes out `Planned` (both the branch's `case plan:` and the base's plan case at `:1304`), with `AcceptanceAuthor`, `kind: feature` and no record on the branch, `routedNext = "sf-acceptance"`; `"sf-acceptance"` added to `routed`. A note says `acceptance tests not written yet` or `acceptance tests written at <short>`.
- `steps/acceptance.md` (and `make skills` → `skills/sf-acceptance/SKILL.md`): `from: [planned]`, `to: [planned]`, `before: [claim]`, `after: [push]`, `reads: [item, plan, decisions, read_first]`, `model: opus`, `effort: medium`. The body: write one test per AC-n naming `<ID> AC-n`, from the item and the plan, reaching the system from outside (the commands, fixtures) so they compile on today's code and fail by assertion; write `acceptance.md` listing every path written; never write code outside the tests; commit `test(<ID>): acceptance tests`; run the tests to see each one fail.
- Tests (`T-127 AC-1`, `T-127 AC-4`): a command test in `cmd/factory/statustest` (new `acceptance_test.go`) on a fixture repository: a feature with a plan on its branch and `acceptance_author: true` reads `planned`, next `sf-acceptance` (`factory state`, and `factory next`/`status --json`); after a commit adding a test file naming every criterion and the record, `factory state` reads `planned`, next `sf-build`, not `built`, not `sf-judge-tests` (AC-4); then a code commit reads `built`; the same fixture without the field reads `planned`, next `sf-build`, and a bug with the field on reads as today (AC-1's "unset as today"). A state-level test in `internal/state` covers the record read (paths at the adding commit, a record edited after, a broken one, one on the base only).
- Docs in the same commit: logical view (States table `planned` row, Extension points untouched, the adapter table), design.md's graph table `planned` row, process view's "One step" if it lists steps, process.md §4's step list, a scenario `docs/architecture/scenarios/T-127.md` and its line in `scenarios.md`, `examples/*.yml` comment for the field, the inception step's adapter field list if it lists every field, `docs/gotchas.md` (from below).
- Leaves alone: briefs, the report, this repository's adapter.

### Stage 2: the briefs (AC-2)

- `internal/brief/brief.go`: a part `acceptance` (`reads` key `acceptance`, closed with `mark("acceptance")`) that, when the record exists on the branch, writes `## Acceptance tests` naming each path and the commit, and saying they were written before the build by another session and are not the build's to change; a change is reported in evidence, the pull request and the tests judge's brief. `Ctx.Acceptance bool` in `steps/steps.go` (true in skills), so `steps/build.md` says, under it, that the stages are built until the acceptance tests pass, not until every criterion is named, and that a test it believes wrong is a build stop or a decision, not an edit. `steps/build.md` adds `acceptance` to `reads`.
- The acceptance brief holds the item and the plan (its `reads`), and nothing from the build: the step starts only from `planned`, where the branch has no work.
- Tests (`T-127 AC-2`) in `cmd/factory/statustest/acceptance_test.go` (or `prtest`, wherever `factory brief` fixtures live; `statustest/brief_test.go` exists): `factory brief <ID> --step sf-acceptance` on the planned fixture holds the item's and the plan's text and, on a fixture whose branch also holds a code commit with a unique token, neither that path nor the token; `factory brief <ID>` after the acceptance commit (next `sf-build`) names each acceptance path under `## Acceptance tests` with the "not the build's to change" sentence; with no record, the build brief has no such section.
- Leaves alone: the report.

### Stage 3: the report, and this repository turns it on (AC-3)

- `internal/state/acceptance.go`: `Engine.AcceptanceChanged(ref, id) ([]CheckChange, error)`: `git diff --no-renames --numstat -z <acceptance commit> <ref> -- <paths>` (a deleted test counts), each `Entry` `acceptance`; nil with no record.
- `internal/tools/checks.go`: `AcceptanceHeading = "## Acceptance tests changed"` and a section built with `ChecksLines`, decisions named as for checks in pr (`checksNamed`'s match on the path), fixed text naming no sha or date (D-024 §2); evidence and pr print it after `## Checks changed` (`internal/tools/evidence.go:86`, `:104`; `internal/tools/pr.go:72`). It never changes evidence's exit code or pr's draft flag.
- `internal/brief/brief.go`: in the `checks` part, the same section for the tests judge; `Ctx.AcceptanceChanged` and a rule in `steps/judge-tests.md` beside the checks one: a change to an acceptance test no decision on the branch names is an `Important` finding naming the path.
- `.claude/factory.yml`: `acceptance_author: true`, and `steps/acceptance.md` added to `checks:`; decision A names both paths.
- Tests (`T-127 AC-3`): `cmd/factory/mergetest` (evidence) and `cmd/factory/prtest` (pr, the tests judge's brief), on the fixture of stage 1 plus a build commit that edits one acceptance test: each output names that path under `## Acceptance tests changed` with its counts; a build that leaves them alone prints no such section; `steps/checks_test.go` gets the rule's case.
- Docs: logical view (the report beside D-117's), process view if it describes evidence/pr sections, the scenario.

## Decisions to record

**A. D-NNN — A feature's acceptance tests may be written before the build by their own session, routed when the adapter sets `acceptance_author: true`; off by default, on for this repository for ten features (agent's choice)**

Context: T-127; the build writes the tests that prove it, and a judge of the same model reads them (the item's Why); `docs/vision.md:72`. Decision: (1) `acceptance_author` (bool, default false). (2) With it set, a `planned` item of `kind: feature` whose branch holds no acceptance record has next `sf-acceptance`; after the record's commit, next `sf-build`. Bugs, chores and every other kind route as before. (3) The step `sf-acceptance` reads the item, the plan, the decisions and the read list, never a build (it starts only from `planned`), and writes tests naming each criterion and `<items_dir>/<ID>/acceptance.md`. (4) This repository turns it on, with `steps/acceptance.md` among its `checks:`, and runs ten features under it before any default changes; the retro reads them. Consequences: one more opus session per feature; the build's brief carries the tests as not its to change; a feature's acceptance-only branch is not red-gated by anything, but its tests fail until the build. Supersedes: none.

**B. D-NNN — The acceptance record is `<items_dir>/<ID>/acceptance.md`, read at the commit that added it on the branch, and its paths are not work (agent's choice)**

Context: built means work and every criterion named (D-028, invariant 3); written first, the tests would make a branch with no code `built` (AC-4). Decision: (1) The record lists paths in `tests:`; the engine reads them at the oldest commit on the branch (not on the base) that added the file, so the build cannot drop a path by editing it. (2) `hasWork` excludes those paths, so an acceptance-only branch reads `planned` (or `filing` with an open pull request, or `blocked` on a dependency, as a plan-only one does). (3) Only `hasWork` excludes them: `WorkPathspec`, the tests verdict's currency, the gate record and pr's unjudged commits still count a change to an acceptance test. (4) A record that does not parse, or has no adding commit on the branch, is none, with a note. Consequences: a build commit that touches only acceptance tests is no work; any other commit is, and with every criterion named the item reads `built` at the build's first commit, as a stage of several does today. Supersedes: none; extends D-028 and D-109.

**C. D-NNN — A build's change to an acceptance test is reported under `## Acceptance tests changed` in evidence, the pull request and the tests judge's brief, against the acceptance commit; nothing is gated (agent's choice)**

Context: AC-3; D-117 reports changed checks against the merge-base, but the acceptance commit is itself on the branch. Decision: the diff runs from the acceptance commit to the head on the record's paths, its own section in the three places D-117 names, rendered by `ChecksLines`; in the pull request each line names the decisions the branch adds that name the path, or `no decision`; the tests judge's rule makes an unexplained change an `Important` finding. A base merge that touched an acceptance path shows in the diff too (agent's choice: rare, since the paths are the branch's new files). Consequences: evidence's exit code and pr's draft flag do not change. Supersedes: none.

## Verification

- `make test-fast` after each stage; `make check TEST_P=8 TEST_PARALLEL=8` before the stage is pushed.
- `go test -count=1 -run 'Acceptance' ./cmd/factory/statustest ./cmd/factory/prtest ./cmd/factory/mergetest ./internal/state ./internal/brief` shows each `T-127 AC-n` test.
- `go test ./steps -update` then `make skills`; `git status` clean after (`TestSkillsInSync`).
- Manual: `make build`; in a `make stage` clone with `acceptance_author: true`, a planned feature reads `planned → sf-acceptance` in `bin/factory status`; `bin/factory brief <ID>` prints the acceptance step; after a hand commit of a test and the record, `bin/factory state <ID>` reads `planned`, next `sf-build`; `bin/factory brief <ID>` holds `## Acceptance tests`; after a build commit editing the test, `bin/factory evidence <ID>` prints `## Acceptance tests changed`.
- `factory evidence`'s `On base` column shows each acceptance test failing on the base (the item's Notes), checked on the stage-3 fixture.

## For the build session

- **Do not put the acceptance paths in `WorkPathspec`.** It is shared with `OwnWorkUnchangedSince` and `pr`'s unjudged commits; there the paths would let a build edit an acceptance test without staling the tests `pass`. Exclude them in `hasWork` only (decision B §3). Write this into `docs/gotchas.md` under "The engine reads git, not your checkout".
- **`preferWork` (`internal/state/state.go:731`) calls `hasWork` with no item id**: pass the id it is choosing for if it is at hand, else `""`; two branches for one item, one acceptance-only, then pick as today. Note the limit in the logical view's Known limits.
- **The build step's "stages whose criteria no test names yet" reads nothing left once acceptance tests exist**: stage 2 must change `steps/build.md` under `{{if .Acceptance}}`. Until stage 2 merges, a repository with the field on would brief a build that sees no stage to build; stages 1 and 2 can merge apart only because no adapter sets the field before stage 3.
- **Go acceptance tests that reference symbols the build will add do not compile**, failing every test of their package and the gate. The step tells the session to reach the system from outside (the binary, fixtures, existing exported API) so the tests compile and fail by assertion. Write this into the step's body, and a gotcha under "Writing tests".
- **`git log --diff-filter=A <ref> --not <base> -- <path>`** finds the adding commit; a merge of the base is not an adding commit for a branch-only file, but read first-parent anyway (`--first-parent`) as `Engine.rounds` does.
- The record is under `items_dir`, so it is not work and a spec verdict is unaffected (the spec judge pins the item file's blob, not the directory).
- `state.Skills()` sorts; `TestStepsMatchTheGraph` will fail on stage 1 until `steps/acceptance.md` exists. Edit `steps/acceptance.md`, never `skills/sf-acceptance/SKILL.md`; run `go test ./steps -update` and `make skills`.
- The item's Notes cite `internal/state/state.go:44` for the `built` rule; that is the constant's comment, the rule is at `:1358`.
- The logical view's States table says "Seventeen are an item's"; no new state is added (the route is a next step), so the count stays.

## Read first

- `docs/architecture/logical-view.md#states-and-the-graph`
- `docs/architecture/logical-view.md#steps-skills-and-briefs`
- `docs/architecture/logical-view.md#the-adapter`
- `docs/architecture/logical-view.md#for-the-next-milestones`
- `docs/architecture/process-view.md#one-step`
- `docs/architecture/scenarios.md#adding-or-changing-a-scenario`
- `docs/design.md#the-graph`
- `docs/decisions/D-117.md`
- `docs/decisions/D-028.md`
- `docs/gotchas.md#steps-and-skills`
- `docs/gotchas.md#writing-tests`
