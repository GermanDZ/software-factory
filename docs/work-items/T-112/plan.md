# T-112 plan: factory verdict writes and commits the tests judge's verdict from the session's answer, so the judge session commits nothing

## Owner questions

None.

## Answers taken

- **No owner call.** Nothing here touches scope, money, safety, privacy, or anything outside the repository (D-005). The item's draft decisions and the calls below are the agent's choice. They are drafted under `## Decisions to record` for the build to write as one `proposed` decision, which the owner judge reviews (D-054, D-071 §3).
- **Tests judge first, later judges in their own items**: the item's Scope and its first draft decision (agent's choice).
- **The answer is a file, not the session's final message**: AC-1 names "the judge's answer as a JSON file", and the item's second draft decision allows either. The runner's after tools get only the id (`runTools`, `internal/runner/runner.go:681`), and the session's `Result` is not in `tools.Env`. A file needs no change to the runner and works the same by hand (agent's choice; see the decision draft).
- **Pushed after the judge** (`after: [verdict, push]`): the item's Scope and AC-3. This changes D-017 §6 ("does not push"), so the new decision names D-017 §6 and D-112 as superseded in part (D-005 §4, append-only).
- **Where each field comes from**: the item's last draft decision, checked against the code. One correction to its wording: `step_hash` is the hash of the step file *embedded in the binary*, not "as the base holds it" (Facts 6). The tool reuses the brief's sources: `steps.Get(...).Hash`, `release.String()`, and `Adapter.ModelFor` over the step's `model`/`effort`.
- **A change to `steps/judge-tests.md` is a `checks:` path** (`.claude/factory.yml:12`, D-117). The new decision names `steps/judge-tests.md` so the change is explained.

## Facts

