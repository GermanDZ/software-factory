# T-120 plan: factory evidence says, for each criterion, how many seeded mutants of the branch's change its tests kill

## Owner questions

None.

## Answers taken

- The engine grades nothing; the column is a report with no threshold, state or routing (D-001, the item's Scope). `Evidence.NotPassing` and the exit code stay the head's, as for `On base` (D-021 §3).
- The repository's own command makes the mutants, and the contract of `commands.mutants` (`{base}`, `{max}`, `{out}`, one `git apply` patch per file, exit 0) with the bound in a top-level `mutants_max` (default 10): drafted in the item's Notes as agent's choices and passed by the spec judge (`judgments/spec.md`, point 4). The build writes them as decision A below.
- The default of 10 in AC-4 stands; a measured value would go into this repository's own `mutants_max`, never into AC-4 (the item's Notes). Measured below (Facts): 10 fits, so `.claude/factory.yml` leaves `mutants_max` unset.
- The tests the column runs are the branch's code, so they run under `lockedEnv` as the head's and the base's do (BUG-033).
- Invariants kept (the development and logical views' For the next milestones): the engine stores nothing and a tool's output enters the model only as files it reads (no state reads the column); steps stay the only source, skills generated (`TestSkillsInSync`); `adapter` imports nothing new. Extension points used: an adapter field (`adapter.Adapter`, `defaults()`, the logical view, `examples/*.yml`, the inception step), a deterministic tool's output (`internal/tools`, the built-in `evidence`), a step (`steps/judge-tests.md`, `go test ./steps -update`).
- Every other call below is the agent's choice, drafted under Decisions to record.

## Facts

- `factory evidence` builds the table in `collectEvidence` (`internal/tools/evidence.go:235`): one row per `AC-n`, the files naming it found by `naming` (`internal/tools/evidence.go:404`), `commands.test` expanded per file by `expandTest` (`internal/tools/evidence.go:441`, `{paths}` and `{packages}` only, values checked against `safe`), each distinct line run once (`ran`, `internal/tools/evidence.go:260`) under `lockedEnv` (`internal/tools/shell.go:57`).
- The header is fixed text in `Evidence.Table` (`internal/tools/evidence.go:181`, `| Criterion | Test | Result | On base |`), and `TestEvidence` matches it as a substring (`cmd/factory/mergetest/evidence_test.go:147`): AC-1 holds when the header and the rows are byte-for-byte today's with `commands.mutants` unset.
- `Evidence.Markdown` (`internal/tools/evidence.go:200`) prints the line naming item, sha and command, the table, and the On base column's explanation; the new column's explanation goes there, only when it ran.
- The On base column is the pattern to copy (`internal/tools/onbase.go:44`, `fillBase`): a row whose head result is `none`, `not run (…)` or a person's word keeps its word (`onbase.go:53-60`); the merge base comes from `Engine.MergeBaseOf` or `git merge-base` (`onbase.go:69-83`); a scratch worktree is made with `git worktree add --detach` in `os.MkdirTemp` and removed by `cleanup` (`onbase.go:154-184`); `commands.test_build` expanded per file tells a test that fails from one that does not build (`onbase.go:100-126`). It never returns an error: what stopped it is the column's word, the reason on stderr.
- `collectEvidence` returns early for a merged item (`env.Vars.Branch == ""`, `internal/tools/evidence.go:312-322`), marking `On base` `not run (merged)`; `fillBase` runs only on the branch path (`evidence.go:323`).
- `factory pr` calls the same `collectEvidence` (`internal/tools/pr.go:54`) and puts `ev.Markdown()` in the body's `## Evidence` (`internal/tools/pr.go:167`); whatever `collectEvidence` adds reaches the pull request too.
- The adapter's `commands` is `map[string]string` (`internal/adapter/adapter.go:45`); a bound cannot sit inside it, hence a top-level key. Top-level ints with a refusal are done as `person_queue` is (`internal/adapter/adapter.go:110`, refused at `:746`); defaults are filled in `defaults()` (`internal/adapter/adapter.go:934`). An adapter field is also named in the logical view's table (`tools/process/architecture_test.go:96`, `TestLogicalViewNamesTheModel`, reads `yamlFields(adapter.Adapter{})` at `:119`), and per the extension points in `examples/*.yml` (`examples/kaze.factory.yml:35` shows the commented form) and the inception step (`steps/inception.md:72`).
- Override placeholders are expanded by `tools.Expand` (`internal/tools/tools.go:46`) for `{id}`, `{branch}`, `{base}`, `{items_dir}` only; `{max}` and `{out}` need their own expansion, as `expandTest` does for `{paths}` (`internal/tools/evidence.go:441-452`), with the same `safe` check (`internal/tools/tools.go:37`).
- The tests judge's brief does not carry the evidence table: the step tells the judge to run `{{tool "evidence"}}` and read `On base` (`steps/judge-tests.md:36-38`). Step text is conditional on `steps.Ctx` fields (`{{if .Verify}}`, `steps/judge-tests.md:47`); `Ctx` is filled per brief in `brief.Ctx` (`internal/brief/brief.go:653`) and in `brief.Build` (`internal/brief/brief.go:124-128`), and for a skill from `SkillCtx` (`steps/steps.go:236-256`), which sets such flags true so a skill carries the sentence always (`Checks: true`, `steps/steps.go:252`).
- `steps/judge-*.md` and `.claude/factory.yml` are in this repository's `checks:` (`.claude/factory.yml`, `checks:` line), so stage 2 and stage 3 each change a check path and each adds a decision naming it (D-117).
- Cost, measured 2026-12-17 on this machine, idle: `go test -count=1 ./cmd/factory/mergetest` (where T-120's evidence tests will live) 23.8 s; `./internal/tools` 1.7 s; `./internal/items` 0.5 s; `go test -count=1 -vet=off -run '^$' ./cmd/factory/mergetest` (the `test_build` check) 0.8 s once cached. A criterion proved in a command-test package costs about 25 s a mutant, so ten mutants on an item whose criteria sit in two or three packages run in about 5 to 10 minutes on each side that runs evidence. 10 stays the default and this repository's value.
- The command-test packages build the binary from the source under test (`cmd/factory/internal/factorytest/bin.go:41`), so a mutant in `internal/` reaches a command test: no extra build step is needed for this repository.
- Mutation notes checked against the code: `internal/items/items.go:285-299` (`Sort`) holds the `x < y` inside `if x != y` the item names as an equivalent mutant.

## Stages

### Stage 1: the `Mutants` column and its contract (AC-1, AC-2, AC-3, AC-4)

Adds `MutantsMax *int yaml:"mutants_max"` to `adapter.Adapter` with `Adapter.MutantsLimit()` (10 when unset) and a refusal of a value below 1 naming the field; and, in `internal/tools`, a new `mutants.go` beside `onbase.go`: `fillMutants(env, wt, sha, ev, rowFiles)`, called from `collectEvidence` after `fillBase` on the branch path only, when `commands.mutants` is set.

What it does, in order:

1. The merge base, as `fillBase` finds it (share the code; `fillBase` already computes it: factor `mergeBase(env, wt, sha)` out of `onbase.go`).
2. `{out}` an `os.MkdirTemp("", "factory-mutants-")`; the line expanded with `{base}` (the merge base's sha), `{max}` (`MutantsLimit()`) and `{out}`, each value checked against `safe`; run with `/bin/sh -c` in `wt` under `lockedEnv`, stdout and stderr to `env.Stderr`.
3. Its files in `{out}`, sorted by name, the first `mutants_max` taken (more is a stderr note).
4. A scratch worktree of `sha` (`scratchAt`, `factory-mutant-`). For each patch: `git apply --check` then `git apply` (one that does not apply is not tried, a stderr note); each runnable row's distinct test lines run once per mutant (a map per mutant, as `ran`); a row's mutant is killed when one of its lines fails and its `test_build` line for that file passes, not tried when its `test_build` fails (does not build, AC-4), survived when every line passes; then `git reset -q --hard` and `git clean -fdq` in that scratch worktree alone.
5. Each row's `Mutants` cell: `<killed>/<tried>`. A row whose head result is not `pass` keeps a word: `none`, `not run (…)` and a person's word are copied, as On base does; `fail` reads `not run (fails on the head)`.
6. Words when the whole column could not run, every runnable row the same: `not run (no commands.test_build)` (AC-4 cannot tell a mutant that does not build without it), `not run (unsafe path)`, `not run (no merge base)`, `not run (mutants command failed)` (non-zero exit; its stderr already printed), `not run (no scratch tree)`.
7. `Evidence` gains `Mutants bool` (the column is printed) and `MutantsRan int` (patches tried); `EvidenceRow` gains `Mutants string`. `Table` adds `| Mutants |` and `|---|` only when `Evidence.Mutants`; `Markdown` adds one paragraph after On base's: `Mutants runs each criterion's lines against <n> mutants commands.mutants made in the lines the branch changed against <mb>: killed over tried; a mutant that does not apply or build is not tried, and a survivor may be equivalent, so the number is a report.` With `commands.mutants` unset nothing is added (AC-1). A merged item's evidence (`Branch == ""`) reads `not run (merged)` in the column when the command is set.

The exit code, `NotPassing`, `Counted` and `pr`'s draft rule are untouched. `pr` gets the column through `collectEvidence` unchanged (decision A §5).

Tests (the real binary on fixture repositories, `cmd/factory/mergetest/mutants_test.go`, helpers `shipEvidenceRepo`/`shipEvidenceRepoOn` and `shipRun` from `evidence_test.go`): the fixture's tests are `sh` scripts and its `commands.mutants` a shell line that writes patches, so no Go is compiled.

- `TestMutants` / `T-120 AC-1`: `commands.test` and `test_build` set, `mutants` unset: the output has `| Criterion | Test | Result | On base |\n|---|---|---|---|\n` and no `Mutants`.
- `T-120 AC-2`: a `feature` file the branch adds holding `on`; `commands.mutants` writes three patches over `feature` into `{out}`; AC-1's test `grep -q on feature` and AC-2's `exit 0`; the header has `| Mutants |`, the rows read `3/3` and `0/3`; a log the command appends to shows `{base}` is the merge base's sha and `{max}` is `10`.
- `T-120 AC-3`: the `0/n` and `n/n` rows above, as their own `t.Run` naming AC-3 (one test asserting nothing of the change, one failing on every mutant).
- `T-120 AC-4`: `mutants_max: 2` and a command writing five patches: tried reads `2`; a patch that deletes `helper.sh`, which the row's `test_build` line needs, is not counted (`2/2` of three patches with one not building, say); with `test_build` unset the cell reads `not run (no commands.test_build)`.
- `internal/adapter/adapter_test.go`: `mutants_max` unset reads 10, `3` reads 3, `0` and `-1` are refused naming the field.

Files: `internal/adapter/adapter.go`, `internal/adapter/adapter_test.go`, `internal/tools/evidence.go`, `internal/tools/onbase.go` (the merge base factored out), `internal/tools/mutants.go` (new), `cmd/factory/mergetest/mutants_test.go` (new), `examples/kaze.factory.yml` and `examples/studiolo.factory.yml` (a commented `# mutants_max: 10` line), `steps/inception.md` (the same comment), `skills/` regenerated, the docs below. Leaves alone: `.claude/factory.yml` (stage 2), `steps/judge-tests.md` (stage 3), routing, `NotPassing`.

Docs in the same commit: the logical view's adapter table (a `mutants_max` row; `commands` row: `mutants`, run by `factory evidence` and `factory pr`, its placeholders); the development view's `factory evidence` row (`docs/architecture/development-view.md:156`) and the `internal/tools` package row; a new scenario `docs/architecture/scenarios/T-120.md` quoting `TestMutants`'s names; decision A.

### Stage 2: this repository's Go mutator and its adapter line (AC-5)

A `package main` at `tools/mutants/` (stdlib only, so a test can copy it into a fixture module): flags `-base`, `-max`, `-out`. It reads `git diff -U0 --no-color <base> -- '*.go' ':(exclude)*_test.go'` from the working directory (the evidence's worktree at `HEAD`), keeps each file's added line numbers from the `@@ … +c,d @@` headers, scans each file with `go/scanner` (comments and string literals are single tokens, so left alone), and takes the sites on changed lines whose token is one of the Notes' operators: `+`↔`-`, `*`→`/`, `<`↔`<=`, `>`↔`>=`, `==`↔`!=`, `&&`↔`||`, the identifiers `true`↔`false`, and the integer literals `0`↔`1`. Sites in diff order, then in file order; when there are more than `-max`, it keeps `max` spread evenly (index `i*n/max`). Each mutant is one file `<NNN>.patch`: a unified diff of that one line with up to three lines of context each side, `a/` and `b/` prefixes, so `git apply` takes it without `--unidiff-zero`. Exit 0 with no sites writes nothing.

`.claude/factory.yml` gains `mutants: go run ./tools/mutants -base {base} -max {max} -out {out}` under `commands:`, with a comment naming T-120 and the decision.

Tests:

- `tools/mutants/main_test.go`: unit tests on a fixture git repository (through `internal/testgit`, as every package whose tests run git must): each operator mutated once; `"a < b"` in a string and `// x < y` in a comment never; a line the branch did not change never; `-max 2` over five sites writes two; each patch passes `git apply --check` on the tree; a `_test.go` file is skipped.
- `T-120 AC-5` (`tools/mutants/evidence_test.go`): builds `bin/factory` from the module (`go build -o`), makes a fixture Go module (go.mod, `tools/mutants/main.go` copied from this repository, `a/a.go` with `func Less(x, y int) bool { return x < y }` changed on the branch, `a/a_test.go` naming `T-1 AC-1` asserting `Less(1, 2)`), writes its adapter's `commands.test`, `test_build` and `mutants` lines read from this repository's `.claude/factory.yml` (`adapter.Parse`), claims T-1 and runs `factory --offline evidence T-1`: the row's `Mutants` cell matches `\d+/[1-9]\d*`. It also asserts this repository's adapter sets `commands.mutants`.

Files: `tools/mutants/main.go`, `tools/mutants/main_test.go`, `tools/mutants/evidence_test.go`, `.claude/factory.yml`, the development view's layout and package map (`tools/mutants/`), decision B (names `.claude/factory.yml`, a `checks:` path). Leaves alone: the engine's code; uncovered lines (decision B §4).

### Stage 3: the tests judge's brief names the column (AC-6)

`steps.Ctx` gains `Mutants bool`; `brief.Ctx` sets it when `strings.TrimSpace(a.Commands["mutants"]) != ""`; `SkillCtx` sets it true, so the skill carries the sentence for a hand run. `steps/judge-tests.md`, after the `On base` paragraph: `{{if .Mutants}}Read its Mutants column too: for each criterion, killed over tried of the mutants {{cmd "mutants"}} made in the lines the branch changed. A criterion at 0/n, or far below its tried count, has tests that pass whatever the change does on those lines: weigh it as you weigh a green On base, never as a verdict by itself; a survivor can be an equivalent mutant.{{end}}` (wording the build's). `go test ./steps -update`.

Test (`cmd/factory/mergetest/mutants_test.go`, `T-120 AC-6`): the real binary's `--offline brief T-1 --step judge-tests` on the stage-1 fixture with `commands.mutants` set contains `` `Mutants` `` and the command's line; without it, neither. Plus the golden skill updated by `-update`.

Files: `steps/steps.go`, `internal/brief/brief.go`, `steps/judge-tests.md`, `skills/sf-judge-tests/SKILL.md` (generated), the test, the logical view's `reads`/Ctx text if it lists the flags (it lists `steps.Ctx.Verify` and `.Checks`), decision C (names `steps/judge-tests.md`, a `checks:` path). Leaves alone: the brief's parts (no `reads` key: the column is the evidence's, not the brief's).

## Decisions to record

Ids from `make next-id P=D` at build time; status `proposed`.

**A. `commands.mutants`: the repository's command makes the mutants; `factory evidence` runs each criterion's lines against them** (agent's choice; the contract as the item's Notes drafted it)

Context: T-120. The `On base` column says a test fails without the change, not that it checks what the change does. The engine grades nothing (D-001).

Decision:
1. The adapter's `commands.mutants` makes mutants; the engine ships no mutator, as it ships no test command. Its line is expanded with `{base}` (the merge base's sha), `{max}` (`mutants_max`) and `{out}` (an empty temporary directory), each refused unless `safe`. It runs in the evidence's worktree at the head, locked as the tests are (BUG-033), and writes at most `{max}` files into `{out}`, one unified patch per mutant that `git apply` takes on the head's tree; exit 0 means it ran.
2. `mutants_max` is a top-level adapter key, default 10, refused below 1; `commands` holds strings only. The first `mutants_max` files by name are taken.
3. Each patch is applied in a scratch worktree of the head; each criterion's distinct test lines run against it. Killed: a line fails and its `commands.test_build` line passes. Not tried: the patch does not apply, or `test_build` fails (it does not build). With no `test_build` the column reads `not run (no commands.test_build)`: a red that may be a build failure is never counted (AC-4).
4. The column is a report: it never changes the exit code, `NotPassing`, the draft rule or a state, and has no threshold. A row whose head does not pass keeps its word; `fail` reads `not run (fails on the head)`.
5. `factory pr` carries the column too, since it calls the same `collectEvidence`: the pull request's reader is one of the two the item names. The cost runs twice per ship (the judge's evidence and `pr`'s); a merged item's evidence does not run it.

Consequences: an item whose criteria sit in a command-test package spends about 25 s a mutant per side (measured, plan Facts). A repository with no `test_build` gets no column until it names one.

**B. This repository's mutator is `tools/mutants`, lexical, bounded to the branch's added lines** (agent's choice)

1. `tools/mutants` (stdlib only) reads `git diff -U0 <base>` over non-test `.go` files and mutates the tokens of the added lines with the operators unclebob/mutator uses for Go (the item's Notes, 2026-12-10): `+`↔`-`, `*`→`/`, `<`↔`<=`, `>`↔`>=`, `==`↔`!=`, `&&`↔`||`, `true`↔`false`, `0`↔`1`; `go/scanner` leaves strings and comments alone.
2. unclebob/mutator itself is not used: it runs only the mutated package's tests, reads whole files from `git status`, counts a mutant that does not compile as killed, and needs Python, tree-sitter and a pinned dependency (the item's Notes).
3. More sites than `-max` are sampled evenly, not the first `max`, so a branch's last file is reached.
4. A site on a line no test covers is mutated anyway and survives; a coverage pass (`-coverpkg=./...`, blocks merged) is left out, a later item's if the survivors mislead.
5. `.claude/factory.yml` (a `checks:` path) gains `commands.mutants: go run ./tools/mutants -base {base} -max {max} -out {out}`; `mutants_max` stays unset (10): the measurement in T-120's plan fits it.

**C. The tests judge's step names the `Mutants` column when the adapter sets `commands.mutants`** (agent's choice)

1. AC-6's "the brief carries the column" is met by `steps/judge-tests.md` (a `checks:` path) saying, under `{{if .Mutants}}`, what the column is and how to weigh it; the brief does not run the evidence itself, since a brief is read-only and runs no test, and the judge already runs `factory evidence` first.
2. `steps.Ctx.Mutants` is set from the adapter's `commands.mutants`; the skill carries the sentence always, for a hand run to apply when the adapter names the command.
3. The step says a low count is weighed like a green On base, never a verdict on its own, and a survivor may be equivalent: the judge, not the engine, reads the number (D-001, D-005).

## Verification

- Stage 1: `go test -count=1 ./internal/adapter ./internal/tools`, `go test -count=1 -run 'TestMutants|TestEvidence' ./cmd/factory/mergetest`; then `make check`. By hand: `bin/factory evidence T-120` in this worktree with `commands.mutants` unset prints today's header (AC-1).
- Stage 2: `go test -count=1 ./tools/mutants ./tools/process`; by hand, `go run ./tools/mutants -base $(git merge-base HEAD origin/main) -max 10 -out $(mktemp -d)` in this worktree lists patches that each `git apply --check`; `bin/factory evidence T-120 --config .claude/factory.yml` (the branch's adapter, since the engine reads the base's) prints a `Mutants` column with tried above 0 on T-120's rows, and its wall time, which the build records in the pull request's ship notes beside the plan's estimate.
- Stage 3: `go test ./steps -update`, `go test -count=1 ./steps ./internal/brief`, `go test -count=1 -run TestMutants ./cmd/factory/mergetest`; by hand, `bin/factory brief T-120 --step judge-tests --config .claude/factory.yml | grep Mutants`.
- Every stage: `make check` before the commit that ends it.

## For the build session

- The engine reads `.claude/factory.yml` from `origin/main`: until stage 2 merges, `factory evidence T-120` on this branch prints no `Mutants` column unless run with `--config .claude/factory.yml`. The tests judge's evidence on this branch will show no column for that reason; say so in the ship notes rather than reading it as a failure of AC-5 (AC-5's test runs a fixture with this repository's lines, not the base's adapter).
- `git apply` refuses a zero-context hunk without `--unidiff-zero`; the contract says `git apply`, so the mutator writes three lines of context. A file whose last line has no newline needs `\ No newline at end of file` after it in the patch.
- `{out}` from `os.MkdirTemp` sits under `$TMPDIR`; a `TMPDIR` with a space fails `safe`, and the column then reads `not run (unsafe path)`. Write that into gotchas.md with the column.
- A mutant of `+` in a string concatenation (`"a" + b` → `"a" - b`) does not compile: AC-4's not-tried path is the common one in Go, not a corner. Test it in `tools/mutants`' AC-5 fixture if cheap.
- The scratch worktree is reset between mutants with `git reset -q --hard` and `git clean -fdq`, only in that scratch worktree, never in the item's: the item's worktree must be left as `dirtyWorktree` found it.
- Running mutants in a worktree of the head means a branch's own `tools/mutants` change runs: as the branch's tests do, and locked for the same reason. Name it in decision A's Consequences if a judge asks.
- Both `.claude/factory.yml` (stage 2) and `steps/judge-tests.md` (stage 3) are `checks:` paths: each needs a decision the branch adds that names it, or the pull request's `## Checks changed` reads `no decision`.
- `TestLogicalViewNamesTheModel` fails until `mutants_max` is named in the logical view; `TestDevelopmentViewNamesEveryPackage` until `tools/mutants` is in the package map.
- Stale doc: the development view's `factory evidence` row and the logical view's `commands` row say the tools run `test` and `test_build` "and no other"; stage 1 makes that `mutants` too.

## Read first

- `docs/architecture/logical-view.md#the-adapter`
- `docs/architecture/logical-view.md#for-the-next-milestones`
- `docs/architecture/development-view.md#commands-and-the-code-behind-them`
- `docs/architecture/development-view.md#for-the-next-milestones`
- `docs/architecture/scenarios/17.md`
- `docs/architecture/scenarios/BUG-033.md`
- `docs/gotchas.md#writing-tests`
- `docs/decisions/D-117.md`
