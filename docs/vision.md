# Vision

## The problem

One person runs several code repositories with Claude Code sessions. Each session should do one task well and leave the repository in a state the next session can pick up with no chat history. Two repositories, kaze-webapp and studiolo, grew the same delivery process by hand: work items with acceptance criteria, a plan before building, test-first builds that name each criterion, an independent acceptance review, a pull request with evidence. Kaze ran it through committed skills; studiolo described it in prose that each session re-read and re-interpreted. The copies drifted, and neither repository could say, without a person reading branches and pull requests, what an item needed next.

The owner notices this as time spent on bookkeeping instead of on decisions: finding the next item, checking whether a branch is planned or built, writing the same brief again, re-explaining the process after it changed in the other repository.

## Who it is for

| Stakeholder | Needs |
|---|---|
| The owner | To point at a repository and get, with one command, what is in flight, what is next, and what waits on them. To change the process once and have every repository follow. |
| A session (Claude Code) | One self-contained brief: the step, the repository's own commands, the item, its plan, the decisions it cites, and what is still missing. A clear target state it can check itself against. |
| An adopting repository | To keep its own tooling and conventions, declared in one small file, with no copy of the process in its tree. |
| The reviewer | The criteria, the tests that name them, and the diff, read-only. |

## What it does

1. **Derives each item's state** from the repository and the forge: frontmatter, branch, plan, tests that name criteria, pull request. Nothing is stored.
2. **Says what each item needs next**: a step for a session, a merge, or the owner.
3. **Briefs a session**: renders the step for one item with the repository's commands, the item, its plan, the cited decisions and the files to read first.
4. **Runs sessions**: one headless `claude -p` per step, in the item's own worktree, judged by the state read afterwards, resumed when the state was not reached, logged. This stays a thin way to start one session: anything that can start a session, a person, a routine, a coordinator, is a runner, and `next --json` and `brief` are its interface (D-019).
5. **Ships the process as a plugin**: the `sf-*` skills and the acceptance reviewer, generated from one step library, installed once and shared by every repository.
6. **Starts a project from a brief**: vision, first decisions, process, adapter and the first milestone's items, so a new repository works for an agent from its first item.
7. **Does the known parts with tools, not a model**: claiming, ids, templates, the gate, the evidence table, the pull request, each a deterministic tool a step calls by name and the runner can run before and after a session; each swappable from the adapter (D-007).
8. **Judges, and writes the verdict down**: sessions with one question each decide whether an item's criteria are good enough, which of a plan's questions truly need the owner, and whether the tests prove the criteria. A verdict is a file on the branch; the owner is contacted only for the cases D-005 lists and re-steers afterwards by superseding decisions.
9. **Studies the product as its users would** (M4, D-140): from the product's definition it writes personas and journeys, each journey a scripted task with the expectations written before anyone tries it; one session per persona and journey walks the running product in a stage that holds no source and records what happened; an analyst session compares the records and the product's data with the expectations and with the last study, and its findings are filed as items, or only listed while the study is observed.

## In scope

- The engine (`factory`), its state graph, the brief, the runner and the run log.
- The step library and the skills and agents generated from it.
- The adapter contract a repository declares in `.claude/factory.yml`.
- GitHub as a forge, and plain git with no forge.
- Running this repository's own development through the factory.
- Studying a product in a controlled stage: personas, journeys, walks and the report that files what they found (D-140).

## Out of scope