1. The design's tool table already lists `verdict <ID> <judge>` ("the verdict file's frontmatter from the judge's output, with the sha"), and no built-in has that name: `docs/design.md:130`, `internal/tools/registry.go:161` (`builtIns`: noop, next-id, new, claim, done, gate, evidence, pr, push, open-pr, replies, merge, sweep).
2. Today the judge writes and commits the verdict and does not push. See `steps/judge-tests.md:118` ("Then write the verdict"), `:120-147` (the frontmatter example with `{{.StepHash}}` etc.), `:150-170` (finding-line rules) and `:172` ("Commit only that file as `docs({{.ID}}): tests judged`, and don't push"). The judgment bullets at `:18` (sha taken before review) and `:19` ("Only the verdict file changes, in one commit, not pushed") say the same. The step has no `before:`/`after:` (`steps/judge-tests.md:1-21`). D-017 §6 records "does not push" (`docs/decisions/D-017.md:18`).
3. The engine reads a verdict with `Engine.Verdict` (`internal/state/state.go:1449`) through `items.Frontmatter` (`internal/items/items.go:224`). `Findings` is every body line that starts with `- ` or `* ` after `TrimSpace` (`state.go:1466`). `Standing` drops a `no findings` line (`state.go:1481`). `Severity` reads a leading `Important|Nit|Pre-existing` word before a colon, optionally bold, and reads anything else as Important (`internal/state/severity.go:24`). So any `- ` line in a body table cell would turn into a finding, and a second line inside a finding is lost or becomes a finding of its own.
4. `factory state` on a refuted item prints the Important findings under "the build's job, its Important findings:", then the Nit and Pre-existing ones under "its Nit and Pre-existing findings: …" (`refutedNotes`, `internal/state/state.go:1760`, called from `tested`, `state.go:1502`). The Verdict struct has `judge, verdict, sha, step_hash, release, model, effort` plus the merge judge's `box`, `reason` (`state.go:1368`).
5. The runner runs a step's `after:` tools after every attempt, each as `tools.Run(reg, env, name, []string{id})`, with the id as the only argument, in process, on a fresh engine (`internal/runner/runner.go:517-521`, `:660-681`). They stop at the first failure. The state decides afterwards, and a failed after tool resumes the session with `retryPrompt`, which says "Fix what it names and commit." (`runner.go:768`).
6. A tool that takes anything other than one id needs `Args{Check, Known}` so that `tools.ItemTool` accepts it in a step's list (`internal/tools/registry.go:105-117`, `:257`; `gate`'s `checkGate` at `internal/tools/gate.go:46`, with `Known: true` at `:37`). `steps.CheckTools` checks `before`/`after` names in `go test ./steps` (`steps/steps.go:318`).
7. The brief resolves model and effort with `a.ModelFor(st.Step, st.Model, st.Effort)` (`internal/brief/brief.go:94`) and fills `StepHash, Release, Model, Effort` from `st.Hash, release.String(), st.Model, st.Effort` (`judgedBy`, `brief.go:677`). `st.Hash` is the git blob id of the step file *as embedded*, cut to 12 hex digits (`steps/steps.go:61-65`, `:92`), not the base's copy. `steps.Get` finds a step by name or skill (`steps/steps.go:103`). The runner passes the same resolved `st.Model` to `claude` (`runner.go:1710`), so a tool that resolves through `e.Adapter.ModelFor` writes what the session ran with. The one exception is the test-only `stepOverride` (`runner.go:361`).
8. `done` is the model for a tool that commits: `itemWorktree` requires a claiming branch and a registered worktree on that branch (`internal/tools/done.go:54`). It then commits with `git commit --quiet -m … -- <rel>` and never pushes (`done.go:25-46`). `push` pushes the branch `Engine.Ref` names without force, skips the push when the remote already has the head, and fetches (`internal/tools/push.go:21-66`). Other steps already list `after: [push]` (`steps/judge-spec.md:10`).
9. `dirtyWorktree` (BUG-035) makes `gate`, `pr` and `evidence` refuse untracked files that are not ignored (`internal/tools/git.go:284`). The judge runs `factory evidence` first (`steps/judge-tests.md:31-34`), so an answer left untracked would block the judge's next evidence run and the ship's gate. `.gitignore` ignores none of the items directory (`.gitignore:1-7`).
10. Tests pin the judge's current text. `internal/brief/brief_test.go:490-508` (T-009 AC-1) expects "`git rev-parse HEAD`", "`docs(T-7): tests judged`" and "don't push" in the judge's brief. `steps/locked_test.go:28` lists the steps whose runner text must say "the runner push", and `judge-tests` is not in that list. `steps/steps_test.go:245-280` checks that the judge's body still carries `agents/sf-ac-reviewer.md`'s four questions and three diff checks word for word.
11. `tools/judgeeval` runs `factory step` with the binary under test. Its fake judge writes `tests.md` itself and commits (`tools/judgeeval/judgeeval_test.go:84-92`, `tools/judgeeval/main.go:354`). The fixtures `factorytest.ShipVerdict` (`cmd/factory/internal/factorytest/ship.go:139`) and `statustest.verdictAt` (`cmd/factory/statustest/severity_test.go:31`) write verdicts by hand, which stays valid, since the file's form does not change.
12. `factory tools` is tested through the binary (`cmd/factory/claimtest/tools_test.go:309`, T-011 AC-4). A runner step through the binary with a fake `claude` that records origin's refs is in `cmd/factory/sessiontest/around_test.go:14-50`.
13. Docs that state the old flow: `docs/design.md:95` ("which the brief supplies and the judge copies"), `docs/architecture/logical-view.md:97` ("it commits the verdict file alone and does not push") and `docs/architecture/scenarios/T-039.md` ("The session copies them into its verdict").

## Stages

### Stage 1: the `verdict` tool (AC-1, AC-2, AC-4)

Adds `internal/tools/verdict.go`, a built-in `verdict` joining `builtIns` (`registry.go:161`):

