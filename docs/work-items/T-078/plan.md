# T-078 plan: `factory study-design` runs a session that writes the product's personas and journeys from its definition, without reading the code, on a branch the owner merges

## Owner questions

None.

## Answers taken

- **The loop's shape, the words, the directory and the formats** are D-140 §2 to §5 and D-141 §2, §3 (accepted). The step writes `<dir>/personas/<slug>.md` and `<dir>/journeys/J-<n>.md` in exactly D-141's formats; D-141 §6 says this step carries them, so no `factory new persona|journey` here.
- **The design session reads the definition and not the code** (D-140 §5.2, D-019 §4). It is told so and nothing fences it (design.md "No fences", D-001); the item's Notes draft it as the agent's choice and it goes into decision A below.
- **How a project step runs and is judged**: one session in the main checkout, rendered by `brief.Project`, judged only by what origin holds after a fetch, one run-log line, no retry (D-035 §2, D-050 §6). The runner, not the session, pushes and opens the pull request (D-096 §4). The step reuses all of it.
- **A dated branch for a step with no item id** is D-050 §2's answer for the retrospective; this step takes it as `docs/study-design-<date>` (decision B).
- **Inception and adoption writing first personas** and **a journeys judge** are out (D-140 "Not in M4", D-019 §5); the item's Scope says so. **Declaring `product:` in this repository's adapter** is T-082's, not this item's (D-141 §7: none until this item's step writes the first personas): this item adds only the `read_first` line for the step.
- **No owner question.** Every open call below is reversible inside the repository and touches neither scope nor safety nor privacy (D-005): model and effort, the branch name, how the prompt lists the base's files, where the no-product check sits, how "new or changed" is computed. Each is written as "(agent's choice)" in the decisions below.

## Facts

Checked against the code at `636d792`.

