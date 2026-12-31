# Design

## The problem

Each Claude session should do one task well and leave the repository in a state the next session can pick up with no chat history. Two repositories had grown the same process by hand. One ran it through committed skills; the other described it in prose that each session re-read and re-interpreted. Neither could say, without a person reading branches and PRs, what an item needed next.

## Two things kept apart

1. **The engine is deterministic.** It works out each item's state from the repository and the forge, and it starts sessions. It never judges quality.
2. **Sessions do the judging.** A session runs one skill on one item. Its result counts only when the engine, reading the repository afterwards, sees the state it was meant to reach.

## State is derived, never stored

`factory state <ID>` is a pure function of:

- the item's frontmatter, read from git (the base's version, or the version on the item's own branch), never from a working tree;
- the item's branch (`<type>/<ID>-<slug>`, the id a whole segment), the remote one before a local one unless the local one is ahead;
- `<items_dir>/<ID>/plan.md` on the branch or the base, and its "Owner questions" section;
- whether the branch changes anything beyond the work items;
- which `<ID> AC-n` names the branch's test files hold, AC-1 never counting for AC-10;
- the branch's pull request, open, merged or closed.

Nothing else is recorded, so stopping the engine loses nothing, and a session that works by hand moves the same states.

## The graph

```
            ┌──────── blocked (a dependency isn't done on the base)
            │         unready (no testable criteria, or its file does not parse)
pending ────┤
            └─▶ ready ─▶ claimed ─▶ planned ─▶ building ─▶ built ─▶ verified ─▶ shipped ─▶ done
                                                         ▲                      │
                                                         └──── commented ◀──────┤
                                                     (sf-build answers the review threads)
                                                                     verified ◀─ conflicted (the branch no longer merges into the base:
                                                                     built ◀──┘   sf-ship merges it; a resolution in code goes to the judge)
                  │        │          ▲  ▲                    │  ▲  (pass)
                  │        │          │  │                    │  └── refuted (fail: sf-build fixes it)
                  │        │          │  │                    └──▶ (the tests judge)
                  │        │          │  └─────────────── needs-owner (the owner judge answers; the owner without one)
                  │        │          │                       ▲
                  │        │      (none kept)                 │ (some kept for the owner)
                  │        └──▶ questioned ───────────────────┘
                  │             (open owner questions: the questions judge)
                  └─▶ filing (a PR that only files the item)
```

| State | Means | Next |
|---|---|---|
| ready | no branch claims it; dependencies done on the base | `sf-judge-spec` until a current spec verdict passes it; then `sf-plan` (`sf-build` for kinds that skip the plan) |
| claimed | a branch, no plan, no work | `sf-judge-spec` as for ready; then `sf-plan` |
| questioned | the plan's owner questions are open, and no questions verdict holds for the plan as it is | `sf-judge-questions` |
| needs-owner | the questions judge kept questions for the owner (or the adapter runs no questions judge), or the spec judge kept the item for the owner, or the spec or tests judge failed it `judge_rounds` times in a row (3 by default, D-078), or the build stopped on it `judge_rounds` times in a row with its `acceptance` list unchanged (T-076, D-138), and no current owner verdict passed it to a person | `sf-judge-owner` (owner when the adapter runs no owner judge) |
| needs-person | the owner judge's current `person` verdict (`<items_dir>/<ID>/judgments/owner.md`, or a decision's): one of D-054 §2's cases | person; `factory run` takes the next item |
| proposed, judged, decided | a decision's rows (T-031): owed the owner judge, judged on `docs/D-NNN-judge`, or no longer proposed | `sf-judge-owner`, merge, none |
| reply-owed, asked, settled | rows of an open issue about an item or decision, beside its own (T-149, D-275): a comment no reply has read, a question or proposal that waits, nothing owed | `sf-discuss`, person, none |
| unready | no criteria, a file that does not parse, a current spec `fail` under `judge_rounds` failed rounds, or, on the item's branch, a current build stop of `kind: spec-mismatch` (T-070; its findings the notes), under `judge_rounds` stops on unchanged criteria | owner; `sf-revise-item` for a spec `fail` or a build stop |
| planned | plan.md, no work yet (the acceptance tests an `acceptance.md` record names are not work, T-127) | `sf-build`; `sf-acceptance` first for a feature under the adapter's `acceptance_author` while its branch holds no acceptance record |
| building | work on the branch, some criteria not named by a test, or a change agreed since not built (D-281) | `sf-build` |
| built | every criterion named by a test on the branch, and no tests verdict holds for its head | `sf-judge-tests` (`sf-ship` when the adapter runs no tests judge) |
| verified | built, and the tests judge passed the branch's head; with an open PR, until `factory pr` names that head in it | `sf-ship` |
| refuted | built, and the tests judge failed the branch's head, under `judge_rounds` failed rounds; the findings are its notes | `sf-build` |
| commented | an open PR, judged and named, with a review thread whose last comment is not a session's answer; the threads are its notes | `sf-build` |
| conflicted | an open PR that would read shipped, whose branch no longer merges into the base's tip (git merge-tree, no forge call); the conflicted paths are its notes | `sf-ship` |
| filing | an open PR that only files or plans the item | merge |
| shipped | an open PR with the work, its head judged and named in it (with the tests judge running) | merge; `sf-ship` under `merge: self` with a forge, which merges it (T-035, D-071); under a `merge_rubric`, `sf-judge-merge` first, whose `hold` reads next none and leaves the PR to the owner (T-087, D-155) |
| done | status done and no open PR carries it; with a forge, a branch with no PR at all, or whose PR the forge was not asked about or failed to answer, must have the base say done too (D-048, D-137) | |
| parked | status parked | |