- **Arguments.** `Args{Check: checkVerdict, Known: true, State: true, Usage: "<ID> [<judge>] [--answer <file>]", Summary: …}`. The judge, when given, must be `tests`. Any other judge is refused as "not yet" and names the item that would add it. When the judge is left out it defaults to `tests`, so the runner's `factory verdict <ID>` works (Facts 5).
- **The answer.** It is read from `--answer <file>`, else from `<worktree>/<items_dir>/<ID>/judgments/tests.answer.json`. The JSON is `{"verdict": "...", "body": "...", "findings": [{"severity": "...", "text": "..."}]}`, decoded with `DisallowUnknownFields`.
- **What it refuses.** Each refusal exits non-zero, names the fault, writes no verdict and makes no commit:
  - no answer file, unless the state is not `built` (the verdict already holds: the tool prints that and exits 0, so a hand-written verdict still lets `push` run);
  - JSON that does not parse, or has an unknown key;
  - a missing verdict, or one other than `pass` or `fail`;
  - a severity other than `Important`, `Nit` or `Pre-existing` (case-insensitive, written in its canonical case);
  - an empty finding text;
  - a body line whose `TrimSpace` starts with `- ` or `* `, named by its line number;
  - tracked files with uncommitted changes in the worktree (the sha would not be what the judge read).
- **What it writes.** In `itemWorktree(env)` (`done.go:54`) it writes `<items_dir>/<ID>/judgments/tests.md`:
  - The frontmatter, marshalled with yaml from a struct of its own, in this order: `judge: tests`, `verdict`, `sha` (the full `git rev-parse HEAD`), `step_hash` (`steps.Get("judge-tests").Hash`), `release` (`release.String()`), `model` and `effort` (`e.Adapter.ModelFor("judge-tests", st.Model, st.Effort)`).
  - A blank line, the body trimmed, a blank line, `## Findings`, a blank line.
  - One `- <Severity>: <text>` line per finding. The text has every run of whitespace, newlines included, collapsed to one space (`strings.Fields`), so each finding stays whole on its line. With no findings it writes `- no findings`, as today.
- **The commit.** `git add -- <rel>`, then `git commit --quiet -m "docs(<ID>): tests judged" -- <rel>`. It never pushes.
- **Removing the answer.** The default-path answer is removed once read, whether the tool writes or refuses, so nothing untracked is left for `evidence` or `gate` (Facts 9). An `--answer` file elsewhere is never removed.