- `Runner.Retro` is the shape to copy: date from `r.now()` (`internal/runner/retro.go:38`, `:193-198`), branch and full ref (`:39-40`), fetch before reading (`:43`), files known on the branch and on the base before the session (`:46-63`), `brief.Project(e, "retro", "")` (`:64`), a date/branch line appended (`:69`), `r.claude(e.Adapter, r.Root, st, prompt, "", "retro")` in the main checkout (`:73`), the entry with `Item: "-"`, `Step: st.Step` (`:75`), the runner's `push` and `open-pr` tools (`:86-96`), fetch and compare again (`:97`, `:115-141`), `stuck` with one `r.record` and an error (`:101-104`), `advanced` with `Reached` (`:106-107`).
- `Runner.retros` lists paths at a full ref with `for-each-ref` then `ls-tree -r --name-only --end-of-options` (`internal/runner/retro.go:145-164`); a ref that does not exist holds none. It records paths only, not blobs: Retro cannot see a changed file, and this item must (AC-3 "or held differently").
- `brief.Project` renders a project step with `read_first` for `all` and the step's own name (`internal/brief/brief.go:554-606`, `readList` at `:575`, `ReadFirst.For(step)` at `:393-394`), copying `path#heading` sections from the base (`:579-592`). So `read_first: {study-design: [...]}` reaches the prompt with no code change (AC-2's third clause).
- `brief.ProjectCommand` defaults to `"factory " + step` (`internal/brief/brief.go:537-547`): `factory brief <ID> --step study-design` already says "run factory study-design" with no change.
- A `read_first` key that names no step is kept and never read (`internal/adapter/adapter.go:739-757`): the adapter line can merge before or with the command.
- `adapter.Product` is a pointer, nil when `product:` is absent or bare (`internal/adapter/adapter.go:116-129`); `Product.Dir` is cleaned and validated by `checkProduct`.
- `product.Load(cat, ref, dir)` reads at any ref through a `gitcat.Reader` (`internal/product/product.go:70`); it returns every fault at once as `<dir> at <ref>:\n<path>: <fault>…`, sorted (`:180-182`), each fault naming its file (`:79`). It reads only regular `.md` files directly under `personas/` and `journeys/` not starting with `_` (`:207-220`). This is the check `factory journeys` runs at the base (`cmd/factory/internal/cli/journeys.go:31-40`), so calling it at the branch's ref is AC-3's "no fault `factory journeys` reports".
- `factory journeys` with no `product:` prints `notDeclared` and exits **0** (`cmd/factory/internal/cli/journeys.go:16`, `:22-27`); AC-4 wants `study-design` to exit **non-zero** with the same fact. Reuse the sentence, not the exit.
- `factory` commands are listed in `cli.Commands` (`cmd/factory/internal/cli/cli.go:97`) and `Usages` (`:481`, `:491`); `retro` is dispatched after the engine, `withPlugin` first (`:242-257`). `help_test.go` reads both lists, so a command missing from either fails there.
- A project step needs no `from`/`to`; it needs `step`, `skill`, `description`, `model`, and 3 to 8 judgment bullets (`steps/steps.go:131-137`). A project skill is the body plus the judgment (`steps/steps.go:284-290`).
- `TestSkillsInSync` holds a subtest per project step's criterion through `checkGenerated` (`steps/steps_test.go:45-50`), which also checks one byte off and a missing skill.
- `steps/locked_test.go:10-16` renders every step with `Ctx.Runner: true` and fails on a forge command: the step's push/PR sentence needs the `{{if .Runner}}…{{else}}…{{end}}` pair `steps/retro.md:64-72` uses.
- The architecture test fails when a step is not named in `docs/architecture/logical-view.md` (`tools/process/architecture_test.go:99-102`); the step list is `docs/architecture/logical-view.md:140` and the skill list `:144`.
- **Where the item departs from accepted text.** D-141 §5 says "`factory status`, the states and the runner never read the directory", and the T-077 scenario's Guarantees say the same (`docs/architecture/scenarios/T-077.md`, "Guarantees"); `docs/architecture/development-view.md:55` says "only `cmd/factory/internal/cli` imports" `internal/product`. The item's Notes have the runner call `product.Load` at the branch. That is a departure: decision B supersedes D-141 §5 in that one clause (the runner reads it to judge this step's session, never as state or a route), and stage 2 fixes the scenario and the view.
- `.claude/factory.yml` is in this repository's `checks:` (`.claude/factory.yml`, the `checks:` line), so the `read_first` edit is reported under `## Checks changed` and needs a decision the branch adds that names `.claude/factory.yml` (gotchas, "`checks:` is read from the base"). Decision B names it.
- The runner's fakes for a project step: `fakeRetro` and `TestRetroReadsANewFile` (`internal/runner/retro_test.go:19-41`) with `bugRepo`, a fixed `Now` and `Forge: "none"`; the real binary's: `retroFake`, `plugBuild`, `plugEnv`, `plugPlugin`, `plugRun` (`cmd/factory/mergetest/retro_test.go:16-60`). `mergetest` is where `retro`'s command test lives (`docs/architecture/development-view.md:50`).
- The process view lists project commands in its table (`docs/architecture/process-view.md:15`), describes `retro` under `## Filing` (`:191`) and its failure row (`:206`) and the no-plugin row (`:209`).

## Stages

### Stage 1: the step and its skill (AC-1)

Adds `steps/study-design.md`: `step: study-design`, `skill: sf-study-design`, `scope: project`, `model: opus`, `effort: high`, `source: T-078; D-140 §2, §5; D-141 §2, §3; D-019 §4`, and the judgment bullets of decision A (at most 8). The body, modelled on `steps/retro.md`:

1. Read the product definition the brief's `## Read first` names, and the personas and journeys the brief lists from the base. Do not open the code, the tests, `docs/architecture/` or the design doc; if the definition is silent on something, say so in the report rather than look it up.
2. A worktree of its own: `git fetch`, then `git worktree add --no-track -B docs/study-design-<date> <dir outside the checkout> <start>`, `<start>` being `origin/docs/study-design-<date>` when it exists, else `{{.Base}}`.
3. Write personas and journeys under the product directory the brief names, in D-141's formats, spelled out in the step (frontmatter fields, `E-n [outcome] …` / `E-n [experience] …`, `J-<n>` ids, body in the persona's words with no command, path or click).
4. On a directory that already holds some: keep ids, add journeys for capabilities the definition gained, and list in the report each expectation changed (T-080 does not compare a changed one with the last study).
5. Commit `docs(study-design): <date>`; `{{if .Runner}}` the runner pushes and opens the pull request `{{else}}` push and open it (`gh pr create`) `{{end}}`; never the base. Remove the worktree. Report the files written and the expectations changed.

Generates `skills/sf-study-design/SKILL.md` (`go test ./steps -update`). Adds the subtest `T-078 AC-1: skills/sf-study-design/SKILL.md is generated from steps/study-design.md, and go test ./steps fails when they differ` to `TestSkillsInSync` (`steps/steps_test.go`), calling `checkGenerated(t, "study-design", "sf-study-design")`. Names the step and skill in `docs/architecture/logical-view.md:140` and `:144`. Writes decision A.

How the test reaches the system: `go test ./steps` reads the real step file and the real skill on disk.

