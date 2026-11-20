# T-070 plan: A build session that finds the item's criteria do not match the code stops with a typed record, and the item routes to sf-revise-item instead of the owner

## Owner questions

None.

## Answers taken

- **No owner question.** Every call below is inside the repository and none touches a D-005 §3 case (scope or measures of the vision, money, an irreversible or outside action, safety, privacy, legal). Each is the agent's choice, drafted under `## Decisions to record` as one decision, D-NNN (the build takes the id).
- **Where the record lives, its fields, the one routed kind, the route to `sf-revise-item`:** the item's Notes drafted them and the spec judge passed the item with them (`docs/work-items/T-070/judgments/spec.md`); taken as written, in D-NNN §1 to §3 (agent's choice, under D-005, D-036, D-001).
- **"Whatever the branch holds" (the spec judge's note):** a current `spec-mismatch` stop routes on any branch that claims the item, an open pull request included (`filing`, `shipped`, `commented`, `conflicted` too), since a build runs from `commented` (`steps/build.md:8`) and may find the mismatch there. Only `status: done` and `parked`, which end `Of` before the branch is read, win over it. D-NNN §4 (agent's choice). AC-1 tests the two cases it names; the others are covered by unit tests in `internal/state`.
- **The push (the item's third note):** the session pushes only when it holds credentials, which is a session run by hand. Under the runner it holds none (T-041), so it does not push: the engine reads a local branch strictly ahead of its remote (`docs/gotchas.md`, "A review fix the build commits is read from the local branch"), the runner reads the stop from the worktree's branch, and `sf-revise-item`'s `after: [push]` (`steps/revise-item.md:10`) pushes the stop with the rewrite. So `build` does not gain `after: [push]`, which would push every build before its gate. D-NNN §5 (agent's choice).
- **A rewritten item that already has a plan or work on its branch is not re-planned and not re-judged by the spec judge** (the item left this to the plan). Once the revise step edits the item, the stop is stale and the item reads what it read before the stop (`planned`, `building`, `refuted`…), next `sf-build`; the build reads the rewritten item, and where the plan's stages disagree with it, the item wins. The tests judge later judges the branch against the rewritten criteria. Routing to `sf-plan` would need a state that tells a stale plan from a current one, and routing to the spec judge from a branch with a plan would make every `done` commit's status edit owe a judge (`Engine.spec` is current on the item's blob, `internal/state/state.go:1286`). A later item can add either. D-NNN §6 (agent's choice).
- **Build stops are not counted toward `judge_rounds`** (out of the item's scope, T-055): a build that stops, a revise, and a build that stops again is a loop nothing caps yet. Written as a known limit in the logical view. D-NNN §7 (agent's choice).
- **Model and effort of the steps are unchanged**: build opus/medium, revise-item sonnet/medium (D-006, D-036 §6).

## Facts