Tests go in a new `cmd/factory/claimtest/verdict_test.go` (or the build's choice of command-test package), reaching the system through the in-process `factory` (`factorytest.Run`) on a fixture repository with a bare origin, a claimed and built item and its worktree. `factorytest.shipPRRepoFiles` up to its `work` commit is the shape; its `ShipVerdict` and `gate` steps are not needed.

- `T-112 AC-1`: `factory tools` (and `--json`) lists `verdict` as built-in. A `fail` answer through `factory verdict T-1 tests` gives:
  - `git show HEAD:<…>/tests.md` with those seven frontmatter keys, read back through `items.Frontmatter`;
  - the body before `## Findings` and one `- ` line per finding;
  - a `HEAD` commit `docs(T-1): tests judged` that touches only that path, whose parent is the `sha` in the frontmatter;
  - the default answer file gone.
- `T-112 AC-2`: the three-finding answer (Important text with a second line `Nit: …`, Nit text with a line `- …`, Pre-existing) gives three findings in `factory state T-1`'s output. The first comes after "its Important findings:", the other two after "its Nit and Pre-existing findings:", and there are no others.
- `T-112 AC-4`: one subtest per fault (no verdict; severity `Minor`; body line `- x`; body line `  * y`) exits non-zero with the fault named. The branch head is unchanged, and no `tests.md` exists in the worktree or at `HEAD`.

Unit tests of the answer check can live in `internal/tools/verdict_test.go`. They don't stand in for the command tests.

Docs in this stage:
- `docs/architecture/development-view.md`: the tools package's list, if it names the built-ins.
- `docs/design.md:130`: the tool is now there; say it reads the answer file.
- `docs/gotchas.md#steps-and-skills`: one bullet on the tool (where the answer goes, that it is removed, that the judge defaults to `tests`).
- The decision (see `## Decisions to record`), written with `bin/factory new decision` and `make next-id P=D`.

Left alone: `steps/judge-tests.md`, the runner and every other judge. After this stage the tool exists and nothing calls it.

### Stage 2: the tests judge answers, the runner writes and pushes (AC-3)

- `steps/judge-tests.md` frontmatter gets `after: [verdict, push]`. The judgment bullets at `:18-19` become "The sha is the head the judge reviewed: the judge commits nothing, so the tool's `HEAD` is that head." and "Only the answer file is written; the judge reviews, it does not build or commit."
- In the body, `:118-172` (the verdict template, the `step_hash` paragraph, the "`- ` for findings only" sentence, the `sha:` paragraph and the commit/push sentence) are replaced by:
  - the answer's path and its JSON shape;
  - that `body` holds the `## Criteria`, `## Earlier findings` and review-rules tables (rows start with `|`) and no `- `/`* ` lines;
  - the severity definitions and the fail-exactly-when-Important rule, kept word for word where `cmd/factory/statustest/severity_test.go:46` reads them;
  - `{{if .Runner}}` "the runner writes the verdict and pushes the branch after the session (you hold no credentials to push)", `{{else}}` run `{{tool "verdict"}}` then `{{tool "push"}}` `{{end}}`.
- The rubric copied from `sf-ac-reviewer` (`:84-115`) is not touched (Facts 10).
- `go test ./steps -update` regenerates `skills/sf-judge-tests/SKILL.md`.
- `steps/locked_test.go:28`: add `judge-tests` to the steps whose runner text says "the runner push".
- `internal/brief/brief_test.go:490-508`: expect the answer path and `factory verdict` instead of "`git rev-parse HEAD`", "`docs(T-7): tests judged`" and "don't push". Keep the AC-1 name and add no new criterion to it.
- `internal/runner/runner.go:768`: `retryPrompt`'s "Fix what it names and commit." also has to read right for a judge whose `verdict` tool failed. Make the sentence say "and write it again" when the failed tool is `verdict`, else as today. The last line of `retryPrompt`, "commit, and end your turn", is the same for every step and is left alone.
- `tools/judgeeval/judgeeval_test.go:84-92`: the fake judge writes the answer file instead of `tests.md` and commits nothing. Check that `tools/judgeeval`'s eval repositories have a remote the `push` after tool can reach, or that a failed push still leaves the verdict there for `ev.verdict` (it reads the branch, `main.go:356`). Run `go test ./tools/judgeeval`.
- Test `T-112 AC-3` goes in `cmd/factory/sessiontest/verdict_test.go` and reaches the system through `factory step T-1` in process, with a fake `claude` on PATH. The fake writes only `docs/work-items/T-1/judgments/tests.answer.json` (one run `pass`, one run `fail` with an Important finding) and commits nothing, on a built item with `judges: [tests]`, a bare origin and its worktree. The test asserts:
  - `factory state T-1` reads `verified`, then `refuted`;
  - the branch's head commit is `docs(T-1): tests judged` and is the only commit the session added;
  - `git ls-remote origin` names that head for the branch;
  - the run log's line has `verdict` and `push` tool runs, both `ok`.
- Docs: `docs/design.md:95` (the tool writes the four fields), `docs/architecture/logical-view.md:97` (who writes, commits and pushes the tests verdict), `docs/architecture/process-view.md#where-new-runtime-pieces-plug-in` (the tests judge's `after: [verdict, push]`) and `docs/architecture/scenarios/T-039.md` (the tests judge's fields come from the tool). Add a new scenario, `docs/architecture/scenarios/T-112.md`: the judge answers, the runner writes, commits and pushes. Update the gotchas entries that tell the judge how to shape its lines: the `Every - line of the verdict's body is read as a finding` sentence in `docs/gotchas.md#the-engine-reads-git-not-your-checkout` now holds for the `body` the tool refuses.
- The evidence names the `checks:` change, and the decision from stage 1 names `steps/judge-tests.md` (D-117 §4).

Left alone: the spec, questions, owner and merge judges, and the verdict's file form. Old verdicts still parse.

## Decisions to record

**D-NNN — `factory verdict` writes and commits the tests judge's verdict from a JSON answer the session leaves in the worktree, and the runner pushes it after the judge; the judge commits nothing**

- **Context.** T-112. The design names `verdict <ID> <judge>` (design.md's tool table), and nothing implements it. The tests judge writes its verdict file by hand. The engine reads that file as prose (`Verdict.Findings`: every `- ` line; `state.Severity`: a leading word), so the step carries format rules a session can break. The judge also holds the pen that commits. D-017 §6 has the judge commit and not push. D-112 has the judge copy `step_hash`, `release`, `model` and `effort` from its brief.
- **Decision.**
  1. **The tests judge first** (agent's choice). The tool takes `tests` only. The spec, questions, owner and merge judges keep writing their files until their own items move them, once this one has run for a release.
  2. **The answer is a file** (agent's choice). `<items_dir>/<ID>/judgments/tests.answer.json`, or `--answer <file>`, holds `verdict`, `body` (markdown) and `findings` (each `severity` and `text`). Unknown keys are refused. It is not the session's final message, because the runner's after tools get only the item's id and a person runs the tool the same way. The tool removes a default-path answer once it has read it, whether it writes or refuses, so no untracked file is left for `evidence` or the gate to refuse (BUG-035). A refusal's message names the fault, and the runner's retry hands it to the resumed session.
  3. **The tool checks the answer's form, never its judgment** (agent's choice, D-001). It refuses:
     - a missing verdict, or one other than `pass` or `fail`;
     - a severity other than `Important`, `Nit` or `Pre-existing`;
     - an empty finding;
     - a body line starting `- ` or `* ` after its indentation;
     - uncommitted changes to tracked files.

     It never checks that a `fail` has an Important finding or that a `pass` has none. That stays the judge's rubric.
  4. **Where the fields come from** (agent's choice, the brief's own sources, so a hand-run verdict matches a runner's):
     - `sha` is the worktree's `HEAD` when the tool runs. The judge commits nothing, so that is the head it reviewed.
     - `step_hash` is the embedded `judge-tests` step's `Hash`. This is the binary's copy, not the base's, as D-112 has it.
     - `release` is `release.String()`.
     - `model` and `effort` come from `Adapter.ModelFor` over the step's frontmatter.
  5. **The file's form is unchanged** (agent's choice). After the frontmatter come the body, then `## Findings` with one `- <Severity>: <text>` line per finding (whitespace collapsed to one line), or `- no findings`. Every verdict already written still parses.
  6. **The runner writes and pushes** (agent's choice). `steps/judge-tests.md` lists `after: [verdict, push]`. The tool commits `docs(<ID>): tests judged` in the item's worktree and pushes nothing itself. Run by hand, the skill runs `factory verdict` and `factory push`. A verdict the session commits by hand still reads: with no answer and the item no longer `built`, the tool says so and exits 0, and `push` runs.
  7. **This changes a check** (D-117 §4). It changes `steps/judge-tests.md`, a `checks:` path: the step loses the verdict's form rules and gains the answer's.
- **Not taken.**
  - The session's final message as the answer: it needs the runner to carry it into the tool's environment, and a hand run has none.
  - Validating fail/pass against severities: that is grading (D-001).
  - Taking `git commit` from the judge's allowed tools: a later item. This decision proves the commit is the tool's, not that the session cannot commit.
- **Consequences.**
  - A tests verdict on a branch is pushed once the judge ends, so a `refuted` branch's verdict is on origin before the build answers it.
  - `retryPrompt` tells a judge whose `verdict` failed to write the answer again.
  - `tools/judgeeval`'s fake judge writes the answer.
- **Supersedes.** In part: D-017 §6 (the judge commits the verdict and does not push), now that the tool commits and the runner pushes; and D-112's "the judge copies" for the tests judge, now that the tool writes the fields. Both stand for the other judges.

## Verification

- Stage 1:
  - `go test -count=1 ./internal/tools/... ./cmd/factory/claimtest/...` (or the package the build chooses), with the T-112 AC-1, AC-2 and AC-4 subtests named.
  - `bin/factory tools` lists `verdict  built-in`.
  - By hand, in a scratch clone with a built item: write an answer with a `- ` body line, run `bin/factory verdict <ID> tests`, and see exit 1 naming the line with no commit. Fix the answer and run again: one commit, and `bin/factory state <ID>` reads `refuted` or `verified`.
  - `make check TEST_P=8 TEST_PARALLEL=8`.
- Stage 2:
  - `go test -count=1 ./steps/... ./internal/brief/... ./internal/runner/... ./tools/judgeeval/... ./cmd/factory/sessiontest/...`, with the T-112 AC-3 subtest named.
  - `go test ./steps -update`, then `git diff skills/` shows only `sf-judge-tests` changed.
  - `bin/factory brief T-112 --step judge-tests` (on any built item) shows the answer's path and shape, no `step_hash:` template, and "the runner … pushes".
  - `make check`.
  - `bin/factory evidence <ID>` shows `## Checks changed` naming `steps/judge-tests.md`, explained by the new decision.

## For the build session

- **`git commit -- <path>` fails on an untracked path** ("pathspec did not match"): `git add -- <rel>` first, as `done` never needs to (its file is tracked).
- **The answer must not stay untracked.** `evidence`, `gate` and `pr` refuse untracked files (BUG-035, `internal/tools/git.go:284`), and the judge runs `factory evidence` first. Remove the default-path answer on every path through the tool, refusals included. Test that the file is gone after a refusal.
- **Write the frontmatter with yaml, not `fmt`.** `release.String()` can be a module version or `dev`, and a model id can carry characters that need quoting. Use a struct of the tool's own: `state.Verdict` has `box`/`reason` with no `omitempty` and would write them empty.
- **`Severity` reads `**Nit**:` and `nit:` as Nit** (`internal/state/severity.go:24`). The tool always writes the canonical word followed by `: `, so the text's own leading word never decides the severity (AC-2's `Nit:` inside an Important finding).
- **The runner calls an after tool with the id alone** (`runner.go:681`). That is why the judge argument defaults to `tests`. Put `Known: true` and a `Check` in `Args` or `tools.ItemTool` refuses `verdict` in `after:`, and `go test ./steps` fails through `CheckTools`.
- **`factory --help` lists each built-in's `Summary`** (T-105). Look for a help test that pins the list of built-ins (`cmd/factory/help_test.go`, `cmd/factory/claimtest/tools_test.go:309`) and add `verdict` there.
- **Stale docs this item makes wrong**, to fix in the stage that changes the behaviour:
  - `docs/design.md:95`, `:130`;
  - `docs/architecture/logical-view.md:97`;
  - `docs/architecture/scenarios/T-039.md`;
  - `docs/architecture/process-view.md`'s tests-judge row under "Where new runtime pieces plug in";
  - `docs/gotchas.md`'s "Every `- ` line of the verdict's body is read as a finding … the step puts them in a table" (still true of the file, now enforced on the answer's `body`).
- **D-017 and D-112 are accepted.** Do not edit their text. Name them under the new decision's Supersedes (in part), and mark each `superseded in part by D-NNN` only if process.md's §6 rule allows a partial mark on a status line. Otherwise leave them as they are, because the engine reads a decision's first `**status**:` line (T-097).
- **`retryPrompt`'s "commit" wording** (`runner.go:768`, `:770`) is written for steps that commit. Change only the tool-failure sentence for `verdict` (stage 2), and test it in `internal/runner` if a test of `retryPrompt` exists.

## Read first

- `docs/design.md#harness-tools-for-the-known-parts-d-007`
- `docs/design.md#judges-d-005`
- `docs/architecture/development-view.md#extension-points`
- `docs/architecture/process-view.md#where-new-runtime-pieces-plug-in`
- `docs/architecture/logical-view.md#work-items`
- `docs/architecture/scenarios/T-039.md`
- `docs/architecture/scenarios/T-041.md`
- `docs/decisions/D-017.md`
- `docs/decisions/D-112.md`
- `docs/decisions/D-117.md`
- `docs/gotchas.md#steps-and-skills`
- `docs/gotchas.md#writing-tests`
