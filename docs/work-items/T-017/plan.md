# T-017 plan: The evidence table says, for each criterion, whether its test fails on the base's code, so a test that proves nothing is a fact and not a judge's guess

## Owner questions

None.

## Answers taken

- No owner question: nothing here changes scope, safety or privacy (D-005): the column reports and gates nothing (D-001), runs only the repository's own `commands.test` with the same safe-path rule as today (D-012 §2, D-021 §3), and every other call is a default below marked "(agent's choice)".
- The tool reports and never gates; the engine derives no state from the column (D-001 §3, D-007 §1, D-019 §4, and the item's Scope).
- Tests run per distinct expanded `commands.test` line, never one test picked inside a file and never by parsing output (D-021 §3). The base run keeps that granularity.
- Placeholders in `commands.test` are `{paths}` and `{packages}` only, never spliced when unsafe (D-012 §2, D-021 §3). The base run reuses `expandTest` as is.
- The tests judge reads the evidence table first and reasons only about what it cannot show (D-007 §4); its rubric is copied word for word from `agents/sf-ac-reviewer.md` and a test keeps them equal (D-017 §5).
- Out of scope: mutation testing beyond "the whole change removed", and a per-criterion patch (item's Scope).

## Facts

- `factory evidence` is `evidence.Run` (`internal/tools/evidence.go:26`): it takes the item's worktree (`itemWorktree`, :27), refuses a modified tracked file (`dirtyTracked`, :31; `internal/tools/git.go:139`), builds the table with `collectEvidence` (:34) and exits 1 when a row is not `pass` (:41-43). The base column must not touch that exit code (AC-2).
- `collectEvidence` (`internal/tools/evidence.go:111`) reads the item at the worktree's `HEAD` (:113-125), finds each criterion's tests with `naming` (`git grep -n -z -I -E` of `state.CriterionPattern` over `test_globs` at the sha, :145, :178-206), and runs each distinct expanded line once with `/bin/sh -c` in the worktree, output to stderr, environment `childEnv` (:127-138; `internal/tools/shell.go:48`). A row is `pass`, `fail`, `none` or `not run (…)` (:150-168).
- The table is `| Criterion | Test | Result |` (`internal/tools/evidence.go:77`) and `Markdown` prefixes one line naming the item, the short sha and the command (:94-100). `EvidenceRow` has `Criterion`, `Tests`, `Result` (:57-61).
- `factory pr` builds its body from the same `collectEvidence` (`internal/tools/pr.go:45`) and puts `ev.Markdown()` under `## Evidence` (`internal/tools/pr.go:82`). A new column and the list under the table reach the pull request with no change to `pr.go`.
- The existing tests assert substrings that survive a column appended after `Result`: `"| Criterion | Test | Result |"` and `"| AC-1 one works | \`a/one_test.go:2\` | pass |"` (`cmd/factory/ship_test.go:268-271`), and `"| AC-1 x | \`a/one_test.go:1\` | pass |"` in the pull request body (`cmd/factory/ship_test.go:416`, :453). `"| pass |"` is counted at `cmd/factory/ship_test.go:304`: with a last column the count still holds only if the base cell never reads `pass`, so the base column must use its own words (`green`, `red`).
- The fixture helpers exist: `shipEvidenceRepo` makes a claimed T-1 with a worktree and committed test files (`cmd/factory/ship_test.go:237-250`), `shipRun` runs the real binary with extra environment (used at :261, :289). Tests use `sh {paths}` as `commands.test` so each fixture file is its own shell test (:260).
- The tool's base is `env.Vars.Base`, the base's full ref (`refs/remotes/origin/main`), not the short name ([gotchas.md](../../gotchas.md), "A tool's `{base}` is the full ref"; `internal/tools/shell.go:38`).
- `git` runs git with each value its own argument (`internal/tools/git.go:17`); `worktrees` lists registered worktrees (`internal/tools/git.go:52`). Built-ins must run git through `git.go`, never a shell (development view, extension point "A deterministic tool").
- `steps/judge-tests.md` never mentions `evidence`: its body (`steps/judge-tests.md:20-50`) has the session find and run each test itself, and question 3 asks "Would it still pass with the feature's branch or template deleted?" (:36-38), the very question this item answers by running. `docs/design.md:121` and D-007 §4 already say the judge reads `evidence` first; the step does not yet. That is stale today, and stage 2 makes it true.
- `agents/sf-ac-reviewer.md:15-31` holds the same four questions and three diff checks; `TestTheTestsJudgeCarriesTheReviewersRubric` (`steps/steps_test.go:93-129`) collects every numbered line and every `- ` line of the agent and fails unless each is in the judge step's body, whitespace flattened, and wants at least 7.
- `TestTestsJudgeBrief` (`internal/brief/brief_test.go:469`) renders the judge's brief for T-7 and asserts substrings, among them `Find the test whose declaration names "<ID> AC-n"` (:489), and reads `skills/sf-judge-tests/SKILL.md`.
- `{{tool "evidence"}}` already renders in the ship step (`steps/ship.md:40`); in a brief it is `factory evidence T-7`, in a skill `factory evidence $0` (logical view, "A tool call").
- A headless session can run `factory` only when the operator passes `--allow-cmd factory`: `factory` is not on `runner.SafeCommands` (`internal/runner/runner.go:389`), and this adapter allows make, go, git, gofmt (`.claude/factory.yml`, `session.allowed_tools`).
- The adapter's `commands.test` here is `go test -count=1 {packages}` (`.claude/factory.yml`), studiolo's the same (`examples/studiolo.factory.yml:10`), kaze's `bin/rails test {paths}` (`examples/kaze.factory.yml:10`). For Go, `go test` exits 1 for a failed test and for a package that does not compile alike, so "fails" and "does not build" cannot be told apart from the exit of `test` alone.
- The views to update: the `factory evidence` row (`docs/architecture/development-view.md:93`), the tools test row (:123), scenario 17 step 2 and its tests (`docs/architecture/scenarios.md:398`, :405-412), the planned row for T-017 (`docs/architecture/scenarios.md:425`), `commands` in the adapter table (`docs/architecture/logical-view.md:155`), and the tool table in `docs/design.md:108`.
- A plan branch must commit only under `docs/work-items/` or the item reads `building` (`state.hasWork`, [gotchas.md](../../gotchas.md) "Planning").

## Stages

Invariants kept (development and process views, "For the next milestones"): the engine runs no repository command and derives no state from a tool's output (the column is stdout and the `pr` body); read-only commands stay free of side effects (`evidence` is a tool, not a reader, and leaves the repository as it found it, AC-3); built-ins run git through `git.go`; steps are the only source and skills are generated. Extension point: "A deterministic tool" (`internal/tools`, the existing built-in `evidence`), and for stage 2 "A step" (edit `steps/judge-tests.md`, `go test ./steps -update`).

### Stage 1: the `On base` column (AC-1, AC-2, AC-3)

What changes:

- `internal/tools/evidence.go` (or a new `internal/tools/onbase.go` beside it): after the head rows are built, and only when at least one row has a test and a test command, `collectEvidence` makes the scratch tree and fills `EvidenceRow.Base` for every row.
  1. `git merge-base HEAD <env.Vars.Base>` in the item's worktree; the scratch tree is that commit (agent's choice, D-new §2). No merge base: every row reads `not run (no merge base)`.
  2. `os.MkdirTemp("", "factory-base-")`, then `git worktree add --detach --quiet <dir> <merge-base>` run from the item's worktree. Detached, so no branch is made.
  3. The branch's test files: `git ls-files -z -- <test_globs…>` in the item's worktree (its index is `HEAD`, since `dirtyTracked` passed; same pathspec semantics as `naming`'s `git grep`), then in the scratch tree `git checkout <head sha> --pathspec-from-file=- --pathspec-file-nul` with that list on stdin (or one `git checkout <sha> -- <file>` per file). Only paths that exist at `HEAD` are laid over; a test file the branch deleted stays as the base has it.
  4. For each distinct expanded line (the same `expandTest`, the same memo, a second map for the base), `/bin/sh -c` with `cmd.Dir` the scratch tree, `childEnv(env)`, output to stderr. Pass: `green`. Fail: when the adapter has `commands.test_build`, run its expansion for the same file in the scratch tree; it fails: `red (does not build)`; it passes: `red (fails)`. With no `test_build`: `red (fails or does not build)`. A row's base result is `green` only when every one of its lines is green; `red (fails)` wins over `red (does not build)` when its files differ (the strongest red is reported). Rows with `none`, `not run (no test command)` or `not run (unsafe path)` keep that word in the base column.
  5. `defer`: `git worktree remove --force <dir>`, then `os.RemoveAll(dir)` and `git worktree prune`, on every path out, an error and a failing test included.
- `Table` gains a last column, `| Criterion | Test | Result | On base |`. Last, so every existing substring assertion holds (Facts).
- `Markdown` adds, under the table, when any row is green on the base: `Passing without the change (green on <merge-base short sha>): AC-2, AC-5.` and one line stating the limits: the base column runs the same lines as `Result` (a file or a package, not one test), so a red package hides a green test beside it; and `does not build` is a weaker red than a failed assertion. The `Evidence for …` line names the base sha too: `Evidence for T-1 at abc1234 (\`…\`), on base def5678:`. The first line must keep `Evidence for T-1 at <sha> (\`sh {paths}\`)` as a prefix (`cmd/factory/ship_test.go:267`): append `, on base <sha>` after the closing parenthesis, before the colon, and update that one assertion; or keep the line and put the base sha only in the line under the table (agent's choice at build: the second avoids touching the T-013 test).
- `NotPassing` and `Run`'s exit stay as they are: the base column never changes the exit code (AC-2).
- `.claude/factory.yml`: `commands.test_build: go test -count=1 -vet=off -run '^$' {packages}` (compiles the package and its tests, runs none). `examples/studiolo.factory.yml` the same. Kaze's example is left alone (no Ruby build step to name).
- Docs, in the same commit as the code: `docs/architecture/development-view.md:93` and :123, `docs/architecture/scenarios.md` scenario 17 step 2, its Guarantees (the scratch tree is removed; the item's worktree, branch and index are untouched) and Tests, and remove the T-017 planned row (:425); `docs/architecture/logical-view.md` `commands` row names `test_build` as the one other line `evidence` expands; `docs/design.md:108` names the column; `docs/gotchas.md` the entries in "For the build session"; the decision file (next-id D).

Tests, all in `cmd/factory/ship_test.go` `TestEvidence`, through the real binary (`shipRun`) on a real temp repository (`shipEvidenceRepo`), with `commands.test: sh {paths}`. The branch commits a non-test file `feature` beside the tests, so a fixture test can tell head from base by the code:

- `T-017 AC-1: factory evidence has an On base column per AC-n, red when the test fails or does not build on the base with the branch's tests laid over it, green when it passes`: AC-1's test is `test -f feature` (green at head, `red (fails)` on base); AC-2's test sources a helper that only the branch adds outside `test_globs` (`. ./helper.sh`), with `test_build: sh -n {paths} && test -f helper.sh` or similar, so it reads `red (does not build)`; AC-3's test changed on the branch from `exit 1` at the base to `exit 0` asserts that the branch's copy, not the base's, ran (green). Assert each row's last cell and the header.
- `T-017 AC-2: a criterion green on the base is listed under the table as passing without the change, and evidence exits 0`: every head row passes, one test is `exit 0` with no dependence on the change; assert exit 0, `Passing without the change`, that row's id in that line and not the others'.
- `T-017 AC-3: the scratch worktree is removed and the item's worktree, branch and index are as they were`: `TMPDIR` set to a fresh `t.TempDir()` for the binary; record, before and after, `git worktree list --porcelain` in the main clone, `git rev-parse HEAD` and `git symbolic-ref HEAD` in the item's worktree, `git ls-files -s` and `git status --porcelain=v1 --untracked-files=all` there, and `git branch --list`; assert all equal, `TMPDIR` empty, and the same after a run in which a base test fails (`red`), so clean-up holds on the failing path. One run with a test that writes an untracked file into its working directory shows `--force` removal.
- Not a criterion, kept as a guard: the `"a command with no placeholder runs once for the whole table"` test (`cmd/factory/ship_test.go:299`) now logs two lines (head and base); update it to expect `ran\nran\n` and say why, or assert the base ran in the scratch directory (`pwd >> "$SHIP_LOG"`).

Leaves alone: `pr.go` (it gets the column through `Markdown`), the exit rule, `state` (no route reads the column), the ship step.

### Stage 2: the judge and the reviewer read the column first (AC-4)

Merges after stage 1 (the column must exist before a step points at it).

What changes:

- `agents/sf-ac-reviewer.md` and `steps/judge-tests.md`, the same words in both (D-017 §5):
  - Before the per-criterion list, a sentence: run {{tool "evidence"}} (the agent says `factory evidence <ID>`) and read its `On base` column first.
  - A new question 1, so the sync test checks it: "1. Read its `On base` result in the evidence table. A test green on the base passes without the change: report it as a finding unless the criterion describes behaviour the base already had. A red that reads `does not build` is weaker than a failed assertion: ask whether the assertion itself would fail." The existing four become 2 to 5; question 3's "Would it still pass with the feature's branch or template deleted?" stays, now answered by the column where it shows (text kept so the sync test still finds it).
- `steps/judge-tests.md` frontmatter `judgment`: one bullet more (6 of the allowed 3 to 8): "Every test green on the base is a finding, or the verdict names the base behaviour its criterion describes."
- `go test ./steps -update` regenerates `skills/sf-judge-tests/SKILL.md`.
- `internal/brief/brief_test.go` `TestTestsJudgeBrief`, a new subtest `T-017 AC-4: the judge's brief tells it to read the evidence table's On base column first and to report a test green on the base as a finding unless the criterion describes behaviour the base already had`: renders the brief for T-7 through `brief.Build` (the real step library) and asserts `` `factory evidence T-7` ``, `On base`, `green on the base`, `unless the criterion describes behaviour the base already had`, and that the index of `On base` is before the index of `Find the test whose declaration names`; reads `skills/sf-judge-tests/SKILL.md` and asserts `factory evidence $0` there. `TestTheTestsJudgeCarriesTheReviewersRubric` keeps the two texts equal and now covers the new question.
- Docs: scenario 16 (`docs/architecture/scenarios.md:364`): its step text and Tests in `docs/architecture/scenarios.md` (the judge runs `factory evidence` first) and the new test name; `docs/design.md:121` is already true then, leave it.

Leaves alone: `steps/ship.md` (it already runs evidence and starts the reviewer, which now reads the column), the verdict format.

## Decisions to record

**D-NNN — `factory evidence` runs each criterion's tests on the base's code with the branch's tests laid over it, in a scratch worktree, and reports the result beside the head's; it gates nothing** (take the id with `make next-id P=D` at build)

Context: `built` means `<ID> AC-n` is in a test file the builder wrote, and the tests judge was asked to guess, by reading, whether the test would pass without the change. Running it answers that (T-017, D-019 §4).

Decision:

1. `evidence` adds an `On base` column, the last one, for every row: `green`, `red (fails)`, `red (does not build)`, `red (fails or does not build)` when the adapter has no `test_build`, or the head's own `none` / `not run (…)` word. Under the table it lists the criteria green on the base as "passing without the change" and states the limits. The exit code is unchanged: only the head's `Result` decides it. `pr` carries the same table. The engine derives no state from the column (D-001).
2. The base's code is `git merge-base HEAD <base>`, not the base's tip (agent's choice): after `gate` merges the base they are the same commit; before it, the tip can hold code the branch has not seen, and the question is what the change itself adds.
3. The scratch tree is a detached `git worktree` of that commit in the operator's temporary directory, with every file at `HEAD` matching `test_globs` checked out over it (agent's choice: the whole branch's tests, not only the naming files, so a test's helper in another `*_test.go` comes with it). It is removed with `git worktree remove --force` and `git worktree prune` on every path out; the item's worktree, branch and index are never touched. A killed run can leave a registered worktree whose directory is in the temp dir; `git worktree prune` clears it once the directory is gone.
4. Granularity stays D-021 §3's: each distinct expanded `commands.test` line runs once, on the head and on the base. A red file or package therefore hides a test in it that would be green alone; the output says so. Picking one test inside a file stays out (a later item could add a placeholder for it).
5. `commands.test_build` (agent's choice), optional, expanded like `commands.test` with `{paths}` and `{packages}` and nothing else, is run on the base only for a line that failed there: failing, the row reads `red (does not build)`, passing, `red (fails)`. This amends D-021 §3's "nothing else in `commands:`" for this one line. Without it the red is not split, and the output says why. This repository sets `go test -count=1 -vet=off -run '^$' {packages}`.

Consequences: `evidence` and `pr` take about twice as long (two runs of each line, plus a checkout). The judge and the reviewer read the column first (stage 2). A bug's test should read red on the base, which is now a fact in the table rather than a claim. Supersedes: nothing; amends D-021 §3 for `test_build`.

## Verification

- Stage 1: `go test -count=1 -run 'TestEvidence|TestPR' ./cmd/factory` (the three T-017 subtests and the T-013 ones unchanged); `make check`. By hand, on this repository after stage 1 is built: `bin/factory evidence T-017` in this worktree shows the `On base` column, AC rows whose tests use the new code read `red (does not build)` (they call functions the base lacks), and `git worktree list` before and after is the same; `ls $TMPDIR | grep factory-base` is empty.
- Stage 2: `go test ./steps -update`, then `go test -count=1 ./steps ./internal/brief` (`TestTheTestsJudgeCarriesTheReviewersRubric`, `TestSkillsInSync`, `TestTestsJudgeBrief`); `make check`; `bin/factory brief T-017 --step judge-tests` shows `factory evidence T-017` before the per-criterion list.
- Either stage: `make check` green, which includes `tools/process` (views name the code, done items' criteria named by tests).

## For the build session

- **Stale today, true after stage 2:** `docs/design.md:121` and D-007 §4 say the tests judge reads `evidence` first; `steps/judge-tests.md` never tells it to. Stage 2 is what makes it so; no doc edit needed beyond scenario 16.
- **A headless judge cannot run `factory evidence` without `--allow-cmd factory`.** `factory` is not on `runner.SafeCommands` (`internal/runner/runner.go:389`) and this adapter allows only make, go, git, gofmt. The ship step has the same need for `pr` (gotchas, "`factory pr` runs `gh` from the operator's `PATH`"). Add a gotcha: a judge session run by `factory step` needs the operator's `--allow-cmd factory`, or it falls back to reading. Do not widen the adapter: the adapter cannot (D-010, gotchas "Running sessions").
- **`"| pass |"` is counted** at `cmd/factory/ship_test.go:304`: the base column must never say `pass`, hence `green`/`red`.
- **The "runs once" test changes meaning** (`cmd/factory/ship_test.go:299-310`): a line with no placeholder now runs once on the head and once on the base. Update it on purpose and say so in the commit; don't loosen it to "at least once".
- **A pathspec that matches nothing makes `git checkout <sha> -- <globs>` fail** ("did not match any file(s) known to git"), and with several `test_globs` one empty glob is enough. List the files first (`git ls-files -z -- <globs>` in the item's worktree) and check out that list; skip the overlay when it is empty.
- **`git worktree add` runs the repository's `post-checkout` hook** in the scratch tree, as `claim` does for the item's worktree. Accept it (same as claim) and say so in the gotcha; don't pass `-c core.hooksPath` silently.
- **Go caches test results by package path and inputs**; the adapter's `-count=1` already disables the cache for `test`; keep `-count=1` in `test_build` too. `go test -run '^$'` still runs vet unless `-vet=off`; a vet complaint would read as `does not build`.
- **Go builds no VCS stamp in a worktree** ([gotchas.md](../../gotchas.md)); irrelevant to the scratch tree's tests, but don't add a test that depends on the binary's version from there.
- **Put the scratch tree in `os.TempDir()`, not under `session.worktrees`**, so it never collides with `<worktrees>/<ID>`, which `claim` and `done` check (`itemWorktree`), and so AC-3's test can point `TMPDIR` at an empty directory and assert it is empty afterwards. On macOS `os.TempDir()` is under `/var/folders`, a symlinked path: compare with `filepath.EvalSymlinks` if a test matches the path in `git worktree list`.
- **New gotchas to write** (docs/gotchas.md, "Steps and skills" next to the evidence entries): `evidence` and `pr` now run each test line twice, once in a scratch worktree at the merge base; a killed run can leave a registered worktree (`git worktree prune`); `test_build` is the second and last `commands:` line `evidence` expands; the base column's granularity is the line's, so a red package hides a green test.
- **Architecture:** the planned-scenarios row for T-017 (`docs/architecture/scenarios.md:425`) is removed when stage 1 lands; scenario 17 gains the base run; the `commands` row of the logical view's adapter table names `test_build`.
- **A plan's `## Owner questions` reads as open unless it is exactly `None.`** This plan first had `None.` followed by its reasoning, and the engine read `questioned` and routed it to the questions judge. Add to gotchas.md "Planning": put the reasoning under `## Answers taken`.