A branch that forked before the base set the item `done` or `parked` (the commit that last changed the item's file on the base is not in it), and that no open PR carries, is stale: the item reads the base's `done` or `parked`, and a note names the branch and how far behind it is, for a person to delete (D-077). Offline or when the forge did not answer, the rule holds and the note says the PR was not checked. A branch cut after the close reads as usual, so an item reopened on purpose reads from its branch.

A local branch strictly ahead of its remote counts before the remote: a build that committed but has not pushed has moved the item on. A local branch behind its remote does not.

An open PR does not end the route (D-042): a head pushed to it that no passing verdict covers reads built, owed to the judge, and a covered head reads verified until `factory pr` names it in the PR's body. Then an unresolved review thread whose last comment is not `factory: fixed in <sha>` or `factory: no change: <reason>` reads commented, next `sf-build` (D-043): a route, as a judge's fail is, never a gate; the owner can merge with threads open, and only the reviewer resolves one. Where it would still read shipped, a branch that no longer merges into the base's tip reads conflicted, next `sf-ship` (D-044): the ship's gate merges the base and meets the conflict; a resolution outside `items_dir` makes the tests verdict stale, so the item goes back to the judge, and otherwise ships again. Read from git, not the forge's `mergeable`.

A merged or closed PR releases its branch when the branch holds nothing past the PR's head: after a filing PR merges, the item is ready; after a stage merges, a planned item is planned again. A commit pushed to the branch after its PR merged (the next stage on a reused branch) keeps the claim until the next PR opens (BUG-036).

## What the engine will not do

Kaze ran two step engines before this one, OpenUP and loom, and retired both (kaze D-036, D-037). What went wrong decides what this one leaves out:

- **No checks of its own.** It reads the repository's own checks and evidence. A rule it seems to need goes into the repository's tests.
- **No fences.** No write-sets, path fences or signed exceptions; the reviewer and the owner's merge rights are the controls.
- **Optional.** Any session can run a skill by hand, and a fix in an outage skips the factory entirely.
- **No completion from bookkeeping.** OpenUP marked work complete when its logs were written (kaze framework defect FD-001). Here, built means tests on the branch name every criterion, and shipped means a PR exists. An adapter's `bookkeeping` paths (a generated status file a repository's `done` commits, T-042, D-109) never make an item `built` or `verified`; they only stop a bookkeeping change from undoing one.
- **Nothing vendored.** The process ships as a plugin; a repository holds only its adapter, so no stale copies sit in the tree for agents to read as instructions.

