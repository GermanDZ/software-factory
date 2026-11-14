---
judge: spec
verdict: fail
sha: dacc319cc10d6a7ffef0042e65c2a0903ac857f4
---

| Point | Holds | Where |
|---|---|---|
| 1 testable from outside | no | AC-2, AC-5 |
| 2 one session's worth | yes | |
| 3 scope in and out | yes | |
| 4 no open call | no | AC-5, Notes (references), Notes (layout) |
| 5 within the vision | yes | |

AC-1, AC-3 and AC-4 hold: each is an outcome `git merge-tree` or `go test ./tools/process` reaches from outside. The Summary drift the Why describes is real at e1b3877: rows run 1 to 16 then 18 to 25, and row 25 is the `## 26.` heading. Point 2 holds: a build can split the sections into files with a script, change one test file and edit two docs, or a plan can cut the move and the checks into two stages. Point 3 holds: the other views and the engine are named as out of scope.

## Findings

- 1 testable from outside, AC-2: "named by anything else that no other scenario already holds" has no clear meaning, since every scenario holds its own name, so a test can pass it whichever reading it takes, and a new `28` would arguably pass; rewrite as "go test ./tools/process fails, naming the scenario, when a scenario's name is neither a work-item id (`T-NNN` or `BUG-NNN`) nor one of the frozen numbers of AC-5, or when two scenarios share a name", and say whether the id must name an item file that exists under `docs/work-items` (the check is one `os.Stat`; recommend yes).
- 1 testable from outside, AC-5: "on main today (1 to 27)" moves with main: any item that merges a `## 28.` before this ships makes the range wrong, and "names the same use case it named before" has no reference point a test can compare against; rewrite as "every numbered scenario on the base when this item ships keeps its number as its name, and its heading text is unchanged from that base", so a test (or the tests judge) compares the headings at the base with the new files.
- 4 no open call, AC-5: `docs/architecture/scenarios.md:779` (the planned table) says "the runner's lists are scenario 25", but the runner's before and after tools are `## 26.`; `## 25.` is the base's gate. Freezing numbers "so every scenario N names the same use case it named before" would keep this wrong reference, and AC-3 cannot catch it since 25 exists; add to Scope "fix the cross-references the renumbering left wrong (scenarios.md:779 names 25 for 26), checked by reading each one against its target's heading", and make AC-5 say references keep naming the use case the text means, not the number written.
- 4 no open call, Notes (references): plans name scenario sections as `docs/architecture/scenarios.md#17-the-ship-steps-known-parts-run-as-tools` in their `## Read first` (T-008, T-014, T-016, T-025 and others), and `brief.entryAt` (`internal/brief/brief.go:321`) turns a heading that no longer exists into a "missing" note, so a plan open on a branch when the move lands silently loses those sections from its briefs; add a Notes line saying how a Read first names a scenario after the move (the whole file, `docs/architecture/scenarios/17.md`), that `docs/process.md` §2 and `docs/architecture/README.md` say so, and that the pull request lists open branches whose plan names a `scenarios.md#<N>-…` heading, as the Risk note already does for branches that edit `scenarios.md`.
- 4 no open call, Notes (layout): one file per scenario named by the item's id leaves open what an item that adds two scenarios does (two use cases, as T-025 added the base gate next to existing ones), and AC-2's "two scenarios share a name" then bites; draft the call in Notes, for example "an item adding more than one scenario names them `<ID>-<slug>`, and AC-2 accepts `<ID>` or `<ID>-<slug>`".