- The item's citations have moved; the code today: build's only early stop is `steps/build.md:73-74` ("Stop early only for an owner question the plan doesn't answer or a check you can't make green, and say which"), not `:67`. The build says not to push at `steps/build.md:90-91`.
- `steps/build.md:8` `from: [ready, claimed, planned, building, refuted, commented]`, `:10` `after: [replies]`, `:11` `to: [built, shipped]`; the step has no `back`, so a build that ends at `unready` reads to the runner as short, and is resumed (`internal/runner/runner.go:451-471`, `:485-489`).
- A step's `back` states count as a move when the step did not start there (`internal/runner/runner.go:465-471`), and the brief names them, "or <states> when the step below sends it back" (`internal/brief/brief.go:114-117`). Only `ship` (`back: [built]`) and `merge` (`back: [proposed]`) use it (`steps/ship.md:10`, `steps/merge.md:10`).
- A `to` state counts only once the engine no longer names the step as next (`internal/runner/runner.go:451`).
- `steps/revise-item.md:8` `from: [unready]`, `:10` `after: [push]`, `:11` `to: [ready, claimed]`. Its text starts "The spec judge failed {{.ID}}" (`:22`) and reads only `judgments/spec.md` (`:29-30`); it rewrites only the item file (`:30-31`) and leaves the verdict (`:54-55`).
- `Engine.Of` with a branch: `planRef`, `plan`, `work`, `Missing` at `internal/state/state.go:816-823`, then the switch at `:824-842` (`open && !work` filing, `open` → `openPR`, `work` and every criterion named → `tested`, `work` → `Building` at `:836-837`, `plan` → `planned` at `:838-839`, else `spec` from `Claimed` at `:840-841`), then `branchDecided` at `:843-846`, which acts only on `built`, `verified`, `shipped` (`internal/state/branchdecisions.go:81`).
- `done` and `parked` return before the branch is read (`internal/state/state.go:777-788`).
- `routedNext` overrides the state's usual next in `Of`'s deferred function (`internal/state/state.go:729-736`); `nextStep[Unready]` is `owner` (`:77`), and `sf-revise-item` is in `state.routed` (`:83`), so `state.Skills()` already lists it.
- The spec judge's `fail` route, which the stop copies: note "the spec judge failed the item; its findings:", `findingNotes(v.Findings(), path)`, "in <path>" when there are none, then `Unready, "sf-revise-item"` (`internal/state/state.go:1294-1305`). An unknown value counts as none with a note (`:1312-1313`); a bad sha too (`:1283-1285`).
- `Engine.Verdict` reads a judgment with `items.Frontmatter`, a parse error as a `Note` and `false` (`internal/state/state.go:967-981`); `Verdict.Findings` is the body's `- ` and `* ` lines (`:984-997`); `findingNotes` caps at ten (`:1248-1257`, `maxFindingNotes` `:999`).
- `Engine.current(sha, ref, path)`: sha matches `shaRe` (7 to 64 hex, `:1499`) and is a prefix of path's blob at ref (`:1502-1509`).
- `hasWork` excludes `items_dir` (`internal/state/state.go:1615-1630`), so `stop.md` is not work, and the tests verdict stays current across it (`OwnWorkUnchangedSince`, `:1353`).
- `tools.PushBranch` pushes the local branch without force and fetches (`internal/tools/push.go:30-60`); `factory run`'s `pick` takes any item with a branch whose next is an `sf-` skill (`internal/runner/runner.go:852`), so an `unready` item with a branch, next `sf-revise-item`, is picked.
- Step text tests render the brief with `Runner: true` in `reviseTexts` (`steps/steps_test.go:644-648`) and the skill with `SkillCtx` (`steps/steps_test.go:538`), through `stepTexts` (`:530-550`) and `requireIn` (`:553`). `factory brief <ID>` renders without the runner.
- A status test through the real binary: `cmd/factory/statustest/rounds_test.go:13-28` (`clone`, `write`, `sh`, `factory`, `states`), `TestJudgeRoundsInStatus` `:30` reading `--json status --all`.
- The views name the spec route: `docs/architecture/logical-view.md:98` (Spec verdict), `:113` (`unready` row), the `Of` order paragraph after the states table, `:151` (`before`/`after`); `docs/architecture/process-view.md:238` (which states the runner counts each judge and revise done on); `docs/design.md:56` (unready row), `:98` (the judge diagram), `:106`; the mermaid graph `docs/architecture/scenarios.md:18` (`UN -->|sf-revise-item| RD`).

## Stages

### Stage 1: the engine reads a build stop (AC-1, AC-2)

Keeps the invariants "a new state is derived, never set" and "a judge's verdict and a tool's output enter the model only as files on the item's branch" (logical view, "For the next milestones"); no new state. Extension point: a verdict-like file read with `Engine.Show`, pinned to a blob through `Engine.current`, its findings through `findingNotes` (logical view, "Extension points in the model", the Verdict row).

- Adds `internal/state/stop.go`: `type Stop struct { Kind, SHA string; Body string; Note string }`, `Engine.Stop(ref, id) (Stop, bool)` reading `<items_dir>/<ID>/stop.md` with `items.Frontmatter` (a parse error is a `Note`, false, as `Engine.Verdict`), and `Engine.stopped(s *State, ref, id string) bool`:
  - no file: false, no note;
  - does not parse: note `<path> does not parse, so the build stop counts as none: <err>`, false;
  - `kind` (lowercased, trimmed) not `spec-mismatch`: note `the build stop's kind "<kind>" is not spec-mismatch: it counts as none`, false;
  - sha not `shaRe`: note `the build stop's sha "<sha>" is not 7 to 64 hex digits: it counts as none`, false;
  - not `current(sha, ref, <items_dir>/<ID>.md)`: note `the build stop is stale: the item changed since the build stopped`, false;
  - else notes `the build stopped: the item's criteria do not match the code; its findings:` and `findingNotes(findings, path)` (findings through `Verdict{Body: body}.Findings()`, or one factored `findings(body)` both use; "in <path>" when none), true.