## Steps

Each step is one file in `steps/`, in the shape of OpenUP's task library: the states it starts `from`, the states that mean it worked (`to`), the parts of the brief it `reads`, its model and effort, where its text came from, and 3–8 `judgment` bullets of what good looks like. The body is the instruction, with the repository's commands as `{{cmd "gate"}}`.

The files are the only source. The skills are generated from them, and a test fails when the two drift. `factory brief` renders the same body with the adapter's real commands. The judgment bullets go to the session and the reviewer; the engine never grades them (kaze's loom and OpenUP turned judgment into gates, and both were retired).

## Judges (D-005)

The engine never judges; sessions do. Where the route depends on a judgment the graph cannot derive (are these criteria good enough to build, must the owner answer this question, do these tests prove the criteria), a **judge** runs: a fresh session with one question, a rubric of 3 to 8 bullets in its step file, and a model at least as strong as the work it judges. Its verdict is a file on the item's branch, `<items_dir>/<ID>/judgments/<judge>.md`, with `verdict: pass | fail | owner`, the `sha` it judged at, and its findings. The engine reads it as it reads any other file and routes: `pass` lets the item on, `fail` sends it back to the step that can fix it with the findings in the brief, `owner` sends it to the owner judge, which answers it or passes it to a person (`needs-person`; to the owner when the adapter runs no owner judge). A verdict older than what it judged is stale, and the judge is owed again. A verdict also records what it was judged by: the judge step's blob id (`step_hash`), the factory's `release`, and the `model` and `effort` it ran with, which the brief supplies and the judge copies (for the tests judge, `factory verdict` writes them from the same sources, T-112, D-205); the engine routes on none of them, so the rules or the model changing is told apart from a judge differing under the same rules (T-039, D-112). A verdict committed on the branch moves the branch past its own sha, so each judge pins its `sha` to its subject: the questions judge to the blob of `plan.md` as it left it (`git hash-object`), so only an edit to the plan makes it stale (D-011); the spec judge to the blob of the item file after its claim, so only an edit to the item makes it stale (D-036); the tests judge to the commit it reviewed, and its verdict holds while the branch's own change outside `items_dir` and the adapter's `bookkeeping` paths is the one at that commit, so the verdict's own commit, a plan edit, a gate record or a clean merge of the base keep it current, and a change of the branch's own to the work, or a conflict with the base resolved outside `items_dir`, makes it stale (D-017, D-041, D-109). The base's code was judged on its own; what the two do together is the gate's, whose record goes stale on any change, a base merge and a bookkeeping path included.

```
ready ──▶ [spec judge] ──▶ sf-plan / sf-build          fail ──▶ unready, sf-revise-item (rewrite the criteria); the judge_rounds-th fail in a row ──▶ needs-owner
plan with questions ──▶ [questions judge] ──▶ planned   owner ──▶ needs-owner ──▶ [owner judge] ──▶ planned / spec judge   person ──▶ needs-person
proposed decision ──▶ [owner judge] ──▶ judged ──▶ merge ──▶ decided              person ──▶ needs-person
built ──▶ [tests judge] ──▶ sf-ship                     fail ──▶ sf-build (with the findings); the judge_rounds-th fail in a row ──▶ needs-owner
sf-build finds the item does not match the code ──▶ stop.md (kind: spec-mismatch) ──▶ unready, sf-revise-item ──▶ the state before the stop; the judge_rounds-th stop on unchanged criteria ──▶ needs-owner
```

Why this is not the gate kaze retired (kaze D-036): a judge never stops the line, since `fail` routes and the owner can edit or delete any verdict; verdicts are evidence in git, not state in a database; a rubric is prose for a model, never a regex bar (kaze D-027 calls that a treadmill); one judge is one bounded session; and ceremony scales with the change while evidence does not: bugs and chores skip the plan but not the spec judge, and nothing skips the tests judge.

