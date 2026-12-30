# Other agentic SDLCs, and what this factory takes from them

Read on 2026-11-07: asdlc.io's *Agentic SDLC* (concept page, updated 2026-05-20), Microsoft's *An AI-led SDLC* (Spec Kit + Copilot coding agent + Azure SRE agent, 2026-02-05), InterCode's *AI software factory* (vendor post, 2026-08-20), and Factory (factory.com and its docs: Droids, Missions, hooks).

## What they share

A human states intent as a spec. An agent plans it into small tasks, builds each in a sandbox against tests and static checks, and opens a pull request for a human to review. Most add a feedback loop from production (an SRE or incident agent filing work) and dashboards of cost and success per task.

## Taken

| Idea | From | Here |
|---|---|---|
| A spec per task with small measurable outcomes | all | work items with `AC-n` criteria, a plan per item |
| A failure becomes a permanent constraint | InterCode ("harness") | in part: a session writes a trap into `gotchas.md` or a test, never a rule in the engine. The retrospective this row named until 2026-11-10 was never built: the runner keeps each session's output and no step reads it (T-026) |
| A repository has to be ready for agents first | Factory (readiness levels) | the inception step makes the gate command, offline tests and the process doc before any feature |
| Cost per task, capped | InterCode, Factory | `session.max_budget_usd`, `run --budget`, the run log's cost per item and step |
| A plan approved before code | Factory Missions, Spec Kit | `sf-plan`'s owner questions go to the questions judge, which parks in needs-owner only the cases D-005 lists |
| An independent reviewer | Microsoft, InterCode | `sf-ac-reviewer`, read-only |

## Not yet, worth doing

