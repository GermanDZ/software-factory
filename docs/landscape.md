# Other agentic SDLCs, and what this factory takes from them

Read on 2026-11-07: asdlc.io's *Agentic SDLC* (concept page, updated 2026-05-20), Microsoft's *An AI-led SDLC* (Spec Kit + Copilot coding agent + Azure SRE agent, 2026-02-05), InterCode's *AI software factory* (vendor post, 2026-08-20), and Factory (factory.com and its docs: Droids, Missions, hooks).

## What they share

A human states intent as a spec. An agent plans it into small tasks, builds each in a sandbox against tests and static checks, and opens a pull request for a human to review. Most add a feedback loop from production (an SRE or incident agent filing work) and dashboards of cost and success per task.

## Taken

| Idea | From | Here |
|---|---|---|
| A spec per task with small measurable outcomes | all | work items with `AC-n` criteria, a plan per item |
| A failure becomes a permanent constraint | InterCode ("harness") | a stuck or retried step goes to the retrospective; its fix is a test or a gotcha in the repository, never a rule in the engine |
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

## Rejected, and why

- **State held by an orchestrator** (Factory Missions, InterCode's planner agent): state here is derived from git on every read, so stopping the engine loses nothing.
- **Completion by bookkeeping**: Factory's troubleshooting advice is to tell the orchestrator to "mark the current item as complete and move on". Kaze's OpenUP did that, and FD-001 shows where it led.
- **Gates in the engine** (blocking hooks, a "constitution" checked by the platform): kaze's loom and OpenUP grew such gates until they blocked real work (kaze D-036, D-037). The repository's own tests are the only gate.
- **Event-driven runs and autonomous remediation**: the owner keeps merges where the repository says so, and all deploys.