The owner side is reached only for the cases D-005 lists: scope or success measures, money beyond the adapter's budgets, actions that cannot be undone or reach outside the repository, safety, privacy or legal exposure, and what the owner asked to be asked. Every other call is the agent's choice, written as a `proposed` decision with its reasons, and the work goes on. The **owner judge** (`steps/judge-owner.md`, T-031, D-054, D-055) then decides in the owner's place: a proposed decision on the base is a row of its own, state `proposed`, next `sf-judge-owner`; the judge, on opus at high effort and given only the decision, the item it came from and what it cites, accepts it or supersedes it with a new accepted decision on a branch `docs/D-NNN-judge`, and writes `<decisions>/judgments/D-NNN.md` (`verdict: accept | supersede | person`, `sha` the decision's blob on the base before its edit). Pushed and unmerged, the decision reads `judged`, next `merge`; merged, it reads `decided` and leaves every list. Only D-054 §2's cases (deploying, deleting data, sending anything, paying, safety, privacy or legal exposure) go to a person: `person` reads `needs-person`, next `person`, which the runner skips, so the line goes on. The step is the one place that list is written. The owner re-steers afterwards by superseding any decision, the judge's included. The work is T-007, T-008 and T-009. The questions judge's step, `steps/judge-questions.md`, is the one place this list is written, so its brief and its skill carry the same text; it writes only `pass` or `owner`, and it edits the plan it judges, since it is a decider, not an independent reviewer (D-011). A plan with open questions is `questioned` until a verdict holds for the plan as it is; a current `owner` verdict makes it `needs-owner`. A judge the adapter's `observe:` names (only `tests` and `spec`, T-050, D-126) is the one exception to "a `fail` routes the item back": its session runs and its verdict is written, but every current verdict routes as a `pass` (tests to `verified`, spec to the usual next), its findings go only to the pull request's `## Observed judge: <judge>` and counts no round, and `log --outcomes` reports how its fails and passes held, so a new or changed judge is measured before it sends work back. Which judges run is the adapter's `judges:`, every known judge when unset; `judges: []` sends open questions straight to the owner and a built item straight to ship, as before. The tests judge, `steps/judge-tests.md`, carries `sf-ac-reviewer`'s rubric word for word (a test fails when the two drift), reads the code and never edits it, and writes only `pass` or `fail`. Every finding line carries one severity, `Important`, `Nit` or `Pre-existing`, and the judge writes `fail` exactly when an `Important` one stands, a line with no severity being read as `Important`; the engine still reads only `verdict:` and grades nothing (D-079). `factory pr` carries a current pass's finding lines under the pull request's Not checked, each with its severity, a refuted item's notes put the `Important` ones first as the build's job, and the ship files each `Pre-existing` one as an item (T-047, D-122). The judge and the ship read the earlier rounds (`## Earlier rounds`: the tests verdict's history on the branch since the base, `ship-notes.md`'s Not checked lines, the fix commits since) and build on them rather than starting over. Its routes are two states, `verified` and `refuted`, rather than `built` with a different next: the runner counts a step done only when it reaches a state in the step's `to`, so a judge or a fix-up build that started and ended at `built` would read as done before it ran (D-017). The other way round, a step may name `back` states, earlier on the route: the ship step's `built`, reached when a fix or a base merge the judge has not seen sends the item back to the judge. Reaching one ends the step unless it started there; and `factory pr` opens a draft, naming the commits the judge never saw, while no passing verdict covers the head it pushes (D-024). The spec judge, `steps/judge-spec.md`, takes the other road: AC-3 of T-008 keeps a passed item at `ready` or `claimed` with its usual next, so it has no state of its own, and the runner counts a step done only when its own skill is no longer next (D-036, D-037). It cites D-005 §3's list rather than copying it, writes `pass`, `fail` or `owner`, and never edits the item: a `fail` makes it `unready`, next `sf-revise-item`, which rewrites the item from the findings and so makes the verdict stale. A build session that finds, mid-build, that a criterion or the scope contradicts the code takes the same road from any branch (T-070, D-116): it writes `<items_dir>/<ID>/stop.md`, `kind: spec-mismatch`, its `sha` the item file's blob as the spec verdict pins it, and its findings as `- ` lines, and ends; the engine reads a current one first on the branch, before the pull request, the work and the plan, as `unready`, next `sf-revise-item`. The revise's edit makes it stale, and the item reads what it read before, next `sf-build`, without a new plan or spec judge (D-116 §6). It is not a judge: the build writes it, and it does not count toward `judge_rounds`.

