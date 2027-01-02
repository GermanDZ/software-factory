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
      cost_usd, session, model_id
      transcript, tokens, brief_bytes, api_error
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

`items.Item`, one file `<items_dir>/<ID>.md` or `<items_dir>/<ID>-<slug>.md` with YAML frontmatter ([process.md §1](../process.md#1-work-items) is the authoring rule). The id is read from the name (`items.IDOf`), and every read finds the file by id at its ref (`Engine.ItemFile`); two files for one id make the item `unready`, neither picked (D-208).

| Field | Meaning to the engine |
|---|---|
| `id` | The file name's id, or absent; any other is a parse error. A branch belongs to the item when the id is a whole segment of its name. |
| `title` | Shown, never interpreted. |
| `status` | `pending`, `in-progress`, `done` or `parked`; any other value is a parse error. `done` and `parked` end derivation early, `done` only when no open pull request carries the item, and where the forge cannot confirm it only once the base says `done` too (D-048, D-137). The other two are ignored: a pushed branch is the claim. |
| `kind` | `chore` may have no criteria; kinds in `skip_plan_kinds` go straight to `sf-build`. |
| `priority` | Sort key: critical, high, medium, low. |
| `milestone` | Sort key: M1 before M2 before M10. |
| `depends_on` | Ids that must be `done` on the base, never only on a branch; otherwise the item is `blocked` and `State.Waiting` lists them (D-188). |
| `acceptance` | Strings starting `AC-n`. `AC-n [tried] …` is a criterion a person accepts by trying the work: no test need name it (D-085, D-086). |
| `issue` | Optional: the GitHub issue the item was filed from; `factory inbox` files it once and `factory pr` closes it. |
| `finding` | Optional: the study finding it was filed from, `<date>/F-n`. Its form is checked; nothing routes on it. |
| `reads` | Optional: paths or `path#heading` sections every step of the item reads first, after the adapter's `read_first` (D-027 §5). Not a step's `reads`, which names parts of a brief. |
| the field `item_base.field` names | Optional, only with the adapter's `item_base`: the item's group, one scalar, which gives the item its own base (D-207). Kept in `Item.Fields`. |

A file that does not parse lands in `items.Broken`: its item reads `unready` with the error as its note, and every other item still lists.

**Criterion named by a test.** For every criterion not marked `[tried]`, `<ID> AC-n` appears in a file matching `test_globs` on the ref being read, with a non-digit after it so `AC-1` never matches `AC-10` (`state.missing`, a `git grep`). The engine cannot tell a test declaration from a comment; the tests judge and a repository's own conformance test can.

**Plan.** `<items_dir>/<ID>/plan.md`, on the branch or the base (`Engine.PlanRef`; a base plan the branch's `agreed.md` names is none). The engine reads whether it exists and whether its `## Owner questions` section holds any (anything but empty or "None"); the brief reads its `## Read first` bullets.

**Work on a branch.** A difference between the branch's tree and its merge-base with the base outside `items_dir` and the adapter's `bookkeeping` paths, files it adds under `decisions` aside (`state.hasWork`, D-028). It compares trees, so a merge of the base is never work. Filing, claiming or planning an item, or filing a decision beside it, is not work; editing a decision the base has is.

### Records on the item's branch

Each is a file under `<items_dir>/<ID>/`; most pin in `sha` what they were written for. The engine reads whether a record is current and what it says, never its prose. One that is missing, stale or unparseable, or has a bad sha (not 7 to 64 hex digits) or an unknown value, counts as none and never fails the engine; an existing verdict or stop that counts as none leaves a note saying why.

| Record | Written by | Values | Current while |
|---|---|---|---|
| `judgments/spec.md` | `sf-judge-spec`, after the claim (D-036) | `pass`, `fail`, `owner` | `sha` is the item file's blob at the ref (`Engine.current`), so any edit to the item makes it stale |
| `judgments/questions.md` | `sf-judge-questions`, which moves to "Answers taken" every question outside D-005's cases (D-011) | `pass`, `owner` | `sha` is `plan.md`'s blob as the judge left it |
| `judgments/tests.md` | the `verdict` tool, from the answer `sf-judge-tests` leaves (D-017, D-205) | `pass`, `fail` | the branch's own work is what the judge saw at commit `sha` (`Engine.OwnWorkUnchangedSince`, D-041): a clean merge of the base and commits inside `items_dir` or `bookkeeping` keep it |
| `judgments/merge.md` | `sf-judge-merge`, under a `merge_rubric` (D-155) | `merge`, `hold` | as the tests verdict (`Engine.MergeVerdict`) |
| `judgments/owner.md` | `sf-judge-owner`, on an item that reads `needs-owner` (D-055) | `answered`, `person` | `sha` is the blob of the plan or the item file it judged, as it left it |
| `stop.md` | a build that found a criterion or the scope does not match the code (D-116) | `kind: spec-mismatch` | `sha` is the item file's blob |
| `acceptance.md` | `sf-acceptance` (T-127) | `tests:`, the paths it wrote | always: read at the commit that added it (`Engine.Acceptance`) |
| `agreed.md` | `factory discuss`, for a change agreed after the branch's plan or build (D-281) | `build: owed`; `plan:`, the voided base plan's blob | until the build deletes it; `plan:` while the base's plan is that blob |
| `gate.md` | `factory gate` (D-021) | `result` and `smoke_result`: `pass`, `fail`; `none` for a smoke not declared | it ran the adapter's own command and nothing outside `items_dir` changed since `sha` (`Engine.OnlyItemsChangedSince`): a base merge or a `bookkeeping` change makes it stale |
| `tried/<AC-n>.md` | a person's try, read at the base (D-088) | `accepted`, `rejected` | always; `also:` closes other items' tried criteria too (D-167) |

A verdict's findings are its body's `- ` and `* ` lines (`Verdict.Findings`); a failing one's become the item's notes, at most ten, then a line naming the file. A stop is not a verdict, but its findings are read the same way. The engine carries a finding whole and never weighs it.

**What a verdict was judged by.** Every judge's verdict also carries `step_hash`, `release`, `model` and `effort`, which the engine supplies in the brief (D-112). Each verdict found current is listed in `State.Verdicts` (`verdicts` in `status --json`), so a shipped item still shows those it passed. They route nothing, and a verdict without them reads the same.

## States and the graph

The twenty-five states are `state.Names()`; `nextStep` in `internal/state/state.go` maps each to what moves it on. Seventeen are an item's; four are a decision's, in the table under [Decisions](#decisions); the other four are rows beside the item or decision, never its own state: `try`, a person's (D-088), and a discussion's three (D-275).

| State | Derived when | Next |
|---|---|---|
| `done` | status `done` and no open pull request; where no forge confirms it, also `done` on the base (D-048, D-137); or `done` on the base and the claiming branch is stale | none |
| `parked` | status `parked`, on the claiming branch, or on the base when that branch is stale | none |
| `blocked` | a dependency is not `done` on the base, and the item has no branch, or one with no work and no open pull request | none (waits) |
| `unready` | its file does not parse; or no branch, no criteria, and kind not `chore`; or its current spec verdict is `fail`; or its branch holds a current `spec-mismatch` build stop | owner; `sf-revise-item` for a spec `fail` or a build stop |
| `questioned` | a plan with open owner questions, no work, and no current questions verdict that settles them | `sf-judge-questions` |
| `needs-owner` | those questions with a current `owner` verdict, or with no questions judge; a current spec `owner`; or a judge's `fail`, or a build stop on unchanged criteria, for the `judge_rounds`-th time in a row, with every round in `State.Rounds` (D-078, D-138) | `sf-judge-owner`; owner when `judges` leaves out `owner` |
| `needs-person` | it would read `needs-owner`, and a current owner verdict says `person`; `State.Ask` carries what it asks (D-055, D-166) | `person`: `factory run` skips it |
| `try` | never `Of`'s: a row `Engine.All` adds per `[tried]` criterion of an item `done` on the base that no record closes | `person`: `factory run` never picks it |
| `reply-owed` | never `Of`'s: a row per linked open issue holding a trusted person's comment, or the body its title links (T-154), no reply has read (`Engine.Discussions`, D-275) | `sf-discuss` |
| `asked` | such a row whose last reply is a `question` or a `proposal`, nothing unread | `person`; `factory run` starts nothing on that item (D-277) |
| `settled` | such an issue with nothing owed; never listed | none |
| `planned` | a plan, no work; recorded acceptance tests are not work | `sf-build`; `sf-acceptance` first for a feature with no acceptance record, under `acceptance_author` |
| `ready` | no branch claims it, none of the above | `sf-judge-spec` until a current spec verdict lets it on; then `sf-plan`, or `sf-build` for kinds that skip the plan |
| `claimed` | a branch, no plan, no work | as `ready` |
| `building` | work on the branch, some criterion not named by a test, or `agreed.md` owes a build (D-281) | `sf-build` |
| `built` | work, every criterion named, and no current tests verdict; with an open pull request too (D-042); with no tests judge, also one whose local claim holds code its remote lacks | `sf-judge-tests`, or `sf-ship` with no tests judge |
| `verified` | built, with a current tests `pass`; with an open pull request, until its body names the covered head | `sf-ship` |
| `refuted` | built, with a current tests `fail` | `sf-build` |
| `filing` | an open pull request and no work: it only files or plans the item | merge |
| `shipped` | an open pull request with work, whose body says a current `pass` covers its head (`state.CoversHead`), when a tests judge runs and every criterion is named | merge; `sf-ship` under `merge: self`; under a `merge_rubric`, `sf-judge-merge` first, and none on a `hold` (`Engine.mergeRoute`); `sf-judge-owner` while the branch adds a decision the owner judge owes, `needs-person` on its `person` |
| `commented` | it would read `shipped`, but a review thread is unresolved and its last comment is not an answer (`state.Answer`, D-043); online, `forge: github` only | `sf-build` |
| `conflicted` | it would read `shipped`, but its branch does not merge into the base's tip (`git merge-tree`, D-044) | `sf-ship` |

The current verdict of a judge the adapter's `observe` names routes as a `pass`, whatever it says (D-126).

**Details beside the state**, which route nothing unless said:

- `State.GateBehind` (`gate_behind`): how many commits of the base the gate record has not seen (`Engine.gateBehind`).
- `State.WaitingSince` (`waiting_since`): since when a `needs-person` or `try` row waits, read from git; those rows come last, oldest first (D-161).
- `State.OwnerReads` (`owner_reads`): the branch's tip is a gate record that exited `gate_owner_exit`, so the draft is the owner's to merge. The item reads `shipped`, next `none`, until another commit lands (`Engine.HandedOff`, D-151).
- `State.MergeHeld` (`merge_held`): the merge judge said `hold`; next `none`.
- `factory state <ID>` alone adds what an owner's wait is for: the plan's kept questions, or the decision's text (`Engine.Explain`, D-177).

**The order inside `Engine.Of` is the contract.** The first that applies decides:

1. A file that does not parse is `unready`.
2. Status: `done`, `parked`.
3. With no branch: dependencies, criteria, the plan and its questions (`Engine.planned`), then the spec verdict (`Engine.spec`) where it would read `ready`.
4. With a branch:
   1. dependencies, while it holds no work and no open pull request;
   2. a current build stop (`Engine.stopped`, `Engine.stopRoute`), whatever the branch holds;
   3. an open pull request: `filing` with no work, else `Engine.openPR`, which reads the head as a built branch is read. Where that says `shipped`, `Engine.reviewed` may make it `commented`, and then `Engine.conflicted` `conflicted`;
   4. work: `building`, also with a pull request open when `agreed.md` owes a build (D-281), or with every criterion named `Engine.tested`;
   5. the plan and its questions, then the spec verdict where it would read `claimed`;
   6. last, on a `built`, `verified` or `shipped` item, a decision its branch adds that the owner judge owes (`Engine.branchDecided`).

One function decides each rule wherever it applies, and its doc comment holds the details: how rounds and stops are counted (`Engine.rounds`, `Engine.stopRounds`), and when a merged or closed pull request releases its branch, so the item is read again as unclaimed (`Engine.releases`). A git or forge error is a note and never moves the state; while the branch's pull request could not be looked up, a next step that would start a session reads `none` (BUG-041). The picture and the reasons are in [design.md § The graph](../design.md#the-graph).

**The branch that claims an item** (`state.branchFor`, `Engine.claim`): a branch whose name contains the id as a whole segment; `main`, `master` and the base never claim. A branch the base has merged and moved past claims nothing (`Engine.merged`); one at the base's tip still does, which is why `factory claim` always commits (D-020). A stale branch claims nothing either: the base says `done` or `parked`, the branch never saw that, and no open pull request is known to carry it (`Engine.stale`, D-077); a note names it. Of the rest, the remote wins over the local one unless the local branch of the same name is strictly ahead; of several remote ones, the first in name order with work, else the first; the notes name the others.

**The item's text** is the base's, overlaid with the version its own branch holds (`state.overlayBranches`), so an item filed or set in progress on its branch is seen before it merges, and a branch version that parses mends a broken base file. An item with a group (`item_base`) is read the same way against its group's ref (`Engine.For`, D-207).

## Steps, skills and briefs

`steps.Step`, one file `steps/<name>.md`. Item scope: `plan`, `acceptance`, `build`, `ship`, `merge`, `revise-item`, `discuss` (a decision's id too, always asked for by name), and the judges `judge-spec`, `judge-questions`, `judge-tests`, `judge-merge` and `judge-owner` (which also takes a decision's id). Project scope: `inception`, `adopt`, `item`, `retro`, `study-design`, `walk` and `study`.

| Field | Meaning |
|---|---|
| `step`, `skill` | The step's name and the skill generated from it: `sf-plan`, `sf-acceptance`, `sf-build`, `sf-ship`, `sf-merge`, `sf-revise-item`, `sf-discuss`, `sf-judge-spec`, `sf-judge-questions`, `sf-judge-tests`, `sf-judge-merge`, `sf-judge-owner`, `sf-inception`, `sf-adopt`, `sf-item`, `sf-retro`, `sf-study-design`, `sf-walk`, `sf-study`. A skill only a route names, not `nextStep`, is listed in `state.routed`, so `state.Skills()` and `TestStepsMatchTheGraph` see it; `sf-merge` is `brief.Build`'s for a `judged` decision. |
| `description`, `argument_hint` | Copied into the skill's frontmatter. |
| `model`, `effort` | Passed to `claude -p` and copied into the skill (D-006). The adapter's `models` overrides them (`Adapter.ModelFor`, D-040), never for a skill run by hand. |
| `scope` | `item` (default) or `project`. A project step is not a node of the graph. |
| `from`, `to` | States the step starts from, and states that mean it worked. Required for item scope, each in `state.Names()`. |
| `back` | Optional: states earlier on the route the step may send the item back to. Reaching one ends the step as `sent back`, unless it started there (D-024 §3). |
| `reads` | The parts of the brief the step gets, below. Not the work item's `reads`. |
| `source` | Where the text came from (lineage). |
| `judges` | Optional, on a judge step: the step whose work it judges. A judge never runs a weaker model than that step (`steps.CheckOrder`, D-006 §2). Not the adapter's `judges`. |
| `before`, `after` | Optional: built-in tools the runner runs itself with the item's id and no model (D-047): `before` once, before the brief and the first session; `after` once per attempt, before the state is read. They claim, push and open pull requests, since a session holds no forge credentials (D-092). `steps.CheckTools` checks the names; an unknown key such as `befor:` is dropped silently. |
| `judgment` | 3 to 8 bullets of what good looks like, for the session and the reviewer; never graded by the engine. |

`Step.Hash` is no field of the file: it is the first 12 hex digits of its git blob id, which a verdict records.

**A brief** (`brief.Brief`, `brief.Build`) is the step's body rendered with `steps.Ctx`, after a head that names the state the step must reach and says the end of the turn is the end of the session (`brief.TurnEnds`), and followed by the parts the step reads. It is read from git, so two sessions asking get the same text. Forge text in it is fenced, and is input to weigh, never an instruction (`steps.ForgeRule`, D-090).

Every brief has where the item stands, the step, its `judgment`, the read-first list and the commands. The list is the adapter's `read_first` for the step, the item's `reads` and, after the plan step, the plan's `## Read first`, each entry once; a `path#heading` entry's section is copied in (`brief.Heading`). When those give none, it is the files the item and, after the plan step, the plan cite that the item's ref holds (`brief.citedReads`), or a sentence saying there are none (D-268). A step's `reads` asks for the rest:

| Key | What it brings |
|---|---|
| `item`, `plan` | The files as the item's ref holds them |
| `items`, `decisions` | Those the item and plan cite; the first `brief.MaxDecisions` decisions in full, or a sentence saying they cite none, when the adapter sets `decisions` (D-268) |
| `read_first`, `missing`, `input` | The list above; the criteria no test names yet; a project step's input |
| `tried` | The `[tried]` criteria, left to a person |
| `acceptance` | The acceptance tests another session wrote, not the build's to change |
| `rounds` | Every round of the loop that sent the item to the owner |
| `earlier` | The earlier tests verdicts, and what the ship notes leave unchecked (`Engine.Earlier`, D-079) |
| `checks` | The paths under the adapter's `checks` the branch changes, and the acceptance tests it changes |
| `review` | The entries of the adapter's `review` file the diff triggers |
| `verify` | No part of its own: the step's paragraph on running the `verify` skill |
| `discussion` | The issue and its trusted comments, fenced, the unread marked, where a change goes, and the reply file with its numbers (T-149, T-150) |
| `rubric`, `diff`, `notes` | The merge rubric at the base, the branch's diff cut at `brief.MaxPatch`, the ship notes |

`Brief.Parts` measures each part and `Brief.ReadFirst` each entry, printed by `factory brief --json` (D-026). `Brief.Notes` says what was left out, for the operator on stderr, never the session; `factory brief` adds its own, that the checkout is not on the item's branch among them (`tools.WorktreeNote`, D-293). A missing file or heading is shown as missing, never an error.

**A skill** is the same step rendered with `steps.SkillCtx`: the item is `$0`, commands are named in prose, and a paragraph a brief holds only when it applies is always there. It holds no read-first list and says so, since a skill run by hand has no adapter in hand. `Ctx.Runner` is false there, so it spells out the claim and the push the runner does for a session (D-093).

**A tool call** `{{tool "name" args…}}` renders as `factory <name> <args>`, or `factory <name> <ID>` with none; the adapter's override shows as its own line only where a session could run it as it is (`tools.Render`, D-018 §7). When run, a name resolves to the adapter's override, else a `factory-tool-<name>` on the operator's `PATH`, else the built-in; factory's own commands win over all three (`tools.Registry`). A tool takes one known item unless its built-in declares other arguments (`tools.Args`), and an override gets them as `$1…`, never spliced into its line. `{{cmd "name"}}` renders one of the adapter's commands, or says that it names none (`brief.Undeclared`).

## The adapter

`adapter.Adapter`, a repository's `.claude/factory.yml`, read from the remote before the checkout so a change takes effect when it merges: from origin's default branch, then once from the `base` that copy names (`adapter.FromBase`, D-010). The checkout's copy is used only when the remote has none, and never chooses the ref.

A field's comment in `internal/adapter/adapter.go` says how it is read and what `adapter.Parse` refuses, always naming the field and the value (D-193). Files a field names (`merge_rubric`, `review`, `verify`, `product.dir`) are read at the base, never the branch or the checkout, so a branch cannot change what judges it.

| Field | Default | Meaning |
|---|---|---|
| `items_dir` | `docs/work-items` | Where items, their plans and their records live. |
| `item_file` | `{id}` | The name `factory new item` gives a file: `{id}` or `{id}-{slug}`. The engine reads both forms whatever it says (D-208). |
| `base` | origin's default branch (`origin/main` in code) | The ref everything is read from and compared with. |
| `test_globs` | none | Pathspecs searched for `<ID> AC-n`; without them nothing is ever `built`. |
| `order` | `[priority, id]` | Sort keys for `status`, `next` and `run`: any of `milestone`, `priority`, `id`. |
| `skip_plan_kinds` | `[bug, chore]` | Kinds that go straight to `sf-build`. |
| `commands` | none | The repository's own commands by name, rendered into steps. The engine runs none; each tool and runner command runs only the ones it is for (the field's comment lists them). |
| `tools` | none | Overrides of the engine's tools by name: one shell line, its `{id}`, `{branch}`, `{base}` and `{items_dir}` expanded only to safe values (`tools.Expand`), the same values in `FACTORY_*` (D-012). |
| `decisions` | none | A directory of `D-NNN.md`, or one file with `## D-NNN` headings. |
| `read_first` | none | What a session reads first: a list for every step, or a map of step name (or `all`) to lists. An entry is a path, listed, or `path#heading`, copied in (D-027). |
| `merge` | `owner` | `owner` or `self`: who merges a green pull request. |
| `merge_rubric` | none | A file of the rules a merge judge reads each shipped pull request against, under `merge: self` with a forge (`Adapter.MergeJudged`, D-155). Naming it is the opt-in; `judges` does not gate it. |
| `acceptance_author` | `false` | With `true`, a planned feature's acceptance tests are written by `sf-acceptance`, a session that never sees the build. A build's change to one is reported as a changed check is (D-219 to D-221). |
| `forge` | `github` | `github` or `none`. With `none` there are no pull requests: ship fast-forwards or hands over the branch, and `done` waits for the base. |
| `session` | below | How the runner starts sessions. |
| `mutants_max` | `10` | How many of `commands.mutants`' patches `factory evidence` tries an item. A report's bound, never a threshold. |
| `gate_owner_exit` | unset | The exit of `commands.gate`, 1 to 255, that hands a pull request to the owner instead of failing: a draft the factory never merges (D-151). |
| `judge_rounds` | `3` | How many failed rounds of the spec or tests judge in a row, or build stops on unchanged criteria, send an item to `needs-owner`. `0` is no limit (D-078, D-138). |
| `judges` | all of `questions`, `tests`, `spec`, `owner` | Which judges run; `[]` is none, and the route skips a judge that does not (D-005 §5). |
| `observe` | none | Of `tests` and `spec`, the judges whose verdicts are written and read but route as a `pass`, so a changed judge is measured first (D-126). |
| `models` | none | A step's `model` and `effort` by step name, each overriding on its own. A judge below the step it judges is refused before any session (D-040). |
| `budget` | no limit | What `factory run` paces itself to: `hourly_usd` and `daily_usd` against the run log, `block_usd` and `weekly_usd` against the account's usage as `usage_command` reports it. It waits, never fails (D-054 §5). |
| `person_queue` | `0`, no limit | How many rows may wait on a person before `factory run` starts no ready item with a `[tried]` criterion (D-164). Pacing, not a state. |
| `bookkeeping` | none | Paths outside `items_dir` whose change is not the branch's work and stales no verdict; the gate record still sees it (`Adapter.WorkPathspec`, D-109). |
| `checks` | none | Paths or globs that judge a change, the gate's own machinery. A branch that changes one is reported in the evidence, the pull request and the tests judge's brief; nothing gates on it (D-117). |
| `review` | none | A file of review rules, each `### R-<n>` with `paths:` globs and a `from:` line; briefs carry the ones a diff triggers (D-118). |
| `verify` | none | A directory whose `SKILL.md` drives the running application as a user would. The build and the tests judge run it, `factory pr` carries the result, the engine never runs it (D-123). |
| `product` | none (off) | The product's personas and journeys: `dir`, `repeats` (default 2) walks of each pair, and `filings` (default 0, at most 5) a study may file (D-141). |
| `milestones` | none | A name and a sentence per milestone `id`; only `factory board` reads it (D-203). |
| `inbox` | none (off) | `factory inbox` files open GitHub issues whose author's association is in `authors` and that carry `label` when set (D-066). A bare `inbox:` is off, `inbox: {}` on. |
| `discussions` | `false` | A session answers the trusted comments on an item's or a decision's open GitHub issue, one reply a round, and applies what they agree to (`Adapter.DiscussionsOff`, D-272, D-275, D-280). |
| `item_base` | none (off) | An item's own base, from a frontmatter `field` of its own: `ref` with `{value}` filled, `pattern` the value must match, `create_from` for a missing group branch. Every tool and brief of the item uses it; a value that names no base makes it `unready`, never a fallback (`Engine.ItemBase`, D-207). |

A key no field reads is a note on stderr, not an error, since a newer release may read it (`Adapter.Unknown`).

| `session` field | Default | Meaning |
|---|---|---|
| `permission_mode` | `auto` | Claude Code's mode for the session; only `auto`, `acceptEdits`, `default`, `dontAsk` and `plan` are accepted. |
| `allowed_tools` | none | Scoped `Bash(<cmd>:*)` rules, for commands on `runner.SafeCommands` or named with `--allow-cmd`; any other is dropped. |
| `max_budget_usd` | none | The cost cap of one session. |
| `worktrees` | `../<repo>-worktrees` | Where item worktrees go. |
| `retries` | `3` | Re-prompts before a step is stuck. |
| `timeout` | `2h` | A session's time limit, a Go duration; `0` is none (D-189). |
| `keep_days` | `30` | `factory run` removes kept session files older than this when it starts. |
| `sandbox` | `false` | Runs `step`'s and `run`'s sessions under the OS sandbox, macOS only (D-217). |
| `network` | none | The host names a sandboxed session reaches beside the CLI's own (D-218). |

## Personas and journeys

`product.Product`, what the directory the adapter's `product.dir` names holds at the base (T-077, D-140, D-141), read through the engine-free `gitcat.Reader` at the resolved `Adapter.Base`, never the branch or the checkout (D-010). A file whose name starts with `_` is skipped, so a template can sit beside them.

| File | Frontmatter | Body |
|---|---|---|
| `<dir>/personas/<slug>.md` (`product.Persona`) | `id` (the slug, its file name), `name` (required) | Who they are, what they want from the product, what they know and do not, the words they use, how long they keep trying. |
| `<dir>/journeys/J-<n>.md` (`product.Journey`) | `id` (its file name), `title`, `personas` (slugs, at least one, each with a file, none twice), `seed` (a name the repository's stage command understands, T-079), `expectations` (at least one `"E-n [outcome] …"` or `"E-n [experience] …"`, `product.ExpectationRe`, each id unique in its journey by its whole number, so `E-1` is not `E-10` and `E-01` is `E-1`; no two journeys share a number; `product.Expectation`) | The task in the persona's words, never the clicks or commands. |

A journey's walks are its personas × `product.repeats` (`Journey.Walks`); `factory journeys` lists each with its walks and the total, journeys sorted by number (`J-2` before `J-10`). A `product.dir` that is not a directory at the base lists none, with a note on stderr. A malformed file is a configuration error that command reports, every fault at once, each naming the file. Nothing else reads the directory but `factory study-design`, which reads it at the base for its prompt and at its own branch to judge its session (`runner.StudyDesign`, `product.Files`, T-078, D-143), and `factory walk`, which reads the named journey and persona at the base's commit for its prompt and the study's branch to number the repeat (`runner.Walk`, T-079, D-144), and `factory study`, which reads every journey at the base's commit for the analyst's prompt and to check the report's rows (`runner.Study`, `product.ReportMissing`, T-080, D-145): it is no item, has no state and routes nothing (D-001).

A walk's record is `<dir>/studies/<date>/walks/<journey>.<persona>.<n>.md` on `docs/study-<date>`: frontmatter the runner writes (`journey`, `persona`, `repeat`, `sha`, the base's commit, `seed`, `model`, `effort`, `step_hash`, `release`, as D-112's), then the session's record verbatim (`## What I did`, `## What I saw`, `## Where I got stuck`, `## What I believe I achieved`). Beside it, `<dir>/studies/<date>/data/<journey>.<persona>.<n>.txt` is `commands.product_data`'s output, headed `factory: commands.product_data exited <n>` when it failed, or `runner.NoProductData`'s line. `<date>` is the runner's local day, or for a walk a study starts the study's day, fixed when it starts, with the study's commit as `sha` (D-145 §2); `<n>` one more than the highest the branch holds for the pair.

A study's report is `<dir>/studies/<date>/report.md` on the same branch, written by the `study` step's session (D-145 §4): `## What was walked`, `## Expectations` (one table, `| Journey | Persona | Expectation | Kind | Walks | Data | Last study |`, a row per journey, persona and `E-n`), `## Findings` (`### F-n: …`, each with its expectation, evidence, `Important` or `Nit`, and the sentence that would file it, ending `(finding <date>/F-n)` so the item filed from it carries `finding:`; the owner declines one with a line `declined: <reason>` in its block, T-081), `## Seen once` and `## Filed`. The runner reads only the first three cells of each `|` line (`product.ReportMissing`, the expectation by its whole number), never another cell or a finding. `log --outcomes` reads a report on the base for its `### F-n` headings under `## Findings` and their `declined:` lines only (`product.Findings`, `outcome.Studies`, T-081, D-146), never what they say.

## The run log

`runner.Entry`, one JSON line per session attempt in `<git common dir>/factory/runs.jsonl`: `time`, `item`, `step`, `attempt`, `model`, `effort`, `model_id`, `session`, `turns`, `cost_usd`, `seconds`, `from`, `reached`, `outcome` (`advanced`, `sent back`, `retry`, `stuck`), `missing`, `error`, `api_error`, `worktree`, `transcript`, `tokens`, `brief_bytes`, `tools`, `reset`, `wait`, `issue` (a discussion's reply, whose `tip` is `comment:<id>`, T-149), `pid` and `tip`. `tokens` (`runner.Tokens`: `input`, `output`, `cache_read`, `cache_creation`) are the session's `modelUsage` summed over every model, minus what the same session had reported on the previous attempt, since `claude -p` reports them cumulatively across `--resume`; `cost_usd` is the same: `total_cost_usd` minus what the session had reported on the previous attempt, or the total as it is when it went down, and `runner.Result.CostUSD` (what `factory run`'s budget adds) is the sum of the step's entries (BUG-009; a line written before it carries the session's total on attempt 2 and later); `brief_bytes` is the size of the brief the step started from, on every attempt (inception's, `file`'s and `retro`'s prompt on theirs; a filing line's `item` is the new id, or `-` when it is stuck; a retrospective's line is `item` `-`, `step` `retro`, `reached` `retro` when it advanced; a study design's is `item` `-`, `step` `study-design`, `reached` `study-design` when it advanced, T-078). Both are absent, not zero, on an entry written before T-020 or from a session that printed no `modelUsage` (D-026). On an item's line, `reached` is empty when the fresh engine could not read the item after the session; that attempt is `stuck` and `error` holds the engine's error (BUG-003). `model` and `effort` are what the session ran with, the step's frontmatter after the adapter's `models:`; `effort` is absent on a line written before T-010 or from a step with none (D-040). `model_id` is the exact model the session said it started on (`claude-opus-5-6` where `model` reads `opus`): the `model` of its own stream's first `system` event of subtype `init` (`runner.startedOn`), on every session's line, each attempt's from its own stream, one that ended before its result included; never read from `modelUsage`, which lists subagents' models too, and absent on a start line, on a line written before T-146 and when the session named none (T-146, D-250). `tools` (`runner.ToolRun`: `name`, `seconds`, `result` `ok` or `failed`, `error`) lists the step's `before:` tools on attempt 1 and each attempt's `after:` tools, in the order they ran; absent when none ran. `turns` and `cost_usd` stay the session's. A before tool's failure is one entry, attempt 1, `stuck`, zero turns, no session, `error` the tool's; an after tool's failure joins `error` after the session's and leaves the outcome to the state (D-047). A session that exits non-zero or ends `is_error` puts the result's first line and stderr's last line in `error` beside the exit status; one whose result carries `api_error_status` reads `API error <status>: <result>` and is that step's last attempt (D-049); the status is also `api_error`, on that attempt's line whatever its outcome, and absent when the session ended with no `runner.APIError`, inception's, `file`'s and `retro`'s lines included (BUG-013). `reset` is when a 429's result says the limit resets (`resets 6:40pm (Europe/Madrid)`), RFC 3339 in the zone it names, absent when the status is not 429 or the text names none the runner reads (T-032). A **start line** is written by `runner.Step` before each attempt's session (T-033, D-064): `outcome` `started`, the attempt's `time` (the same value its ending line carries), `item`, `step`, `attempt`, `model`, `effort`, `worktree` and `pid`, the factory process; `runner.IsStart` reads it, and `Report` and the medians skip it, so `factory log`'s table and `status`'s estimates are as before (`factory log --raw` prints it as it is). `runner.Running` matches each to its ending line by item, step, attempt and `time.Equal`; one with none is a session in flight, unless its `pid` names no live process, or one that started after the line (`runner.aliveSince`, BUG-055, D-266) (it ended with no line). `runner.Held` keeps those in flight whose `pid` is above zero and not the reader's own: each item a live factory process of this clone holds, which `factory run`'s pick leaves and `factory step` refuses with `runner.HeldError` (BUG-039, D-194). `tip` is set only on a `stuck` line the item caused (`Runner.recordStuck`: its sessions ran and ended short, a session timed out, or its claim failed; never a refusal, an interrupt, a worktree failure, a session with no id, a failed after tool or a `merge` step): what the item's work stood at (`state.Engine.Tip`: the commit of the branch `Engine.Ref` reads, or `blob:` and the item's, or a decision's own, file's blob on the base when it reads the base); `factory run`'s pick leaves an item whose newest line is `stuck` at the step it is still next for with the same tip (`Runner.leaveStuck`, BUG-040, D-195), and a line with no tip skips nothing. A **wait line** is `factory run`'s, not a session's: `item` `-`, `step` `wait`, `outcome` `waited`, `seconds` the time waited, and `wait` (`runner.Wait`: `reason` `budget`, `refused`, `usage` or `paused` (T-033, D-065 §5: the whole time the base held `.claude/factory-paused`, `until` equal to `ended`), `detail` naming the limit, `started`, `until`, `ended`, and `interrupted` when a signal cut it short); a usage wait holds only the limit's name, the total compared, the limit and the times (T-032, D-061). Beside it, `sessions/` (mode 0700, its files 0600, since a stream holds every tool's output) keeps each session's whole stream and its prompt: `claude -p --output-format stream-json --verbose` prints every event of the session, one JSON line each, its tool calls and their results among them, and the runner writes all of it to `sessions/<time>-<tag>-<step>.jsonl` (the time to the nanosecond) and its prompt beside it as `<name>.prompt.md`; `transcript` on the session's line names that file relative to `<git common dir>/factory/` (absent on a line written before T-124 or when the file could not be written; a session that ended before its result event, timed out, interrupted or crashed, still names its partial stream, `runner.keptError`). The line's `session`, `turns`, `cost_usd` and `tokens` come from the stream's last `type: result` event (`runner.resultJSON`, which also reads a single `--output-format json` object, as older outputs and fakes print), as before (T-124). Files before T-124 are `<name>.json`, the result alone. `factory status` reads it too, for each open item's estimate (`runner.Medians`, `runner.PassPath`, `runner.Estimates`: the run log's median cost and seconds per kind and step, summed over the item's pass path, and a due date that places the queue against `budget.hourly_usd` and `daily_usd` from now; D-062), recomputed on every call and never state. It is what `factory retro` puts in front of the retrospective (D-050), and evidence for the success measures in [vision.md](../vision.md#success-measures); nothing reads it as state, though a live start line keeps another session of this clone off its item (`runner.Held`), and a stuck line's tip keeps `factory run` off its item until its work moves (BUG-040).

Its one reader is **the report** (`runner.ReadLog`, `runner.Report`, `runner.Totals`, D-013), which `factory log` prints: a `runner.Row` per item with steps run, first, retries, refused, cost, tokens (`Row.Tokens`, summed over the entries that have them, nil when none has; `Row.Untokened` counts the others), session seconds, and cycle time from the item's first session to the end of its last `ship` that `advanced`. An item's entries of one step are taken in `time` order (ties by `attempt`, `outcome`, `session`), and a step starts at each entry with `attempt` 1; refused (`runner.IsRefused`: the entry neither `advanced` nor was `sent back`, and carries `api_error`, or is a line from before that field whose `error` names the refusal in BUG-012's words or is exactly `exit status 1` after at most one turn at no cost) counts the sessions the API refused, and nothing else counts them; steps counts the steps with an attempt that was not refused, first those whose first such attempt `advanced` or was `sent back`, and retries the later ones (D-051). Inception's `item: "-"` is a row like any other; a wait line is none (`runner.IsWait`): `runner.Waited` sums its seconds by reason, and `factory log` prints them under the table as `waited <d> (budget <d>, refused <d>, usage <d>)`, with `, paused <d>` before the parenthesis closes when the run was paused (T-033); `--json` and `--raw` are unchanged (T-032). The fold depends on no line order.

## Decisions

`docs/decisions/D-NNN.md` here; elsewhere whatever `decisions` names. The engine finds a decision by id to copy it into a brief, from the item's branch first and then the base. Where `decisions` is a directory and the adapter runs the `owner` judge, a decision is also a row (T-031, D-055): `state.New` loads the base's `D-NNN.md` files (`Engine.loadDecisions`, not recursive, so `judgments/` stays out; `state.DecisionStatus` reads the `**status**:` line, as `factory pr`'s Decisions section does), and `Engine.Of` reads a decision's id before any item (`Engine.decisionOf`). With `decisions` unset or one file, no decision is a row.

**Owner verdict.** `<decisions>/judgments/D-NNN.md`, written by the `judge-owner` step (`sf-judge-owner`) on the branch named exactly `docs/D-NNN-judge` (`Engine.judgeBranch`; the local branch when strictly ahead, a closed pull request releases it): frontmatter `judge: owner`, `verdict: accept | supersede | person` and `sha`, the decision's blob on the base before the judge's edit (`Engine.DecisionVerdict`). It is current against the **base's** blob wherever it is read (`Engine.current`), so an edit to a still-proposed decision lists it again; another value, a short sha or a file that does not parse counts as none, with a note. A verdict file's verdict and findings are notes in every state. `Engine.OwnerCalls` lists every decision's owner verdict (from its judge branch, else the base), titled and dated by the last commit that wrote it on that ref, newest first: `factory decisions` and the dashboard read it (T-092, D-168).

| State | Derived when | Next |
|---|---|---|
| `proposed` | the base's file reads `**status**: proposed`, and no current owner verdict on the base or on `docs/D-NNN-judge`; `factory state D-NNN` alone (`Engine.Explain`) prints after the row its title, its decision part (`state.DecisionText`, read from the base's file only then: after a `**Decision**:` label, `**Decision:**` or `**Decision** (a note):` too, up to the next label line or heading; else the section under a level-two-or-deeper heading starting `Decision`; fenced lines never end it; else `<path> has no decision part`) and who decides it, the owner judge in the owner's place unless the owner sets its status on the base first, or the owner alone with no owner judge; `--json` carries `decision` and `decided_by` (T-096, D-177) | `sf-judge-owner`; none, with a note, when the adapter's `judges` leaves out `owner` |
| `judged` | still `proposed` on the base, and a current `accept` or `supersede` on `docs/D-NNN-judge`; under `merge: self` with a forge, only while that branch merges into the base (`Engine.mergeTree`), else `proposed` with a `conflicts with` note (D-071 §6) | `merge`: a person's under `merge: owner`; under `merge: self` the `merge` step (`sf-merge`) merges its pull request |
| `needs-person` | a current `person` verdict, on the base or the judge branch: one of D-054 §2's cases; the row carries the verdict's four sections as `State.Ask`, as an item's does (T-091) | `person` |
| `decided` | the base's status is not `proposed`, or the base holds a current `accept` or `supersede` | none; `factory state` reads it, no list shows it |

`Engine.All` lists the `proposed` and `judged` decisions first, lowest id first, then the items, then the person's rows: `needs-person` rows (decisions and items) and `try` rows together, oldest `WaitingSince` first, rows with none after them, ties in that order (`personLast`, T-089, D-161); `factory status` prints the age first in DETAIL as `waiting: <N>d` (`state.Age`, whole days, `<1d` under a day); `Engine.NextReady` returns the first `proposed` one (and under `merge: self` a `judged` one) before any ready item, and `runner.pick` takes it in the same order (D-055 §4); under `merge: self`, `NextReady` takes a `shipped` item next `sf-ship` before a ready one too (T-035). `Engine.Queue` lists that whole order, decisions, then shipped items under `merge: self`, then ready items, and `NextReady` is its first row (T-132, D-191 §6); `factory board` shows it as its open queue.

**Branch decisions** (T-035, D-071 §3). Under `merge: self` with the owner judge, a `D-NNN.md` an item's branch **adds** (`Engine.BranchDecisions`, `git diff --diff-filter=A` against the merge-base, not `judgments/`) is judged on that branch: its verdict is `<decisions>/judgments/D-NNN.md` on the branch, its `sha` the decision's blob **at the branch, after the judge's last edit** (`BranchDecision.Current`). It is owed while it reads `proposed` or has a verdict, and no current `accept` or `supersede` pins it; `Engine.branchDecided` sends a `built`, `verified` or `shipped` item with an owed one to `sf-judge-owner` (notes per decision, the brief's `branch decisions` part), and makes it `needs-person` on a current `person`. A branch decision is not a row. `factory status` keeps those rows without `--all`. Status (`proposed`, `accepted`, `superseded`) is what drops a judged decision once merged: the judge's own `accept` edit moves the blob past the verdict's `sha`.

## Key invariants

1. **A state is a pure function of git and the forge.** Same refs and same pull requests, same state. Nothing in a working tree, the run log or a session's report counts (D-001, D-003).
2. **One branch per item, found by name.** The id is a whole segment, so `T-1` never claims `T-15`'s branch.
3. **Built means named.** An item is `built` (and so `verified` or `refuted`) only when a test file on its branch names every criterion not marked `[tried]` (D-085); `shipped` only when an open pull request exists; `done` only when no open pull request still carries it and, when the forge holds none for the branch or gave no answer, the base says `done` (D-048, D-137). The base is the item's own: its group's branch under the adapter's `item_base`, the default base otherwise (T-140, D-207 §4).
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
| A verdict (D-005) | `<items_dir>/<ID>/judgments/<judge>.md` with `verdict` and `sha`; read with `Engine.Verdict` (on `Engine.Show`, like the plan), and the judge's name added to `adapter.KnownJudges` so `judges` defaults to it; the merge judge is the exception, run when the adapter names a `merge_rubric`, its values `merge` and `hold` read by `Engine.MergeVerdict` (T-087, D-155 §3). A sha pinned to a commit is current through `Engine.OnlyItemsChangedSince` (records), one pinned to a blob through `Engine.current`; a judge routed by the next step rather than a state of its own (the spec judge) adds its skill to `state.routed`; the tests verdict uses `Engine.OwnWorkUnchangedSince` when a clean base merge should not count (the tests verdict, D-041), with `Engine.WorkUnchangedSince` as its first test so the adapter's `bookkeeping` paths do not count either (D-109); findings reach the next session as notes through `Verdict.Findings`, and a current `pass`'s reach the pull request's Not checked through `factory pr`, each with the severity `state.Severity` reads from its leading word (T-047). A judge the adapter's `observe` names routes any current verdict as a `pass`, its findings in no note, only in the verdict file, the pull request's `## Observed judge: <judge>` and the judge's own earlier rounds (T-050, D-126). A decision's verdict is `<decisions>/judgments/D-NNN.md`, read with `Engine.DecisionVerdict` (T-031) |
| A step or judge | `steps/<name>.md` with `from`, `to`, `reads`, `model`, `effort`, `judgment`; a judge also `judges: <step>` |
| A part of the brief | A new `reads` key and a block in `brief.Build` guarded by `wants`, closed with `mark(name)` so `Brief.Parts` measures it |
| An adapter field | `adapter.Adapter`, `defaults()`, the table above, `examples/*.yml`, the inception step |
| A work-item field | `items.Item`, the table above, [process.md §1](../process.md#1-work-items), `_TEMPLATE.md`, `TestWorkItemsAreWellFormed` |
| A forge | `state.PRLookup` and its choice in `cmd/factory` for reading, and `outcome.Forge` for the merged pull requests `log --outcomes` reads; `tools.Forge` and `forgeFor` for `factory pr` writing (see the [development view](development-view.md#for-the-next-milestones)) |

### Known limits

- Of two branches claiming one item, the claim's preferred branch (`preferWork`) counts an acceptance-only branch's tests as work, since it reads no item's record (T-127): two such branches pick as before, by name and work.
- A criterion named only in a comment counts as named.
- `status: in-progress` with no branch reads `ready` with a note; status is not a claim.
- A plan has no structure the engine reads beyond its owner questions.
- A build stop counts toward `judge_rounds` only when the revise left the `acceptance` list as it was (T-076, D-138): a revise that rewords one criterion each time restarts the count each time, and such a loop is capped only by `factory run`'s budget. The engine compares the lists, never the findings. A rewrite of an item that already has a plan or work on its branch is not re-planned and not re-judged by the spec judge (D-116 §6).
- A `questioned` item with no branch (a plan merged through a filing pull request) is not picked by `factory run`, which takes only items with a branch; brief or step it by id.
- `log --outcomes` takes an item's merge as the first first-parent commit of the base at which its file reads `status: done`. Under a merge commit that is the merge; under fast-forward merges (`forge: none`) the first-parent chain runs through the branch, so it is the branch's own `docs(<ID>): done` commit, and a `fix` on the branch after it counts as rework (D-025).
- `log --outcomes`' merged as opened passes over every merge after opening, so a base merge whose conflicts were resolved by hand can change the work uncounted, and the report's note says so. A commit the clone lacks (a squash merge's branch deleted before a fetch) counts as work, so such a repository reads low, never high; the forge gives the first 100 commits of a pull request, so one with more under-counts (BUG-052, D-249).
- `log --outcomes`' VERIFIED carries `tests`, `smoke` and `verify` from an item's earlier records onto any later first-parent commit naming it (a direct fix, a second pull request); only `gate` is checked for currentness. A merge naming no item is never reworked, since rework is found by an id, so the `none` line understates rework of unverified work; a filing merge shares its item's later fixes and overstates it (T-049, D-125).
- `log --outcomes`' observed lines (T-050, D-126 §6) read the adapter at each item's merge commit, so an `observe:` added on a branch counts from that branch's own merge; the verdict counted is the one at the merge that holds at the merged head, and under fast-forward merges only a verdict whose tree is the head's holds. Observed `fail` rounds stay in the verdict's history, so a judge moved from observed to enforced counts them toward `judge_rounds`.
- `log --outcomes`' study section counts a finding by its heading's number: a report rewritten so a finding's heading changes number moves its counts, and nothing guards that. A finding is taken only through an item on the base; one filed on an unmerged branch is a stray line until it merges (T-081, D-146).
- A branch merged by squash or rebase is not held by the base, so it still claims the item offline until it is deleted; online its merged pull request releases it. One merged by fast-forward claims until the base moves on (D-020).
- A group item (`item_base`, T-140, D-207 §4) reads done from its group's branch while that branch is on the remote, and from the default branch once it is gone; a group branch deleted without merging leaves its items read against the default branch with a note. A dependency counts once the dependent's own base holds it done (§5): a dependent in another group or on the default branch waits for the group's merge. Changing an item's group after its claim moves its base under its branch.
- A plan the owner answers only in part is `questioned` again, and the judge runs once more (one session).
