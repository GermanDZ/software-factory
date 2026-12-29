# T-137 plan: The architecture views fit a byte budget, and a test fails when a section or a package row outgrows it

The item's numbers are from `57623848` and the tree has moved. Today **seven** `##` sections are over budget, not six, and the three views total 310 KB, not 266. T-134 has landed; its imports table is small, and what makes `Package dependencies` large is the command table under it.

## Owner questions

None.

## Answers taken

- **12 KB is 12,000 bytes, and a section is what `brief.Heading` cuts**: from its `##` line to the next heading of level 2 or above, `###` parts included, trailing blanks trimmed. T-121 set both (D-260 §1), and the item says it does not decide them again.
- **A section that needs more is a decision that raises the number** (D-260 §3).
- **The budget is this repository's own test, not an engine check** (D-260 §3).
- **The build adds a decision naming `tools/process/`**, a `checks:` path (D-117 §4). The pull request is then the owner's to merge (D-254); that is expected, not a stop.
- **The imports table stays as it is, in `## Package dependencies`** (D-224): `TestPackageDependencies` parses it.

## Facts

Sizes measured on this branch at `db767efc`.

1. Sections over 12,000 bytes:

   | View | Section | Bytes |
   |---|---|---|
   | development | `## Package map` (`docs/architecture/development-view.md:49`) | 42,508 |
   | development | `## Test layers` (`:187`) | 38,943 |
   | development | `## Package dependencies` (`:88`) | 30,727 |
   | logical | `## The adapter` (`docs/architecture/logical-view.md:168`) | 24,894 |
   | logical | `## States and the graph` (`:108`) | 15,421 |
   | logical | `## Steps, skills and briefs` (`:142`) | 15,091 |
   | logical | `## Work items` (`:73`) | 13,394 |

2. The process view passes, narrowly: `## Filing` (`docs/architecture/process-view.md:209`) is 11,780 bytes, `## One step` (`:95`) 11,266, `## Failure and recovery` (`:225`) 11,216.
3. The package map is 34 rows (`development-view.md:53-86`), 27 of them over 600 bytes; the longest is `internal/tools`, 3,450 (`:65`). 34 rows in 12,000 bytes is about 340 each, so the section budget binds before the row budget. One row names six packages (`:57`).
4. In `Package dependencies`, prose and imports table are 4,460 bytes; `### Commands and the code behind them` (`:136`) is 26,267, 35 rows. `depsSection` cuts at the next heading of any level (`tools/process/deps_test.go:39-48`), so the subsection can become a `##` without touching that test.
5. `Test layers` is 34 rows (`:191-224`); `Tools` alone is 5,343 bytes (`:221`).
6. The largest logical-view lines: the brief paragraph, 5,198 (`logical-view.md:162`); the order inside `Engine.Of`, 3,983 (`:138`); the `reads` row, 3,597 (`:154`); the `commands` row, 3,368 (`:180`); the tests verdict, 2,797 (`:98`); the claiming branch, 2,026 (`:140`).
7. Tests that read these views and must pass unedited:
   - `TestDevelopmentViewNamesEveryPackage` (`tools/process/architecture_test.go:37`): every directory with Go files, in backticks, inside `## Package map`.
   - `TestLogicalViewNamesTheModel` (same file): every state, step, skill, step field, adapter field, session field and work-item field in backticks, anywhere in the logical view.
   - `TestDocLinksResolve` (same file): link targets are files that exist. It does not check fragments of ordinary files.
   - `TestViewsNameTheBatchedReads` (`tools/process/batchedreads_test.go:84`): the development and process views name `internal/gitcat`; all architecture docs together cite at least 50 Go files, each existing.
   - `TestViewsNameTheTestPackages` (`tools/process/testpackages_test.go:201`): the development view names each test package under `cmd/factory`.
   - `TestPackageDependencies` (`tools/process/deps_test.go:174`), and the scenario references in `tools/process/scenarios_test.go`.