- Changes `internal/state/state.go` `Of`: after `s.Tried = it.Tried()` (`:823`) and before the switch, `if e.stopped(&s, ref, id) { s.State, routedNext = Unready, "sf-revise-item" } else { switch … }`. `branchDecided` still runs and is a no-op on `unready`.
- Tests:
  - `cmd/factory/statustest/stop_test.go`, `TestBuildStop`: a clone with T-7 (feature, AC-1) on the base, a branch `feat/T-7-x` pushed with the claim, and `stop.md` at `git hash-object` of the item there; reached through the real binary, `factory status` (text, the DETAIL column) and `factory --json status`:
    - "T-070 AC-1: a current spec-mismatch stop on a branch with work reads unready, next sf-revise-item, its findings the notes, in status and status --json" (the branch also adds `main.go`; without the stop, assert first that it reads `building`, next `sf-build`);
    - "T-070 AC-1: a current spec-mismatch stop on a branch with only a plan reads unready, next sf-revise-item" (`plan.md` with `## Owner questions\n\nNone.`; first `planned`, next `sf-build`);
    - "T-070 AC-2: after a commit that changes the item file the stop is stale: the item reads building, next sf-build, with a note saying the build stop is stale";
    - "T-070 AC-2: a stop of another kind, or one that does not parse, counts as none, with a note naming why" (`kind: needs-access`; then a file whose frontmatter is not YAML).
  - `internal/state/stop_test.go` (fast, `gitfixture`, no binary): the same rules on a claimed branch with nothing else (`claimed` → `unready`), on a refuted branch (a current tests `fail`), on an open pull request (`LookupPR` fake answering OPEN, as `conflict_test.go` does), a bad sha, more than ten findings (the "more findings in" line), and a stop with no `- ` lines ("in <path>"); `status: done` on the branch with no open pull request still reads `done`.
- Docs in the same commit (D-008): `docs/architecture/logical-view.md`, a **Build stop.** paragraph after **Spec verdict.**, the `unready` row ("or a branch claims it and its current build stop is `spec-mismatch`"), and the `Of` order paragraph (the stop is read first on a branch); `docs/design.md:56` row; `docs/architecture/scenarios/T-070.md` (new: trigger, path, guarantees, the tests above quoted by name); the mermaid in `docs/architecture/scenarios.md` gains the edge from the branch states to `UN` labelled `build stop`; D-NNN written (`factory next-id D` right before).
- Leaves alone: the steps and skills (stage 2), `Engine.spec`, `rounds.go`, the runner.
- Merges alone: no step writes the file yet, so nothing routes in practice; a hand-written stop reads as AC-1 says.

### Stage 2: the build writes the stop, the revise step reads it (AC-3, AC-4)

Keeps the rule "edit `steps/*.md`, never `skills/*/SKILL.md`". Extension point: a step's `from`/`to`/`back` (logical view, the step row).

- Changes `steps/build.md`:
  - frontmatter `back: [unready]`, so a build that stops is `sent back`, not resumed;
  - replaces `:73-74` with: stop early for an owner question the plan doesn't answer, or a check you can't make green, and say which; and, when you find that a criterion or the scope contradicts the code (an API it assumes does not exist, a criterion current behaviour already contradicts), stop with a typed record instead of building something else: write `{{.Items}}/{{.ID}}/stop.md` with frontmatter `kind: spec-mismatch` and `sha:` the item file's blob (`git hash-object {{.Items}}/{{.ID}}.md`), and a body of `- ` lines: what you found, with `file:line`, why you stopped, and the rewrite you recommend; commit it as `docs({{.ID}}): build stopped`, {{if .Runner}}don't push (the runner reads your branch, and the revise step pushes it){{else}}push the branch{{end}}, and end. The item reads `unready`, next `sf-revise-item`;
  - one sentence: when a note says the build stop is stale, the item was rewritten from it; build what the item now says, and where the plan's stages disagree with it the item wins.
