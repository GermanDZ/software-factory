# Scenarios (+1 view)

The use cases that tie the [logical](logical-view.md), [process](process-view.md), [development](development-view.md) and [physical](physical-view.md) views together. Each scenario is a file in [`scenarios/`](scenarios/): its trigger, the path through the packages, the guarantees it keeps, and the tests that prove it. This file holds the item's life every scenario is a stretch of, how a scenario is written and added, the numbered scenarios, and the planned ones with the items that build them. The index of all views is [README.md](README.md).

Tests are listed as `` `file` `TestFunc` "t.Run name" ``; `tools/process/scenarios_test.go` fails when a listed function or subtest does not exist in that file. A scenario with no test says so.

## The item's life

Every scenario is a stretch of this path. Each arrow is a step a session runs, a merge, or the owner; the engine derives the box an item is in from git and the forge, every time it is asked.

```mermaid
flowchart LR
    P[pending item<br/>on the base] --> R{derived}
    R -->|dependency open| BL[blocked]
    R -->|no criteria| UN[unready] -->|owner writes criteria| R
    R --> RD[ready]
    RD -->|sf-judge-spec, fail| UN
    UN -->|sf-revise-item| RD
    RD -->|sf-judge-spec, owner| NO
    RD -->|sf-judge-spec, pass; then sf-plan| PL[planned]
    RD -->|sf-plan, open questions| QU[questioned]
    QU -->|sf-judge-questions, none kept| PL
    QU -->|sf-judge-questions, kept| NO[needs-owner] -->|owner answers| PL
    RD -->|sf-judge-spec, pass; then sf-build for bug, chore| BU
    PL -->|sf-build| BU[building] -->|sf-build| BT[built]
    BT -->|sf-judge-tests, pass| VE[verified]
    BT -->|sf-judge-tests, fail| RF[refuted] -->|sf-build| BT
    VE -->|sf-ship| SH[shipped] -->|owner merges| DN[done]
    SH -->|a review thread unanswered| CO[commented] -->|sf-build, a fix| BT
    CO -->|sf-build, answers only| SH
    SH -->|the base moved, the branch conflicts| CF[conflicted] -->|sf-ship, resolved in items_dir or no judge| SH
    CF -.->|sf-ship, a resolution in code| BT
    BT -.->|sf-ship, no tests judge| SH
    VE -.->|sf-ship, a fix or a conflict resolution the judge has not seen| BT
    RD -.->|PR that only files| FI[filing] -.->|merge| RD
```

## Adding or changing a scenario

A scenario is one file, so two items adding theirs touch no common lines and merge in either order (D-052, T-030).

- **A new scenario** is `docs/architecture/scenarios/<ID>.md`, named by the item that adds it, with the first heading `# <ID>: <the use case>`. An item that adds two names them `<ID>-<slug>.md` (`T-025-base-gate.md`). Never take a number: the numbered scenarios below are frozen, and no number is added again.
- **A changed scenario** is edited in its file; the item adds none. A heading of a numbered scenario does not change: decisions and plans cite it.
- **A planned scenario** is a row in the table at the end until its item builds it; the build removes the row and adds the file.
- **A reference** is "scenario <name>" (`scenario 17`, `scenario T-030`) or a relative link to the file. A plan's `## Read first` names the whole file, `docs/architecture/scenarios/17.md`; the old `scenarios.md#17-…` headings are gone, and a brief reads them as missing.
- `tools/process/scenarios_test.go` fails on a name that is neither a frozen number nor an item id whose item file exists, on two scenarios with the same name, on a reference in `docs/architecture` or `docs/process.md` to a scenario that does not exist, and on a quoted test that does not exist. That a reference names the scenario its sentence means is for its writer to read.

## Numbered scenarios

The scenarios written before D-052, under their numbers. The scenarios named by an item's id are the other files in [`scenarios/`](scenarios/).

1. [The owner asks what is in flight and what is next](scenarios/1.md)
2. [A session builds an item by hand from its brief](scenarios/2.md)
3. [`factory step`: a session falls short, is resumed, advances](scenarios/3.md)
4. [A build is committed but not pushed yet](scenarios/4.md)
5. [An item is filed through a pull request](scenarios/5.md)
6. [Ship, merge, done](scenarios/6.md)
7. [A plan leaves owner questions; the questions judge decides which reach the owner](scenarios/7.md)
8. [An adapter tries to widen what sessions may do](scenarios/8.md)
9. [A step's text changes](scenarios/9.md)
10. [A new repository starts from a stakeholder brief](scenarios/10.md)
11. [`factory run` works through the roadmap](scenarios/11.md)
12. [A step calls a tool, and a repository or the operator swaps it](scenarios/12.md)
13. [The owner reads cost, tokens and retries per item](scenarios/13.md)
14. [An installed `factory` finds the installed plugin](scenarios/14.md)
15. [The owner cuts a release](scenarios/15.md)
16. [A built item is judged before ship](scenarios/16.md)
17. [The ship step's known parts run as tools](scenarios/17.md)
18. [The owner sees what happened to each pull request after it opened](scenarios/18.md)
19. [The owner runs the pinned benchmark](scenarios/19.md)
20. [A session files a work item through the factory](scenarios/20.md)
21. [An item's criteria are judged before a plan is spent on it](scenarios/21.md)
22. [A repository runs a step on another model, and a judge is never below its work](scenarios/22.md)
23. [A review thread on an open pull request sends the item back to the build](scenarios/23.md)
24. [A branch that no longer merges into the base sends its item back to ship](scenarios/24.md)
25. [The base's tip is gated after a merge and carries a `factory/gate` status](scenarios/25.md)
26. [The runner runs a step's before and after tools around its session](scenarios/26.md)
27. [A retrospective reads the run log and the outcomes and files what it finds](scenarios/27.md)

## Planned scenarios (not built yet)

| Scenario | Changes | Items | Decisions |
|---|---|---|---|
| A repository runs the ship step's known parts as tools, and the session only reviews and fixes | The ship step lists `after:` tools, with a design for the review between gate and pr (the runner's lists are scenario 26; the tools are scenarios 12 and 17) | a later item, after T-014 | D-007, D-047 |
| `factory run` steps independent items in parallel within one budget | `runner.Run`, `pick` | T-006, parked | D-019 |
| kaze-webapp and studiolo run their process through the factory | Their adapters, with the binary and plugin installed (scenario 14) | studiolo in M1, kaze-webapp in M2 | D-014, D-019 |
| A brief names what to read for its step and its item, not every document | The adapter's `read_first` by step and by section; the plan's read list | T-021 | D-019 |