Leaves alone: the runner, the CLI, the adapter. `factory brief` of an item with `--step study-design` already refuses it as a project step naming `factory study-design`; until stage 2 that command does not exist, which is acceptable for one merge and says so in the stage's commit.

### Stage 2: `factory study-design` (AC-2, AC-3, AC-4, AC-5)

Adds `internal/runner/studydesign.go`: `func (r *Runner) StudyDesign() ([]string, error)`, in `Retro`'s shape:

1. `e := r.Engine()`; `e.Adapter.Product == nil` returns `runner.ErrNoProduct` (`no product directory is declared: the adapter has no product:`) before any fetch or session (AC-4).
2. `day := r.now()`, `branch := "docs/study-design-" + day`, `ref := "refs/remotes/origin/" + branch`; fetch.
3. `known`: for each of `ref` and `e.Adapter.Base` (a full ref, gotchas), the set of `(path, blob)` under `<dir>/personas/` and `<dir>/journeys/`, from `git ls-tree --end-of-options <ref> -- <dir>/personas/ <dir>/journeys/` (non-recursive), regular `.md` files not starting with `_`, the filter of `product.files` (`internal/product/product.go:213-220`). A new helper `designFiles(ref, dir) (map[string]string, error)` (path → blob; a missing ref holds none, as `retros` does).
4. The prompt: `brief.Project(e, "study-design", "")`, then the `<date>`/branch line as Retro's `:69`, then `## The product directory` naming `<dir>` and, from `product.Load` at the base through `gitcat.New(r.Root)`: one line per persona (`id`, name, path) and per journey (`id`, title, personas, expectation count, path), or the line `runner.NoDesign` (`The base holds no persona and no journey under <dir>: this run writes the first.`). When the base's `Load` reports faults, the paths from `designFiles(base)` are listed instead, followed by the faults fenced (`brief.Fence`), with the sentence that the run fixes them (AC-2).
5. `r.claude(e.Adapter, r.Root, st, prompt, "", "study-design")`; entry `Item: "-"`, `Step: st.Step`; push and open-pr as Retro `:86-96`.
6. Fetch; `after := designFiles(ref)`; also re-read the base's (a design merged while it ran is not this session's). A path is **this session's** when its blob at `ref` after is neither its blob at the base (before or after the fetch) nor its blob at `ref` before. None: `stuck`, `no new or changed persona or journey under <dir> on origin/<branch>` (AC-3, AC-5). Some: `product.Load(cat, ref, dir)` at the branch; an error is `stuck` with Load's text, which names each file and fault (AC-3). Else `advanced`, `Reached: "study-design"`, return the paths sorted.

CLI (`cmd/factory/internal/cli/cli.go`): `study-design` in `Commands` and `Usages` (`usage: factory study-design`), dispatched beside `retro` after the engine: no argument; `a.Product == nil` returns `runner.ErrNoProduct` before `withPlugin` (so the message does not depend on a plugin, and no session starts); then `withPlugin`, `r.StudyDesign()`, print each path. `factory journeys` keeps its own exit 0 (D-141 §5).