A loop between a judge and the step that answers it ends with the owner judge (T-055, D-078): a round is a `fail` of the spec or tests judge at a subject (item blob, reviewed commit) other than the last round's, counted from the verdict file's history on the ref the state is read from (`Engine.rounds`); a `pass`, a spec `owner` or an owner `answered` restarts the count. Once a current `fail` is the adapter's `judge_rounds`-th round in a row (3 by default, `0` for no limit), the item reads `needs-owner` instead of `unready` or `refuted`, with every round's subject in a note and every round's findings in `State.Rounds`. The owner judge rewrites the item (a spec loop), or, for a tests loop, chooses one of four (T-046): build again with a call the plan records for the build, re-plan, split (the item narrowed to a first slice and its tests verdict deleted, so it reads `built` and is judged afresh, the later slices filed as new items), or park (`status: parked`); every one reads through a state the engine already derives, and its `answered` sends the item on for the full number of rounds again. A build that stops on the item again and again is the same loop (T-076, D-138): a stop counts while the revise before it left the `acceptance` list as it was, and the `judge_rounds`-th reads `needs-owner`; the owner judge builds again with a call, rewrites the criteria, re-plans, splits, parks, or passes it to a person.

## Models

Each step declares `model` and `effort` in its frontmatter; the runner passes them to `claude -p` as `--model` and `--effort`, and the generated skill carries the same frontmatter so a session run by hand gets the same. The choice follows OpenUP's tiers: mechanical writes and coordination on the cheapest model, template-and-rubric authoring on sonnet, judgment and open-ended implementation on the strongest, and a judge never on a weaker model than the work it judges. Today plan and build run opus at medium effort, ship runs sonnet, inception runs opus at high effort, filing an item (`sf-item`), the retrospective (`sf-retro`) and the spec judge opus at medium, and revising an item from the spec judge's findings (`sf-revise-item`) sonnet at medium. The tier is declared, never advised in prose: OpenUP's audit of kaze found 1 of 88 runs on the cheap model when the guidance was a sentence. The adapter's `models:` overrides a step's model and effort by step name, so a repository trades cost for quality in one place; `factory brief --json` shows what a step will run with (D-006, D-040).

## Harness: tools for the known parts (D-007)

Most of what a step does is not judgment. Claiming an item is a branch name, a frontmatter edit, a commit and a push. Shipping is a merge of the base, the gate command, a table of criteria and the tests that name them, a pull request from a template. Today a session does these by hand from prose, and every run can do them a little differently. OpenUP's reference driver made the point: the deterministic steps are code the driver runs, so enforcement never depends on the model remembering.

The factory moves the known parts into **tools**: named, deterministic operations the engine provides, that a step calls by name and the runner can run before and after a session with no model at all.

| Tool | Does | Replaces |
|---|---|---|
| `claim <ID>` | branch `<type>/<ID>-<slug>` from the base, `status: in-progress`, commit, push, worktree | the first paragraph of plan and build |
| `next-id <prefix>` | the next free id across files and every branch | each repository's own script |
| `new item\|plan\|decision` | a valid file from the template, id and frontmatter filled; the session writes the prose | hand-written frontmatter |
| `gate <ID>` | fetch, merge the base, run the adapter's `gate`, record the result and the sha | ship steps 1 and 3 |
| `evidence <ID>` | the table of every `AC-n`, the test that names it by file:line, its result at the sha, and its result on the base's code with the branch's tests over it (`On base`) | the table the ship session types |
| `pr <ID>` | push and open the pull request from the template with the evidence, or write `shipped.md` with no forge | ship step 5 |
| `done <ID>` | `status: done` in the item, committed | ship step 4 |
| `verdict <ID> <judge>` | the verdict file from the judge's answer (`judgments/<judge>.answer.json`: its verdict, a body, its findings with their severities), the frontmatter and the sha filled, committed; the tests judge's alone so far (T-112, D-205) | a judge writing and committing the file |