- The engine judging quality. Judges, which are sessions, decide and write their verdict into the repository; the engine only reads it (D-001, D-005, [design.md](design.md)).
- Stopping for a human. A session decides and records the call as a proposed decision; the owner judge accepts or supersedes it and answers what would have waited on the owner, in the owner's place (D-054 §1, T-031). Only deploying, deleting data, sending anything, paying, and safety, privacy or legal exposure wait on a person (`needs-person`), and the line goes on meanwhile (D-054 §2); so does a person's try of a criterion marked `[tried]`, which waits after the merge, not before it (T-037); so does a question or a proposal on an item's or a decision's issue the owner commented on, which holds that item alone (T-149, D-277). In this repository one thing waits before the merge: a pull request that changes a `checks:` path, one of the files that judge a change, is left for the owner to merge, and the line goes on to other items meanwhile (D-254). The owner re-steers afterwards by superseding any decision.
- Repository-specific steps such as deployment (kaze's `sf-deploy` stays in kaze).
- Orchestrating sessions: parallel runs, and schedules or queues started by the platform; `factory run` paces itself to the adapter's budgets (D-054 §5). The platform does the rest, and a session started any other way moves the same states (D-019).
- Feedback from production: errors, telemetry or real users' reports read from a deployed product. A study (D-140) walks a staged copy at a known commit with seeded data; what a deployed product says is the repository's own to read and to file (`factory file`, the inbox).
- An ideas lifecycle, a hosted dashboard or service, or any forge other than GitHub and none, until an adopting repository needs one; the local `factory dashboard` is D-054 §4's. An operator with several repositories may run a tracker of their own and `factory-bridge`, which shows the dashboards on it and can take steering back ([bridge.md](bridge.md), D-272); the factory still hosts nothing.
- Copying the process into a repository's tree. A repository holds only its adapter.

## Success measures

| Measure | Direction and size | Where the number comes from |
|---|---|---|
| Pull requests merged as opened: no commit after they opened changed the work, where commits that touch only `items_dir` and merges do not count (D-249) | at least 3 in 4 | `factory log --outcomes` (T-019, BUG-052), from the forge and the clone |
| Shipped items reworked: a `fix` commit names the item after its merge | at most 1 in 10, reported apart for items the tests judge passed | `factory log --outcomes` (T-019), from the base's log |
| Time from a pull request opening to its merge | reported per item; no target; on a `merge: owner` repository it is owner time | `factory log --outcomes` (T-019), from the forge |
| Held-out scenarios the pinned benchmark's result passes, beside the share of its own tests | reported per release; the gap between the two falling | the `make bench` report (T-016) |
| Items and decisions waiting on a person | at most 1 in 5 items, and each for a case D-054 §2 lists | `needs-person` rows in `factory status` (an open question on a discussion, `asked`, is not counted, D-277) and the owner judge's verdicts |
| Criteria waiting for a person's try | each try row under 7 days from its item's merge (D-162); reported per release, the share of `[tried]` criteria among a release's criteria reported beside it | the `waiting: <N>d` age of `try` rows in `factory status` (T-089) and `try` rows there (T-037, D-088) |
| Proposed decisions no judge has read | none older than a day | `proposed` rows in `factory status` |
| Study findings the owner takes | reported per study; no target while a study is observed; beside it, of the items filed from findings, how many are done, parked and reworked | `factory log --outcomes` (T-081), from the reports and the items on the base |
| Cost per shipped feature item | known, and falling release over release | `cost_usd` summed per item in the run log, on the pinned benchmark (T-016) |
| Process copies in adopting repositories | zero `sf-*` skills under a repository's `.claude/skills` | a listing of kaze-webapp and studiolo |
| Time for the owner to learn what is in flight | one command, under 10 seconds for a repository of 200 items | `time factory status` |
| Repositories running on the factory | this one, then kaze-webapp, studiolo and bugbunny-sim; bugbunny-sim is the first adopted with `factory adopt`, which a person starts (D-084) | each repository's adapter and its adoption decision |

Steps that reach their target state on the first attempt (at least 4 in 5, `outcome` and `attempt` in `.git/factory/runs.jsonl`) stays as a number about the harness. It is not a measure of success: the first benchmark met it with every retry a bookkeeping miss (D-019).

## Milestones

- **M1, the factory proves itself.** Closed 2026-11-17 (D-075): all three conditions met, the benchmark at `v0.1.0` passing 10 of 10 held-out scenarios. Done when (a) this repository's run log shows five items taken from ready to shipped by `factory step` or `run`, with no stop for the owner; (b) a pinned benchmark report, with its holdout, exists for a tagged release (T-016); and (c) studiolo's adapter is merged there and its sessions take their briefs from `factory brief`. On the way: the judges record their verdicts, the known parts of plan, build and ship run as tools, the evidence says what the builder's own tests cannot (T-017, T-018), the owner sees what happened to each pull request after it opened (T-019), and a brief names what to read for its step and its item (T-020, T-021). Studiolo's adoption item lives in studiolo and records its own decision (D-019).
- **M2, adoption.** kaze-webapp runs its process through the factory, and neither repository holds a copy of the process. The adoption item lives in kaze-webapp and records its own decision.
- **M3, verification.** The verification layer is treated as a system of its own (D-076): the checks that judge a change are out of the change's reach, review rules are read from the base and triggered by the diff, a judge stops the loop after three refutations, findings carry a severity, a verify skill runs the change end to end, each merge says how it was verified, and the tests judge is measured against the bugs that mattered. Done when a branch that changes its own checks says so in its evidence (T-044), the tests judge reads review rules from the base (T-045), and a judge evaluation report on its test set exists for a tagged release (T-051). The items are T-044 to T-052.
- **M4, product feedback.** The factory reads a product as its users would (D-140): personas and journeys written from the product's definition and not from its code, walks of the running product that record and do not grade, a report that compares the records and the product's data with expectations written beforehand and with the last study, and findings filed as items once the owner lets a study file. The pilot is this repository, observed. Done when this repository's base holds personas and journeys written by `factory study-design` (T-078, T-082), an observed study's report exists for a tagged release (T-080), and every finding of that report is marked taken or declined, with `factory log --outcomes` printing the share taken (T-081). The items are T-077 to T-082.
- **M5, it pays off elsewhere.** The factory is judged by the repositories that use it, not by its work on itself (D-248). Work here is for what kaze-webapp, bugbunny-sim or studiolo needs, or for removing a part that a measurement says does not earn its cost. Done when (a) kaze-webapp and bugbunny-sim have each shipped 30 items through the factory since 2026-12-22, with at least 3 in 4 of their pull requests merged with no change to the work after they opened (BUG-052) and at most 1 in 10 of the items reworked; (b) studiolo has shipped five items through the factory in the same time, or a decision there says it leaves the factory and why; and (c) in one calendar month, more than half of what the four repositories' run logs cost was spent outside this one (1 to 21 December 2026: about $306 of $848, 36%). The first item is BUG-052.

## Risks

- **Judges turn into gates.** Kaze retired two engines for this. The guard is in the design: a verdict routes, it never blocks; the owner can edit any verdict; no rule becomes a regex.
- **The factory mostly works on itself.** OpenUP's retrospectives found a framework debugging itself for twelve iterations. Studiolo's adoption inside M1 and kaze-webapp's in M2 are the counter (D-019), and the success measures read from those repositories and from a benchmark whose holdout no session sees.
- **A model playing a persona is not a user.** It finds dead ends, missing answers and data that contradicts what it was told; it does not know what a real owner would want. A study starts observed, a finding needs two walks or the product's data, and the share of findings the owner takes is reported before a study files anything unasked (D-140 §5, §6).
- **Cost per item grows with every judge and retry.** The run log and `factory log` (T-004) make it visible per item; the adapter caps each session and each run.

## Key terms

- **Work item**: one markdown file with YAML frontmatter under the adapter's `items_dir`; its acceptance criteria are `AC-n` lines.
- **State**: where an item stands, derived on every run (ready, claimed, planned, building, built, shipped, done, and the waiting states).
- **Step**: one file in `steps/`, the instruction for one kind of session, with the states it starts from and reaches.
- **Skill**: the `sf-*` command a session runs; generated from a step.
- **Brief**: the rendered input for one session on one step of one item.
- **Adapter**: a repository's `.claude/factory.yml`, naming its directories, commands and merge rule.
- **Forge**: where pull requests live; GitHub, or none.
- **Judge**: a session with one question and a rubric whose verdict, a file on the item's branch, decides the item's route.
- **Persona**: who uses the product, written from its definition: what they want, what they know, the words they use.
- **Journey**: one task a persona came to do, in their words, with expectations `E-n` written before any walk; not an architecture scenario.
- **Walk**: one session doing one journey as one persona on the staged product; it records, it does not grade.
- **Study**: every walk of one run and the report that compares them with the expectations and the last study.
- **Agent's choice**: a call a session made because the owner had not; recorded as a proposed decision for the owner to accept or supersede.