Adapter: `.claude/factory.yml` gains `read_first: study-design: [docs/vision.md]` (the item's Scope). Not `product:` (T-082).

Docs, same commit (D-008): `docs/architecture/process-view.md` (a table row beside `:15`, a paragraph after `:191`, a failure row beside `:206`, `study-design` in the no-plugin row `:209` and the "write no start line" limit); `docs/architecture/development-view.md` (`:55` `internal/product` imported by `internal/runner` too; a `factory study-design` row beside `:128`; `mergetest` holds `study-design` at `:50`; the `Personas and journeys` test row `:170`); `docs/architecture/logical-view.md` (the run-log paragraph: a study design's line is `item` `-`, `step` `study-design`; the Personas and journeys paragraph `:205`: "Nothing else reads the directory" becomes "nothing but `factory study-design`'s check of its own session"); `docs/architecture/scenarios/T-077.md` Guarantees likewise; a new `docs/architecture/scenarios/T-078.md`; decision B; the traps under "For the build session" into `docs/gotchas.md`.

Tests, and how each reaches the system:

- `internal/runner/studydesign_test.go`, `TestStudyDesign`, a fake `claude` in `fakeRetro`'s shape (`internal/runner/retro_test.go:19`) on `bugRepo` with `product: {dir: docs/product}`, a fixed `Now` and `Forge: "none"`; the runner's real push reaches the bare origin. Modes: `new` (a persona and J-01, pushed), `nothing`, `local` (committed, never pushed), `fault` (J-01 names a persona with no file), `edit` (changes J-01 the base holds), `same` (rewrites the branch's file to the bytes it held), `second` (adds J-02 beside a branch pushed earlier from another clone).
  - `T-078 AC-3: factory study-design succeeds only when origin's docs/study-design-<date> holds a new or changed persona or journey with no fault, and is stuck naming the file and the fault otherwise, with one run-log line`: `new` and `edit` succeed, returning their paths, run log `-` `study-design` `advanced`; `nothing`, `local` and `fault` return an error, the last naming `docs/product/journeys/J-01.md` and `persona "…" has no file`, each one line `stuck`.
  - `T-078 AC-5: a second run the same day succeeds only on its own change`: with the branch pushed earlier holding J-01, `same` is stuck though the branch differs from the base; `second` succeeds returning only J-02.
- `cmd/factory/mergetest/studydesign_test.go` (helpers named `design*`, per the development view's naming rule), the real binary with `plugBuild`/`plugEnv`/`plugPlugin` and a fake `claude` that writes its prompt to a file and exits:
  - `T-078 AC-2: the prompt factory study-design gives names the product directory, lists the base's personas and journeys or says there are none, and names read_first for study-design`: a clone whose adapter has `product: {dir: docs/product}` and `read_first: {study-design: [docs/vision.md]}`; once with the base holding a persona and J-01 (the prompt holds `docs/product`, the persona's id and `J-01`), once with none (the prompt holds `runner.NoDesign`'s text); both hold `` - `docs/vision.md` `` under `## Read first`. The command exits 1 (the fake wrote nothing), which the test expects.
  - `T-078 AC-4: with no product: factory study-design exits non-zero saying so and starts no session`: exit non-zero, stderr holds `no product directory is declared`, the fake's prompt file does not exist.

Leaves alone: `factory journeys` (no ref flag, item Notes), `factory run` (never runs it, D-140 §2), the engine's states.

## Decisions to record

**Decision A (stage 1): `sf-study-design` is a project step, opus at high effort, whose judgment says what a persona and a journey owe and that nothing comes from the code; nothing fences the session**

Context: D-140 §2 names `sf-study-design`; §5.1 and §5.2 make a study controlled only if its expectations come from the product definition, before any walk, from a session that has not read the code (as D-019 §4's holdout author). D-141 §2, §3 fix the formats and §6 puts them in this step.

Decision:
1. `steps/study-design.md` is `scope: project`, `sf-study-design`, `opus` at `high` effort, as inception: it reads a definition and decides what the product owes its users (agent's choice). A repository lowers it with `models: {study-design: …}`.
2. Its judgment bullets (agent's choice): each persona is a stakeholder the product definition names, with what they know and do not know; each journey is one task a persona came to do, in their words, with no command, path or click; each journey has one to five expectations, each a single thing an outsider can observe, `[outcome]` when the product's data can show it and `[experience]` when only the walk's record can; the set covers every capability the definition lists before it covers one twice; a run on a directory that already holds journeys keeps their ids and names each expectation it changed; nothing was learned from the code, the tests or the architecture docs; nothing reaches the base but by the owner's merge.
3. The session is told what to read and what not to; nothing fences it (design.md "No fences", D-001). The stage a walk runs in keeps the source from a walker (T-079); a designer is kept honest by its brief and by the owner reading its pull request (agent's choice).

Consequences: the formats live in the step's text and in `internal/product`; a format change edits both. Supersedes: nothing.

**Decision B (stage 2): `factory study-design` runs the step in the main checkout and is judged by a new or changed persona or journey, with no fault, on origin's `docs/study-design-<date>`; the runner reads the product directory for that check only**

Context: D-050 §6 judges a retrospective by a new file on a dated branch. A design's run often revises files that exist, so a new path is not enough; and its files have faults `product.Load` can name. D-141 §5 says the runner never reads the product directory.

Decision:
1. `factory study-design` (`runner.StudyDesign`) refuses, exit non-zero, before any session, when the adapter has no `product:` (unlike `factory journeys`, which exits 0: there is nothing for a design to write into).
2. The branch is `docs/study-design-<date>`, `<date>` the local day the command runs, from the base or from that branch when it exists; the runner pushes it and opens its pull request (D-096 §4) for the owner to merge (agent's choice).
3. The prompt is `brief.Project`'s, then the date and branch, then the product directory and the personas and journeys `product.Load` reads at the base, or a line saying there are none; faults at the base are listed for the session to fix (agent's choice).
4. It succeeds only when, after a fetch, the branch holds a persona or journey file (a regular `.md` under `personas/` or `journeys/`, not starting with `_`) whose blob neither the base nor the branch before the session held at that path, and `product.Load` at the branch reports no fault. Anything else is stuck: one run-log line (`item -`, `step study-design`), the reason returned (Load's text names each file and fault), no retry, as D-035 and D-050. A second run the same day is judged against what the branch held before it.
5. The runner reads the product directory here, at the branch, to judge this step's session, as it lists a retrospective's files (D-050 §6). Nothing reads it as state, a row or a route (D-001). This supersedes D-141 §5's "the runner never read[s] the directory" in that one respect; the rest of §5 stands.
6. This repository's adapter gains `read_first: {study-design: [docs/vision.md]}` in `.claude/factory.yml`, the product definition the session reads (agent's choice). `product:` stays undeclared until T-082 (D-141 §7).

Consequences: `study-design` joins factory's own commands and shadows a tool of that name (D-012 §4). `internal/runner` imports `internal/product` and `internal/gitcat`. A design that edits only a template (`_…`) or a file outside `personas/` and `journeys/` is stuck. `factory run` never runs it (D-140 §2). Supersedes: D-141 §5, in part (the runner clause).

## Verification

- Stage 1: `go test ./steps -update` then `go test -count=1 ./steps ./tools/process`; the AC-1 subtest passes; edit one byte of `skills/sf-study-design/SKILL.md` by hand and see `go test ./steps` fail, then restore. `make check`.
- Stage 2: `go test -count=1 ./internal/runner -run 'TestStudyDesign'`, `go test -count=1 ./cmd/factory/mergetest -run 'TestStudyDesign'`, `go test -count=1 ./cmd/factory -run Help`, `go test -count=1 ./tools/process`; then `make check`.
- Manual (stage 2): `bin/factory study-design` in this repository exits non-zero with `no product directory is declared` and writes no run-log line (no `product:` here yet). `bin/factory brief T-078 --step study-design` says to run `factory study-design`. `bin/factory study-design --help` prints the usage and starts nothing (BUG-014).

## For the build session

- **D-141 §5 and the T-077 scenario say the runner never reads the product directory**, and `docs/architecture/development-view.md:55` says only the CLI imports `internal/product`. Stage 2 changes all three in the commit that adds the runner's read, with decision B superseding D-141 §5's clause; leaving one stale is the trap `make check` will not catch.
- **`Runner.retros` compares paths, not blobs.** Copying it makes a run that edits an existing journey read stuck. Compare `(path, blob)` from `ls-tree` (not `--name-only`).
- **Base is a full ref** (`refs/remotes/origin/main`, `state.New`): pass `e.Adapter.Base` as is to `ls-tree` and `product.Load`, never `origin/main`, and use `--end-of-options` as `retros` does.
- **Match `product.files`' filter exactly** (regular files, `.md`, no `_` prefix, not recursive). Otherwise a template edit or a file in a subdirectory counts as the session's change while `Load` never reads it.
- **`.claude/factory.yml` is a check**: the `read_first` line shows under `## Checks changed` and needs decision B, added on the branch, to name `.claude/factory.yml`; under `merge: self` the owner judge judges it on the branch, before the tests judge (gotchas, "Under `merge: self` a decision an item's branch adds").
- **The step's push sentence must branch on `{{if .Runner}}`**, or `steps/locked_test.go` fails on a `gh`/`git push` in a runner's brief.
- **`study-design` in `cli.Commands` needs a `Usages` entry** or `cmd/factory/help_test.go` fails.
- **The mergetest AC-2 fake writes nothing, so the command exits 1**; assert on the prompt file and expect the error, as `TestRetroCommand`'s "nothing" mode does. A fake that does write must use `date +%F`, the local day, as `retroFake` does, or the runner's check looks at another branch.
- **D-141 §7**: do not add `product:` to `.claude/factory.yml` here; T-082 declares it once the first personas exist.
- The architecture views to touch are listed in stage 2; `tools/process` fails on a step the logical view does not name (stage 1) and on a scenario test name that is not a real `t.Run` (stage 2's new scenario).

## Read first

- `docs/architecture/scenarios/27.md`
- `docs/architecture/scenarios/T-077.md`
- `docs/architecture/process-view.md#filing`
- `docs/architecture/process-view.md#for-the-next-milestones`
- `docs/architecture/development-view.md`
- `docs/architecture/logical-view.md#personas-and-journeys`
- `docs/decisions/D-140.md`
- `docs/decisions/D-141.md`
- `docs/decisions/D-050.md`
- `docs/gotchas.md#the-engine-reads-git-not-your-checkout`