- Changes `steps/revise-item.md`:
  - `description`: "…because the spec judge failed it, or a build stopped on it";
  - `to: [ready, claimed, planned, building, built, verified, refuted, shipped, commented, conflicted]`: once the edit makes the stop stale the item reads what it read before the stop, any state a build starts from or a build's rewrite of the criteria moves it to;
  - text: "The spec judge failed {{.ID}}, or a build stopped on it." and: when `{{.Items}}/{{.ID}}/stop.md` is there and the notes say the build stopped, read it and answer each of its findings as you answer a spec verdict's, by a rewrite or a line in Notes; leave `stop.md` where it is, as the verdict: the edit makes it stale.
- `go test ./steps -update` regenerates `skills/sf-build/SKILL.md` and `skills/sf-revise-item/SKILL.md`.
- Tests in `steps/steps_test.go`, `TestABuildStop` (new):
  - "T-070 AC-3: the build step tells a session that finds a criterion or the scope contradicts the code to write stop.md with kind spec-mismatch, the item's blob sha and its findings as - lines, commit, push and end, and no longer offers only the owner question": `requireIn` over the skill file, `SkillCtx` and a brief rendered with `Runner: false` (what `factory brief` renders: "push the branch") for `stop.md`, `kind: spec-mismatch`, `git hash-object`, `file:line`, the recommended rewrite; and fails on the old sentence `Stop early only for an owner question the plan doesn't answer or a check you can't make green`; also that `Get("sf-build").Back` holds `unready`;
  - "T-070 AC-4: the revise step reads stop.md when it is there and answers each of its findings as a spec verdict's, by a rewrite or a line in Notes": `requireIn` over `reviseTexts` and the skill file.
  - `internal/runner`: a test that a build session whose fake commits a current stop is logged `sent back`, not resumed (the runner's existing fake-claude tests, `internal/runner/*_test.go`, which set up a stage and read the run log).
- Docs: `docs/architecture/process-view.md:238` (build done again on `built`, sent back at `unready` by a stop; revise done on the states above); `docs/architecture/logical-view.md:151` if the step row lists `back`; `docs/design.md:98` and `:106` (the stop's route beside the spec judge's); `docs/gotchas.md` the traps below; scenario T-070 gains the session's side.
- Leaves alone: `internal/state` (stage 1), the spec judge's step.

## Decisions to record

### D-NNN — A build that finds the item does not match the code writes `<items>/<ID>/stop.md`, `kind: spec-mismatch`, and the item reads `unready`, next `sf-revise-item`

**Date**: (the build's date)

**status**: proposed

**Context**: T-070. The build's only early stops are an owner question and a red check (`steps/build.md:73-74`); a mismatch between the item and the code is neither, so it ended in a transcript no step reads, and the next build found it again. The spec judge's `fail` route (`unready`, `sf-revise-item`, D-036 §5) runs only from `ready` and `claimed`.

**Decision** (every point the agent's choice, under D-005):

1. The record is `<items_dir>/<ID>/stop.md`, not under `judgments/`: a build session writes it, not a judge, and the engine only reads it (D-001). Frontmatter `kind` and `sha`, the item file's blob (`git hash-object`) as the spec verdict pins it (D-036 §3); the body's `- ` lines are the findings: what was found with `file:line`, why the build stopped, the rewrite recommended.
2. Only `kind: spec-mismatch` routes. Another kind, a bad sha, a stale sha, or a file that does not parse counts as none, with a note, and never fails the engine. The field is a kind so later kinds need no new file.
3. A current `spec-mismatch` stop reads `unready`, next `sf-revise-item`, its findings the notes (`findingNotes`), not `needs-owner`: a rewrite from a recorded finding is the agent's call under D-005 §3. The revise step's edit makes the stop stale by itself; nothing deletes it.
4. It is read first on any branch that claims the item, before the open pull request, the work, the plan and the spec verdict: "whatever the branch holds". Only `done` and `parked`, read earlier, win.
5. A session run by hand pushes the branch with the stop; under the runner the session holds no credentials and does not push: the engine reads the local branch strictly ahead, and the revise step's `after: [push]` pushes the stop with the rewrite. `build` gains `back: [unready]` so the runner reads the stop as sent back, and `revise-item`'s `to` gains every state the item can read once the stop is stale.
6. A rewritten item with a plan or work on its branch is not re-planned and not re-judged by the spec judge: it reads what it read before the stop, next `sf-build`, and the build follows the rewritten item where the plan's stages disagree. The tests judge judges against the rewritten criteria.
7. Build stops do not count toward `judge_rounds` (T-055).

**Consequences**: a mismatch costs one sonnet revise session instead of a build session spent on the wrong criteria. A stale `stop.md` stays on the branch with a note on every read until the branch merges. A rewrite of an item with a plan skips the spec judge, and a build that stops again and again is capped by nothing but `factory run`'s budget (known limits, logical view). The steps `build` and `revise-item`, their skills, the logical and process views, design.md and scenario T-070 change.

**Supersedes**: nothing; it adds a route beside D-036 §5's.

## Verification

- Stage 1: `go test -count=1 ./internal/state` (the unit tests), `go test -count=1 ./cmd/factory/statustest -run TestBuildStop` (AC-1, AC-2 through the binary), `make test-fast`, then `make check` (the architecture and scenario conformance tests in `tools/process` read the new scenario's quoted tests).
- Stage 2: `go test ./steps -update`, then `go test -count=1 ./steps ./internal/runner ./internal/brief`, `make check`.
- Manual, after stage 2: on a scratch clone, write a stop on a branch with work and run `bin/factory status --all` and `bin/factory brief <ID>`: the brief is `sf-revise-item`'s and names the stop's findings in "Where the item stands"; `bin/factory brief <ID>` of a planned item renders the build's stop text with "push the branch".
- `git grep -n "Stop early only for an owner question" steps skills` prints nothing.

## For the build session

- The item cites `steps/build.md:67` and `internal/state/state.go:827-828`, `:1215-1225`, `:802`, `:832`; on this branch they are `steps/build.md:73-74` and `state.go:836-837` (building), `:1294-1305` (spec fail), `:811` and `:841` (spec from ready and claimed). Cite the new lines in the docs, not the item's.
- `reviseTexts` renders the brief with `Runner: true`; the AC-3 test must render the build's brief with `Runner: false` too, or "push the branch" is never checked (the runner text says not to push).
- A stop note that starts with `- ` in the stop's body is a finding, as in a verdict: the step text should tell the session to put anything else (a table, an explanation) in prose or a table, never as `- ` lines, as `docs/gotchas.md` says for verdicts.
- The stop's sha is the item's blob **after** the claim's status edit, as for the spec verdict; a build that ran on a claimed branch already has it. Write it in the step text as `git hash-object {{.Items}}/{{.ID}}.md` run in the worktree, after any commit to the item.
- `stop.md` lives in `items_dir`, so it is not work and keeps a tests verdict current: on a `refuted` branch, after the revise, the old `fail` is still current and its findings may name criteria the rewrite renamed. Write it as a gotcha.
- With `forge: github` and an open pull request, the stop under the runner is read from the local branch only until the revise pushes it; `factory status` from another clone reads the pull request's state until then. A gotcha under "The engine reads git, not your checkout", beside the review-fix one.
- `revise-item`'s `before: [claim]` meets a local branch strictly ahead of its remote under the runner (the unpushed stop); check that `factory claim` names the branch and changes nothing there (`internal/tools/claim.go:80-145`), and add a runner test if it does not.
- Gotchas to add: the stop is read before everything on a branch (an open pull request included), so a stale-kind typo (`kind: spec_mismatch`) only notes; and a stale stop stays as a note until the branch merges.

## Read first

- `docs/architecture/logical-view.md#work-items`
- `docs/architecture/logical-view.md#states-and-the-graph`
- `docs/architecture/logical-view.md#steps-skills-and-briefs`
- `docs/architecture/logical-view.md#for-the-next-milestones`
- `docs/architecture/process-view.md#for-the-next-milestones`
- `docs/architecture/scenarios/T-055.md`
- `docs/design.md#judges-d-005`
- `docs/gotchas.md#the-engine-reads-git-not-your-checkout`
- `docs/decisions/D-036.md`
