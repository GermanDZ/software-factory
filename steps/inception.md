---
step: inception
skill: sf-inception
scope: project
description: Start a new project from a stakeholder brief, writing the vision, the first decisions, the process doc, the factory adapter, and the first milestone's work items. Use once, in an empty repository, when the owner hands over a brief.
argument_hint: <path to the stakeholder brief>
model: opus
effort: high
reads: [input]
source: OpenUP Develop Technical Vision, Author Initial Roadmap and Identify and Outline Requirements (docs-eng-process/task-library.yaml); vision rubric (.claude/rubrics/vision-rubric.md); kaze-webapp and studiolo docs/process.md
judgment:
  - The vision states the problem and who has it before any solution, names each stakeholder and what they need, and says what is in scope and, explicitly, out.
  - Each success measure has a direction and size, and names the event or query that will produce the number.
  - The first milestone is the smallest set of items that lets a real user get the core value end to end; everything else is a later milestone or left in the vision.
  - Each item fits one session and has 1–5 criteria a test can reach from outside (an HTTP request, a persisted record, a page the server renders), stated from the user's side.
  - The repository works for an agent from the first item, with one command for the gate, tests that run offline, and a written process.
  - A project that serves requests or renders pages has a smoke command that starts it and makes a request a user would make.
  - Every call a later session would reopen (stack, storage, auth) is a decision with its reasons, marked "(agent's choice)" when the brief didn't make it.
---

Start the project from the stakeholder brief: {{.Input}}.

You are in the repository's main checkout, on its base branch. It is new: work
here directly, commit, and {{if .Runner}}the runner pushes to origin's base branch after the session{{else}}push to origin's base branch when you are done{{end}}. Don't
write application code; the first work item does that.

1. **Vision**, `docs/vision.md`: the problem and who has it; each stakeholder and
   what they need; 3–7 features at capability level; what is in scope and what
   is out; success measures, each with a direction, a size and where the number
   comes from; the key terms.
2. **Decisions**, one file each, `docs/decisions/D-001.md`, `D-002.md`, …:
   `# D-NNN — the call in one line`, then Date, status (`accepted`), Context,
   Decision, Consequences. Record the stack and storage at least. Choose what is
   small, needs few dependencies, runs its tests offline, and fits the brief's
   constraints. Mark the calls the brief didn't make "(agent's choice)".
3. **Process**, `docs/process.md`, one page that the factory's engine relies on:
   - a work item is `docs/work-items/<ID>.md` with YAML frontmatter `id`,
     `title`, `status` (pending, in-progress, done, parked), `kind` (feature,
     bug, chore), `priority` (critical, high, medium, low), `milestone` (M1,
     M2, …), `depends_on` (ids), `acceptance` (a list of "AC-n <criterion>"
     strings; a chore may have none), then Why, Scope and Notes;
   - its plan, when it has one, is `docs/work-items/<ID>/plan.md`;
   - every criterion of a done item is named "<ID> AC-n" in the declaration of
     the test that proves it, and that test reaches the system;
   - a branch is `<kind-type>/<ID>-<slug>` (feat, fix, chore) in its own
     worktree; commits are `type(scope): description` naming the item;
   - decisions are append-only: a later one supersedes an earlier one.
   Add `CLAUDE.md` pointing a session at the vision, the process, the decisions
   and `docs/gotchas.md` (start it empty, with one line on what goes there).
