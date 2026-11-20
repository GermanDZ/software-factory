# T-045 plan: Review rules live in one file read from the base, each with a path trigger, the check and the items or pull requests it came from; the tests judge and the code review are given only the rules the diff triggers

## Owner questions

None.

## Answers taken

- Rules are matched by path glob, by the engine, at brief time: a tool, not a judgment (D-007); the session still decides whether a rule holds (D-001). The item's Notes draft it; it is written as the decision below.
- The rules file is read from the base, never from the branch or the checkout, for D-010's reason: a change must not edit the rules that review it. `--config` still picks the adapter (D-010 §3), so it may name the file; the file itself is read at `Adapter.Base` either way.
- The build reviews the whole branch (`<base>...HEAD`) and the ship only the commits since a current tests verdict's `sha`, outside `items_dir` (D-039 §1, §2). The ship's rules are matched against the paths those commits change; with no current tests verdict, against the whole branch.
- The retro criterion is tested on the prompt `runner.Retro` sends and on `skills/sf-retro/SKILL.md`, since retro is a project step with no item (D-050 §1, the item's Notes).
- Nothing grades or routes on a rule (D-001): the section is text in a brief; no state, exit code or draft flag reads it. No second reviewer is added (D-019 §5).
- No owner question: the change adds an optional adapter field and brief text, reads only the base, touches no secret and changes no scope the item did not name. Every other call below is the agent's choice, under D-005 ("decide, record, go on").

## Facts

- The item's claim holds: the tests judge's rubric is the same for every diff. `steps/judge-tests.md:13` reads `[item, plan, decisions, read_first, earlier, checks, tried]`; nothing reads a repository's own review list.
- The closest precedent is T-044's `checks` part. `internal/brief/brief.go:91-101` computes `e.ChecksChanged(ref)` before the body, only when `wants(st, "checks") && ref != a.Base`, and sets `ctx.Checks` so the step says its rule only when there is something to apply; `internal/brief/brief.go:187-196` writes the section between `earlier` and `step` and closes it with `mark("checks")`. The new part follows the same shape.
- `wants` is `slices.Contains(st.Reads, part)` (`internal/brief/brief.go:628`); there is no list of allowed `reads` keys to extend (`steps/steps.go:57`), only the logical view's table (`docs/architecture/logical-view.md:150`).
- `steps.Ctx` carries `Checks bool` (`steps/steps.go:174-177`) and `SkillCtx` sets it true so a skill always holds the sentence (`steps/steps.go:224`). `brief.Ctx` builds the per-item context from the adapter (`internal/brief/brief.go:576-606`) and `brief.Project` renders retro with it (`internal/brief/brief.go:520-537`).
- `Engine.ChecksChanged` diffs `e.Adapter.Base + "..." + ref` (three dots: the branch's own changes) with `git` run in `e.Root` (`internal/state/checks.go:36-45`). The new changed-paths read uses the same range with `--name-only -z --no-renames`.
- `Engine.Show(ref, path)` reads a blob at a ref through gitcat (`internal/state/state.go:684`); `a.Base` is the full ref (`refs/remotes/origin/main`, D-010 §5), so `e.Show(a.Base, a.Review)` is the base's copy whatever the branch holds.
- A current tests verdict is in `State.Verdicts` with `Judge == "tests"` and its `SHA` (`internal/state/state.go:897-918`; appended only where `tested` finds it current, `docs/architecture/logical-view.md:102`). That is what the ship's range starts from; `steps/ship.md:49-59` gives the ship the command, `git log --first-parent --no-merges --oneline <sha>..HEAD -- . ':(exclude)<items_dir>'`.
- The build runs `/code-review` on `{{.Base}}...HEAD` at `steps/build.md:97-104`; the ship runs it at `steps/ship.md:53-59` (verified) and `steps/ship.md:66-69` (no judge). Both are where "give these rules to `/code-review`" goes.
- The tests judge's diff checks are at `steps/judge-tests.md:83-95`, with the `{{if .Checks}}` block at `steps/judge-tests.md:88-94`, mirrored by `steps/checks_test.go:12-50`, which strips the block and compares renders: the pattern AC-7's step test copies.
- Every `- ` line of a verdict's body is a finding (`Verdict.Findings`, `internal/state/state.go:990`; `docs/gotchas.md#the-engine-reads-git-not-your-checkout`), so AC-7's per-rule rows must be a table, never bullets.
- `factory brief` prints `b.Text` and, with `--json`, a map of fields (`cmd/factory/internal/cli/cli.go:401-432`); it has no stderr output today. The note of AC-4 is new output there.
- `adapter.Parse` validates `bookkeeping` and `checks` after `defaults()` (`internal/adapter/adapter.go:330-346`); `Checks` is at `internal/adapter/adapter.go:87-93`. `adapter.ChecksEntry` matches with `path.Match` per directory prefix (`internal/adapter/adapter.go:110-126`), which has no `**`: the item's Notes rule it out for review rules.
- `runner.Retro` renders `brief.Project(e, "retro", "")` and appends the date line and the two reports (`internal/runner/retro.go:64-70`); `internal/runner/retro_test.go:14-20` has a fake `claude` that keeps the prompt as `retro-prompt.md`, read at `internal/runner/retro_test.go:141` and `:189`.
- `steps/retro.md:45-49` is the "File what needs work" step the new paragraph joins.
- The views to change: adapter table (`docs/architecture/logical-view.md:164-190`, `checks` row at `:187`), the `reads` row (`:150`) and the brief paragraph (`:158`); the package map's `internal/brief` and `internal/state` rows (`docs/architecture/development-view.md:42-68`) and its test layers (`:150-178`). `tools/process/architecture_test.go:96-131` fails until the logical view names the new adapter field `review`.
- Extension points used: "A part of the brief: a new `reads` key and a block in `brief.Build` guarded by `wants`, closed with `mark(name)`" and "An adapter field: `adapter.Adapter`, `defaults()`, the table above, `examples/*.yml`, the inception step" (`docs/architecture/logical-view.md:240-241`; `docs/architecture/development-view.md:221-222`).
- Invariants kept: the engine routes on nothing new and stores nothing (`docs/architecture/logical-view.md:227-231`); the brief is read from git, not the checkout (`internal/brief/brief.go:6-7`); read-only commands stay free of side effects (`docs/architecture/development-view.md:200-211`); steps are the only source of skills (`TestSkillsInSync`).
- `checks:` names `steps/judge-*.md`, `.claude/factory.yml` and `tools/process/` (`.claude/factory.yml`), all three of which this item changes: each needs a decision the branch adds that names it, or the tests judge's `Important` finding (D-117, T-044).
- The `cmd/factory/*test` packages name helpers per file (`docs/architecture/development-view.md:230`); `review*` is taken by `review_test.go` (review threads) and `factorytest.Review*`, so this item's tests use `rules*`.

## Stages

### Stage 1: the `review:` field, the rules, and the tests judge's section (AC-1, AC-2, AC-4, AC-6)

Adds or changes:

- `internal/adapter/adapter.go`: `Review string \`yaml:"review"\``, no default; `Parse` refuses an absolute path or one holding `..`, naming the field (as `checks` does); `internal/adapter/review_test.go`.
- `internal/brief/review.go` (new): `Rule{ID, Check, Paths, From, Text}`, `ParseRules(text) (rules []Rule, skipped []string)` and `MatchGlob(pattern, path) bool`. An entry is a `### R-<n> <check>` heading up to the next heading of level 3 or above; its first line starting `paths:` gives globs separated by commas or spaces, its first line starting `from:` gives ids. An entry whose `paths:` or `from:` line is missing or empty, or whose glob is bad, is skipped and named. `MatchGlob`: segments split on `/`; a `**` segment matches zero or more segments; other segments by `path.Match` (`*` and `?` inside one segment, classes as Go has them). `internal/brief/review_test.go` for the parser and the matcher (`**` at the start, middle and end, `*` not crossing `/`, `?`).
- `internal/state/review.go` (new): `Engine.ChangedPaths(ref)` (`git diff --name-only -z --no-renames <base>...<ref>`) and `Engine.ChangedPathsSince(sha, ref)` (`git log --first-parent --no-merges --name-only -z --format= <sha>..<ref> -- . ':(exclude)<items_dir>'`), each sorted and unique; `internal/state/review_test.go`.
- `internal/brief/brief.go`: a `review` part, guarded by `wants(st, "review")`, `a.Review != ""` and `ref != a.Base`, written after `checks` and before `step`, closed with `mark("review")`: `## Review rules for this diff`, one fixed sentence naming the file and the base (short), then the matched entries' text in order, in one `Fence`. No section when no entry matches. The text read at `a.Base`; a file absent there is a note. `Brief.Notes []string` holds the review note: one line naming every skipped entry (`R-3: no from: line; R-7: no paths: line`), or the file missing at the base. `ctx.ReviewRules` is true when the section is written.
- `cmd/factory/internal/cli/cli.go`: `brief` prints each of `b.Notes` on stderr as `factory: review rules: …`, and `--json` adds `notes`. Exit stays 0.
- `steps/steps.go`: `Ctx.ReviewRules bool` and `Ctx.Review string` (the adapter's path); `SkillCtx` sets `ReviewRules: true` and `Review: ""`.
- `steps/judge-tests.md`: `review` added to `reads`, nothing else (the step's paragraph is stage 2). `go test ./steps -update`.
- The decision below, its id from `factory next-id D` right before writing it.
- Views: logical view (adapter row `review`, `reads` row `review`, the brief paragraph's parts and `Ctx` fields), development view (package map's `brief` and `state` rows, a test-layers row), scenario `docs/architecture/scenarios/T-045.md`; `examples/studiolo.factory.yml` and `steps/inception.md` get a commented `# review: docs/review.md` line as they did for `checks`.

Tests (in `cmd/factory/statustest/rules_test.go`, `TestReviewRules…`, helpers `rules*`, the real binary in process on a fixture clone): the base holds an adapter with `review: docs/review.md`, a `docs/review.md` with entries whose globs match `internal/state/state.go` (`internal/state/**`, `**/state.go`, `internal/*/state.go`) and ones that must not (`internal/state/*_test.go`, `cmd/**`, `internal/state`), and an item claimed on a branch that edits `internal/state/state.go`.

- AC-1: `factory brief T-1 --step judge-tests` has exactly one `## Review rules for this diff`, holding each matching entry's heading and no other's, and `review` in `--json`'s parts.
- AC-2: the branch also adds an entry matching `state.go`, removes one, and edits a third's check text; the brief holds the base's three as the base has them and not the branch's added one or edited text.
- AC-4: the base's file has one entry with no `paths:` and one with no `from:` whose globs would match; neither is in the brief, stderr holds one `factory: review rules:` line naming both ids, stdout still holds the brief, exit 0.
- AC-6: with `--config` an adapter without `review:` and one whose `review:` file's entries match nothing the branch changes, `--step judge-tests`, `build` and `ship` print the same stdout, with no `Review rules` text, empty stderr, and no `review` part.

Leaves alone: the build and ship steps' text, the retro, this repository's adapter and `docs/review.md`.

### Stage 2: the build and the ship hand the rules to `/code-review`; the judge writes a row per rule (AC-3, AC-7)

Adds or changes:

- `steps/build.md` and `steps/ship.md`: `review` in `reads`; a `{{if .ReviewRules}}` sentence where each runs `/code-review` (`steps/build.md:97-104`, `steps/ship.md:53-69`): "give `/code-review` the rules under `## Review rules for this diff` above and have it check each; a rule that does not hold is a finding like any other" (a skill: "the rules `factory brief $0 --step <step>` prints under …").
- `internal/brief/brief.go`: for the ship, the paths come from `Engine.ChangedPathsSince(v.SHA, ref)` when `State.Verdicts` holds a current `tests` verdict whose sha names a commit, else `Engine.ChangedPaths(ref)`. The section's text does not name the step, so a whole-branch ship and the judge print the same section.
- `steps/judge-tests.md`: a `{{if .ReviewRules}}` block in the diff checks (beside the `checks` block, `steps/judge-tests.md:88-94`): check each rule under `## Review rules for this diff` against the diff, and in the verdict write one row per rule in a table, `| Rule | Holds |`, the rule's `R-n` and `held` or the finding; a rule that does not hold is also a finding line with its severity. `steps/review_test.go`, as `steps/checks_test.go`: without `ReviewRules` the step renders as it does with the block taken out.
- `go test ./steps -update`; the logical view's brief paragraph and the scenario updated.

Tests (`cmd/factory/statustest/rules_test.go`, same fixture):

- AC-3: `--step build` and `--step ship` (no tests verdict on the branch) print a `## Review rules for this diff` section byte-equal to the judge's, and the step text holds the `/code-review` sentence; with a current tests `pass` at the branch's head plus a later commit touching only `docs/work-items/`, the ship's brief has no section (the commits since the sha change nothing outside `items_dir`), while the judge's still has it.
- AC-7: `--step judge-tests` holds the one-row-per-rule sentence, `R-n` and `held` or the finding, in its step text; with no matched rule it does not.

Leaves alone: the retro, this repository's adapter and rules.

### Stage 3: the retrospective files and prunes rules; this repository's own rules (AC-5)

Adds or changes:

- `steps/retro.md`: in step 4 ("File what needs work"), a paragraph and a `judgment` bullet: a miss, an item reworked after the tests judge passed it, seen in at least two items and visible from a diff, is filed with `factory file "<sentence>"` as a new review rule for {{if .Review}}`<path>`{{else}}the file the adapter's `review:` names{{end}}, its trigger paths and the items it came from in the sentence; a rule whose `paths:` matched no diff in the span read, or that no tests verdict's rule row cited with a finding, is a finding to prune it, filed the same way. `brief.Ctx` sets `Review: a.Review`. `go test ./steps -update`.
- `internal/runner/retro_test.go`: with an adapter naming `review: docs/review.md`, the prompt holds both sentences (AC-5, the prompt half); `steps/steps_test.go` (or `steps/review_test.go`): `skills/sf-retro/SKILL.md` read from disk holds them (AC-5, the skill half).
- This repository: `.claude/factory.yml` gets `review: docs/review.md`; `docs/review.md` (new) opens with the format and the rule that the file is read from the base, then entries taken from `docs/gotchas.md` that a diff can trigger (the build picks them; candidates: `internal/state/state.go` and `hasWork`'s items_dir, BUG-007, D-028; `steps/**` and regenerated skills, D-002; `cmd/factory/**/*_test.go` and per-file helper names, T-061; tests that run git and `testgit`, T-068; `internal/adapter/adapter.go` and the views an adapter field needs, T-044; a judge step's verdict and `- ` lines, T-054), each with `paths:` and `from:`.
- `tools/process/review_test.go` (new, `TestThisRepositoryReviewRules`): this repository's `docs/review.md` parses with nothing skipped, every glob matches at least one tracked file, and every `from:` id is an item, a decision or `#<n>`.
- `docs/process.md` §5 and §9 a sentence each on the rules; `docs/gotchas.md` the traps below.

Leaves alone: the engine's code beyond `brief.Ctx`'s one field.

## Decisions to record

### D-NNN — Review rules are entries in one file the adapter names, read from the base, matched by path glob against the diff, and handed to the tests judge, the build's and the ship's code review

**status**: proposed. Origin: T-045's item and plan, under D-005; every point is the agent's choice.

**Context**: the tests judge's rubric is the same for every repository and every diff (`steps/judge-tests.md`); what a repository learns about its own misses goes into `docs/gotchas.md`, which no judge reads by default and nothing narrows to the diff. The fifth landscape read (2026-11-17) found a reviewer given only the checklist entries its diff triggers.

**Decision**:

1. An adapter field `review: <path>`, unset by default, names one markdown file. An entry is a `### R-<n> <the check>` heading up to the next heading of level 3 or above, with a `paths:` line (globs, separated by commas or spaces) and a `from:` line (the items, pull requests or decisions it came from). The rest of the entry is the check in full. (agent's choice)
2. The file is read at the base (`Adapter.Base`), never from the branch or the checkout, as the adapter is (D-010): a branch that edits a rule is reviewed by the base's rules. `--config` may name another path; the file is still read at the base. (agent's choice)
3. The engine matches, the session judges (D-007, D-001): `brief.Build` lists the paths the branch changes, `git diff --name-only <base>...<ref>` (D-039 §1), and prints, under `## Review rules for this diff`, every entry one of whose globs matches one of them. Globs: `**` as a whole segment for any depth, zero included; `*` and `?` within one segment; classes as Go's `path.Match` has them. The ship's paths are those of the branch's own commits outside `items_dir` since a current tests verdict's `sha` (D-039 §2), the whole branch when no tests verdict is current. (agent's choice)
4. The part is `review`, read by `judge-tests`, `build` and `ship`. No section when no entry matches. The build and the ship give the rules to `/code-review`; the judge writes one table row per rule in its verdict, `R-n` and `held` or the finding, the finding also a finding line with its severity. (agent's choice)
5. An entry with no `paths:` or `from:` line, either empty, or with a bad glob, is left out of every brief; `factory brief` names every such entry in one `factory: review rules:` line on stderr and in `--json`'s `notes`, and still prints the brief and exits 0. A file missing at the base is the same kind of note. The runner does not log the note. (agent's choice)
6. Nothing routes, gates or grades on a rule (D-001): no state, exit code or draft flag reads the section.
7. The retrospective files a new rule, with `factory file`, for a miss (an item reworked after the tests judge passed it) seen in at least two items and visible from a diff, and files the pruning of a rule whose trigger matched no diff in the span it read or that no verdict's row cited with a finding (D-050 §3). (agent's choice)
8. This repository names `review: docs/review.md` in `.claude/factory.yml`, started from the traps in `docs/gotchas.md` a diff can trigger, and `tools/process/review_test.go` holds that every entry parses, every glob matches a tracked file and every `from:` id exists. `docs/review.md` is not added to `checks:`: it is read from the base, so a branch cannot weaken its own review, and the retrospective adds rules routinely; a change to it is still in the diff the judge reads. This branch changes `steps/judge-tests.md`, `.claude/factory.yml` and `tools/process/review_test.go`, paths `checks:` names, for the reasons above. (agent's choice)

**Consequences**: a judge and a code review read 0 to a handful of rules per diff, not a whole list; the brief grows by the matched entries. A rule's trigger is a path, so a check that needs content to trigger waits for a later item. A rule left out for a missing line shows only on `factory brief`'s stderr, not in a runner's log. `factory status` and the graph do not change.

**Supersedes**: nothing.

## Verification

- Stage 1: `go test -count=1 ./internal/adapter ./internal/brief ./internal/state ./steps`, then `go test -count=1 -run 'TestReviewRules' ./cmd/factory/statustest`; `make test-fast`; by hand, on a scratch clone with `review:` set, `bin/factory brief <ID> --step judge-tests` shows the section and `--json` shows the `review` part and `notes`.
- Stage 2: `go test -count=1 ./steps ./internal/brief`, the statustest run above; `diff <(bin/factory brief T-1 --step judge-tests | sed -n '/^## Review rules/,/^## The step/p') <(bin/factory brief T-1 --step build | sed -n '/^## Review rules/,/^## The step/p')` on the fixture is empty.
- Stage 3: `go test -count=1 ./internal/runner -run Retro ./steps ./tools/process -run 'Review|Skills'`; `bin/factory brief T-045 --step judge-tests` on this branch (with `--config .claude/factory.yml`, since `review:` is read from the base's adapter until it merges) prints this repository's rules for this diff.
- Every stage: `make skills` leaves no diff, then `make check`.

## For the build session

- `review:` is read from the base's adapter (D-010): on this branch `factory brief T-045` shows no rules until stage 3's adapter edit merges. Pass `--config .claude/factory.yml` to see the branch's adapter, whose `review:` file is still read at the base, where `docs/review.md` does not exist yet: the brief notes the file is missing. A test fixture puts both on the base.
- `steps/judge-tests.md`, `.claude/factory.yml` and `tools/process/` are in this repository's `checks:`. The decision must name each by path, as a whole path (`tools/process/review_test.go` or `tools/process/`), or the tests judge raises an `Important` finding (T-044, D-117).
- Every `- ` line of a verdict is a finding: AC-7's rows must be a table, and stage 2's step text must say so, or each `held` rule becomes a finding the build is sent to fix.
- `review*` helper names are taken in `cmd/factory` (`review_test.go`, `factorytest.Review*`): name the new file's helpers `rules*` (gotchas, "Writing tests").
- A `**` segment must match zero segments (`internal/**/state.go` matches `internal/state.go`), and `*` must not cross `/`: `path.Match` alone does neither of the first; `filepath.Match` is OS-dependent and must not be used.
- The section's fixed sentence must not name the step, the sha or the date, or AC-3's "same section" comparison fails and the brief changes from run to run.
- With `review:` unset, the brief must not differ by a byte from today's apart from `step_hash` (the step files change, D-112), which the AC-6 test does not compare: it compares two adapters at one release.
- `steps/inception.md` and `examples/studiolo.factory.yml` show optional fields as comments; add `review:` the same way (logical view extension point).
- The retro paragraph sits inside step 4's numbered list: keep its indentation, or the rendered skill breaks the list (check `skills/sf-retro/SKILL.md` after `make skills`).
- `docs/process.md` §5 (ship and merge) describes the build's and ship's `/code-review`; add one sentence that each is handed the rules its diff triggers, in stage 2.

## Read first

- `docs/architecture/scenarios/T-044.md`
- `docs/architecture/logical-view.md#steps-skills-and-briefs`
- `docs/architecture/logical-view.md#the-adapter`
- `docs/architecture/logical-view.md#for-the-next-milestones`
- `docs/architecture/development-view.md#for-the-next-milestones`
- `docs/architecture/scenarios.md#adding-or-changing-a-scenario`
- `docs/gotchas.md#writing-tests`
- `docs/gotchas.md#steps-and-skills`
- `docs/decisions/D-117.md`
