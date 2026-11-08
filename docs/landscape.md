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
- **Work the agents file**: follow-ups and tech debt found while building (InterCode). An `sf-item` step that a session may call, landing as `pending` items the owner orders.
- **Feedback from production** (Microsoft's SRE agent, InterCode's incident stage): out of scope until a project deploys.

## Rejected, and why

- **State held by an orchestrator** (Factory Missions, InterCode's planner agent): state here is derived from git on every read, so stopping the engine loses nothing.
- **Completion by bookkeeping**: Factory's troubleshooting advice is to tell the orchestrator to "mark the current item as complete and move on". Kaze's OpenUP did that, and FD-001 shows where it led.
- **Gates in the engine** (blocking hooks, a "constitution" checked by the platform): kaze's loom and OpenUP grew such gates until they blocked real work (kaze D-036, D-037). The repository's own tests are the only gate.
- **Event-driven runs and autonomous remediation**: the owner keeps merges where the repository says so, and all deploys.