4. **Adapter**, `.claude/factory.yml`:
   ```yaml
   items_dir: docs/work-items
   # item_file: "{id}-{slug}"   # factory new item names files <ID>-<slug>.md; the engine reads both forms
   base: origin/{{.BaseBranch}}
   test_globs: [<the pathspecs your stack's test files match>]
   order: [milestone, priority, id]
   skip_plan_kinds: [bug, chore]
   decisions: docs/decisions
   read_first: [CLAUDE.md, docs/process.md, docs/vision.md, docs/gotchas.md]
   forge: none
   merge: self
   commands:
     gate: <the one command that runs lint, every test and the build>
     fast: <a quick check: lint and the unit tests>
     test: <run the tests in {paths}>
     smoke: <for a project that serves requests or renders pages: start the application, make at least one request a user would make, check the answer, stop what it started; exit non-zero on a wrong answer and bound its own wait; omit this line for a project that serves no requests and renders no pages>
   session:
     allowed_tools: [<Bash patterns for the stack's tools, e.g. "Bash(make:*)">]
     max_budget_usd: 10
     # sandbox: true   # macOS: run each factory step session under sandbox-exec, writing only in its worktree and reaching only network's hosts (D-217)
     # network: [proxy.golang.org, sum.golang.org]   # the hosts the repository's commands fetch from, read only under sandbox; the CLI's own are added
   # models: {build: {model: sonnet, effort: low}}   # a step's model and effort; unset keeps the step's
   # budget: {hourly_usd: 5, daily_usd: 40}   # factory run waits for room in these instead of stopping; unset: no limit
   # mutants_max: 10   # how many of commands.mutants' patches factory evidence tries an item, for its Mutants column; unset: 10
   # person_queue: 3   # factory run starts no ready item with an AC-n [tried] criterion while this many try or needs-person rows wait; unset or 0: no limit
   # acceptance_author: true   # a planned feature's acceptance tests are written by their own session (sf-acceptance) before the build, which does not see them as its to change (T-127); unset: off
   # inbox: {label: factory}   # factory inbox files open GitHub issues by the owner, members and collaborators as items; unset: off
   # discussions: true   # a session answers the owner's, members' and collaborators' comments on an item's or a decision's open GitHub issue, each reply a paid session (T-149, D-272); unset: off
   # judge_rounds: 3   # failed rounds of the spec or tests judge in a row before the owner judge reads the item; 0: no limit
   # observe: [tests]   # judges whose verdicts route as a pass while they are measured; only tests and spec (D-126)
   # bookkeeping: [docs/progress.md]   # generated files a done commit regenerates, outside items_dir: not a branch's work, still the gate's
   # review: docs/review.md   # review rules, each a `### R-n <check>` with `paths:` and `from:` lines; read from the base, and the tests judge and the code review get those the diff triggers
   # verify: .claude/skills/verify   # a directory holding a SKILL.md that drives the running application as a user would; read from the base, the build and the tests judge run it and the pull request carries what it saw, never gated
   # product: {dir: docs/product}   # the product's personas and journeys, read from the base; factory journeys lists them and the walks a study would run (repeats 2, filings 0, observe, by default)
   # checks: [Makefile, "steps/judge-*.md"]   # the paths that judge a change (the gate's own machinery): a branch that changes one is reported in evidence, the pull request and the tests judge's brief, never gated
   # gate_owner_exit: 3   # the gate's exit that hands the draft to the owner (D-151); needs a forge, refused under forge: none; unset: every non-zero exit fails
   # merge_rubric: docs/merge-rubric.md   # under merge: self with a forge, a merge judge passes or holds each shipped PR by it, read from the base (D-155); refused under merge: owner or forge: none; unset: merge: self merges every green PR
   # item_base: {field: group, ref: "origin/integration/{value}", pattern: '^[a-z0-9-]+$', create_from: origin/main}   # an item's own base from its front-matter field (here `group:`), so a group of items ships into one short-lived integration branch a person reviews once; read from the default branch; a value the pattern refuses reads unready; unset: every item uses base
   ```
   The commands it names are the ones the first item will create.
5. **Work items** for the first milestone, M1, `T-001` upward, priorities set,
   dependencies set. `T-001` is a chore that creates the skeleton: the app that
   starts and serves one page, the gate command, one test that reaches the
   running server, and the smoke command. For a project that serves requests or
   renders pages, the smoke command starts the application and makes at least
   one request a user would make, as a user would make it, and checks the
   answer; it stops what it started (`trap 'kill $pid' EXIT`) and bounds its
   own wait, since `factory gate` runs it after the gate and sets no timeout. Each later item is one capability a user can see, small
   enough for one session. Put what M1 leaves out in later milestones only when
   it is clear; otherwise leave it in the vision.
6. Commit as `docs: inception from the stakeholder brief`{{if .Runner}}; the runner
   pushes it to `{{.BaseBranch}}` after the session (you hold no credentials to push).{{else}} and push:
   `git push origin HEAD:{{.BaseBranch}}`.{{end}}

Read the brief before anything else.