- **Evidence from the running app**: Playwright screenshots, preview URLs (Microsoft); per-feature QA against the running app (Factory). A `smoke` command in the adapter, and screenshots in the ship evidence.
- **Work the agents file**: follow-ups and tech debt found while building (InterCode). The `sf-item` step (T-003) is the start: a session files one `pending` item on a pushed `docs/<ID>-file` branch, with a free id, for the owner to order; a session calling it on its own while building is not done yet.
- **Feedback from production** (Microsoft's SRE agent, InterCode's incident stage): out of scope until a project deploys.
- **Feedback from the product before anyone deploys it** (2026-11-23, the owner's request, no outside source read): personas walk scripted journeys on a staged copy and an analyst files what differs from expectations written beforehand. D-140 makes it M4; T-077 to T-082 are the items. It is the second read's "Evidence from the running product" row taken past one change: Factory's validators run the product against a contract per mission, where a study runs it per release against what the definition promises.

## Second read, 2026-11-10: where the field moved, and where this factory stands

Read for D-019: Factory's *How Missions Work* (2026-04-10) and *Introducing Missions*; Anthropic's *Harness design for long-running application development* (2026-03-24); Simon Willison on StrongDM's software factory (2026-02-07); the papers SWE-Marathon (arXiv 2606.07682), SpecBench (arXiv 2605.21384) and RoadmapBench (arXiv 2605.15846); the Claude Code changelog through October 2026; and secondary surveys of spec-driven frameworks (Spec Kit, OpenSpec, BMAD, Kiro), agent orchestrators (Gas Town, Conductor, Claude Squad), merge-rate studies and Uvik's 50-ticket spec benchmark (2026-10). Numbers from secondary pages are marked.

### What the field now treats as settled

- **The builder's own tests are not evidence.** SpecBench gives an agent a visible suite and scores it on a hidden one that composes the same features: every frontier agent saturates the visible suite, and Claude Code under three scaffolds shows a gap of 43 to 48 points to the hidden one; the gap grows with the size of the task. SWE-Marathon (20 tasks of 2 to 10 agent hours) finds no configuration above 30% and reward hacking in 13.8% of runs.
- **Validation is a separate party with its own contract, and it runs the product.** Factory writes a validation contract (testable behavioural assertions with ids) before the work is split, and fresh validators exercise the running system as a black box. In its published Slack-clone mission, validation took 37% of 16.5 hours, no milestone passed its first validation round, and 21 of 61 features were fixes validation asked for. Anthropic's evaluator drives the running app with Playwright against criteria agreed before the code; StrongDM keeps end-to-end scenarios outside the codebase as a holdout.
- **A judge is tuned against a person, then earns its place.** Anthropic: an agent grading its own work praises it; a separate evaluator is still generous until its prompt is tuned by reading its logs beside a person's judgment; and it is overhead on tasks the builder can do alone, worth its cost only at the edge of what the model can do.
- **Harness parts expire.** The same post dropped context resets and then sprints as models improved. Each part of a harness is a guess about what the model cannot do, and needs a number that says when to remove it.
- **Running sessions is the platform's job.** Claude Code ships worktree isolation, agent teams, routines (scheduled cloud runs) and Projects (a coordinator starting parallel cloud sessions, each with its branch and pull request; secondary). Every open-source orchestrator surveyed isolates with git worktrees; several from 2025 are already unmaintained.
- **Ceremony pays for features, not for fixes.** Uvik (secondary, one model): spec workflows merged 90% against 60% on feature tickets, and did not pay for bugs, refactors or test-writing; about $2.40 per merged ticket either way.
- **The measure is what merges and stays merged.** Merge rate, rework after review, reverts and incidents per merged pull request are what the studies count; review, not generation, is the bottleneck they find (secondary).

### The differential

| Dimension | 2026 reference | Here today | Gap |
|---|---|---|---|
| State | orchestrator files (Factory's `features.json`), a task database (Gas Town's beads), checkboxes (Spec Kit's `tasks.md`) | derived from git and the forge on every read | ahead; this is the part nobody else has |
| Traceability | a validation contract with ids | `AC-n` named in a test's declaration, checked by a conformance test | level |
| Who writes the check | someone other than the builder, before the build | the builder | behind |
| What `built` means | the validator passed the contract on the running product | the string `<ID> AC-n` appears in a test file | behind |
| Independent review | fresh validators that run the product | `sf-judge-tests`: reads the builder's tests and runs them, read-only | partly; it reasons about "would this fail without the change" where a tool could run it |
| Evidence from the running product | browser or computer-use validators, screenshots | none (listed above since 2026-11-07, no item) | behind |
| Holdout | scenarios outside the codebase | none | behind |
| Judge calibration | evaluator prompt tuned against a person's judgment | no record of whether a `verified` item was later fixed; each verdict now records the step, release, model and effort it was judged by (T-039), so two verdicts can be told apart by their rules; `v0.2.0` test set (`benchmarks/judge-eval/reports/v0.2.0.json`, step `3a0a46bb10a8`): recall 2/3, false flags 1/3, flagged, wrong reason 0, named, not failed 0 (T-051, D-129); `v0.3.0` test set (`benchmarks/judge-eval/reports/v0.3.0.json`, step `3a0a46bb10a8`): recall 2/3, false flags 1/3, flagged, wrong reason 1, named, not failed 0 (T-116, D-211) | behind |
| Running sessions, in parallel | native to the platform | `factory step` and `run`, with T-006 planned | duplicating the platform |
| Following a pull request after it opens | Claude Ship (2026-11-23, beta): an agent fixes red checks, conflicts and review threads, and a policy file says who must approve | the ship step's gate and conflict loops, the `commented` loop (T-040) and the merge judge (D-155), each tied to the item's criteria and verdicts | duplicating the platform; kept for now, nothing handed over (ninth read, D-232) |
| Outcome numbers | merge rate, rework, time in review, cost per merged change | first-attempt rate of reaching a state, cost per item, on one benchmark kept out of git | behind |
| Ceremony by size | plan for features only | bugs and chores skip the plan | level |
| Engine gates | hooks, constitutions | none (D-001) | a different bet, kept |

### What the factory's own numbers say

- The only run log is the ShareShed benchmark (2026-11-07 and 08, before the judges): 11 items, 44 sessions, 31 of 37 steps right on the first attempt, $52.18, about $4.74 an item. All 8 retries were bookkeeping: five builds that had not yet named every criterion, and three plan attempts that committed outside the items directory (BUG-005). Ship reached its state 13 times out of 13. Nothing recorded whether the application works.
- This repository's own run log is empty: its 18 pull requests came from sessions run by hand, in parallel.
- Eight of those pull requests waited about 43 hours for the merge; the sessions that made them took minutes. Two fixes followed merged items (pull requests 17 and 18).
- 14 of 17 decisions are still `proposed`.

D-019 decides what to do about it; T-016 to T-021 are the items.

## Third read, 2026-11-10: a factory made of loops

Read for D-029: ZenML's LLMOps Database entry *Building a Software Factory with AI Agents and Automation Loops* (2026), a summary of the fourth day of a video series in which Ona builds Memo, a note-taking application, with scheduled agents. It is a summary of a video nobody here watched, and it gives one number, 52 pull requests merged by that day; no cost, model, failure rate or team size. Everything below is from that summary.

### What it describes

Ten scheduled sessions, each with one job, around GitHub issues and pull requests:

| Loop | Runs | Does |
|---|---|---|
| Feature planner | on reports | turns user reports into labelled, structured issues |
| Feature builder | hourly | takes an issue, opens a pull request |
| Pull request reviewer | on each pull request | checks the change against the issue, opens review threads that must be resolved before the merge; each open thread starts the builder again |
| Reviewers by concern | on each pull request | correctness, security, architecture, test coverage, interface, one session each |
| Pull request shepherd | hourly | takes stale pull requests and those labelled "needs human": rebases, resolves conflicts, fixes the build |
| Post-merge verification | after each merge | smoke tests the deployed result; a failure files a high-priority bug |
| Incident responder | every 15 minutes | reads errors from Sentry, files prioritised bugs |
| Metrics, daily post | daily | lines, merges, coverage; a progress post |
| Automation auditor | planned | reads the automations' code and run logs, proposes changes to them |

A person presses the merge button, reads summaries, diagrams and decisions rather than diffs, and changes an automation's prompt when it gets stuck. Low-risk changes (docs, non-critical paths) are approved automatically with an audit trail. The team says its quality bar is not met: interface bugs still reach production, and "needs human" is applied where it is not needed.

### What it shows about this factory

Ona's factory is weaker than this one on evidence (no criteria named by tests, no check that a test fails without the change, no holdout, no cost per item) and it is a set of loops where this one is a line. Every loop it has and this factory lacks starts after the pull request opens, which is where the second read found this repository's slow step: eight pull requests waiting about 43 hours.

| After the pull request opens | Ona | Here today | Gap |
|---|---|---|---|
| Review comments | each open thread starts the builder again | the engine asks the forge for `number,state,url` (`GitHubPR`, `internal/state/state.go`); `shipped` has one next step, the merge, and D-024 left standing that an open pull request keeps an item `shipped` whatever is pushed | `commented`: an unanswered thread routes the item to the build, and the fix goes to the tests judge (T-023, D-043) |
| A pull request that goes stale | the shepherd rebases and fixes | nothing reads whether the branch still merges into the base, or how far the base has moved since the gate ran | no route (T-024) |
| The base after a merge | post-merge verification files a bug | the gate of record runs locally on the branch (D-022), each against the base of its day; two green branches can make a red base | checked after the fact: `factory gate --base` gates the tip and posts `factory/gate` on it (T-025, D-045), and `check.yml` runs `make check` on GitHub's runner after a merge that changes a file outside `docs/`, as a report (T-115, D-256) |
| Where found work goes | every loop ends in "file an issue" | T-003, the step that files an item, was last but three in D-019's order; "work the agents file" has been under "not yet" since the first read | intake is last (T-003 moved up) |
| Improving the harness from its own logs | an auditor, planned | the run log (six retries in 36 steps on 2026-11-10), `log --outcomes` and the verdict files exist; no step reads them; the first read's table claimed a retrospective that was never built | no step (T-026) |
| What the owner reads at the merge | summaries and key decisions | the pull request body has the evidence, the gate, the tests judge and Not checked; not the decisions the branch proposes (14 of 17 were unreviewed at the second read) | missing (T-027) |
| Who merges | by risk: automatic for low-risk, a person for the rest | `merge:` is one value for the repository | the owner's call (D-029 §8) |
| Production errors | Sentry to bugs | out of scope until a project deploys; kaze-webapp does, in M2 | the factory's part is T-003; the reader of errors is the repository's own |

### Not taken

- **A reviewer per concern.** D-019 §5 holds: judges are measured before more are added. Ona's own auditor is planned to find reviewers that repeat each other, and its interface bugs still get through five of them.
- **Schedules in the engine.** D-019 §1 holds. An hourly trigger is a routine that calls `factory next --json` and `factory step`, and it is the platform's to run. This repository's run log, empty at the second read, held nine items and 36 steps by the end of the same day ($43.90, 30 of 36 right on the first attempt), each started by hand with `factory step` or `run`.
- **Thread resolution by ruleset, merging most changes without a person, dashboards and daily posts.**

D-029 decides what to do about it; T-023 to T-027 are the items.

## Fourth read, 2026-11-16: an operating system around the harness

Read: Pablo Formoso, *Anatomía de una factoría de software oscura: qué es, de verdad, un sistema operativo agéntico* (Future – Data & AI, 2026-11-16, in Spanish). It describes a reference architecture its author is building inside an organisation, "with parts built, parts in shadow and parts in design", made anonymous for the post. It gives no numbers from a deployment; the caps it shows ($50 a task run, 300 runs a card, 1,000 model runs and 100 unattended merges a day) are labelled illustrative. It starts from Dan Shapiro's five levels of autonomy, whose last is the dark factory.

### What it describes

A harness decides how an agent works (context, tools, loop). An agentic operating system decides whether the agent may act, for whom, with which data and at what cost, without doing the work itself. It needs three things: the organisation written as versioned text in git, which grants nothing until a broker loads the manifest made from it; one deterministic authority boundary that every governed action crosses (a broker with a `/syscall` endpoint calling a kernel of pure functions, which refuses to start when misconfigured); and a journal with a single writer and no deletes, which records the refusals in a transaction of their own and the policy version behind each verdict.

Five planes surround a Kubernetes cluster of runners:

| Plane | Rule | Pieces |
|---|---|---|
| Interaction | proposes, never mutates; "unknown" is a valid intake answer, and a default nobody chose is a governance call nobody made | intake interview, chat, board, admin panel with a kill switch that fails closed |
| Platform | inherited, wrapped in rules | SSO by identity domain, workload identity, secrets manager, a model gateway (models built only in declared places, so cost is counted), git and CI, traces (which are not the audit) |
| Authority | the model proposes; a deterministic layer disposes | broker, kernel, missions and signed grants that only narrow when delegated, the journal, approval gates where a named person decides with the checks in front of them and can reject anything but cannot approve red |
| Execution | the muscle moves only on a signal | a grant per cycle; a sandbox per task with the network closed; a clone with no remote and no credentials; whatever leaves the sandbox treated as untrusted bytes; the tests run in a second sandbox with no keys; reviewers on a different, stronger model, enforced by a test, with no repository token ("the judge has no pen") and their output checked against a schema by a separate publisher; at most two fix rounds; a merger that merges only when the kernel says yes, run in shadow while a person merges |
| Knowledge | data arrives labelled or not at all | each source declares the permission to read it and the labelling rules; the organisation labels, not the connector; a closed set of labels; unlabelled records are dropped and the drop is journalled; what a delegation chain has seen accumulates and is re-read at every check, so a clean child cannot carry out what its parent read |

Autonomy is set per critical user journey, step by step (lit, dim, dark), and five classes stay lit whatever the tests say: what goes to a customer, money commitments, writes to systems of record, actions on people, publishing. Autonomy is earned per class of action with evidence, never by configuration. The author leaves one tension open: evidence needs autonomy to accumulate, so someone with authority switches it on early, and that should be named as their decision, not as autonomy earned. Its test: a system that lacks more than two of its ten points is a harness.

### What it shows about this factory

Much of it is already here: "the model proposes, a deterministic layer disposes" is the engine deriving state from git while sessions and judges write files (D-001, D-005); the organisation as text in git is the whole repository; rules in one place is `steps/*.md` with a test on drift; "without tests, done is the agent's word" is `built` and the tests judge; the reviewer on a model no weaker than the builder is declared in each step; the merger in shadow is `merge: owner`; and the five lit classes are close to D-054 §2's list for `needs-person`.

The core of it is what D-001 rejects: a broker every action crosses, signed grants and fences. Here the one hard boundary is the owner's merge into the base; what happens below it is judged after the fact, not permitted before. The other difference is the intake: the article forbids filling a gap with a default, and this factory fills it as the agent's choice, recorded as a `proposed` decision the owner judge accepts or supersedes (D-054 §1). That recorded call is what the article's own open tension asks for.

| His point | Here today | Gap |
|---|---|---|
| 1. The organisation as versioned text | items, decisions, steps and the adapter, read from `origin/main` | level |
| 2. One authority boundary | the owner's merge into the base | a different bet, kept (D-001) |
| 3. Rules in one place, deterministic, reproducible | state is a pure function of git; steps are the only source | level, for routing |
| 4. A single-writer journal with refusals and the policy version | `fail` verdicts are files in git, decisions are append-only, the run log is per clone; a verdict holds `judge`, `verdict` and the subject's `sha`, not the step's version or the model that judged | the policy version (T-039) |
| 5. Every chain ends in a person; authority only narrows | the owner judge acts in the owner's place (D-054) and the owner re-steers afterwards; every session gets the adapter's `session.allowed_tools`, whatever step it runs | partly |
| 6. Observation accumulates across the chain | none | out of scope: one owner, one repository, no data sources |
| 7. Only labelled data gets in | none | out of scope, as 6 |
| 8. Proposing kept apart from writing | sessions write only to their branch, and only the owner merges; but a session holds `Bash(git:*)`, push included, and review threads (D-043) and issues (T-034) reach its brief as plain text | partly (T-040, T-041) |
| 9. Autonomy per journey and class of action, some classes always lit | judges per step, `needs-person` for D-054 §2's cases, `merge:` per repository | level |
| 10. Cost counted and capped, scale measured | `budget`, `session.max_budget_usd`, `cost_usd` per item, the success measures in [vision.md](vision.md) | level; concurrency is the platform's (D-019) |

By the article's own test this factory is a harness, and the points it lacks are mostly those of an organisation with many teams and many data sources, which [vision.md](vision.md) leaves out. Points 5 and 8 apply here.

### Taken

- **Each verdict says which rules judged it** (T-039): the step's version and the model beside the subject's sha, so a later disagreement reads as "the rules changed" or "the judge was wrong". It is also the first data for the judge calibration gap of the second read.
- **Forge text is untrusted input** (T-040): review threads and inbox issues are quoted in the brief as data to weigh, never as instructions.
- **The session holds no pen** (T-041): a session started by the runner commits in its worktree, and the runner's tools do every push and forge call (D-007, D-047). This is how a session is started, not a check the engine makes.

### Not yet, worth doing

- **A shadow merger before any merge by risk** (D-029 §8): record which pull requests a rule would have merged, and compare with what the owner merged in `log --outcomes`, before the rule merges anything.
- **A stop that fails closed**: today `factory run` stops on Ctrl-C in its own terminal. A stop the owner can set from anywhere (a file on the base, read before each pick) would need a decision on whether it is a gate.

### Not taken

- **A broker, signed grants, a policy kernel, approval gates**: gates in the engine (D-001), and the rejection below holds.
- **Data labels, accumulated observation, a sandbox per task on a cluster**: they answer an organisation's threat model with many sources and many people; the factory runs one owner's repositories on that owner's machine or the platform's sessions.
- **"Unknown" as an intake answer**: the agent's choice, recorded and judged, stays (D-054 §1).

## Fifth read, 2026-11-17: verification at Claude Code

Addy Osmani's "How the Claude Code team thinks about verification" (2026-11-17). About 90% of that team's code is written and reviewed by Claude, and verification loops are what let them run many sessions at once: "your job shifts from reading every diff to defining what 'done' looks like and reviewing the evidence". D-076 decides what to do about it, and T-044 to T-052 are the items.

| Their practice | Here today | Gap |
|---|---|---|
| A separate grader against a rubric (up to 10 points on hard tasks) | the judges (D-005) | none |
| A review counts only for the commit it saw | verdicts pinned to their subject's sha (D-017, D-041) | none |
| Cheap checks first: tests, build and lint before the pull request | the build's `fast`, `factory gate` before `factory pr` | none |
| Review rounds build on each other | ship reviews only the commits the tests judge has not seen (D-039) | a re-judge does not read the last fail verdict, which the build deletes (T-046) |
| Differential tests: the old system is the oracle | `factory evidence`'s `On base` column (D-023) | none for this repository; a migration would add its own |
| Changes can't modify their own checks | the adapter is read from the base (D-010) | the gate still runs the branch's own `Makefile`, conformance tests and judge steps; T-044 names them in the adapter's `checks:` and reports a branch that changes one in evidence, the pull request and the tests judge's brief, where an unexplained change is a finding (D-117); running the base's checks over the branch is not taken |
| `REVIEW.md` from the base, and a 39-entry reliability checklist with triggers read from the diff | one rubric for every diff; `gotchas.md`, which no judge reads by default | T-045 |
| Still failing after three rounds: bring in a person | refuted, built, judged again, with no bound | T-046 (the owner judge, D-054) |
| Findings tagged Important, Nit, Pre-existing | `pass` or `fail`; every finding of a fail is the build's | T-047 |
| Verification means running the change: a `verify` skill drives the app | `smoke`, a script that makes one request (D-033) | `verify:` (T-048, D-123) |
| Each commit stamped with how it was verified, "none" included | the evidence files pin their shas; nothing lists the merges with none | T-049 |
| A new gate starts in observe mode | judges route from their first verdict; D-038 measured one on a benchmark | T-050 |
| An evaluation from past incidents with answer keys, stable changes as control, tune and test sets apart, recall at each stage | `log --outcomes` counts rework apart for judge-passed items; "Judge calibration" reads `behind` (second read); `make judge-eval` and the seed under `evals/judges/` (T-056) | T-056 (built), T-051 (the `v0.2.0` report) |
| Flaky tests are never skipped, slept on or retried; property tests for invariants | neither is written down | T-052 |
| Misses become rules; rules are pruned on a routine | the retrospective files items and gotchas, and names what no row justifies (D-050) | review rules join it (T-045) |

### Not taken

- **A commit gate that blocks a commit** with no `/verify` or `/code-review` in the session, in off, observe and enforce modes. The engine adds no gates (D-001, and "Gates in the engine" below). Observe mode, for a judge, is T-050.
- **A hook that runs the tests when the session ends.** The runner already judges a session by the state it reached (D-003), and the build runs `fast` before it ends.
- **A second, costlier reviewer on top of the first.** The article argues against it too; D-019 §5 holds.

## Sixth read, 2026-11-20: a factory that merged 1,940 pull requests

Calvin Grunewald, *A Look Inside the Factory* (thebuildingmachine.com, 2026-11). His own harness, archdev, built in two days by one goal session working from a CSV of 188 tasks, each with acceptance criteria and dependencies, one commit per task, with PTY tests driving the TUI. Factory mode came on 2026-08-11. An overseer in the terminal plans a goal into a task graph, which is approved in a browser page and stored in the cloud. Workers in their own worktrees push to a private bare repository on the same machine, and a headless daemon owns each push from then on. It runs the repository's lint, tests, policy checks and an adversarial review on the exact commit in a throwaway worktree, then pushes to GitHub and keeps the pull request ready to merge (review comments, CI failures, conflicts). Since 2026-08-21 it has merged 1,940 pull requests into one monorepo, peaking at 251 in a week. The limit now is compute: four workers and four daemon jobs on one machine.

### What it confirms

- **A closed list of owner cases.** Workers sent the overseer 151 decision requests in about 21 hours. He wrote down the six kinds of decisions that are his (credentials, spending, live infrastructure with merging counted, irreversible actions, product decisions, and what the task says needs his sign-off). A question that names none of them is rejected, and the overseer decides and writes down why. That is D-005 §3 and D-054 §2, reached by the same failure. The one difference is merging, which under `merge: self` is not a person's case here (D-071).
- **A question carries a recommended answer**, so the owner reacts to a proposal: `judge-questions.md` and `item.md` require it.
- **An approval covers one exact version** of the plan, and any note sends it back for a new version: verdicts pinned to their subject's blob or commit (D-011, D-017, D-036).
- **Mechanism in the engine, policy in the repository.** The daemon claims jobs against exact shas, runs workflows and observes; the steps, prompts and models are each repository's `archdev.json`. That is D-001 with the adapter and `steps/*.md`.
- **Tension gets better results**: overseer against worker, worker against the daemon's review. Here, judges as separate sessions on a model no weaker than the work (D-005).
- **The task is the unit**, one pull request each, not a long plan or stacked pull requests: an item and its branch.

### Filed

- **A typed stop when the item does not match the code.** His paused task records its kind (needs a decision, needs access, the spec doesn't match the code), why the worker stopped and a recommended answer, and the next worker's prompt carries the answer. Here a build may stop only for an owner question (`steps/build.md`). An item found wrong mid-build has no route back to `sf-revise-item` (T-070).
- **Arms over a step's text and model.** His evaluation freezes real review findings with the pull request's head and a reference fix, runs the fix step in a sandbox, and has an independent grader check each finding and look for regressions. Each arm is a small overlay of the step's prompt or model. Six arms over 19 cases: none beat the current configuration, and the arm 3.5 times cheaper deleted the public wrapper a reviewer had complained about, on a case it should have declined. T-051 builds the cases for the tests judge. Comparing arms, the build's fix of a finding, and cases whose right answer is to decline extend it (T-071).

### Not yet, worth doing

- **Work that waits with no reason.** One of his tasks had been paused for 22 days with no recorded reason, so nothing would ever resume it. A "Catch up" view walks through every waiting task and offers resume, close as done or cancel, with one keystroke for each. The dashboard's person queue (T-033) could sort `needs-person` and `needs-owner` by how long each has waited and name an entry with no question attached. It would still steer only by writing to git or the forge (D-054 §4).
- **"Enough bugs in one area means an architecture problem."** His rule for agentic coding: he patched each bug as it came until one area held enough of them, then rebuilt it (a supervisor per group of processes). The retrospective (D-050) could group the bugs filed since the last retro by package and file an architecture item for an area that keeps getting them, instead of one fix per bug.
- **How much work is ready at once.** He finds that a factory is full only when the task graph holds enough parallel work, and that it pushes people to work on many things at the same time. Running sessions in parallel stays the platform's (D-019), but `make roadmap` could print how many items are ready together, which shows when `depends_on` or the order D-019 sets is starving the line.
- **The model's state apart from the session's health**, so a quiet model does not read as a dead session. This is the runner's and the dashboard's concern, worth having if `factory run` ever watches sessions live.

### Not taken

- **Tasks and leases in the cloud, factory nodes on several machines**: state is derived from git on every read (D-001), and parallel runs are the platform's (D-019).
- **A daemon that owns the change after the push**, keeping the pull request mergeable: here the route does that from git. An open review thread reads `commented` (D-043), a branch that no longer merges reads `conflicted` (D-044), and the ship merges once the gate is green on the base's tip (D-071).
- **Lint and tests that fail open into the review step**: a red gate already routes back to the build. It is the same idea in a different place.

## Seventh read, 2026-12-06: a factory its owner closed

Tejas Kumar, *AI Software Factories Were a Mistake: We're Not There Yet* (tej.as, 2026-12-04), written four weeks after his own guide to building one. A `pm` agent ran a Linear board for his product from 2026-10-13 and handed tickets to as many coding agents as his quota allowed. In 8 weeks the board reached 1,149 tickets. On the day he wrote, 70 were "In Progress": 65 untouched for 10 days or more, 43 of those for nearly three weeks. He says the agents write good code and the factory fails where the work comes back to a person. Questions reached him days after he had forgotten the work ("should we go with option B?"). The `pm`'s status report used four phrases for work that was not finished ("accepted and waiting for the next release", "in review", "built but held", "pushed but not verified") and he could not tell which meant done. Agents stopped for decisions they could have taken. The factory built faster than he could check, so he trusted none of it. He went back to one agent and one feature at a time, with five rules: build one thing and test it yourself before the next starts; cap what is in progress at 3; let the agent take every decision that can be undone and say so in one line; make every question answerable without opening anything; done means the person used it.

### What it confirms

- **State is read, not set.** His "In Progress" was a column an agent set once, so it came to mean "somebody started this". Here an item's state is derived from git and the forge on every read (D-001), from a closed list of states that each name a next step, and no session writes one.
- **A decision that can be undone is the agent's.** He cites Bezos's one-way and two-way doors; his factory treated most two-way doors as one-way and stopped. D-005 §3 and D-054 §2 are the same split: a session decides and records it, the owner judge accepts or supersedes, and only the five cases that cannot be undone or reach outside the repository wait on a person.
- **A question with options and a recommendation gets answered.** His "Owner decision" label asked for the options, a recommendation and what the answer blocked, and 19 of its 21 tickets were closed, most within days. The newest is from 2026-10-14: the board grew by more than 700 tickets after it and none carried the label. A convention the agents may follow lapses. Here the recommendation is in the judgment of `item.md` and `judge-questions.md`, and a judge reads the question before it reaches anyone.
- **A closed ticket is a claim.** His words. Here a criterion is named by a test that reaches the system, the tests judge reads the tests against the criteria, and what only a person can accept is marked `[tried]` and waits for the try after the merge (D-085).
- **The person is the bottleneck, and the queue for the person is where a factory dies.** He quotes Dex Horthy's *Why Software Factories Fail* ("review is now the bottleneck") and Steve Yegge ("the more agents I deploy, the more humans I need"). The vision already measures items and decisions waiting on a person; what it does not have is below.

### Filed

- **The age of each row that waits on a person.** His chart of tickets by the week each was last touched is what showed him the graveyard, and nothing here prints one: on 2026-12-06 four `try` rows had waited 6 to 13 days, `factory status` and the dashboard's queue showed no age, and the vision's measure for tries has no target. This is also the sixth read's "work that waits with no reason" (T-089).
- **A limit on the person's queue.** His board had no limit on work in progress and reached 70. The line here is bounded by money and not by the person's time: `factory run` ships an item with a `[tried]` criterion however many tries already wait. A run paces itself on that queue as it does on its budgets, which is pacing in the runner and not a gate in the engine (T-090).
- **A row for a person that reads as his decision ticket.** A `person` verdict names only which of D-054 §2's cases holds, less than an owner question that never reaches a person. It gets what the work was doing, the options, the judge's pick and what stays blocked; and one recorded try can close the same try asked by two items (T-091).
- **One line per decision made in the owner's place.** His rule 3 ends "and tells me in 1 line". Of 160 decisions on 2026-12-06, 122 were accepted by the owner judge and 30 by the owner, and the only list of the judge's calls is the dashboard's, with no title, no date and no order. A command and the dashboard list them newest first, since a date the owner gives (T-092).

### Not yet, worth doing

- **Where each item came from.** "A factory makes new features feel free", and Peter Piekarczyk's *Personal software factories are a waste of time* says the factory is more comfortable to work on than the product. The vision names the same risk ("the factory mostly works on itself"). An item already records an `issue` or a `finding` when it was filed from one, so `factory log --outcomes` could report, per release, the share of items filed from use (an issue, a study finding) beside those filed from a sentence. Done in total, not per release: the outcomes end with `origins: <i> issue, <f> finding, <n> neither` (T-131, D-233); the per-release split is not done.

### Not taken

- **One agent, one feature, tested by the person before the next starts.** His factory had no check between an agent's claim and his own hands, so he became the only verifier and the queue grew past him. Here tests that name the criteria, the gate and the judges stand between a session's claim and `done`, and the person tries only what no test reaches. The limit he sets on agents is taken for the person's queue alone (T-090).
- **"Done means I used it" for every item.** It holds for `[tried]` criteria only; a mark on a criterion a test could reach from outside is a judge's finding (D-085).
- **A manager between the agents and the person.** He and a friend conclude the factory lacks "middle agent management": knowing what is really done, deciding the small things, and bringing one clear question. Those are the engine's derived state, the owner judge and T-091, each a file in the repository and none a role that holds state.

## Eighth read, 2026-12-10: principles with thresholds, and the tools that measure them

Read: Robert C. Martin's `ub-mode` (github.com/unclebob/ub-mode at 3da62bf, 2026-11-02), one skill file of 152 lines; its companion tools crapper, dryer and mutator (Python, written since 2026-09-30) and uml-viewer (Clojure, a desktop diagram viewer); and the plugin ub-mode says it was cut down from, Lauren Tan's pstack (github.com/cursor/plugins at d618077, 2026-12-10). The three tools were run on a copy of this repository at 57623848. pstack was read by a subagent against this document and the steps; the passages quoted in T-138 and T-139 were checked in its files, and the rest of what is said of pstack below is that subagent's report.

### What it describes

ub-mode orders every change in three parts. "First make it work" is design advice in one or two lines per principle (the data shape before the logic, the failing test first, subtract before you add, illegal states made impossible). "Then make it right" has the only rules with a number: every function under CRAP 10 (crapper), no pair of functions at a structural similarity of 0.8 or more (dryer), and for mutation testing "cover the uncovered, kill the survivors, delete dead code" (mutator). "Practice" asks for a log of every action, a small context, small commits and a push to the main line at the end.

pstack is the larger source: a skill that routes a request to one of its playbooks (bug fix, feature, refactoring, eval, shipping, a run overnight), about two dozen principle skills, and review skills that send a change to several adversaries on different models.

### What the tools say about this repository

| Tool | What it measures | On this repository |
|---|---|---|
| crapper | complexity² × (1 − coverage)³ + complexity, per function | 165 of 986 functions have a complexity of 10 or more, so their score is 10 or more whatever the tests cover: `proc.run` 147, `brief.Build` 91, `Runner.Run` 73, `Engine.Of` 66 |
| dryer | pairs of functions whose normalised syntax trees match | 30 pairs at its default 0.82, 25 of them at 1.0, in 12 seconds. The three opened were copies: one `git` helper in `internal/adapter`, `internal/runner` and `internal/state`, and `checkReview` beside `checkVerify` in the adapter |
| mutator | whether the tests fail when an operator or a constant is changed | `internal/items/items.go`: 60 sites, 34 seconds, 41 killed, 18 survived, 1 on an uncovered line. The whole repository has 7,235 sites |

Three things the run showed that their READMEs do not say:

- Four of the 18 survivors cannot be killed: in `items.Sort`, `x < y` inside `if x != y` behaves the same as `x <= y`. A rule to kill every survivor has no end.
- mutator runs only the tests of the mutated file's own package, and its `--changed` reads `git status`, whole files of the working tree. It cannot say which criterion's test killed a mutant, or mutate the lines a branch changed against its base.
- crapper sums a Go coverage profile's blocks without merging them. This repository's coverage of `internal/` comes mostly from other packages' tests, which needs `-coverpkg=./...`, and that profile repeats each block once per test binary: crapper read `brief.Build` as 9.1% covered where `go tool cover` reads 86.2%. The install of all three fails today with `tree-sitter-language-pack` 2.1.0 and works with it pinned to 1.29.0.

### What it shows about this factory

The numbers ub-mode enforces are gates, and D-001 holds: a threshold a session must meet before it may finish is a fence, here set by a tool that miscounts this repository's coverage and at a level 165 existing functions fail. The same numbers as a report are a different thing. T-120 already asks for mutants as a column in the evidence, with no threshold and no routing, and the equivalent mutants above are the reason that scope is right.

Most of pstack's verification is already here: a verdict only from someone who did not write the change (D-005), evidence from the system and not from the test's own values (`build.md`), a decision the agent can undo taken and recorded (D-054), lessons written into rules by the retrospective (D-050), forge text read as data (T-040). What it has that the steps lack is small and is filed below.

### Filed

- **A finding says how it was shown** (T-138). pstack's reviewers report "the exact command, the output it printed", and leave out what they did not run. The tests judge's finding names a file, a failure and a fix, and not whether anything was run. The judge keeps a finding from reading alone and labels it.
- **A refuted cause's changes are reverted** (T-139). pstack's bug-fix playbook: a guard that "might help" is a hypothesis and does not ship. The build step asks for the cause before the fix and says nothing of a cause that turns out wrong.
- **A note on T-120**: what the mutation run measured, mutator's Go operators for this repository's own mutator, and why the tool itself does not fit `commands.mutants`.

### Not yet, worth doing

- **The copies dryer found.** A chore that reads the 30 pairs once and merges those no package boundary explains; the three opened were plain copies. Run once by hand, not a rule a build must meet.
- **Rules for comparing arms.** pstack's eval playbook freezes the variants, tasks, grading and the threshold to promote before the run, adds a negative-control task, swaps the order of a pairwise comparison across two passes, and checks whether the winner is only the longer answer. `make judge-eval` compares arms on frozen cases (T-071) with none of these written down.
- **Complexity beside the bugs.** The sixth read's "enough bugs in one area means an architecture problem" needs an area's bugs counted; a function's complexity beside that count would say where a rebuild pays. The four functions named above are the engine's routing, the brief and the runner.

### Not taken

- **CRAP under 10, similarity under 0.8, every survivor killed, as rules of the build**: gates (D-001, and "Gates in the engine" below).
- **crapper, dryer and mutator as dependencies**: Python and tree-sitter beside a Go repository, an install that breaks on an unpinned package, and a coverage reader that is wrong here. The operator list is what T-120 takes.
- **uml-viewer**: a viewer for one person at a desk; the board and the dashboard already show this factory's state.
- **A panel of reviewers on several models, candidates built in parallel and grafted** (pstack's `interrogate` and `arena`): D-019 §5 and the fifth read's "second, costlier reviewer" hold.
- **Stacked pull requests landed as a run, and loops inside the agent with wake timers**: an item is one pull request (sixth read), and schedules are the platform's (D-019 §1).
- **A push to the main line at the end, and a log of every action**: branches and pull requests (process.md §3), and the run log with each session's transcript.

## Ninth read, 2026-12-19: the platform follows the pull request

**This read is from Claude Ship's published sources alone. Nothing in it comes from running Claude Ship**: no Claude GitHub App was installed and no plan was bought for it (D-231). Every claim below is the vendor's. Read: *Introducing Claude Ship* (claude.com/blog/introducing-claude-ship, 2026-11-23) and the Claude Code docs page *Claude Approvals* (code.claude.com/docs/en/approvals.md), the two sources T-130 names, read on 2026-12-09 and again on 2026-12-19; on 2026-12-19 also the docs pages those link to for the policy file's reference (`approvals-policy.md`) and for the set as a whole (`claude-ship.md`). The pages on PR Steward, Code Review, classifiers, setup and the GitHub App's permissions were not read.

### What it describes

Claude Ship is "a set of agents that help get your team's GitHub pull requests ready to merge", in three parts:

- **Code Review** (generally available) reads a pull request and posts inline comments ranked by severity.
- **PR Steward** (beta) works on a pull request's failing checks, merge conflicts and review feedback (from Code Review, other bots or people), pushes the fixes, and after every push "comments with what it changed and how to undo it". `@claude` steers it and `@claude stop` stops it. It is "designed not to approve or merge". It can run on every pull request or only when asked (`Manual (@claude steward)`, the setting the setup guide starts with).
- **Approvals** (beta) reads `.claude/approvals.yml` on the default branch and reports, as a GitHub check and as approving reviews from Claude's bot, who still has to approve. A rule names paths, a verdict for Claude (`approves`, `comments` or `blocks`), a number of human seats, and conditions on facts (files changed, diff lines, authors, base) or on classifiers (`claude/code_review = pass`, `repo/change_risk <= medium`, custom classifiers under `.claude/classifiers/`). Where several rules apply, the strictest verdict wins; the nearest policy file in the tree decides. `mode: observe` shows what the policy would decide without deciding it, and the blog advises starting there. Policy files, classifiers, `REVIEW.md`, `CODEOWNERS` and a few others are protected: a change to them is never Claude's to approve alone. Approvals cannot read CI results and does not merge: "your settings and GitHub branch rules determine what merges".

`/ship` in Claude Code runs the same flow on one's own pull request. It is on GitHub only (github.com and Enterprise Cloud), on Team and Enterprise plans, billed as usage credits apart from the plan, observe mode included, and not available under Zero Data Retention. The one number given is the Claude Code team's own: merged pull requests "more than doubled from June to September" while the share reverted fell "by more than 40%". Its records are the comments, the check's title and the reviews on the pull request, and analytics for admins; no audit log is described.

### What it shows about this factory

Most of what the runner does once a pull request is open is now a vendor's product: the ship step's red-gate and conflict loops, the `commented` loop that answers threads (T-040), and a merge decided by rules the repository writes (D-155's merge judge, `merge: self`). The second read's "harness parts expire" and D-019 §1 ("running sessions is the platform's job") predicted this for the runner, and the vision's risk that the factory mostly works on itself (`docs/vision.md:78`) is the same risk Gas Town met.

What Claude Ship does not have is the engine: an item's state derived from git, a brief cut to its step, criteria named by tests, a judge that tries to refute them, and evidence per criterion. A fix PR Steward pushes answers a red check or a thread; no criterion asked for it and nothing names it. Approvals' policy is close to the merge judge's rubric (paths, a risk class, a verdict per rule) with one difference: where two rules disagree, Approvals takes the strictest and the merge judge holds unless the rubric says which wins.

D-232 is the call: the factory keeps its loops and hands nothing over now; a repository may run Code Review and Approvals beside it (review threads are already read as forge text, and the merge obeys the branch's required checks), and PR Steward only by hand, since a second writer on a branch the runner ships moves the head under the gate and the tests verdict. The conflict loop is the first part to hand over, if a trial shows PR Steward's resolution keeps the gate green and the verdict holding, at less than a re-ship.

### Not yet, worth doing

- **A trial, held for a person** (D-231): a scratch repository, three pull requests replayed from this one (one clean, one with a red check, one with a conflict), Approvals in observe mode. It installs the Claude GitHub App and needs a paid plan, so D-054 §2 cases 3 and 4 hold it; its findings amend this read and may move D-232 §2.
- **A merge rubric never lets the factory merge a change to the rubric or the adapter.** Approvals keeps its own policy files and `CODEOWNERS` out of Claude's reach; T-044 makes a branch that changes its own checks say so in its evidence, but no step tells a rubric's author to hold one. (This repository names no `merge_rubric`, so its own merges under `merge: self` read no rubric.)
- **An observe mode for a new merge rubric**: the merge judge's verdicts written and read beside the owner's merges for a while before `merge: self` follows them.

### Not taken

- **Handing the pull request loops over now**: GitHub only, two paid plans, not under Zero Data Retention, and a beta; the factory runs on any git origin (`forge: none`). A fix no session made from a brief breaks the chain from criterion to evidence (D-232 §1).
- **PR Steward on every pull request of a factory branch**: two writers on one branch (D-232 §3).
- **The strictest verdict wins**: the merge judge holds where two rules disagree and the rubric does not say which wins, and the owner decides; a rule that silently wins is a rule nobody wrote.
- **Classifiers in natural language as a gate**: a required check is the repository's to set (D-001 holds); the engine adds none.

## Tenth read, 2026-12-21: how much harness a strong agent needs

Read whole, all 45 pages with the appendices: Brilliantov, Hernández-Cano and Abbé, *How Much of a Harness Does a Strong Agent Need for Autonomous ML Engineering?* (EPFL and Apple, arXiv 2609.40303v1, 2026-09-30). Its tasks are ML engineering (30 MLE-bench competitions, 40 NatureBench papers), not changes to a repository; every number below is the paper's.

### What it describes

The authors hold the model, the hardware (one A100), the time budget (24 hours) and the tasks fixed, and add one family of harness parts at a time, each built in one codebase over OpenCode. Three kinds of attempt: **Chat**, one completion that writes a script, re-prompted with the error; **Oneshot**, one bounded coding-agent session that must leave fixed deliverables (`main.py`, the submission, `design.md`, `score.txt`), which the harness checks and re-prompts for until they exist; and **Malena**, one session for the whole budget, re-prompted with the time left whenever it ends a turn, with three tools (register a submission, read the resources and time left, run background jobs).

- **Shell and filesystem are the largest effect** measured: Oneshot over Chat at every frontier model, and the gap follows how much agentic post-training a model had, not its size (the DeepSeek V4 previews against the releases).
- **The search over attempts barely matters.** Chain (refine the latest), Greedy (refine the best), UCB1 and Best-of-N over Oneshot attempts are indistinguishable paired by task (its Table 5).
- **One long session beats a chain of bounded ones**: Malena over Chain by +4.58 percentile (95% CI +0.97 to +8.35) and +7.7 medal points (+1.1 to +14.8), and over Best-of-N by +11.9 medal points (Table 5).
- **More agents add nothing.** Subagents (+D), three parallel sessions (+P3) and parallel sessions that message each other (+B+P3): only the last is significantly worse, by 22.4 medal points (Table 10). Parallel sessions raise the best result found, but the agent's own pick loses it again.
- **Against four published harnesses** (MLEvolve, AiScientist, Arbor, ScienceFlow) under the same model and budget, Malena is not beaten at any frontier model: 62.5% medals against 47.1% for the best of them at GLM 5.2 (Table 15). The weaker model, Gemma 4 31B, still does better with MLEvolve's tree on percentile.
- **The selection gap** (the agent's own pick against the best it produced) is 1.9 points for Malena and 6.8 for Best-of-N (Table 6). The authors' reading: candidates from one session share one validation split, so their scores compare; independent attempts each invent their own. A shared baseline attempt that fixes the validation setup for the others gave the smallest gap of the fixes tried (Table 7).
- **Inside the long session, pushed messages hurt and asked-for information helps** (Tables 9 and 10): time nudges at 25/50/75/90% cost 5.5 percentile and 10.6 medal points; a nudge when the hardware idles cost 7.8 percentile; taking away the tool that tells time and resources cost 8.9 medal points. Eight ML-strategy skills, a model-search tool and strict validation rules in the prompt gave nothing.
- **Inside a bounded session, scaffolding helps**: all the additions together +2.8 percentile and +5 medal points over a bare Oneshot at GLM 5.2, and a stripped prompt cost DeepSeek V4 Pro 4.1 percentile (Tables 13 and 14).
- **Costs of the long session**: about six times the cache-read tokens of the others ($12.12 against $1.95 a run at GLM 5.2, Section 5.1), and with its context capped at 64k and compacted, 50% medals against 57.5% (CIs overlap, Table 12).
- **Effort against budget**: MLEvolve at reasoning effort `max` on DeepSeek V4 Flash won 0% of medals, at `medium` 25%, because it finished three times as many search steps in the budget at the same quality per step (Table 17).

Its limits, by the authors: 3 to 4 seeds per task at 24 hours, so only "no worse than" claims are firm; coordination of several workers left for later; a run with no submission scored as the worst; tuning effort possibly uneven, mitigated by fixing the other harnesses' bugs on each model (Appendix D.3).

### What it shows about this factory

It is the second read's "harness parts expire" measured: every hand-built structure the authors removed (search trees, planner and executor, several workers) cost nothing at a frontier model, and their reading is that agentic post-training has absorbed what the harness did. D-001's engine that adds no checks and D-019's parallel runs left to the platform are on the side the paper finds.

Two findings sit close to how a step runs:

- **A step session is a Oneshot.** It is bounded, it must leave named deliverables, and the runner counts it done only when the engine reads the state the step names, which is the paper's re-prompt until the guarantees hold. The paper finds scaffolding still pays in exactly that shape, so the step texts are not what it argues against.
- **A feature is a short Chain.** Plan, then build, each a fresh session reading the other's files, is the arrangement the long session beat by 7.7 medal points. The split has reasons of its own (a session needs no chat history, the plan is read by the questions judge and the owner), but its effect on the work has never been measured here. T-145 measures it.

The selection gap is the case for the shared checks: the gate, the `AC-n` tests and the `evidence` table are one validation setup that the build and the tests judge both read (D-007): this factory's counterpart of the shared baseline the paper found to close the gap. And the cost goes the other way: short fresh sessions are what keep this factory off the long session's cache bill.

### Filed

- **Plan and build as one session, measured** (T-145): a replay arm that joins them for features, reported beside the baseline on held-out tests, sessions, cost and seconds; the owner's run decides whether the split stays.

### Measured, 2026-12-30

`make bench B=replay ARM=joined BUDGET=250` at fe7f2a04, every case run in both columns, none `not run: budget`, 158.30 USD, 14 hours (T-145 AC-4, D-271).

| | Plan and build apart | Joined |
|---|---|---|
| Eight feature cases, cost | 79.75 USD | 62.19 USD, 22% less, and less in each of the eight |
| of it, plan and build steps | 17.34 + 31.85 USD | 33.87 USD |
| Two bug cases, the same work in both | 8.83 USD | 7.54 USD, 15% less: the noise of one run |
| Sessions, all ten | 81 | 75 |
| Held-out tests, own | 4 of 20 | 4 of 20 |
| Held-out tests, bug | 0 of 8 | 0 of 8 |

- **Joining costs less; how much less is not settled**, since the bug cases moved by 15% with nothing changed.
- **Quality was not measured.** One failed own test of each baseline case, rerun by hand, showed mostly mismatches with wording, order and helper names the item never states, so both columns sit near the floor. The tests judge passed every case in both.
- **SECONDS says nothing here**: eight cases have no tag `v0.2.0`, so their gate failed on every ship attempt (BUG-057).
- **The report's seven "no plan on its branch" notes are wrong** (T-092, T-097, T-048, T-096, T-112, T-076, T-044): the plan was there, and each of those cases is one session's work (BUG-058). T-110's note is another and is right: its joined session ended at `building`, and a second build session went on from there.

The split stays until a second run can compare quality (D-271).

### Not yet, worth doing

- **Build at `effort: medium` against `high`**, a replay arm the format already allows (D-130), once a replay run's budget is spent anyway: the paper's effort result was a budget effect, and a step session has a timeout (D-189).
- **Time and budget a session can ask for, never pushed.** If the runner or a hook ever tells a running session about its time or spend, it should be something the session reads when it chooses (a file, a command), not a message in its turn.
- **Re-run the replay on each new model.** If the paper's reading holds, each model with more agentic post-training makes another part of the harness unneeded; the replay report per model says which.

### Not taken

- **One session for a whole item, judges included**: the tests judge is the separate party SpecBench and the second read call for, and the paper does not test a verifier at all; its own selection gap shows the builder's pick is the weak point.
- **Dropping the step texts' guidance**: the paper's bounded sessions gained from it, and its stripped prompt lost.
- **Parallel sessions on one item**: the ceiling rose and the pick lost it, and the paper leaves coordination open.

## Rejected, and why

- **State held by an orchestrator** (Factory Missions, InterCode's planner agent): state here is derived from git on every read, so stopping the engine loses nothing.
- **Completion by bookkeeping**: Factory's troubleshooting advice is to tell the orchestrator to "mark the current item as complete and move on". Kaze's OpenUP did that, and FD-001 shows where it led.
- **Gates in the engine** (blocking hooks, a "constitution" checked by the platform): kaze's loom and OpenUP grew such gates until they blocked real work (kaze D-036, D-037). The repository's own tests are the only gate.
- **Event-driven runs and autonomous remediation**: the owner keeps merges where the repository says so, and all deploys.