A step's body calls a tool as `{{tool "claim"}}`, which renders to the command to run (`factory claim T-7`), and a step's frontmatter may name tools the runner runs itself: `before: [claim]`, `after: [gate, evidence, pr]`. The session is left with the part that needs a model: reading the code, writing the plan, writing the tests, fixing what the reviewer found. The ship step shrinks to the review and the fixes; a bug fix's session never types a git command.

**Pluggable by design.** Every tool has a default in Go and three ways to swap or extend it:

1. **The adapter overrides by name**: `tools: {claim: "bin/claim {id}"}` makes `{{tool "claim"}}` render the repository's command, and the runner runs that instead. An override that reads `$FACTORY_*` or `$1`, or a call with arguments, renders as `factory claim <ID>` with the line beside it, since only `factory` sets those (D-018 §7). This is how kaze keeps `bin/worktree` and studiolo keeps `make next-id`.
2. **The forge is an interface**: look a pull request up, open one, merge one. GitHub and none exist; another forge is one implementation chosen by `forge:`.
3. **An executable on the path** named `factory-tool-<name>` is picked up as a tool, for a tool no repository's adapter should have to name.

What stays the same: a tool reports, it never gates. `gate` runs the repository's own command and writes what it saw; the engine still derives `built` from tests and `shipped` from the pull request, and a session may run any tool by hand or not at all. The engine still adds no checks of its own (D-001): the tools are hands, not judges. Judges (D-005) decide where a tool cannot; the tests judge reads `evidence` first, and reasons only about what the table cannot show.

The work is T-011 (the tool registry, `{{tool}}` and the override), T-012 (claim, next-id, new, done), T-013 (gate, evidence, pr), T-014 (before and after tools run by the runner, D-047).

## Lineage

What came from where, and what each source taught.

- **kaze-webapp** (`.claude/skills/sf-*`, `docs/process.md`, `docs/decisions.md`): the step texts, the owner's merge, `<ID> AC-n` named in a test's declaration with a conformance test behind it. D-036 and D-037 retired loom and OpenUP there: gates cost more than they bought for a single-owner product, a regex bar for evidence grows one pattern per class of chore, and a fence stopped an outage fix.
- **studiolo** (`docs/process.md`, `docs/decisions/`): the one-page process, one decision per file, "(agent's choice)" and "Go, iterate later", a worktree per item, `merge: self` once CI and the reviewer had earned it.
- **OpenUP for AI agents** (`~/personal-code/ai-dev-framework/open-up-for-ai-agents`): the task library's shape (a step is inputs, an output, and 3 to 8 judgment bullets); the task-spec rubric's split between a blocking question, which is asked, and a non-blocking one, which becomes a stated, vetoable assumption; declared model tiers and the judge-no-weaker rule (`docs-eng-process/model-tiers.md`); judgment as a fresh, bounded sub-run that writes a structured verdict the engine reads (`scripts/openup_agent/cycle.py`, `assess.py`); tracks, where ceremony scales with the change and evidence never does (`tracks.md`); its framework defect FD-001, completion derived from bookkeeping; and two retrospective lessons: an item whose completion condition is a thought has nothing to grep for, and a framework that mostly debugs itself needs an external consumer, which is what M2 is for.

## What comes next

The roadmap is `docs/work-items/` (`make roadmap`), in the order D-019 sets. M1 proves the factory: it runs its own items, a pinned benchmark with a holdout reports each release, the evidence and the outcome reports say what the builder's tests cannot, and studiolo takes its briefs from it. M2 brings kaze-webapp on ([vision.md](vision.md#milestones)). The factory is the protocol and the reader; `step` and `run` stay a thin way to start one session, `run` paces itself to the adapter's budgets and waits on a 429 instead of stopping (T-032), `factory dashboard` serves a local, stateless page of what runs, each item's state, cost and due date, the timeline, the owner judge's calls, budget burn and the person's queue, and steers only by writing to git or the forge (D-054 §4, D-064, T-033), and parallel runs are left to the platform (D-019, [landscape.md](landscape.md#the-differential)).