8. Every package with non-test Go files has a package comment. `tools/process`, `tools/gate`, `tools/smoke`, `tools/stage` and the six command-test packages have only test files, and `go doc ./tools/process` prints "no source-code package": their detail can only sit in a comment of a `_test.go` file.
9. Much of the detail is already beside the code: for example `openPR` (`internal/state/state.go:1674`), `spec` (`:1865`) and `hasWork` (`:2329`) have comments telling what the logical view tells again.
10. `brief.Heading` (`internal/brief/brief.go:537`) is exported, skips fenced blocks, and `tools/process` tests already use it for a budget (`tools/process/readfirst_test.go:84-131`). `readDoc` and `root` are there too (`architecture_test.go`, `conformance_test.go:17`).
11. The adapter sets `acceptance_author: true`, so `sf-acceptance` writes the tests for AC-1 and AC-2 before the build. A build may not edit them.

## Stages

Invariants kept: dependencies point one way (no import changes); the views name every package, state, step and field. No extension point is used: no package, state, step or field is added. Go changes are comments only.

The acceptance session writes both criteria in one new file, `tools/process/viewsbudget_acceptance_test.go` (package `process`), holding its own checker, since nothing the build adds can be called. The tests reach the system by reading the real files under `docs/architecture/`; the same checker then runs on synthetic view text, so that a failure is shown to name what the criterion says:

- AC-1: over the three real views, no problem. On synthetic views: 12,000 bytes passes and 12,001 fails, naming the file, the section and the size; `###` parts count toward their `##`; a `## ` line inside a fence starts no section; a view with no `##` section fails rather than passing empty.
- AC-2: over the real package map, no problem. On a synthetic map: a row of 600 bytes passes and 601 fails, naming the package (every package, for a row that names several); bytes are the line without its newline, not characters; a long row in another section is not reported; a missing `## Package map` or one with no rows fails.

Both fail by assertion today (Facts 1 and 3). `make check` therefore stays red on the branch until stage 2 ends.

### Stage 1: the development view (AC-2)

Changes `docs/architecture/development-view.md` and comments in the Go files that receive detail.

- **`## Package map`**: each row at most 600 bytes, the section at most 12,000. A row keeps what the package is for and its few entry points. Imports and importers are left to the table in `## Package dependencies`.
- **`### Commands and the code behind them` becomes `## Commands`**, at most 12,000 bytes: per command, its form, one clause on what it does, and the function or file that does it. The paragraph on global flags goes with it.
- **`## Package dependencies`** keeps its prose and imports table untouched.
- **`## Test layers`**, at most 12,000: per layer, where it lives (a package or a file pattern, not every file) and what it proves, in a sentence.

Proves AC-2 (`go test -run 'T-137_AC-2'` on the acceptance test). It also leaves no development-view section in AC-1's failures, though AC-1 stays red on the logical view.

Leaves alone: the other two views, `physical-view.md`, the scenarios, every test in Fact 7.

### Stage 2: the logical view, and the rule for the next change (AC-1)

Changes `docs/architecture/logical-view.md`, comments in the Go files that receive detail, `docs/architecture/README.md`, `docs/process.md` and the new decision.

- **`## The adapter`**: a row per field, with its default and one sentence. How it is parsed, refused and used goes to the field's comment in `adapter.Adapter` (`internal/adapter/adapter.go:27`) or `adapter.Session` (`:698`).
- **`## States and the graph`**: the table keeps each state's condition and next step. The order inside `Of` stays as a short numbered list, since it is a contract a plan needs; the details go to the functions named in Fact 9 and to `branchFor` (`internal/state/state.go:679`) or `claim`, which it points to.
- **`## Steps, skills and briefs`**: keeps every step field and the name of every `reads` key; what each brief part holds goes to `internal/brief`.
- **`## Work items`**: every field stays; each verdict keeps its path, its values and what makes it current; the rest goes to `internal/state`.
- **`README.md`, "Keep the views current"**: one sentence with the two budgets, where detail goes instead, and the decision's id. `process.md` §8: one clause saying the same beside its mention of D-260.
- **The process view is not cut.** If a base merge pushes a section over, trim that section only.

Proves AC-1, which needs all three views under budget.

Leaves alone: `physical-view.md`, `scenarios.md`, `gotchas.md` (beyond the entry below), `design.md`, every behaviour of the code.

## Decisions to record

One file, its id taken with `make next-id P=D` when written, `proposed`, naming `tools/process/`:

> **A `##` section of the development, logical or process view is at most 12,000 bytes and a package map row at most 600; the detail lives beside the code**
>
> Context: the three views were 310 KB on 2026-12-28. A plan reads the one its change lives in, and later briefs copy the sections it names. A test failed when a view stopped naming the code; none failed when it said too much.
>
> Decision (agent's choice, each point):
>
> 1. **12,000 bytes a `##` section**, D-260's number and its measure, for all sections of the three views, whether or not a brief names them. **600 bytes a package map row**, without its newline.
> 2. **The test is this repository's own**, in `tools/process/`, a path of the adapter's `checks:` (D-117). A section or a row that needs more is a decision that raises the number.
> 3. **Where detail goes**: how a function or field behaves, to that function's or field's doc comment; what holds for a whole package, to its package comment; one flow end to end, to a scenario; for a package with only tests, to a comment at the top of the test file concerned. The history of an item or decision goes nowhere: git and `docs/decisions/` hold it.
> 4. **A row does not repeat imports.** The `Package dependencies` table holds them and a test keeps it true (D-224).
> 5. **The command table is a section of its own**, `## Commands`. It describes commands, not dependencies. It is cut to the budget by itself; the split is not what makes it fit.
> 6. **No budget on a whole view.** So a view can still grow by adding sections; a plan names sections, not views, for later briefs.
>
> Not taken: a budget per view (one more number, and the criteria do not ask for it); putting everything in the package comment, as the item's draft had it (the comment of `internal/tools` or `internal/state` would become the wall of text the row was, away from the function it describes).
>
> Consequences: a change that adds a command, a field or a package adds a short row and writes the rest beside the code. A reader who wants the detail runs `go doc`, or `go doc -u` for an unexported name. Comments are not checked against the code by any test, as the views' prose was not.
>
> Supersedes: nothing.

## Verification

Per stage:

- `go test -count=1 ./tools/process`: after stage 1 only T-137 AC-1 fails, naming logical-view sections alone; after stage 2 all pass.
- `git diff origin/main -- '*.go' ':!*_test.go'`: every changed line is a comment. `make build` and `make lint` pass.
- For each paragraph or row cut, the commit body says where its content went, by group (moved to which function, already there, or history dropped). Read the diff once against that list.
- `go doc ./internal/tools`, `go doc ./internal/state` and `go doc ./internal/adapter Adapter` read as documentation, not as pasted table cells.

At the end: `make lint test-fast`, then `make check`; and by hand, append 600 bytes to one package row and then a long line to one section, see each test fail naming it, and undo both.

## For the build session

- **Read the three views in this checkout, section by section, as you cut them.** They are not under `## Read first` on purpose: that list is copied into every later brief, the judges' and ship's too.
- **Before moving a sentence, look at the code it describes.** Many are already in a comment (Fact 9): delete those. A sentence that disagrees with the code is dropped or corrected, never moved as it is.
- **Aim for 11,000 bytes or less a section**, so the next item can add a row without cutting first.
- **Names a test looks for are easy to cut by accident**: all states, steps, skills and fields in the logical view, and all packages in the package map (Fact 7). Run `go test ./tools/process` after each section.
- **Keep the file citations above 50 across the architecture docs**, and `internal/gitcat` in the development view.
- **Keep the headings' names.** `logical-view.md#the-adapter`, `development-view.md#extension-points` and `#for-the-next-milestones` are linked, and older plans name others. After the rename, search for `commands-and-the-code-behind-them`; `TestDocLinksResolve` does not check fragments.
- **A second package comment is joined to the first by `go doc`**: extend the existing one, do not add a `doc.go` beside it.
- **Editing `adapter.go`, `state.go` or `internal/brief` triggers review rules R-5, R-1, R-4 and R-7** by path. Comments alone break none of them.
- **`origin/chore/T-094-…` is unmerged and edits three lines or so of the development view.** If it merges first, take its facts into the shortened text when resolving the conflict, not its long rows. The same holds for any base merge into these files.
- **T-098 (pending) cites line numbers of both views** that will be wrong after this; leave its file alone, its build will find the text by name.
- Gotcha to write, in the section "Working in this checkout" if its budget (D-260) allows, else in one no brief reads: a view's section or package row has a byte budget, so a new command, field or package gets a short row, with its detail beside the code.

## Read first

- `docs/architecture/README.md#for-sessions-designing-or-building-an-item`
- `docs/architecture/development-view.md#invariants-a-change-must-not-break`
- `docs/process.md#8-what-a-session-leaves-behind`
