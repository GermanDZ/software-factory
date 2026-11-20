# T-044 plan: The adapter names the paths that judge a change, and factory evidence, factory pr and the tests judge report a branch that changes them, so a change cannot quietly weaken the checks that judge it

## Owner questions

None.

## Answers taken

- **A report and a rubric line, never a gate** (D-001, D-005 §5, D-021 §4). The `Checks changed` section never changes `evidence`'s exit code, never makes `pr`'s pull request a draft, and never refuses. Only the tests judge's verdict routes the item, as today. The item's Scope says so, and its Notes draft it as the agent's choice; D-117 below records it.
- **The diff is against the merge-base** (D-028 §1, D-046 §1): `git diff <base>...<head>`, the comparison `hasWork` and `pr`'s Decisions section already make. A base merge brings nothing into it, and the body stays the same from one `pr` run to the next (D-024 §2).
- **"The decisions the branch adds" are `Engine.BranchDecisions`** (D-046, D-071 §3): the `A` entries under the decisions directory against the merge-base, `D-NNN.md` only, `judgments/` aside. A decision the branch only edits does not explain a change to a check (agent's choice, in D-117 §4).
- **The adapter is read from the base** (D-010). A branch that adds or edits `checks:` changes nothing until it merges, so a branch cannot drop its own paths from the list. That is why `.claude/factory.yml` is itself one of this repository's checks.
- **No timeout, no redaction, no CI.** Nothing here runs a command. It only reads git (D-021, D-022).

## Facts

- `Adapter.Bookkeeping` (`internal/adapter/adapter.go:80-86`) is the model for a list of repository-relative paths, and `checkBookkeeping` (`adapter.go:117-136`) is the model for refusing one. It refuses an empty or `.` entry, spaces around one, an absolute one (`path.IsAbs || filepath.IsAbs`) and one holding `..`, with messages `<name>: bookkeeping entry "<e>" is absolute: …` and `… holds ..: …`. `Parse` calls it after `defaults()` (`adapter.go:262-275`). Every caller, `FromBase`, `AtRef`, `Load` and `--config`, goes through `Parse`, so `factory status` exits non-zero on a bad entry. T-042 AC-5 proves that from the base and from `--config` (`cmd/factory/statustest/bookkeeping_test.go:12-54`).
- Bookkeeping entries are literal (`:(exclude,literal)`, `adapter.go:96`) and take no globs (`docs/architecture/logical-view.md:186`). AC-4's own list holds a glob, `steps/judge-*.md`, so `checks` entries must be read with `:(glob)` magic. Checked in this checkout: `git ls-files -- ':(glob)tools/process/'` lists the files under the directory, `':(glob)tools/process'` does too, and `':(glob)steps/judge-*.md'` lists the four judge steps.
- `evidence.Run` (`internal/tools/evidence.go:29-61`) has two paths. The branch path runs in the item's worktree. The merged path, taken when `Vars.Branch == ""` and the base says `done`, reads the base's tip in a scratch worktree (`evidence.go:31-41`, D-089). It prints `ev.Markdown()` (`evidence.go:54`), and the exit comes only from `ev.NotPassing()` (`evidence.go:57-59`).
- `Evidence.Markdown` (`evidence.go:144-169`) is also the body of `pr`'s `## Evidence` section (`internal/tools/pr.go:101`). A `Checks changed` part added inside `Markdown` would therefore land inside `## Evidence` in the pull request, not as its own section.
- `pr.Run` builds the body in fixed order: template, ship notes, `Closes #n`, then `## Decisions`, `## Evidence`, `## Gate`, `## Smoke`, `## Tests judge`, `## Not checked` (`pr.go:65-101`). `Draft` is `!gateOK || !smokeOK || !testsOK || ev.NotPassing() > 0` (`pr.go:109`). `decisionsSection` diffs `a.Base+"..."+head` under the decisions directory (`pr.go:464-524`, D-046). It names no sha, so the body stays stable (D-024 §2).
- `Engine.BranchDecisions(ref)` (`internal/state/branchdecisions.go:39-61`) lists the decisions a ref adds (`--diff-filter=A`, merge-base) with their path, blob and status, reading the text with `e.Show(ref, p)`. An empty decisions dir or ref returns nil.
- `Engine.hasWork` (`internal/state/state.go:1621-1635`) is the merge-base diff D-028 names. It runs git in `e.Root`, as every engine read does. A worktree's `HEAD` sha is readable there, since worktrees share the object store, which `pr`'s `env.Engine.OnlyItemsChangedSince(rec.SHA, head)` already relies on (`pr.go:183`).
- `brief.Build` (`internal/brief/brief.go:60-321`) adds a part of the brief only when the step's `reads` name it (`wants`, `brief.go:607`), and closes it with `mark(name)` so `Brief.Parts` measures it. `earlier` is the latest such part (`brief.go:172-175`). The brief reads the item's ref from `e.Ref(id)` (`brief.go:95`). The logical view names this as the extension point: "A part of the brief: a new `reads` key and a block in `brief.Build` guarded by `wants`, closed with `mark(name)`" (`docs/architecture/logical-view.md`, "Extension points in the model").
- `steps/judge-tests.md:11` reads `[item, plan, decisions, read_first, earlier, tried]`. Its diff checks are at `steps/judge-tests.md:83-88`, and it already runs `{{tool "evidence"}}` first (`judge-tests.md:34`), so the judge also sees the evidence's section.
- A step body is a Go template over `steps.Ctx` (`steps/steps.go:142-174`, `Render` at `:181-201`, `missingkey=error`). The brief fills Ctx from the adapter in `brief.Ctx` (`internal/brief/brief.go:555-588`). A skill fills it from `steps.SkillCtx` (`steps/steps.go:205-221`). `Step.Hash` is the step file's blob id (`steps/steps.go:61-65, 92`), and the judge brief prints it as `step_hash` (D-112). Any edit to `steps/judge-tests.md` therefore changes that one line of the brief, with or without `checks:`, and every release changes `release:`.
- `tools/process/architecture_test.go:98-120` fails when an adapter field (`yamlFields(adapter.Adapter{})`) is not named in the logical view. A new `checks` field needs its row in the adapter table (`docs/architecture/logical-view.md:164-189`). T-042 also named its field in `examples/studiolo.factory.yml`, `steps/inception.md`, `docs/design.md` and `docs/architecture/development-view.md` (grep `bookkeeping`).
- This repository's adapter (`.claude/factory.yml`) names no `checks:` today. `tools/process/bookkeeping_test.go:13-27` shows how a test reads this repository's own adapter (`adapter.Load(filepath.Join(root, ".claude/factory.yml"))`).
- Fixtures to reuse: `shipEvidenceRepoOn` (`cmd/factory/mergetest/evidence_test.go:24-45`, a claimed T-1 whose base holds given files) and `TestEvidence` (`:56`); `shipPRRepoFiles` with extra adapter lines and base files (`cmd/factory/prtest/bookkeeping_test.go:15-20`); `cliRun` with `--config` (`cmd/factory/statustest/bookkeeping_test.go:21-28`); `factory brief T-1 --step <s>` through `cliOK`/`shipRun` (`cmd/factory/statustest/brief_test.go:49`, `cmd/factory/prtest/review_threads_test.go:306`).
- The item's claim checks out against the code. The gate runs the branch's own `make check` in the worktree (D-021 §2, `internal/tools/gate.go`), and nothing reads or reports which of the branch's paths are the gate's own machinery. The landscape table names this gap already (`docs/landscape.md:180`).

## Stages

Invariants kept (logical view, "Invariants a change must not break"): a tool's output enters the model only as files or text the engine reads, never as stored state. No new state: `Engine.Of` is untouched and nothing routes on the section. The engine adds no gate (D-001). Extension points used: "An adapter field" (`adapter.Adapter`, `defaults()`, the logical view's table, `examples/*.yml`, the inception step) and "A part of the brief" (a `reads` key `checks`, a `wants`-guarded block, `mark("checks")`).

