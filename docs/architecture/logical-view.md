# Logical view

What the factory knows about and what must always hold between those things. The concepts live in four packages: `internal/items` (work items), `internal/adapter` (a repository's declaration), `internal/state` (the graph and how a state is derived), `steps` (the step library), with `internal/tools` naming the engine's deterministic tools, and `internal/brief` and `internal/runner` producing the two artifacts that are not repository files: the brief and the run log. [design.md](../design.md) says why the model looks like this; this view says what it is.

## The model in one paragraph

A repository holds **work items**, each with **acceptance criteria** (`AC-n`), maybe a **plan**, and at most one **branch** that claims it; the branch may have a **pull request** on the **forge**. From those, and nothing else, the engine derives the item's **state**, one node of a fixed **graph**, and the **next** thing it needs: a **step** a session runs (through the **skill** generated from it), a merge, or the owner. A step rendered for one item is a **brief**. The **adapter** tells the engine where a repository keeps these things and which commands its steps should run. A **runner** turns a brief into a **session** and records each **attempt** in the **run log**, which is never read back as state. **Decisions** are cited by items and plans and copied into briefs. A step calls a **tool**, a deterministic operation the engine provides and a repository may swap, by name (D-007). **Judges** are steps whose **verdicts** are files on the item's branch (D-005); the adapter's `judges` says which run. The spec judge says whether an item's criteria are good enough to plan or build, the questions judge decides which of a plan's owner questions reach the owner, and the tests judge tries to refute a built item's criteria before it ships; the state reads all three verdicts (`Engine.Verdict`). A step may list `before:` and `after:` tools, which the runner runs itself around the session (T-014, D-047).

```mermaid
classDiagram
    direction LR
    class Adapter {
      items_dir, base, test_globs
      order, skip_plan_kinds
      commands, tools, decisions, read_first
      merge, forge, session
      judges
    }
    class WorkItem {
      id, title, status, kind
      priority, milestone
      depends_on, acceptance
    }
    class Plan {
      plan.md
      Owner questions
    }
    class Branch {
      type/ID-slug
      local or origin/
    }
    class PullRequest {
      number, state, url
    }
    class State {
      state, next, branch, pr
      missing, waiting, notes
    }
    class Step {
      step, skill, model, effort
      scope, from, to, reads
      judgment, body
    }
    class Brief
    class RunLogEntry {
      item, step, attempt
      from, reached, outcome
      cost_usd, session
      tokens, brief_bytes, api_error
    }
    class Decision {
      D-NNN, status
    }
    class Verdict {
      judgments/judge.md
      judge, verdict, sha
    }
    Adapter "1" --> "*" WorkItem : items_dir
    WorkItem "1" --> "0..1" Plan
    Plan "1" --> "0..1" Verdict : questions judge
    Branch "1" --> "0..1" Verdict : tests judge
    WorkItem "1" --> "0..1" Branch : claimed by
    Branch "1" --> "0..1" PullRequest
    WorkItem "*" --> "*" WorkItem : depends_on
    WorkItem "*" --> "*" Decision : cites
    State --> WorkItem : derived from
    State --> Step : next
    Brief --> Step : renders
    Brief --> State : for
    RunLogEntry --> Brief : one session attempt
```

## Work items

`items.Item`, one file `<items_dir>/<ID>.md` with YAML frontmatter ([process.md §1](../process.md#1-work-items) is the authoring rule):

| Field | Meaning to the engine |
|---|---|
| `id` | Must equal the file name. A branch belongs to it when the id is a whole segment of the branch name. |
| `title` | Shown, never interpreted. |
| `status` | `done` and `parked` end derivation early (`done` only when no open pull request carries the item, and, with a forge that answered it holds no pull request for the branch, only once the base says `done` too: otherwise derivation goes on and a note says it is not shipped, D-048). The base's `done` or `parked` wins over a stale claiming branch, one that forked before the base's last change to the item's file and that no open pull request carries (`Engine.stale`, D-077): the branch claims nothing, so the item reads the base's state, and a note names the branch. `pending` and `in-progress` are otherwise ignored: a pushed branch is the claim, not the status. |
| `kind` | `chore` may have no criteria; kinds in `skip_plan_kinds` go from `ready` or `claimed` to `sf-build`. |
| `priority` | Sort key (`items.Priorities`: critical, high, medium, low). |
| `milestone` | Sort key (`items.MilestoneRank`: M1 before M2 before M10). |
| `depends_on` | Ids that must be `done`; otherwise the item is `blocked` and `Waiting` lists them. |
| `acceptance` | Strings starting `AC-n`; `Item.Criteria` extracts the ids. |
| `issue` | Optional: the number of the GitHub issue the item was filed from (T-034). `factory inbox` reads it, on the base or on a branch under origin named after the item, as the issue being filed; `factory pr` writes `Closes #<N>` for it. |
| `reads` | Optional: paths or `path#heading` sections every step of the item reads first, after the adapter's `read_first`, read from the item's ref (D-027 §5). Not a step's `reads`, which names parts of a brief. |

**Criterion named by a test.** `<ID> AC-n` appears in a file matching the adapter's `test_globs` on the ref being read, with a non-digit after it so `AC-1` never matches `AC-10` (`state.missing`, a `git grep`). The engine cannot tell a test declaration from a comment; the acceptance reviewer and a repository's own conformance test can.

**Plan.** `<items_dir>/<ID>/plan.md`, on the branch or the base. The engine reads whether it exists, its `## Owner questions` section (anything but empty or "None" means open questions) and, for the brief only, its `## Read first` bullets (`brief.PlanReads`: each bullet's first backticked span or word), which every step after the plan reads first (D-027 §5).

**Questions verdict.** `<items_dir>/<ID>/judgments/questions.md`, written by the `judge-questions` step (`sf-judge-questions`) next to the plan it judges: frontmatter `judge: questions`, `verdict: pass | owner` and `sha`, the blob sha of `plan.md` as the judge left it (`git hash-object`), then the questions kept for the owner and the ones answered (D-011). The judge edits the plan: it moves every question outside D-005's cases to "Answers taken" with a proposed decision. `Engine.Verdict` reads the file at the ref the plan was read from; the verdict is current when its `sha` (7 or more hex digits) is a prefix of the plan's blob there. A missing, stale or unparseable verdict, or one that is neither `pass` nor `owner`, counts as none, with a note, and never fails the engine.

**Tests verdict.** `<items_dir>/<ID>/judgments/tests.md`, written by the `judge-tests` step (`sf-judge-tests`) on a `built` branch: frontmatter `judge: tests`, `verdict: pass | fail` and `sha`, the commit the judge reviewed (`git rev-parse HEAD` before it commits the verdict), then a table of the criteria and one `- file:line: what fails; the smallest fix` line per finding (D-017). The judge only reads the code; it commits the verdict file alone and does not push. The verdict is current while `Engine.OwnWorkUnchangedSince(sha, ref)` holds (D-041): the sha (7 to 64 hex digits, checked before git sees it) names a commit, and either `git diff --name-only <sha> <ref> -- . ':(exclude)<items_dir>'` is empty (`OnlyItemsChangedSince`), or the head's tree outside `items_dir` equals the tree `git merge-tree --write-tree <sha> <merge-base of the base and ref>` writes with no conflict outside `items_dir`. It compares trees, not history, with `hasWork`'s pathspec, so the verdict's own commit, a plan edit, a gate record or a clean merge of the base keep it current, and a change of the branch's own to code, tests or other docs, or a conflict with the base resolved outside `items_dir`, makes it stale. `Verdict.Findings` is the body's `- ` and `* ` lines; a `refuted` item carries them as notes, at most ten and then a line naming the file. A missing, stale or unparseable verdict, a bad sha, or one that is neither `pass` nor `fail` counts as none, with a note, and never fails the engine. T-013's gate record (and its smoke result) reuses `OnlyItemsChangedSince`; the spec verdict reuses `Findings` (through `findingNotes`, which caps both judges' notes) but pins a blob, not a commit. A record goes stale on any change outside `items_dir`, a base merge included, since what the branch and the base do together is the gate's to check (D-041 §4).

**Spec verdict.** `<items_dir>/<ID>/judgments/spec.md`, written by the `judge-spec` step (`sf-judge-spec`) on the item's branch after it claims it: frontmatter `judge: spec`, `verdict: pass | fail | owner` and `sha`, the blob sha of the item file (`git hash-object <items_dir>/<ID>.md`) after the claim commit, then a table of the rubric's five points and one `- ` line per finding (D-036). `Engine.spec` reads it where `Of` would otherwise say `ready` (at the base) or `claimed` (at the branch), when the adapter runs `spec`. It is current when its sha (7 to 64 hex digits) is a prefix of the item file's blob at that ref (`Engine.current`, as for the questions verdict), so any edit to the item, a claim's status edit included, makes it stale. No current verdict keeps the state with next `sf-judge-spec`; a `pass` keeps the usual next (`sf-plan`, or `sf-build` for `skip_plan_kinds`); a `fail` is `unready`, next `sf-revise-item`, its findings the notes; `owner` is `needs-owner`. A missing, stale or unparseable verdict, a bad sha, or another value counts as none, with a note, and never fails the engine. Every kind is judged: bugs and chores skip the plan, not the spec judge.

**Work on a branch.** A difference between the branch's tree and its merge-base with the base outside `items_dir`, `git diff <base>...<ref>`, files it adds under the adapter's `decisions` directory aside (`state.hasWork`, D-028). It compares trees, as `OnlyItemsChangedSince` does, so a merge of the base is never work and a commit with its revert is none either. Filing or claiming an item, writing its plan, or filing a decision beside it is not work; editing a decision the base has is.

## States and the graph

The twenty-one states are `state.Names()`; `nextStep` in `internal/state/state.go` maps each to what moves it on. Seventeen are an item's; the last four are a decision's (T-031, D-055), in the table under [Decisions](#decisions).

| State | Derived when | Next |
|---|---|---|
| `done` | status `done` and no open pull request; with `forge: none`, or with a forge that holds no pull request for the branch (D-048), also `done` on the base; or `done` on the base and the claiming branch is stale (D-077) | none |
| `parked` | status `parked`, on the claiming branch, or on the base when the claiming branch is stale (D-077) | none |
| `blocked` | no branch, and a dependency is not `done` | none (waits) |
| `unready` | no branch, no criteria, kind not `chore`; or, before anything else, its file does not parse at the base or on its own branch (`Engine.Broken`, the error in a note); or it would be `ready` or `claimed` and its current spec verdict is `fail`, under `judge_rounds` failed rounds (its findings the notes) | owner; `sf-revise-item` for a spec `fail` |
| `questioned` | a plan with open owner questions, no work yet, and no current questions verdict (none, stale, unreadable, or a `pass` that left questions open) | `sf-judge-questions` |
| `needs-owner` | a plan with open owner questions, no work yet, and a current `owner` verdict, or an adapter that runs no questions judge; or it would be `ready` or `claimed` and its current spec verdict is `owner`; or a current spec or tests `fail` is the `judge_rounds`-th failed round in a row (`Engine.roundsRoute`, T-055, D-078), a note naming each round and `State.Rounds` carrying their findings; with the owner judge running, and no current owner verdict `person` (`Engine.owner`) | `sf-judge-owner` (T-031); owner when `judges` leaves out `owner` |
| `needs-person` | where it would read `needs-owner` with the owner judge running, a current `<items_dir>/<ID>/judgments/owner.md` with `verdict: person`, its `sha` the blob of the plan (a questions `owner`) or the item file (a spec `owner`) as the judge left it; the findings are the notes (D-055 §6, §7). A decision's `person` verdict reads it too | `person`: `runner.pick` skips it |
| `planned` | a plan, no work | `sf-build` |
| `ready` | no branch claims it, none of the above | `sf-judge-spec` while the adapter runs `spec` and no current spec verdict lets it on; then `sf-plan`, or `sf-build` for kinds that skip the plan |
| `claimed` | a branch, no plan, no work | `sf-judge-spec` as for `ready`; then `sf-plan` (or `sf-build`) |
| `building` | work on the branch, some criterion not named by a test | `sf-build` |
| `built` | work on the branch, every criterion named (a chore with none is built on any work), and no current tests verdict (none, stale, unreadable, neither `pass` nor `fail`), or an adapter that runs no tests judge; an open pull request too (D-042), and with no tests judge one whose local claim holds code its remote lacks (next `sf-ship`) | `sf-judge-tests`, or `sf-ship` when `judges` leaves out `tests` |
| `verified` | built, and a current tests verdict `pass`; with an open pull request, until `factory pr` has named the covered head in its body (D-042) | `sf-ship` |
| `refuted` | built, and a current tests verdict `fail`, under `judge_rounds` failed rounds; its findings are the notes | `sf-build` |
| `filing` | an open pull request and no work: it only files or plans the item | merge |
| `shipped` | an open pull request with work; with the tests judge running and every criterion named, only once a current `pass` covers the head and the body's Tests judge section names that verdict and head (`state.CoversHead`); with no tests judge, not while a local claim holds code its remote lacks | merge; `sf-ship` under `merge: self` with a forge (`Engine.MergesSelf`, T-035), which merges it or runs the gate again; `sf-judge-owner` when the branch adds a decision the owner judge owes (below), `needs-person` on a current `person` |
| `commented` | where an open pull request would read `shipped`, an unresolved review thread on it whose last comment is not an answer (`factory: fixed in <sha>` or `factory: no change: <reason>`, `state.Answer`); read online with `forge: github` only (`Engine.LookupThreads`, `state.GitHubThreads`); the threads and their count are the notes (D-043) | `sf-build` |
| `conflicted` | where an open pull request would read `shipped` (after `Engine.reviewed`), its branch does not merge into the base's tip: `git merge-tree --write-tree <base> <ref>` exits 1 (`Engine.conflicted`, any path, `items_dir` included); git alone, no forge call; the conflicted paths are a note, and a git error is a note that leaves `shipped` (D-044) | `sf-ship` |

Beside the state, an item with an open pull request and work carries `State.GateBehind` (`gate_behind` in `status --json`, `gate ran <n> commits behind <base>` in `status`'s DETAIL): `git rev-list --count <sha>..<base>` from the `sha` of `<items_dir>/<ID>/gate.md` on its branch (`Engine.gateBehind`). No record, one that does not parse, or a sha that names no commit is 0, with no note. It is a detail and routes nothing (D-044 §4).

The order inside `Engine.Of` is the contract: status first, then (with no branch) dependencies, criteria, plan and questions; then (with a branch) open pull request, work and named criteria, the tests verdict, plan and questions. An open pull request with work goes through `Engine.openPR`: with the tests judge running and every criterion named it reads `tested`'s state, and a `verified` head becomes `shipped` only once the body's `## Tests judge` section says `state.CoversHead` of the current verdict's sha and the branch's last commit outside `items_dir` (`Engine.namesHead`; the draft flag is not read); a stage of several reads `shipped` (D-042). Wherever `openPR` would say `shipped`, `Engine.reviewed` asks `LookupThreads` for the unresolved review threads: any unanswered one is `commented`, next `sf-build`, and a failed lookup is a note (D-043). Where `reviewed` still says `shipped`, `Engine.conflicted` merges the branch's head with the base's tip in `git merge-tree`: a conflict is `conflicted`, next `sf-ship`; `commented`, `built`, `refuted` and `verified` keep their state whatever the merge, since each round ends in a ship whose gate meets the conflict (D-044). Plan and questions are one rule at both places (`Engine.planned`): no open questions is `planned`; open questions are `needs-owner` when the adapter runs no questions judge or its current verdict is `owner`, and `questioned` otherwise. An item about to start is one rule at both places too (`Engine.spec`): where `Of` would say `ready` or `claimed`, the spec verdict at that ref keeps the state, with next `sf-judge-spec` until a current one holds, or makes it `unready` or `needs-owner`. A built item is one rule too (`Engine.tested`): with the tests judge running, a current `pass` is `verified`, a current `fail` is `refuted`, and anything else stays `built`. A current `fail`, spec or tests, is counted (`Engine.roundsRoute`, T-055, D-078): `Engine.rounds` reads the verdict file's and `owner.md`'s history on the same ref (`git log --first-parent`, then one `cat-file --batch`), a round being a `fail` at a subject no earlier round named, restarted by a `pass`, a spec `owner` or an owner `answered` by its commit; at `judge_rounds` rounds the item reads `needs-owner` (`needs-person` on an owner `person` after the last round), and under it as before. A merged or closed pull request releases its branch, so the item is read again as if unclaimed, its status still the branch's copy. A stale branch (below) never reaches `Of` as the claim: the item is read from the base, and its notes name the branch. The picture and the reasons are in [design.md § The graph](../design.md#the-graph).

**The branch that claims an item** (`state.branchFor`): a branch whose name contains the id as a whole segment (`(^|/)<ID>(-|$)`); `main`, `master` and the base never claim. A branch the base has merged and moved past (its head held by the base, and not the base's tip: `state.Engine.merged`) claims nothing, so a merged filing branch neither hides the branch building the item nor keeps it claimed offline (BUG-006). A branch at the base's tip still claims, since refs alone cannot tell it from a claim with no commit yet; `factory claim` always commits, so its claims are never at the tip (D-020). A branch stale for the item claims nothing either (`state.Engine.stale`, D-077): the base says the item is `done` or `parked`, the branch does not hold the base's last commit to change the item's status line (else its file), its copy of the item does not say the same, and the forge did not answer that an open pull request carries it (offline, a failed lookup or `forge: none` count as none); `Engine.staleNotes` names each such branch in the item's notes, with how many of the base's commits it lacks, and says when its pull request was not checked. So the overlay, dependencies, `Ref`, `factory claim` and the brief all read the base's copy. Of the branches left, the remote wins over the local one unless the local branch of the same name is strictly ahead of it; of several remote ones, the first in name order with commits outside `items_dir` is read, else the first, and the item's notes name the others. The item's frontmatter is the base's, overlaid with the version its own branch holds (`state.overlayBranches`), so an item filed or set in progress on its branch is seen before it merges. A version that does not parse makes the item broken; a branch version that parses mends a broken base file.

## Steps, skills and briefs

`steps.Step`, one file `steps/<name>.md`; the steps today are `plan`, `build`, `ship`, `judge-spec`, `revise-item`, `judge-questions`, `judge-tests`, `judge-owner` (item scope; `judge-owner` takes a decision's id), `inception`, `item` and `retro` (project scope).

| Field | Meaning |
|---|---|
| `step`, `skill` | The step's name and the skill generated from it (`sf-plan`, `sf-build`, `sf-ship`, `sf-judge-spec`, `sf-revise-item`, `sf-judge-questions`, `sf-judge-tests`, `sf-judge-owner`, `sf-merge` (a judged decision's pull request; `brief.Build` gives it for a `judged` decision's `merge`, so it is not in `state.Skills()`), `sf-inception`, `sf-item`, `sf-retro`). A skill only `Engine.spec` names, not `nextStep`, is listed in `state.routed`, so `state.Skills()` and `TestStepsMatchTheGraph` see it. |
| `description`, `argument_hint` | Copied into the skill's frontmatter. |
| `model`, `effort` | Passed to `claude -p` as `--model` and `--effort`, and copied into the skill (D-006). The adapter's `models:` overrides them for `factory brief`, `step`, `run` and `file`, resolved in `brief.Build` and `brief.Project` through `Adapter.ModelFor`; a skill run by hand keeps the frontmatter (D-040). |
| `scope` | `item` (default) or `project`. A project step is not a node of the graph. |
| `from`, `to` | States the step starts from, and states that mean it worked. Required for item scope; every name must be in `state.Names()`. |
| `back` | Optional: states earlier on the route the step may send the item back to (the ship step's `built`, next `sf-judge-tests`). Reaching one ends the step as `sent back` unless the step started there (`runner.Step`, D-024 §3); every name must be in `state.Names()`. |
| `reads` | Parts of the brief the step gets (not the work item's `reads`, which names sections to read): `item`, `plan`, `decisions`, `items`, `read_first`, `missing`, `input`. |
| `source` | Where the text came from (lineage). |
| `judges` | Optional, on a judge step: the step whose work it judges (`judge-questions` and `judge-owner` judge `plan`, `judge-tests` judges `build`). `steps.CheckOrder` refuses a judge whose model ranks below that step's in `steps.ModelOrder` (haiku < sonnet < opus), naming both; a model outside the order is noted, not compared. `runner.Step` and `runner.Run` run it on the steps after the adapter's `models:`, before any session (D-006 §2, D-040). Not the adapter's `judges:`, which names which judges run. Not copied into the skill. |
| `before`, `after` | Optional: tools the runner runs itself, with the item's id and no model (D-007 §2, D-047). `before` runs once per step, before the brief is built and before the first session; `after` once per attempt, after its session and before the state is read. Each name must be a built-in that takes one item (`tools.ItemTool`): `steps.CheckTools` refuses an unknown name, or `next-id` and `new`, naming the step and the tool, in `go test ./steps`. The adapter's `tools:` may swap what a name runs, never which names a step lists. Not copied into the skill. `yaml.Unmarshal` ignores an unknown key, so a misspelt `befor:` is dropped silently. |
| `judgment` | 3 to 8 bullets of what good looks like, for the session and the reviewer; never graded by the engine. |

**A brief** (`brief.Brief`) is the step's body rendered with `steps.Ctx`, built by `brief.Ctx` (the item id, base, items dir, the adapter's commands through `{{cmd "name"}}`, the engine's tools through `{{tool "name"}}`, the merge sentence, the forge), after a head that names the state the step must reach and says the end of the turn is the end of the session, so checks run in the foreground and the turn never ends waiting on a background task (`brief.TurnEnds`, D-034; `factory brief --step` on a project step is an error), followed by where the item stands, the judgment bullets, the read-first list for the step (the adapter's `ReadList.For(st.Step)`, then the item's `reads`, then, for every step but the plan, the plan's `## Read first`, each entry once), each `path#heading` entry's section, resolved at the item's ref by `brief.Heading` (by heading text or GitHub anchor slug, case-insensitively, outside fenced code, to the next heading of the same or a higher level) and copied in fenced, the commands, and, as `reads` asks, the item and plan as the item's ref holds them, the items they cite, and the decisions they cite (first mention first, up to `brief.MaxDecisions` in full). A brief is read from git, so two sessions asking get the same text. It is measured as it is written: `Brief.Parts` (`brief.Part`, name and bytes) tile the text in order, `head`, `step`, `read_first`, one `section <path#heading>` per section copied in, `commands`, `item`, `plan`, `items`, `decisions` (the heading and the "Also cited" line) and one `D-059-NNN` per decision copied in, a part the step does not read being absent; `Brief.ReadFirst` (`brief.File`) sizes each `read_first` entry at the item's ref, a path with `Engine.FileSize` and a section by its length, `null` with a note for a directory, a missing path or a missing heading (shown in the brief as missing), never an error (D-026 §5, D-027 §4). `factory brief --json` prints both and `bytes`.

**A skill** is the same step rendered with `steps.SkillCtx`: the item is `$0`, commands are named in prose and a tool is always `factory <name> $0` (or `factory <name> <args>` when the call has arguments), since a skill run by hand has no adapter in hand; `factory` runs the repository's override. For the same reason a skill holds no read-first list: its header says the brief adds one (the adapter's `read_first` for the step, the item's `reads`, the plan's `## Read first`) and that without `factory` the session reads those lists itself.

**A tool call** `{{tool "name" args…}}` renders, in a brief, `factory <name> <args>`, or `factory <name> <ID>` with no arguments (`tools.Render`). The adapter's override for `name` is shown instead, its placeholders expanded, only when the call has no arguments and the line reads no `$FACTORY_*` or positional parameter; otherwise the brief shows factory's command with "(the adapter's override: `<line>`)" beside it, because only `factory` sets those (D-018 §7). The plan and build steps claim with `{{tool "claim"}}`, the plan step starts its plan with `{{tool "new" "plan" .ID}}`, the build step takes a decision's id with `{{tool "next-id" "D"}}`, and the ship step finishes with `{{tool "done"}}`. Rendering does not check that the tool exists (D-012). A name resolves, when run, to the adapter's override, else a `factory-tool-<name>` executable on the operator's `PATH`, else the built-in; factory's own commands win over all three. A path tool is never rendered by its file, so the brief stays a function of git. A tool takes one known item, unless the built-in of its name declares other arguments (`tools.Args`; `next-id <PREFIX>`), and an override or path tool of that name takes the same: an override gets them as `$1…`, a path tool as its argv, never spliced into a line (D-018). It runs from the main worktree (`Env.Root`, `FACTORY_REPO`), whichever checkout `factory` was started in.

## The adapter

`adapter.Adapter`, a repository's `.claude/factory.yml`, read from the remote before the checkout so a change takes effect when it merges: from origin's default branch, then once from the `base` that copy names (`adapter.FromBase`, D-010). The checkout's copy is used only when the remote has none, and never chooses the ref. A base is checked as a ref before git reads it (`adapter.CheckRef`).

| Field | Default | Meaning |
|---|---|---|
| `items_dir` | `docs/work-items` | Where items and their plans live. |
| `base` | origin's default branch on the remote's copy (`origin/main` in code) | The ref everything is read from and compared with. Must name a commit and not start with `-`. |
| `test_globs` | none | Pathspecs searched for `<ID> AC-n`; without them nothing is ever `built`. |
| `order` | `[priority, id]` | Sort keys for `status`, `next` and `run`: any of `milestone`, `priority`, `id`. |
| `skip_plan_kinds` | `[bug, chore]` | Kinds that go straight to `sf-build`. |
| `commands` | none | The repository's own commands by name (`gate`, `smoke`, `fast`, `test`, …), rendered into steps. `factory gate` runs `gate`, then `smoke` when it is set (D-021 §2, D-033 §2), in the item's worktree, or at the base's tip with `--base` (D-045; an adapter's override of the `gate` tool is called with `--base` too), and `factory evidence` and `factory pr` run `test` and `test_build`; the engine itself runs none, and the tools run no other. Their placeholders (`{packages}`, `{prefix}`, …) are shown as written, never expanded, except in `test` and `test_build`, where `factory evidence` and `factory pr` fill `{paths}` and `{packages}` (D-021 §3, D-023 §5): `test_build` compiles a test without running it, and splits a red on the base into `fails` and `does not build`. |
| `tools` | none | Overrides of the engine's tools by name (`claim: "bin/claim {id}"`): one shell line, in which the engine expands `{id}`, `{branch}`, `{base}` and `{items_dir}` (`tools.Expand`; it fails closed: an empty value or one outside `[A-Za-z0-9._/-]` stays as written in the brief and refuses the run, never quoted). The same values reach the line as `FACTORY_ID`, `FACTORY_BRANCH`, `FACTORY_BASE`, `FACTORY_ITEMS_DIR`, `FACTORY_REPO`, which an override should prefer. `{base}` and `FACTORY_BASE` are the base's full ref (`refs/remotes/origin/main`), as git should read it (D-010), not the short form a brief's text shows. `factory <name> <ID>` runs it in the item's worktree, else the main worktree; `FACTORY_REPO` is the main worktree. A tool with its own arguments (`next-id <PREFIX>`) gets them as `$1…`. `{{tool "claim"}}` renders it (D-007, D-012). |
| `decisions` | none | A directory of `D-NNN.md`, or one file with `## D-NNN` headings. |
| `read_first` | none | What a session reads first: a list for every step, or a map of step name (or `all`) to lists (`adapter.ReadList`; a step gets `all`'s entries then its own, each once, through `ReadList.For`; a key that names no step is never read). An entry is a path, listed in the brief and not copied, or `path#heading`, the section the brief copies in (D-027). |
| `merge` | `owner` | `owner` or `self`: who merges a green pull request. |
| `forge` | `github` | `github` or `none`. With `none`, ship fast-forwards or hands over the branch, and `done` waits for the base. |
| `session` | see below | How the runner starts sessions. |
| `judge_rounds` | `3` (`adapter.DefaultJudgeRounds`) | How many failed rounds of the spec or the tests judge in a row send an item to `needs-owner` instead of another fix (`Adapter.Rounds`, T-055, D-078). `0` is no limit; a negative value is refused by `adapter.Parse`. A pointer in `adapter.Adapter`, so `0` and unset differ. |
| `judges` | every judge in `adapter.KnownJudges` (`questions`, `tests`, `spec`, `owner`) | The judges this repository runs, by name. Unset means all; `[]` means none: a `ready` or `claimed` item goes straight to its usual next (D-036), open owner questions go straight to `needs-owner` (D-011), a `built` item straight to `sf-ship` (D-017), and no decision is a row (T-031). It names which judges run, not which step a judge reviews or on which model. |
| `models` | none | A step's model and effort by step name (`build`, not `sf-build`): `models: {build: {model: sonnet, effort: low}}` (`adapter.ModelOverride`). Each field overrides on its own; an empty one keeps the step's frontmatter. `brief.Build` and `brief.Project` resolve it with `Adapter.ModelFor`, so `factory brief --json`, `step`, `run` and `file` agree; inception and a skill run by hand keep the frontmatter. `factory step` and `factory run` refuse, before any session, a key that names no step and a set of models that puts a judge below the step it judges (the step's `judges`, D-006, D-040). |
| `budget` | none (no limit) | What `factory run` paces itself to (`adapter.Budget`, T-032, D-054 §5): `hourly_usd` and `daily_usd` bound the run log's `cost_usd` over the rolling last 60 minutes and 24 hours; `block_usd` and `weekly_usd` bound the account's usage as `usage_command` reports it (default `ccusage blocks --json`), the active 5-hour block and the blocks that started in the last 7 days. Zero or absent is no limit, and the usage command runs only when `block_usd` or `weekly_usd` is set. `FACTORY_BLOCK_USD`, `FACTORY_WEEKLY_USD` and `FACTORY_USAGE_COMMAND` override the last three, since they are the account's, not the repository's. The run waits instead of starting a session with no room; `factory status` places its due dates against `hourly_usd` and `daily_usd`. |
| `inbox` | none (off) | `factory inbox` files the repository's open GitHub issues as items (`adapter.Inbox`, T-034, D-054 §3, D-066). A bare `inbox:` decodes to nothing and is off; `inbox: {}` is on. `authors` lists the GitHub author associations filed (default and most `OWNER`, `MEMBER`, `COLLABORATOR`, `adapter.InboxAuthors`; any other value is dropped with a line, since the adapter can only narrow it); `label`, when set, must be on the issue. Off with `forge: none` (`Adapter.InboxOff`). |

`session` holds `permission_mode` (default `auto`; only `auto`, `acceptEdits`, `default`, `dontAsk`, `plan` are accepted), `allowed_tools` (only scoped `Bash(<cmd>:*)` rules for commands on `runner.SafeCommands` or named by the operator with `--allow-cmd`; others are dropped), `max_budget_usd` (per session), `worktrees` (default `../<repo>-worktrees`) and `retries` (default 3).

## The run log

`runner.Entry`, one JSON line per session attempt in `<git common dir>/factory/runs.jsonl`: `time`, `item`, `step`, `attempt`, `model`, `effort`, `session`, `turns`, `cost_usd`, `seconds`, `from`, `reached`, `outcome` (`advanced`, `sent back`, `retry`, `stuck`), `missing`, `error`, `api_error`, `worktree`, `tokens`, `brief_bytes`, `tools`, `reset`, `wait` and `pid`. `tokens` (`runner.Tokens`: `input`, `output`, `cache_read`, `cache_creation`) are the session's `modelUsage` summed over every model, minus what the same session had reported on the previous attempt, since `claude -p` reports them cumulatively across `--resume`; `cost_usd` is the same: `total_cost_usd` minus what the session had reported on the previous attempt, or the total as it is when it went down, and `runner.Result.CostUSD` (what `factory run`'s budget adds) is the sum of the step's entries (BUG-009; a line written before it carries the session's total on attempt 2 and later); `brief_bytes` is the size of the brief the step started from, on every attempt (inception's, `file`'s and `retro`'s prompt on theirs; a filing line's `item` is the new id, or `-` when it is stuck; a retrospective's line is `item` `-`, `step` `retro`, `reached` `retro` when it advanced). Both are absent, not zero, on an entry written before T-020 or from a session that printed no `modelUsage` (D-026). On an item's line, `reached` is empty when the fresh engine could not read the item after the session; that attempt is `stuck` and `error` holds the engine's error (BUG-003). `model` and `effort` are what the session ran with, the step's frontmatter after the adapter's `models:`; `effort` is absent on a line written before T-010 or from a step with none (D-040). `tools` (`runner.ToolRun`: `name`, `seconds`, `result` `ok` or `failed`, `error`) lists the step's `before:` tools on attempt 1 and each attempt's `after:` tools, in the order they ran; absent when none ran. `turns` and `cost_usd` stay the session's. A before tool's failure is one entry, attempt 1, `stuck`, zero turns, no session, `error` the tool's; an after tool's failure joins `error` after the session's and leaves the outcome to the state (D-047). A session that exits non-zero or ends `is_error` puts the result's first line and stderr's last line in `error` beside the exit status; one whose result carries `api_error_status` reads `API error <status>: <result>` and is that step's last attempt (D-049); the status is also `api_error`, on that attempt's line whatever its outcome, and absent when the session ended with no `runner.APIError`, inception's, `file`'s and `retro`'s lines included (BUG-013). `reset` is when a 429's result says the limit resets (`resets 6:40pm (Europe/Madrid)`), RFC 3339 in the zone it names, absent when the status is not 429 or the text names none the runner reads (T-032). A **start line** is written by `runner.Step` before each attempt's session (T-033, D-064): `outcome` `started`, the attempt's `time` (the same value its ending line carries), `item`, `step`, `attempt`, `model`, `effort`, `worktree` and `pid`, the factory process; `runner.IsStart` reads it, and `Report` and the medians skip it, so `factory log`'s table and `status`'s estimates are as before (`factory log --raw` prints it as it is). `runner.Running` matches each to its ending line by item, step, attempt and `time.Equal`; one with none is a session in flight, unless its `pid` names no live process (it ended with no line). A **wait line** is `factory run`'s, not a session's: `item` `-`, `step` `wait`, `outcome` `waited`, `seconds` the time waited, and `wait` (`runner.Wait`: `reason` `budget`, `refused`, `usage` or `paused` (T-033, D-065 §5: the whole time the base held `.claude/factory-paused`, `until` equal to `ended`), `detail` naming the limit, `started`, `until`, `ended`, and `interrupted` when a signal cut it short); a usage wait holds only the limit's name, the total compared, the limit and the times (T-032, D-061). Beside it, `sessions/` keeps each session's JSON output and its prompt. `factory status` reads it too, for each open item's estimate (`runner.Medians`, `runner.PassPath`, `runner.Estimates`: the run log's median cost and seconds per kind and step, summed over the item's pass path, and a due date that places the queue against `budget.hourly_usd` and `daily_usd` from now; D-062), recomputed on every call and never state. It is what `factory retro` puts in front of the retrospective (D-050), and evidence for the success measures in [vision.md](../vision.md#success-measures); nothing reads it as state.

Its one reader is **the report** (`runner.ReadLog`, `runner.Report`, `runner.Totals`, D-013), which `factory log` prints: a `runner.Row` per item with steps run, first, retries, refused, cost, tokens (`Row.Tokens`, summed over the entries that have them, nil when none has; `Row.Untokened` counts the others), session seconds, and cycle time from the item's first session to the end of its last `ship` that `advanced`. An item's entries of one step are taken in `time` order (ties by `attempt`, `outcome`, `session`), and a step starts at each entry with `attempt` 1; refused (`runner.IsRefused`: the entry neither `advanced` nor was `sent back`, and carries `api_error`, or is a line from before that field whose `error` names the refusal in BUG-012's words or is exactly `exit status 1` after at most one turn at no cost) counts the sessions the API refused, and nothing else counts them; steps counts the steps with an attempt that was not refused, first those whose first such attempt `advanced` or was `sent back`, and retries the later ones (D-051). Inception's `item: "-"` is a row like any other; a wait line is none (`runner.IsWait`): `runner.Waited` sums its seconds by reason, and `factory log` prints them under the table as `waited <d> (budget <d>, refused <d>, usage <d>)`, with `, paused <d>` before the parenthesis closes when the run was paused (T-033); `--json` and `--raw` are unchanged (T-032). The fold depends on no line order.

## Decisions

`docs/decisions/D-NNN.md` here; elsewhere whatever `decisions` names. The engine finds a decision by id to copy it into a brief, from the item's branch first and then the base. Where `decisions` is a directory and the adapter runs the `owner` judge, a decision is also a row (T-031, D-055): `state.New` loads the base's `D-NNN.md` files (`Engine.loadDecisions`, not recursive, so `judgments/` stays out; `state.DecisionStatus` reads the `**status**:` line, as `factory pr`'s Decisions section does), and `Engine.Of` reads a decision's id before any item (`Engine.decisionOf`). With `decisions` unset or one file, no decision is a row.

**Owner verdict.** `<decisions>/judgments/D-NNN.md`, written by the `judge-owner` step (`sf-judge-owner`) on the branch named exactly `docs/D-NNN-judge` (`Engine.judgeBranch`; the local branch when strictly ahead, a closed pull request releases it): frontmatter `judge: owner`, `verdict: accept | supersede | person` and `sha`, the decision's blob on the base before the judge's edit (`Engine.DecisionVerdict`). It is current against the **base's** blob wherever it is read (`Engine.current`), so an edit to a still-proposed decision lists it again; another value, a short sha or a file that does not parse counts as none, with a note. A verdict file's verdict and findings are notes in every state.

| State | Derived when | Next |
|---|---|---|
| `proposed` | the base's file reads `**status**: proposed`, and no current owner verdict on the base or on `docs/D-NNN-judge` | `sf-judge-owner`; none, with a note, when the adapter's `judges` leaves out `owner` |
| `judged` | still `proposed` on the base, and a current `accept` or `supersede` on `docs/D-NNN-judge`; under `merge: self` with a forge, only while that branch merges into the base (`Engine.mergeTree`), else `proposed` with a `conflicts with` note (D-071 §6) | `merge`: a person's under `merge: owner`; under `merge: self` the `merge` step (`sf-merge`) merges its pull request |
| `needs-person` | a current `person` verdict, on the base or the judge branch: one of D-054 §2's cases | `person` |
| `decided` | the base's status is not `proposed`, or the base holds a current `accept` or `supersede` | none; `factory state` reads it, no list shows it |

`Engine.All` lists the `proposed`, `judged` and `needs-person` decisions first, lowest id first, then the items; `Engine.NextReady` returns the first `proposed` one (and under `merge: self` a `judged` one) before any ready item, and `runner.pick` takes it in the same order (D-055 §4); under `merge: self`, `NextReady` takes a `shipped` item next `sf-ship` before a ready one too (T-035).

**Branch decisions** (T-035, D-071 §3). Under `merge: self` with the owner judge, a `D-NNN.md` an item's branch **adds** (`Engine.BranchDecisions`, `git diff --diff-filter=A` against the merge-base, not `judgments/`) is judged on that branch: its verdict is `<decisions>/judgments/D-NNN.md` on the branch, its `sha` the decision's blob **at the branch, after the judge's last edit** (`BranchDecision.Current`). It is owed while it reads `proposed` or has a verdict, and no current `accept` or `supersede` pins it; `Engine.branchDecided` sends a `built`, `verified` or `shipped` item with an owed one to `sf-judge-owner` (notes per decision, the brief's `branch decisions` part), and makes it `needs-person` on a current `person`. A branch decision is not a row. `factory status` keeps those rows without `--all`. Status (`proposed`, `accepted`, `superseded`) is what drops a judged decision once merged: the judge's own `accept` edit moves the blob past the verdict's `sha`.

## Key invariants

1. **A state is a pure function of git and the forge.** Same refs and same pull requests, same state. Nothing in a working tree, the run log or a session's report counts (D-001, D-003).
2. **One branch per item, found by name.** The id is a whole segment, so `T-1` never claims `T-15`'s branch.
3. **Built means named.** An item is `built` (and so `verified` or `refuted`) only when a test file on its branch names every criterion; `shipped` only when an open pull request exists; `done` only when no open pull request still carries it and, when the forge holds none for the branch, the base says `done` (D-048).
4. **Steps and the graph agree.** Every `from`, `to` and `back` is a state the engine derives, and every `sf-*` skill `nextStep` names has a step file (`TestStepsMatchTheGraph`).
5. **The adapter narrows, never widens.** A repository can choose a supervised permission mode and name scoped commands from the safe list; anything wider needs the operator (`TestTheAdapterCannotWidenPermissions`). The adapter that counts is the remote's, read from origin's default branch; a checkout or an unmerged branch never chooses which ref it is read from, and a base is a ref git cannot read as an option (D-010, `TestTheAdapterIsReadFromItsBase`).

## For the next milestones

M1 adds judges (T-007, T-009, T-008; the spec judge is benchmarked with and without it on its first release, D-038), per-step model overrides (T-010, D-040), tools (T-011 to T-014), the evidence and outcome reports and the per-step read lists (T-016 to T-021, D-019) and studiolo's adoption; M2 brings kaze-webapp onto the factory ([vision.md § Milestones](../vision.md#milestones)).

### Invariants a change must not break

- The five above. A judge's verdict and a tool's output enter the model only as **files on the item's branch** the engine reads like any other; never as state the engine stores (D-005, D-007).
- A new state is derived, never set: it needs a rule in `Engine.Of` over things already in git or the forge.
- The run log stays write-only for the engine; only the report, the pacing and the estimate read it, and never as state (T-032).

### Extension points in the model

| To add | Where it goes |
|---|---|
| A state (a judge's `fail` or `owner` route, for example) | A constant, `state.Names()`, `nextStep`, a case in `Engine.Of` in the right precedence, this view's table, design.md's graph, `state_test.go` |
| A verdict (D-005) | `<items_dir>/<ID>/judgments/<judge>.md` with `verdict` and `sha`; read with `Engine.Verdict` (on `Engine.Show`, like the plan), and the judge's name added to `adapter.KnownJudges` so `judges` defaults to it. A sha pinned to a commit is current through `Engine.OnlyItemsChangedSince` (records), one pinned to a blob through `Engine.current`; a judge routed by the next step rather than a state of its own (the spec judge) adds its skill to `state.routed`; the tests verdict uses `Engine.OwnWorkUnchangedSince` when a clean base merge should not count (the tests verdict, D-041); findings reach the next session as notes through `Verdict.Findings`. A decision's verdict is `<decisions>/judgments/D-NNN.md`, read with `Engine.DecisionVerdict` (T-031) |
| A step or judge | `steps/<name>.md` with `from`, `to`, `reads`, `model`, `effort`, `judgment`; a judge also `judges: <step>` |
| A part of the brief | A new `reads` key and a block in `brief.Build` guarded by `wants`, closed with `mark(name)` so `Brief.Parts` measures it |
| An adapter field | `adapter.Adapter`, `defaults()`, the table above, `examples/*.yml`, the inception step |
| A work-item field | `items.Item`, the table above, [process.md §1](../process.md#1-work-items), `_TEMPLATE.md`, `TestWorkItemsAreWellFormed` |
| A forge | `state.PRLookup` and its choice in `cmd/factory` for reading, and `outcome.Forge` for the merged pull requests `log --outcomes` reads; `tools.Forge` and `forgeFor` for `factory pr` writing (see the [development view](development-view.md#for-the-next-milestones)) |

### Known limits

- A criterion named only in a comment counts as named.
- `status: in-progress` with no branch reads `ready` with a note; status is not a claim.
- A plan has no structure the engine reads beyond its owner questions.
- A `questioned` item with no branch (a plan merged through a filing pull request) is not picked by `factory run`, which takes only items with a branch; brief or step it by id.
- `log --outcomes` takes an item's merge as the first first-parent commit of the base at which its file reads `status: done`. Under a merge commit that is the merge; under fast-forward merges (`forge: none`) the first-parent chain runs through the branch, so it is the branch's own `docs(<ID>): done` commit, and a `fix` on the branch after it counts as rework (D-025).
- A branch merged by squash or rebase is not held by the base, so it still claims the item offline until it is deleted; online its merged pull request releases it. One merged by fast-forward claims until the base moves on (D-020).
- A plan the owner answers only in part is `questioned` again, and the judge runs once more (one session).
