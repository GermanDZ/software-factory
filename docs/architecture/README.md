# Architecture

How the factory is built, described in Kruchten's 4+1 views. Each view answers a different reader's question about the same system; the scenarios tie them together. The views describe the code on `main`. Why it is built this way, with the options discarded, is in [design.md](../design.md) and the [decisions](../decisions/); what it is for is in [vision.md](../vision.md).

| View | Question it answers | Main reader | File |
|---|---|---|---|
| Logical | What are the concepts (item, state, step, adapter, brief, run), and what must always hold between them? | Designer of a new state, step, judge or tool | [logical-view.md](logical-view.md) |
| Process | What runs, in what order, as which process, and how does it fail and recover? | Anyone touching `state`, `runner` or a command | [process-view.md](process-view.md) |
| Development | Where does the code live, what depends on what, how is it built, generated and tested? | Implementer | [development-view.md](development-view.md) |
| Physical | Where does it run: which machine, checkout, worktrees, CLIs, forge and CI? | Operator, adopting repository | [physical-view.md](physical-view.md) |
| Scenarios (+1) | How do the four views act together in the key use cases, and which tests prove it? | Everyone; start here | [scenarios.md](scenarios.md), one file per scenario in [scenarios/](scenarios/) |

## For sessions designing or building an item

**How to build is decided from these docs.** They tell you what already exists, which invariants a change must keep, and where new code plugs in. The plan session reads them in full for its change and lists, under the plan's `## Read first`, the sections the build, the judges and ship need; a later session gets those sections in its brief and reads this section, not every view (D-027). Open a view beyond them when the work reaches past what the plan named.

The plan session reads, in this order:

1. [scenarios.md](scenarios.md) and the scenarios in [scenarios/](scenarios/) the change touches: the use cases end to end, one file each, the tests that prove each one, and the scenarios planned items add or change. A plan's `## Read first` names a scenario as its whole file (`docs/architecture/scenarios/17.md`), not a `scenarios.md#…` heading.
2. The view your change lives in. Each view ends with **For the next milestones**: the invariants a change must not break, the extension points to plug into, and the known limits the roadmap will hit.
3. `docs/decisions/D-NNN.md` for any decision a view cites, and [gotchas.md](../gotchas.md) before writing code.

Rules for using them:

- **Follow the views; record a decision to depart from them.** A plan names the invariants it keeps and the extension point it uses. A change that must break an invariant, or that the views don't cover, is a decision ([process.md §6](../process.md#6-decisions)) before it is code.
- **When a view disagrees with the code or the decision log, the code and the decision log win.** Don't design against stale text: trust the code, and fix the view in the same commit ([process.md §8](../process.md#8-what-a-session-leaves-behind)).
- **Test names are checkable.** Every test a scenario quotes is a `func Test…` or `t.Run` name in the file given; `tools/process/scenarios_test.go` fails when one is not, as it does on a scenario name that is not an item's id or a frozen number and on a reference to a scenario that does not exist.
- **Keep the views current.** A change that adds or moves a package, a state, a step, an adapter or work-item field, a runtime flow or a deployment piece updates the matching view and adds or updates its scenario. A new scenario is a new file, `docs/architecture/scenarios/<ID>.md`, named by the item's id and headed `# <ID>: <the use case>` (`<ID>-<slug>.md` for an item's second); never the next number, and no list to append to, so two items in flight never conflict on it ([scenarios.md](scenarios.md#adding-or-changing-a-scenario), D-052). A changed scenario is edited in its file. The architecture test catches a package, state, step or field the views never name; it cannot catch prose that has gone wrong.
- **Keep the views short.** A `##` section of the development, logical or process view is at most 12,000 bytes and a package map row at most 600, and a test fails past that: a view says what exists and where, and how it behaves goes to the doc comment of the function, field or package it describes, or to a scenario when it is one flow (D-264).

## The system in one paragraph

The factory is one Go binary, `factory` (`cmd/factory`), and a Claude Code plugin (`skills/`, `agents/`, `.claude-plugin/`) generated from one step library (`steps/*.md`). The binary reads a repository through `git` and the forge through `gh`. From an item's frontmatter, its branch, its plan, the tests that name its criteria and its pull request, it derives one of seventeen states and the step that moves the item on (`internal/state`). It stores nothing. It renders that step for that item with the repository's own commands as a brief (`internal/brief`), and it can run the brief as a headless `claude -p` session in the item's own worktree (`internal/runner`). The runner judges the session only by the state it reads afterwards, resumes the session a bounded number of times, and appends one line per attempt to a run log under `.git/factory/`. A repository declares its directories, commands, merge rule and session limits in one adapter, `.claude/factory.yml` (`internal/adapter`). The engine never grades work and adds no checks of its own (D-001); judges, which are sessions, do, and the engine only reads their verdict files (D-005).
