# T-007 plan: the questions judge

**First, where the item's wording and the code part ways.** The item says the verdict is read "at the branch's sha". Taken literally that can never hold: the judge commits its verdict on the branch, and that commit moves the branch past the sha the verdict names (D-005 §2 has the same problem). Freshness is pinned instead to the input the judge actually judges: the plan, by its blob sha as the judge leaves it. T-008 already does the same for the spec judge with the item file's blob sha (`docs/work-items/T-008.md:24`). Every other claim the item makes matches the code: any open question parks the item today (`internal/state/state.go:304`, `:331`), and nothing reads a verdict yet.

Invariants kept (logical view, "For the next milestones"): a state is a pure function of git and the forge; the verdict enters only as a file on the item's branch, read with `Engine.Show` like the plan; the new state is derived, never set; steps and the graph agree (`TestStepsMatchTheGraph`); the run log stays write-only. Extension points used: "A state" (constant, `Names()`, `nextStep`, a case in `Engine.Of`, the view's table, design.md's graph, `state_test.go`), "A verdict", "A step or judge" and "An adapter field". The process view's row "Judges: a step like any other, picked by `nextStep`, no special runner path" (`docs/architecture/process-view.md:123`) holds. No runner change is needed.

## Owner questions

None.

## Answers taken

- The item leaves `from: [needs-owner]` versus a new `questioned` state to the plan (`docs/work-items/T-007.md:23`). This plan takes a new state, `questioned`. (agent's choice; D-011 draft below)
- Freshness: the verdict's `sha` is the blob sha of `plan.md` as the judge left it, not the branch head. (agent's choice; D-011)
- The questions judge writes only `pass` or `owner`. A `fail`, any other value, or a file that does not parse counts as no verdict, and the item stays `questioned`. (agent's choice; D-011)
- `judges:` left unset means every known judge; `judges: []` means none, and then open questions go straight to `needs-owner` as they do today. (agent's choice; D-011, the same nil-versus-empty rule `skip_plan_kinds` uses at `internal/adapter/adapter.go:100`)
- The judge is a decider, not an independent reviewer, so it edits the plan it judges (the item's Notes, `docs/work-items/T-007.md:29`). D-005.
- The contact policy is D-005 §3, written once in the step file so the brief and the skill carry the same text. D-005 and the item's Notes.
- The judge runs on opus, the plan step's model (D-006 §2: a judge is never weaker than the work it judges). D-006.
- The step is staged so it can run by hand first (`factory brief <ID> --step judge-questions`) before the engine routes to it. (agent's choice)

## Facts

- `internal/state/state.go:32`: `NeedsOwner` is "the plan has open owner questions". `:42-53` `nextStep` sends it to `owner`. `:56-58` `Names()` lists twelve states.
- `internal/state/state.go:304-306` (no branch, plan on the base) and `:331-333` (a branch, no work): open questions give `NeedsOwner` directly. These are the two places the new rule goes in.
- `internal/state/state.go:318`: the plan is read from the branch or, failing that, from the base. `openQuestions` (`:425-441`) does the same fallback. The verdict and the plan's blob sha must come from the same ref the plan was read from.
- `internal/state/state.go:401-403`: `hasWork` excludes `items_dir`, so committing `plan.md` edits and `judgments/questions.md` is not work. The item stays in the plan-phase branch of `Of` and its precedence does not change: open pull request, then work, then plan.
- `internal/state/state.go:240-243`: `Engine.Show(ref, path)` reads a file at a ref. The verdict is read with it, as the logical view's "A verdict" extension point says (`docs/architecture/logical-view.md:179`).
- `internal/state/state.go:61-70`: `Skills()` lists the `sf-*` values of `nextStep`, and `steps/steps_test.go:64-68` fails when one has no step file. A state cannot name `sf-judge-questions` before `steps/judge-questions.md` exists, so the step comes first (stage 1).
- `steps/plan.md:9`: `to: [planned, needs-owner]`. After stage 2 a plan that leaves questions reads `questioned`. The runner counts a step as done only when the state is in `To` (`internal/runner/runner.go:135`), so the plan step's `to` must gain `questioned`. Otherwise `factory step` retries a plan that worked.
- `steps/plan.md:43-45`: the plan step tells the session "the engine reads this section to decide whether the item waits on the owner". After stage 2 that is stale: the questions judge reads it.
- `internal/runner/runner.go:226`: `pick` takes in-flight items whose next step starts with `sf-` and that have a branch. A `questioned` item on its branch is picked with no runner change. A `questioned` item with no branch (a plan merged through a filing PR) is not picked. That is a known limit, written down, not fixed here.
- `internal/brief/brief.go:38-49`: with no step named, the brief takes `s.Next` and refuses when it is not an `sf-` step. `questioned` → `sf-judge-questions` is briefed. `needs-owner` → `owner` still is not, unless a step is named (`--step`).
- `internal/adapter/adapter.go:90-114`: `defaults()` fills unset fields. `:100` keeps `skip_plan_kinds: []` distinct from unset by checking `nil`. Adapters built in code (`internal/state/state_test.go:61`, `internal/brief/brief_test.go:59`) skip `defaults()`, so a nil `Judges` there means no judges and the existing test at `internal/state/state_test.go:132-137` (open question gives `NeedsOwner`) still passes.
- `steps/steps.go:83-102`: `parse` needs step, skill, description, model, `from` and `to`, and 3 to 8 judgment bullets. The body is a Go template with `missingkey=error` (`:126`; `docs/gotchas.md`, "A step's body is a Go template").
- `docs/decisions/D-005.md:15`: the five cases that reach the owner. The step body carries them.
- `tools/process/architecture_test.go:86-121`: the logical view must name every state, step, skill and adapter field. So `questioned`, `judge-questions`, `sf-judge-questions` and `judges` go into `docs/architecture/logical-view.md` in the same commit that adds them.
- `docs/architecture/README.md:32` and `docs/architecture/logical-view.md:88` say "twelve states". `docs/design.md:27-45` draws the graph and its table. `docs/architecture/scenarios.md:7-23` (mermaid), `:137-148` (scenario 7) and `:200` (planned row) describe this flow.

## Stages

### Stage 1: the questions judge step, run by name (AC-2)

The judge exists and can be run by hand on a `needs-owner` item. The engine still routes open questions to the owner.

- Add `steps/judge-questions.md`: `step: judge-questions`, `skill: sf-judge-questions`, `model: opus`, `effort: medium`, `from: [needs-owner]` (changed to `[questioned]` in stage 2), `to: [planned, needs-owner]`, `reads: [item, plan, decisions, items, read_first]`, `source: D-005; kaze-webapp sf-plan's owner-questions section; OpenUP task-spec rubric (blocking vs. non-blocking)`, and judgment bullets (3 to 8) such as: every question kept for the owner names the D-005 case it falls under; every other question is answered with its reasons and moved to Answers taken with a draft decision marked "(agent's choice)"; no question is dropped; the verdict's sha is the plan as left.
  The body:
  1. Claim the item if no branch claims it.
  2. **The cases that reach the owner** (D-005 §3, the only place this text lives): a change to the vision's scope or to a success measure; money beyond the budgets the adapter sets; an action that cannot be undone or that reaches outside the repository (deploying, deleting data, sending anything, paying); safety, privacy or legal exposure; a question the brief or the owner has already said to ask.
  3. For each question under `## Owner questions`: if it is one of those cases, keep it, name the case, and keep or add a recommendation. Otherwise answer it as the agent's choice: take the recommendation unless the facts argue for another, move it to `## Answers taken` with a decision id, and add the decision's draft text, marked "(agent's choice)" and `proposed`, to `## Decisions to record`.
  4. Leave `## Owner questions` as `None.` when nothing was kept.
  5. Write `{{.Items}}/{{.ID}}/judgments/questions.md`. Its frontmatter is `judge: questions`, `verdict: owner` when any question was kept, `pass` otherwise, and `sha:` set to the output of `git hash-object {{.Items}}/{{.ID}}/plan.md` run after the plan edits. Its body lists the questions kept for the owner, each with its case, then the ones answered, each with its decision id.
  6. Commit both files as `docs({{.ID}}): questions judged` and push.
- `go test ./steps -update` writes `skills/sf-judge-questions/SKILL.md`.
- Write the decision file D-011 from the draft below (take the id with `make next-id P=D` at build time; renumber if it is taken by then). Drafted as D-009; at build time BUG-001 and BUG-002 had both taken D-009, so one of them will move to D-010, and this is D-011.
- Docs in the same commit: `docs/architecture/logical-view.md` (the step list in "Steps, skills and briefs", "the steps today are plan, build, ship, judge-questions"; the verdict file under "Plan"); `docs/architecture/scenarios.md` scenario 7 (the judge can be run by name, with the new test listed); `docs/architecture/development-view.md` if it lists the steps or skills; `docs/design.md` "Judges" (the questions judge's sha is the plan's blob, D-011).
- Test: `internal/brief/brief_test.go` `TestQuestionsJudgeBrief`, with `t.Run("T-007 AC-2: the judge's brief carries D-005's contact policy and tells the session to answer the rest as the agent's choice")`. It sets up a real temp clone with an item whose pushed branch holds a plan with two open questions, calls `Build(e, id, "judge-questions")`, and asserts that the rendered text contains each of the five cases, "(agent's choice)", "Answers taken", "proposed", `docs/work-items/<ID>/judgments/questions.md`, `verdict:` and `git hash-object`, and that the plan's questions are copied in. The test reaches the system through the real step file, the real renderer and git.
- Leaves alone: `internal/state`, `internal/adapter`, `internal/runner`, `steps/plan.md`.

### Stage 2: the engine routes open questions through the judge (AC-1, AC-3)

- `internal/adapter/adapter.go`: add `Judges []string yaml:"judges"`. In `defaults()`, nil becomes every known judge (`adapter.KnownJudges = []string{"questions"}`; T-008 and T-009 append `spec` and `tests`). An explicit `[]` stays empty.
- `internal/state/state.go`:
  - add `Questioned Name = "questioned"` (a plan with open owner questions and no current questions verdict) to the constants and `Names()`, with `nextStep[Questioned] = "sf-judge-questions"`.
  - add `Verdict{Judge, Verdict, SHA, Body}` and `(e *Engine) Verdict(ref, id, judge string) (Verdict, bool)`, which reads `<items_dir>/<ID>/judgments/<judge>.md` at `ref` with `Show` and parses its frontmatter. A file that does not parse is `false` plus a note, never an error (unlike BUG-002's failure mode).
  - add one helper used at both sites (`:304`, `:331`). No open questions gives `Planned`. Open questions with `questions` not in `Judges` give `NeedsOwner` (today's rule). Open questions with a current verdict of `owner` give `NeedsOwner`, with the note "the questions judge kept questions for the owner". Anything else gives `Questioned`, with the note "plan.md has open owner questions and no questions verdict at its sha" (or "… the questions verdict is stale"). The verdict is current when its `sha` has at least 7 hex digits and is a prefix of `git rev-parse <ref>:<plan path>`, using the ref the plan was read from.
- `steps/judge-questions.md`: `from: [questioned]`. `steps/plan.md`: `to: [planned, needs-owner, questioned]`, and its sentence at `:43-45` becomes "the questions judge reads this section next and keeps for the owner only the cases D-005 lists". Then `go test ./steps -update`.
- `examples/kaze.factory.yml`, `examples/studiolo.factory.yml`, the adapter example in `steps/inception.md:55` and `.claude/factory.yml`: no change is needed, since the default is all judges. Name `judges:` in the logical view's adapter table and in one example, commented.
- Docs in the same commit: `docs/architecture/logical-view.md` (the states table gets the `questioned` row and `needs-owner` changes to "open questions and a current `owner` verdict, or no questions judge"; "The twelve states" becomes thirteen; the adapter table gets `judges`; Known limits gets the no-branch `questioned` item that `factory run` does not pick, and the extra judge run after a partly answered plan); `docs/architecture/README.md:32` (thirteen); `docs/architecture/scenarios.md` (mermaid `RD -->|sf-plan, open questions| QU[questioned] -->|sf-judge-questions| NO/PL`, scenario 7 rewritten with the new tests, the T-007 planned row removed); `docs/design.md` graph and table; `docs/architecture/process-view.md:123` (the judges row: the questions judge is built).
- Tests: `internal/state/state_test.go` `TestQuestionsJudge`, a real temp clone with an `origin`. The adapter comes from `adapter.Parse` of a small YAML with no `judges:`, so the default is exercised through the real parser.
  - `t.Run("T-007 AC-1: open owner questions with no questions verdict at the plan's sha go to the questions judge")`: the plan with questions is pushed on the branch, with no verdict, so the state is `Questioned` and next is `sf-judge-questions`. Then a verdict whose sha is an older blob of the plan is pushed, and the state is still `Questioned` (stale counts as none). Also, with `judges: []` the same plan is `NeedsOwner`.
  - `t.Run("T-007 AC-3: an owner verdict at the plan's sha is needs-owner; a pass with no open questions is planned")`: a verdict `owner` with `sha` from `git hash-object` of the pushed plan gives `NeedsOwner` and next `owner`. Then the plan's questions are moved to Answers taken (`None.`), a `pass` verdict at the new blob is pushed, and the state is `Planned`.
  - These tests reach the system through real git refs, `state.New` and `Engine.Of`.
- `steps/steps_test.go` `TestStepsMatchTheGraph` already covers the new state and skill. Nothing is added there.
- Leaves alone: `internal/runner` (pick and the retry loop already work by state and `To`), `cmd/factory` (the `status` filter keeps `needs-owner`; a `questioned` item with a branch is already shown), T-008 and T-009's judges.

## Decisions to record

### D-011 — The questions judge: a `questioned` state, a verdict pinned to the plan's blob, `pass` or `owner` only

**status**: proposed. **Accepted by**: nobody yet. All of it is the agent's choice, drafted in T-007's plan under D-005 ("Decide, record, go on").

**Context**: D-005 makes the questions judge the only way to `needs-owner` for a plan's questions, and says a verdict at an older sha than the branch is stale. T-007 leaves open whether the judge starts from `needs-owner` or a new state. A verdict committed on the branch always moves the branch past the sha it names, so "at the branch's sha" cannot be read literally.

**Decision**:

1. A plan with open owner questions and no current questions verdict is `questioned`, next `sf-judge-questions`. `needs-owner` means the judge kept questions for the owner, or the adapter runs no questions judge (agent's choice). The alternative, `from: [needs-owner]`, would have one state mean both "a session is owed" and "the owner is owed". That breaks `status`, `pick` and the brief's refusal, all of which read `needs-owner` as the owner's.
2. The questions verdict is current when its `sha` (7 or more hex digits) is a prefix of the blob sha of `plan.md` at the ref the plan is read from. The judge writes `git hash-object` of the plan after its edits. Any later edit to the plan makes the verdict stale. A merge of the base or a commit elsewhere does not (agent's choice; T-008 does the same with the item file's blob). The tests judge (T-009) chooses its own subject.
3. The questions judge writes `pass` or `owner`. A `fail`, an unknown value, or a verdict file that does not parse counts as none, with a note, and never fails the engine (agent's choice).
4. With no open questions the item is `planned` whatever the verdict says. With open questions and a current `pass`, it is still `questioned`: the judge did not finish, and the runner resumes it (agent's choice).
5. `judges:` unset means every known judge. `judges: []` means none, and open questions are then `needs-owner` as before (agent's choice, the nil-versus-empty rule of `skip_plan_kinds`).

**Consequences**: the graph gains a thirteenth state. The plan step's `to` gains `questioned`. A plan the owner only partly answers is judged again, which costs one session. A `questioned` item with no branch is not picked by `factory run` (known limit). T-008 and T-009 reuse `Engine.Verdict` and `KnownJudges`.

**Supersedes**: nothing; it refines D-005 §2 for the questions judge.

## Verification

- Stage 1: `go test -count=1 ./internal/brief ./steps ./tools/process` passes. Then `make check`. By hand, `bin/factory brief T-007 --step judge-questions` (on any item with a plan) prints the five cases and the verdict instructions, and `skills/sf-judge-questions/SKILL.md` carries the same text with `$0`.
- Stage 2: `go test -count=1 ./internal/state ./internal/adapter ./internal/brief ./steps ./tools/process` passes. Then `make check`. By hand, on a scratch branch of this repository: a plan with an open question reads `questioned` in `bin/factory --fetch state <ID>`; a `judgments/questions.md` with `verdict: owner` and `sha: $(git hash-object <plan>)` pushed reads `needs-owner`; an edit to the plan reads `questioned` again. `bin/factory step <ID>` on a `questioned` item starts `sf-judge-questions` on opus.
- Both stages: `make roadmap` lists every item without error, and the architecture test names the new state, step, skill and field.

## For the build session

Two gotchas found while planning, for stage 1's first commit to add to `docs/gotchas.md`. They are not there yet because the plan phase cannot commit there; see the second one.

- **`git worktree add <dir> -b <branch> origin/main` makes the new branch track `origin/main`.** A bare `git push` then refuses, because the upstream's name differs. Push the first time with `git push -u origin <branch>`.
- **Before the build, commit only under `items_dir`.** `hasWork` (`internal/state/state.go:401`) counts any commit outside `docs/work-items/` as work. A plan session that also fixes `docs/gotchas.md` turns its item from `planned` into `building` and skips the plan's checks. Put the note in the plan, and have the build add it.
