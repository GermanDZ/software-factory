# Vision

## The problem

One person runs several code repositories with Claude Code sessions. Each session should do one task well and leave the repository in a state the next session can pick up with no chat history. Two repositories, kaze-webapp and studiolo, grew the same delivery process by hand: work items with acceptance criteria, a plan before building, test-first builds that name each criterion, an independent acceptance review, a pull request with evidence. Kaze ran it through committed skills; studiolo described it in prose that each session re-read and re-interpreted. The copies drifted, and neither repository could say, without a person reading branches and pull requests, what an item needed next.

The owner notices this as time spent on bookkeeping instead of on decisions: finding the next item, checking whether a branch is planned or built, writing the same brief again, re-explaining the process after it changed in the other repository.

## Who it is for

| Stakeholder | Needs |
|---|---|
| The owner | To point at a repository and get, with one command, what is in flight, what is next, and what waits on them. To change the process once and have every repository follow. To keep the merge decision. |
| A session (Claude Code) | One self-contained brief: the step, the repository's own commands, the item, its plan, the decisions it cites, and what is still missing. A clear target state it can check itself against. |
| An adopting repository | To keep its own tooling and conventions, declared in one small file, with no copy of the process in its tree. |
| The reviewer | The criteria, the tests that name them, and the diff, read-only. |

## What it does

1. **Derives each item's state** from the repository and the forge: frontmatter, branch, plan, tests that name criteria, pull request. Nothing is stored.
2. **Says what each item needs next**: a step for a session, a merge, or the owner.
3. **Briefs a session**: renders the step for one item with the repository's commands, the item, its plan, the cited decisions and the files to read first.
4. **Runs sessions**: one headless `claude -p` per step, in the item's own worktree, judged by the state read afterwards, resumed when the state was not reached, logged.
5. **Ships the process as a plugin**: the `sf-*` skills and the acceptance reviewer, generated from one step library, installed once and shared by every repository.
6. **Starts a project from a brief**: vision, first decisions, process, adapter and the first milestone's items, so a new repository works for an agent from its first item.
7. **Does the known parts with tools, not a model**: claiming, ids, templates, the gate, the evidence table, the pull request, each a deterministic tool a step calls by name and the runner can run before and after a session; each swappable from the adapter (D-007).
8. **Judges, and writes the verdict down**: sessions with one question each decide whether an item's criteria are good enough, which of a plan's questions truly need the owner, and whether the tests prove the criteria. A verdict is a file on the branch; the owner is contacted only for the cases D-005 lists and re-steers afterwards by superseding decisions.

## In scope

- The engine (`factory`), its state graph, the brief, the runner and the run log.
- The step library and the skills and agents generated from it.
- The adapter contract a repository declares in `.claude/factory.yml`.
- GitHub as a forge, and plain git with no forge.
- Running this repository's own development through the factory.

## Out of scope

- The engine judging quality. Judges, which are sessions, decide and write their verdict into the repository; the engine only reads it (D-001, D-005, [design.md](design.md)).
- Stopping for a human by default. A session decides and records the call as a proposed decision; the owner reviews and re-steers afterwards, and is contacted up front only for the short list in D-005.
- Repository-specific steps such as deployment (kaze's `sf-deploy` stays in kaze).
- An ideas lifecycle, dashboards, a hosted service, or any forge other than GitHub and none, until an adopting repository needs one.
- Copying the process into a repository's tree. A repository holds only its adapter.

## Success measures

| Measure | Direction and size | Where the number comes from |
|---|---|---|
| Steps that reach their target state on the first attempt | at least 4 in 5 | `outcome` and `attempt` in `.git/factory/runs.jsonl` |
| Items parked for the owner before shipping | at most 1 in 5, and each for a case D-005 lists | `needs-owner` rows in `factory status` and the questions judge's verdicts |
| Cost per shipped feature item | known, and falling release over release | `cost_usd` summed per item in the run log |
| Process copies in adopting repositories | zero `sf-*` skills under a repository's `.claude/skills` | a listing of kaze-webapp and studiolo |
| Time for the owner to learn what is in flight | one command, under 10 seconds for a repository of 200 items | `time factory status` |
| Repositories running on the factory | this one, then kaze-webapp and studiolo | each repository's adapter and its adoption decision |

## Milestones

- **M1, the factory runs on itself.** This repository has its adapter, its items and its process, its tests cover every package, the three judges run and record their verdicts, the known parts of plan, build and ship run as tools, and the engine's own gaps found in the first review are fixed. Done when `factory run` can take an item of this repository from ready to shipped with no stop for the owner except the merge.
- **M2, adoption.** The binary installs alongside the plugin, the run log reports cycle time and cost, and kaze-webapp and studiolo run their process through the factory. The adoption items live in those repositories; each records its own decision.

## Risks

- **Judges turn into gates.** Kaze retired two engines for this. The guard is in the design: a verdict routes, it never blocks; the owner can edit any verdict; no rule becomes a regex.
- **The factory mostly works on itself.** OpenUP's retrospectives found a framework debugging itself for twelve iterations. M2's adoption by two real repositories is the counter, and the success measures read from those repositories.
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
- **Agent's choice**: a call a session made because the owner had not; recorded as a proposed decision for the owner to accept or supersede.