### Stage 1: the `checks:` field, its refusal, the changed checks, and `factory evidence`'s section (AC-1, AC-5)

Adds:
- `Adapter.Checks []string` (`yaml:"checks"`) and `checkChecks(name)`, called from `Parse` after `checkBookkeeping`. It refuses empty or `.`, spaces around an entry, absolute, `..`, and a leading `:` (pathspec magic of its own). It keeps each entry cleaned, with a trailing `/` kept off.
- `Adapter.ChecksPathspec()`, which returns `"--"` then `":(glob)"+entry` for each entry.
- `Engine.ChecksChanged(ref string) ([]CheckChange, error)` in a new `internal/state/checks.go`. It runs `git diff --no-renames --numstat -z <base>...<ref> <ChecksPathspec>` and returns `CheckChange{Path string; Added, Removed int; Binary bool}`, sorted by path. With no checks it returns nil and runs no git. A git error is returned, and its callers print a fixed sentence (stage 2's rule, D-046 §5).
- A `Checks changed` renderer in `internal/tools/checks.go`: `checksMarkdown(changes []state.CheckChange, named map[string][]string) string`. It writes `## Checks changed`, a fixed sentence naming the adapter's `checks:`, then one line per path, `` - `path`: +A −R `` (`binary` for a binary file). Lines have no sha and no date. With `named != nil` each line ends with `: D-NNN, D-MMM` or `: no decision` (stage 2).
- `evidence.Run`, on the branch path only, calls `ChecksChanged(sha)` after the table and prints the section after `ev.Markdown()` when it is non-empty. `Evidence.Markdown` itself is left alone, so `pr`'s `## Evidence` is unchanged. The merged path prints no section (D-117 §5). The exit code still comes only from `NotPassing`.

Tests:
- AC-1: `cmd/factory/mergetest/checks_test.go`, `t.Run("T-044 AC-1: …")`. It builds a fixture through `shipEvidenceRepoOn` whose adapter adds `checks: [Makefile, tools/process/]` and whose base holds `tools/process/conformance_test.go`. The branch edits that file (2 lines added, 1 removed), and the test runs the real `factory evidence T-1` binary. It asserts stdout holds `## Checks changed` and `` `tools/process/conformance_test.go`: +2 −1 ``, and that the exit code equals the same branch's exit with `checks:` removed. It runs once with a passing row and once with a failing row. On a second branch that changes only a non-listed file, the test asserts no `## Checks changed` in stdout.
- AC-5: `cmd/factory/statustest/checks_test.go`, `t.Run("T-044 AC-5: …")`. It mirrors T-042 AC-5: `cliRun` with `--config` for `/etc/x`, `../x`, `docs/../../x`, and from the base's own adapter with no `--config`. It asserts a non-zero exit and that stderr names `checks entry "<e>"` and `is absolute` / `holds ..`, and that a good entry is accepted.
- Unit tests in `internal/adapter/checks_test.go` (the parse rules, the pathspec) and `internal/state/checks_test.go` (numstat parsing over a gitfixture repo, a binary file, a merge of the base not counted).

Docs in the same commit:
- the logical view's adapter table (`checks` row: glob pathspecs, never routes, D-117);
- the development view's `factory evidence` row;
- `examples/studiolo.factory.yml` (commented example);
- `steps/inception.md`, only if it lists adapter fields as it does `bookkeeping` (then `make skills`);
- a new scenario `docs/architecture/scenarios/T-044.md`;
- D-117 written as `proposed`.

Leaves alone: `Engine.Of`, `hasWork`, the gate, `Evidence.Markdown`, `pr`.

### Stage 2: `factory pr`'s section with the decisions that name each path (AC-2)

Changes `pr.Run`:
- It calls `ChecksChanged(head)`, and when there are changes, adds a `## Checks changed` section between `## Decisions` and `## Evidence`.
- It builds `named` from `env.Engine.BranchDecisions(head)`. A decision names a changed path when its text at head contains the path, or the `checks:` entry the path matched (the entry as written, and cleaned with and without a trailing `/`). For a glob entry, only the entry as written or the full path counts.
- With no decisions directory, every line reads `no decision`.
- A git error prints git's message to stderr and a fixed sentence in the section.
- The section never touches `Draft` and never refuses.

Tests:
- AC-2: `cmd/factory/prtest/checks_test.go`, `t.Run("T-044 AC-2: …")`. It uses `shipPRRepoFiles` with `checks: [Makefile, tools/process/]` and a base holding `Makefile` and `tools/process/conformance_test.go`. The branch changes both and adds `docs/decisions/D-9.md` whose text names `tools/process/conformance_test.go`. The test runs real `factory pr T-1` against the fake `gh` and reads the body it was handed (or `shipped.md` under `forge: none`). It asserts:
  - the body holds `## Checks changed` before `## Evidence`, with the conformance line ending `D-9` and the `Makefile` line ending `no decision`;
  - the pull request's draft flag equals the run with `checks:` removed;
  - a second run leaves the body byte-identical.

Leaves alone: the Decisions section, the evidence table, the gate status, the draft rule.

### Stage 3: the tests judge's brief, its step text, and this repository's checks (AC-3, AC-4)

Changes:
- `steps/judge-tests.md` adds `checks` to `reads`, and a paragraph under `{{if .Checks}}…{{end}}` in the "Then check the diff for" list. The paragraph says the adapter names the paths that judge a change, the brief lists the ones this branch changes under `## Checks changed`, and a change to a listed path that no decision the branch adds names is an `Important` finding naming the path. A change a decision names is judged on its reasons.
- `steps.Ctx` gains `Checks bool`, filled from `len(a.Checks) > 0` in `brief.Ctx`. `SkillCtx` sets it true, so the skill carries the paragraph, worded so a hand run reads `## Checks changed` from `factory brief $0 --step judge-tests`. `make skills`.
- `brief.Build` gets a block guarded by `wants(st, "checks")`, the item's ref not the base, and `len(a.Checks) > 0`. It computes `e.ChecksChanged(ref)` and, when non-empty, writes `## Checks changed`, one line per path as in stage 1 (counts, no decisions column), then `mark("checks")`. Place it after `earlier`, before `## The step`.
- `.claude/factory.yml` gets `checks: [Makefile, tools/process/, "steps/judge-*.md", .claude/factory.yml]` (quoted where YAML needs it).
- Update the logical view's brief paragraph (new part `checks`) and the scenario.

Tests:
- AC-3: `cmd/factory/prtest/checks_test.go` (or statustest), `t.Run("T-044 AC-3: …")`, on the stage-2 fixture branch. It runs real `factory brief T-1 --step judge-tests` and asserts:
  - exactly one `## Checks changed` heading, under which both changed paths appear;
  - the text holds the rule sentence ("no decision on the branch names" … "finding");
  - `--json`'s `parts` holds `checks`.
- AC-4, three parts:
  - `tools/process/checks_test.go`, `t.Run("T-044 AC-4: this repository's adapter names its gate's machinery as checks")`, loads `.claude/factory.yml` and asserts `Checks` holds exactly `Makefile`, `tools/process/`, `steps/judge-*.md`, `.claude/factory.yml`.
  - In the same cmd test file, `t.Run("T-044 AC-4: with no checks …")` runs `evidence`, `pr` and `brief --step judge-tests` on the same branch with the adapter's `checks:` removed. It asserts no `Checks changed` anywhere, no rule sentence, no `checks` part, and that evidence's stdout and pr's body are byte-equal to what the same binary produces with a `checks:` that names no changed path. The brief compares with the `step_hash:` and `release:` lines masked, since those name the step file and the binary (D-117 §6).
  - A unit test in `steps` asserts that rendering `judge-tests` with `Checks: false` equals the step rendered from the base's text, minus nothing. It is skipped if that proves brittle; the cmd test is the criterion's.

Leaves alone: every other step, the questions and spec judges, the owner judge's rubric.

## Decisions to record

### D-117 — A branch that changes the paths the adapter names as checks is reported in evidence, the pull request and the tests judge's brief, and the tests judge finds an unexplained change; nothing is gated

(Take the next free id with `factory next-id D` when writing it. D-117 was the next free id offline on 2026-11-20 and may be taken by then.)

**Date**: <build date>

**status**: proposed

**Context**: `factory gate` runs the branch's own `make check` (D-021 §2), so a branch can weaken the conformance tests, the gate target or a judge's rubric and pass the gate it changed. Under `merge: self` (D-071) no person reads the diff. The adapter already comes from the base (D-010), and the gate's machinery does not. T-044.

**Decision**:

1. **`checks:`** (agent's choice of name and form). It is a list of repository-relative paths in the adapter: a file, a directory covering what is under it, or a git glob (`steps/judge-*.md`). It is read as `:(glob)<entry>` pathspecs. `Parse` refuses an entry that is empty or `.`, has spaces around it, is absolute, holds `..` or starts with `:`, naming the entry and the rule, as for `bookkeeping` (D-109). An entry under `items_dir` is allowed. It is pointless, since `items_dir` is never work, but harmless.
2. **What changed** (agent's choice). The paths under `checks:` that `git diff --no-renames --numstat <base>...<head>` names, with their added and removed line counts (a binary file reads `binary`), sorted by path. This is the merge-base diff of D-028 and D-046, so a base merge brings nothing into it and the text names no sha.
3. **Where it is reported** (agent's choice):
   - `factory evidence` prints `## Checks changed` after its table.
   - `factory pr` puts the section between `## Decisions` and `## Evidence`.
   - The tests judge's brief carries it as a part of its own (`reads: checks`).
   - No section is printed when no listed path changed or the adapter names no `checks:`.
4. **Explained by a decision** (agent's choice). In the pull request, each path lists the decisions the branch adds (`Engine.BranchDecisions`: added `D-NNN.md` files against the merge-base) whose text at the head contains the path or the `checks:` entry it matched. Otherwise the path reads `no decision`. A decision the branch only edits does not count, since decisions are append-only (D-005 §4). Substring matching is crude, and the judge reads the decision's reasons.
5. **Merged evidence** (agent's choice). `factory evidence` of a merged item, read at the base's tip (D-089), prints no section: there is no branch against a merge-base to compare.
6. **Nothing gates** (D-001, D-005 §5). The section never changes `evidence`'s exit code, never makes the pull request a draft and never refuses. The tests judge's step says a change to a listed path that no decision on the branch names is an `Important` finding. A `fail` routes the build back as any finding does. With no `checks:`, evidence, pr and the brief print what they printed before. The exceptions are the judge brief's `step_hash` and `release` lines, which name the step file and the binary and change with any edit (D-112).
7. **This repository's checks** (agent's choice): `Makefile`, `tools/process/`, `steps/judge-*.md` and `.claude/factory.yml`. The adapter is read from the base (D-010), so a branch that edits `checks:` is itself reported, and its own edit takes effect only when it merges.

**Not taken, and why**:

- **Running the base's checks over the branch's code**: this is a different design (the item's Out), and it would refuse legitimate check changes.
- **Drafting the pull request on a check change**: that is a gate (D-001). The judge's finding is the route.
- **Literal paths only, as `bookkeeping`**: the item's own list holds `steps/judge-*.md`.

**Consequences**:
- A branch that changes a listed path needs a decision that names it, or the tests judge fails it.
- This item's own branch adds `checks:` and D-117 names those paths, so it reads explained once merged.
- A path named in a decision by its directory only (`tools/process/`) counts for every file under it.

**Supersedes**: nothing.

## Verification

- Stage 1:
  - `go test -count=1 ./internal/adapter ./internal/state ./internal/tools`, then `go test -count=1 -run 'Checks' ./cmd/factory/mergetest ./cmd/factory/statustest`.
  - By hand in this worktree: `bin/factory --config <tmp adapter with checks: [Makefile, tools/process/]> evidence T-044` after a commit touching `tools/process/`. It shows the section and the exit is unchanged. A `checks: [/etc/x]` adapter makes `bin/factory --config … status` exit 1 naming the entry.
- Stage 2: `go test -count=1 -run 'Checks' ./cmd/factory/prtest`. Read the generated body in the test's log for order (Decisions, Checks changed, Evidence).
- Stage 3:
  - `go test ./steps -update`, then `go test -count=1 ./steps ./internal/brief ./tools/process`, then `go test -count=1 -run 'Checks' ./cmd/factory/prtest ./cmd/factory/statustest`.
  - `bin/factory brief T-044 --step judge-tests --config .claude/factory.yml` on this branch lists `.claude/factory.yml` and `steps/judge-tests.md` under `## Checks changed`. Without `--config`, the base's adapter has no checks yet, so the section is absent.
- Each stage: `make check` before the stage's last commit.

## For the build session

- **`make next-id P=D` could not fetch from here** (no credentials): D-117 was counted from this clone only. Take the id again when writing the decision.
- **Don't put the section inside `Evidence.Markdown`**: `pr` embeds `ev.Markdown()` under `## Evidence` (`pr.go:101`), so the section would land in the wrong place and twice in the body. Print it from `evidence.Run` and `pr.Run` separately.
- **`Step.Hash` changes with any edit to `steps/judge-tests.md`**, so AC-4's "what they print at the base" cannot hold byte-for-byte for the judge brief. Compare with `step_hash:`/`release:` masked, and say so in D-117 §6 and in the test's comment.
- **Keep the judge-step paragraph under `{{if .Checks}}`** and add no `judgment:` bullet for it. Judgment bullets print in every brief, and AC-4 wants no checks text when the adapter names none.
- **`steps.Ctx` is built literally in tests** (`steps/locked_test.go:15`, `steps/buildstop_test.go:13`, `steps/steps_test.go:116,193,216,289,313`). A new `bool` field defaults to false and breaks none of them, but `missingkey=error` applies only to maps, so a typo'd `.Checks` fails at parse time, not silently.
- **The engine's git runs in `e.Root`.** Passing the worktree's `HEAD` sha to `Engine.ChecksChanged` works because worktrees share objects (as `OnlyItemsChangedSince` already does from `pr`). Pass the full sha, never a branch name the root may not have.
- **`:(glob)` pathspecs**: `*` does not cross `/`, and a directory entry with or without its trailing `/` matches what is under it (checked with `git ls-files`). `**` needs glob magic, which this gives.
- **Adding `checks:` to `.claude/factory.yml` changes nothing for the engine until it merges** (D-010, gotchas "The adapter is read from origin's default branch first"). To see it on the branch, pass `--config .claude/factory.yml`.
- **A new adapter field must be named in the logical view** or `tools/process/architecture_test.go:98-120` fails. T-042 also named its field in `examples/studiolo.factory.yml`, `steps/inception.md`, `docs/design.md` and the development view; follow that list.
- **A gotcha to add at build**, under "The engine reads git, not your checkout": "`checks:` is read from the base; a branch's own edit to it is reported, not obeyed."
- **`docs/landscape.md:180`** names T-044 as the gap. Once built, the row's "not taken" column should say what T-044 did.

## Read first

- `docs/architecture/logical-view.md#the-adapter`
- `docs/architecture/logical-view.md#steps-skills-and-briefs`
- `docs/architecture/logical-view.md#for-the-next-milestones`
- `docs/architecture/development-view.md#commands-and-the-code-behind-them`
- `docs/architecture/development-view.md#test-layers`
- `docs/architecture/scenarios/T-042.md`
- `docs/decisions/D-046.md`
- `docs/decisions/D-109.md`
- `docs/gotchas.md#the-engine-reads-git-not-your-checkout`
- `docs/gotchas.md#writing-tests`
