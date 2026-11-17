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
| Judge calibration | evaluator prompt tuned against a person's judgment | no record of whether a `verified` item was later fixed | behind |
| Running sessions, in parallel | native to the platform | `factory step` and `run`, with T-006 planned | duplicating the platform |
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
| The base after a merge | post-merge verification files a bug | the gate of record runs locally on the branch (D-022), each against the base of its day; GitHub Actions starts no job; two green branches can make a red base and nothing runs there | checked after the fact: `factory gate --base` gates the tip and posts `factory/gate` on it (T-025, D-045) |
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

## Fourth read, 2026-11-17: verification at Claude Code

Addy Osmani's "How the Claude Code team thinks about verification" (2026-11-17). About 90% of that team's code is written and reviewed by Claude, and verification loops are what let them run many sessions at once: "your job shifts from reading every diff to defining what 'done' looks like and reviewing the evidence". D-076 decides what to do about it, and T-044 to T-052 are the items.

| Their practice | Here today | Gap |
|---|---|---|
| A separate grader against a rubric (up to 10 points on hard tasks) | the judges (D-005) | none |
| A review counts only for the commit it saw | verdicts pinned to their subject's sha (D-017, D-041) | none |
| Cheap checks first: tests, build and lint before the pull request | the build's `fast`, `factory gate` before `factory pr` | none |
| Review rounds build on each other | ship reviews only the commits the tests judge has not seen (D-039) | a re-judge does not read the last fail verdict, which the build deletes (T-046) |
| Differential tests: the old system is the oracle | `factory evidence`'s `On base` column (D-023) | none for this repository; a migration would add its own |
| Changes can't modify their own checks | the adapter is read from the base (D-010) | the gate runs the branch's own `Makefile`, conformance tests and judge steps (T-044) |
| `REVIEW.md` from the base, and a 39-entry reliability checklist with triggers read from the diff | one rubric for every diff; `gotchas.md`, which no judge reads by default | T-045 |
| Still failing after three rounds: bring in a person | refuted, built, judged again, with no bound | T-046 (the owner judge, D-054) |
| Findings tagged Important, Nit, Pre-existing | `pass` or `fail`; every finding of a fail is the build's | T-047 |
| Verification means running the change: a `verify` skill drives the app | `smoke`, a script that makes one request (D-033) | T-048 |
| Each commit stamped with how it was verified, "none" included | the evidence files pin their shas; nothing lists the merges with none | T-049 |
| A new gate starts in observe mode | judges route from their first verdict; D-038 measured one on a benchmark | T-050 |
| An evaluation from past incidents with answer keys, stable changes as control, tune and test sets apart, recall at each stage | `log --outcomes` counts rework apart for judge-passed items; "Judge calibration" reads `behind` (second read) | T-051 |
| Flaky tests are never skipped, slept on or retried; property tests for invariants | neither is written down | T-052 |
| Misses become rules; rules are pruned on a routine | the retrospective files items and gotchas, and names what no row justifies (D-050) | review rules join it (T-045) |

### Not taken

- **A commit gate that blocks a commit** with no `/verify` or `/code-review` in the session, in off, observe and enforce modes. The engine adds no gates (D-001, and "Gates in the engine" below). Observe mode, for a judge, is T-050.
- **A hook that runs the tests when the session ends.** The runner already judges a session by the state it reached (D-003), and the build runs `fast` before it ends.
- **A second, costlier reviewer on top of the first.** The article argues against it too; D-019 §5 holds.

## Rejected, and why

- **State held by an orchestrator** (Factory Missions, InterCode's planner agent): state here is derived from git on every read, so stopping the engine loses nothing.
- **Completion by bookkeeping**: Factory's troubleshooting advice is to tell the orchestrator to "mark the current item as complete and move on". Kaze's OpenUP did that, and FD-001 shows where it led.
- **Gates in the engine** (blocking hooks, a "constitution" checked by the platform): kaze's loom and OpenUP grew such gates until they blocked real work (kaze D-036, D-037). The repository's own tests are the only gate.
- **Event-driven runs and autonomous remediation**: the owner keeps merges where the repository says so, and all deploys.
