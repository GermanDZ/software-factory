# T-021 plan: A brief names what to read for its step and for its item, as sections of the documents, so no session is pointed at every document

## Owner questions

None.

## Answers taken

- Not an owner question: narrowing what a build, judge or ship session is told to read departs from D-008 §2 and §3, but D-019 §6, which the owner accepted, directs that cut, and it is none of D-005 §3's cases; it is drafted as a proposed decision (D-027 below) for the owner to re-steer in review.
- Cut what a session reads by step and by item, as sections of the existing documents, never copies, and measure it: D-019 §6 (accepted).
- An entry is `path#heading`, resolved when the brief is rendered; no digest file per step: the item's Scope, "(agent's choice)", recorded in D-027 §2.
- The engine checks nothing about what a session read; a missing file or heading is shown, never refused: D-001 §3, and D-026 §5's precedent for `read_first` sizes.
- The brief is measured in parts that tile its text, and new blocks join the same list: D-026 §5 ("T-021 adds its sections as parts through the same list").
- A change to an adapter or work-item field updates the logical view and its scenario in the same commit: D-008 §4.
- Edit `steps/*.md`, regenerate skills: D-002.

## Facts

Checked at `origin/main` 6492cd0 (T-020 merged as e997250).

- The adapter's `read_first` is one `[]string` for every step: `internal/adapter/adapter.go:44-46`. This repository's is `[CLAUDE.md, docs/process.md, docs/architecture/README.md, docs/gotchas.md]`: `.claude/factory.yml:8`.
- The brief writes it as a plain list under `## Read first` for any step whose `reads` has `read_first`, and sizes each path with `fileAt`: `internal/brief/brief.go:140-148`, `fileAt` at `internal/brief/brief.go:250-258` (whole-file size via `Engine.FileSize`, `internal/state/state.go:316`; a missing path gets `Note`, never an error).
- Every item step reads `read_first`: `steps/plan.md:10`, `steps/build.md:10`, `steps/judge-questions.md:10`, `steps/judge-tests.md:10`, `steps/ship.md:11`. So the step's name (`brief.Build`'s `st.Step`) is what a by-step key selects on.
- **AC-5's "before"**: `factory --json brief T-021 --step build` at 6492cd0 names 41,312 bytes to read first (CLAUDE.md 3,156; docs/process.md 7,843; docs/architecture/README.md 4,314; docs/gotchas.md 25,999). The item's figure "16 KB gotchas" is stale: it is 26 KB. Half is 20,656.
- Section sizes today (heading to the next heading of the same or higher level): gotchas.md "The engine reads git, not your checkout" 6,268, "Working in this checkout" 1,531, "Writing tests" 1,936, "Reading the forge" 1,561, "Steps and skills" 10,121, "Planning" 862, "Running sessions" 3,559; process.md §1 1,281, §2 588, §3 527, §4 993, §5 1,384, §6 502, §7 317, §8 973, §9 891; architecture/README.md "For sessions designing or building an item" 1,813; scenarios.md is 53,635 in all.
- A work item's fields are `items.Item`: `internal/items/items.go:25-34`; it has no `reads`. The brief reads the item's text at its ref (`internal/brief/brief.go:85`), and `e.Items` holds the branch's copy for an item in flight (`internal/state/state.go:199`).
- The plan is read at the item's ref, falling back to the base (`internal/brief/brief.go:86-89`). A plan section is already parsed by regexp for Owner questions: `internal/state/state.go:708` (`questionsRe`, ends at the next `## `).
- The plan template has no `## Read first`: `internal/tools/templates/plan.md`. The plan step lists the sections to write: `steps/plan.md` body, "Write {{.Items}}/{{.ID}}/plan.md with these sections".
- **The item's Notes claim "a session run by hand through a skill gets the same list" is not true today**: `Step.SkillFile` (`steps/steps.go:183-217`) writes no `read_first` at all; its header only says `factory brief` adds "the item, its plan and the decisions it cites". A skill cannot hold a repository's list (it is per adapter), so the skill can only say where the list is.
- The decisions log has a `## D-NNN` section helper named `section` (`internal/brief/brief.go`, near the end): a new markdown-heading resolver needs another name.
- `tools/process/architecture_test.go:96-124` fails when an adapter or work-item yaml field is not named in the logical view (`yamlFields` reads struct tags, `:83`): `reads` on `items.Item` must appear in `docs/architecture/logical-view.md`'s work-item table. A custom type for `read_first` keeps its tag, so that check is unchanged.
- The step field `reads` (`steps/steps.go:42`, logical-view.md:136) already means "parts of the brief"; the new work-item field `reads` (AC-4) means "sections to read". Same word, two meanings.
- Docs that send every session to the scenarios and a whole view: `docs/process.md:42` (§4), `CLAUDE.md:12`, `docs/architecture/README.md:15-23`; D-008 §2 and §3 (accepted) say the same.
- T-020's test of brief sizes: `cmd/factory/brief_test.go:26` (`TestBriefSizes`), real binary on a temp clone with a list `read_first`; it must keep passing (a plain list still works, AC-1).
- `steps/inception.md:57` writes a new repository's `read_first` as a plain list: still valid, left alone.
- Next free decision id: D-027 (`bin/factory next-id D`).

## Stages

Invariants kept (logical and process views, "For the next milestones"): the brief is read from git, never a working tree; the engine stores nothing and grades nothing (a missing entry is reported, not refused); parts tile the brief's text (D-026 §5); steps are the only source of skills (D-002). Extension point: the brief's parts and the adapter's fields; no new state, step or tool.

### Stage 1 — `read_first` by step, entries as sections (AC-1, AC-2)

- `internal/adapter/adapter.go`: `ReadFirst` becomes a type (e.g. `adapter.ReadList`) with `UnmarshalYAML` that accepts a sequence (every step) or a mapping of step name or `all` to sequences, and a method `For(step string) []string` returning `all`'s entries then that step's, exact duplicates dropped, first kept. A key that names no step is ignored by the engine.
- `internal/brief/brief.go`: an exported resolver, e.g. `brief.Heading(doc []byte, frag string) (string, bool)`, and `brief.Build` uses `a.ReadFirst.For(st.Step)`. An entry without `#` is listed and sized as today. An entry `path#frag` is resolved at the item's ref and **inlined** under `### path#frag`, fenced like the item (`fence`), as its own part `section path#frag`; `File` gains the entry and `Bytes` is the section's length. A missing file or heading is a line `- \`path#frag\` (missing: …)`, `Bytes` null with the note; the brief still renders.
- Tests: `internal/adapter/adapter_test.go` (parse a list, a map with `all`, a map without `all`); `cmd/factory/brief_test.go`, real binary on a temp clone (as `TestBriefSizes` does): `T-021 AC-1` with a map adapter, `--step build` lists `all` and `build` entries and not `ship`'s, `--step ship` the reverse, and a list adapter lists every entry for both; `T-021 AC-2` with a committed file holding `## A`, `### A.1`, `## B`: `file#A` inlines A and A.1 and not B, `file#a` (slug) matches too, `file#Nope` and `gone.md#A` show as missing and the command exits 0, and `--json`'s parts still sum to `bytes`.
- Docs in the same commit: logical-view.md (adapter table row `read_first`, the brief paragraph at :140), scenarios.md §2, development-view.md test-layer row; `docs/decisions/D-027.md` written from the draft below.
- Leaves alone: this repository's adapter (Stage 4), items, plans, steps.

### Stage 2 — an item's `reads` (AC-4)

- `internal/items/items.go`: `Reads []string \`yaml:"reads"\``. `brief.Build` appends the item's `reads` (from `e.Items[id]`, the branch's copy) after the adapter's entries for every step that reads `read_first`, through Stage 1's resolver.
- Test: `cmd/factory/brief_test.go` `T-021 AC-4`: temp clone with a `kind: bug` item carrying `reads: [doc.md#B]` and no plan; `--step build` and `--step ship` both inline section B; a feature item's `--step plan` does too.
- Docs: logical-view.md work-item table (`reads`, saying it is not the step's `reads`), `docs/process.md` §1 field table, `_TEMPLATE.md` left alone (the field is optional).
- Leaves alone: plans, steps.

### Stage 3 — the plan's `## Read first` (AC-3)

- `internal/brief/brief.go`: parse `## Read first` from the plan text already loaded (bullets whose first backticked or bare token is an entry), appended after the item's `reads` for every step other than `plan`.
- `steps/plan.md`: a bullet in the list of sections: "`## Read first`: the sections (`path#heading`) the build, the judges and ship need for this item, chosen from the views and gotchas you read; each a bullet." `internal/tools/templates/plan.md` gains the heading. `Step.SkillFile`'s header says the brief also lists what to read first (the adapter's `read_first` for this step, the item's `reads`, the plan's `## Read first`), so a session run by hand knows where the list is. `go test ./steps -update`.
- Test: `cmd/factory/brief_test.go` `T-021 AC-3`: temp clone with a plan whose `## Read first` names `doc.md#A`; `--step build`, `--step judge-tests` and `--step ship` inline it, `--step plan` does not add it; and the rendered `--step plan` brief (and `skills/sf-plan/SKILL.md`) contains the instruction to write `## Read first`.
- Docs: logical-view.md brief paragraph; scenarios.md §2 and §7's plan; development-view.md row.
- Leaves alone: the questions judge's parsing of Owner questions.

### Stage 4 — this repository's set by step (AC-5)

- `.claude/factory.yml`: `read_first` as a map, draft (the build may tune it, under the test's bound):
  - `all`: `CLAUDE.md`, `docs/process.md#3-branches-worktrees-and-commits`
  - `plan`: `docs/process.md#1-work-items`, `#4-steps`, `#6-decisions`, `#8-what-a-session-leaves-behind`, `docs/architecture/README.md`, `docs/gotchas.md#planning`, `docs/gotchas.md#the-engine-reads-git-not-your-checkout`
  - `build`: `docs/process.md#2-criteria-are-named-by-tests`, `#7-the-step-library-and-the-skills`, `#8-what-a-session-leaves-behind`, `docs/architecture/README.md#for-sessions-designing-or-building-an-item`, `docs/gotchas.md#working-in-this-checkout`, `docs/gotchas.md#writing-tests` (about 10.8 KB against 41.3 KB)
  - `judge-questions`: `docs/process.md#6-decisions`
  - `judge-tests`: `docs/process.md#2-criteria-are-named-by-tests`, `docs/gotchas.md#writing-tests`
  - `ship`: `docs/process.md#5-ship-and-merge`, `docs/gotchas.md#reading-the-forge`
- `docs/process.md` §4, `CLAUDE.md` (the read-in-order list and line 12), `docs/architecture/README.md` "For sessions designing or building an item": the plan session reads the scenarios and the view its change lives in and names the sections the later steps need under `## Read first`; every other session reads what its brief names. The documents stay the reference a person reads.
- Test: `tools/process` (a repository test, so the rule lives in this repository's tests, not the engine): `T-021 AC-5`: load `.claude/factory.yml`, resolve `For("build")` on the working tree with `brief.Heading`, sum the bytes, and assert the sum is under half the whole-file sizes of the old list (`CLAUDE.md`, `docs/process.md`, `docs/architecture/README.md`, `docs/gotchas.md`) in the same tree; plus a plain test that every entry of every key resolves and every key is `all` or a step name.
- Leaves alone: the documents' content beyond those sentences (not in scope).

## Decisions to record

### D-027 — A brief names what to read by step and by item, as sections it inlines; the build, the judges and ship read what the plan names instead of every view

**status**: proposed. Origin: T-021, under D-019 §6; points marked "(agent's choice)".

**Context**: every step was pointed at the same four files (41,312 bytes for a build brief at 6492cd0), and the plan and build were also sent to the scenarios (53 KB) and a view. D-008 §2 sent every planning or building session to the scenarios and a view; §3 put the architecture index in every brief.

**Decision**:

1. The adapter's `read_first` is a list (every step) or a map of step name, or `all`, to lists; a step's set is `all`'s entries then its own, duplicates dropped. A key that names no step is ignored by the engine; a repository's tests may check its own keys (agent's choice).
2. An entry is `path` or `path#heading`. The heading matches a markdown heading of any level by its text or its GitHub anchor slug, case-insensitively, outside fenced code; the section runs to the next heading of the same or a higher level (agent's choice).
3. A section is inlined in the brief, fenced, as its own part `section <entry>`; a whole file is listed, not copied, as before. Inlining makes the size exact for the run log and spares a session reading the whole file to find the part; the documents remain the only source, read at the item's ref on every render, so nothing is copied into the repository (agent's choice).
4. A missing file or heading is shown in the brief as missing; the brief still renders (D-001).
5. The item's `reads` (every step) and the plan's `## Read first` (every step after the plan) are added after the adapter's set, in that order (agent's choice).
6. The plan session still reads the scenarios and the view its change lives in, and names in `## Read first` the sections the later steps need; build, judges and ship read what their brief names. This supersedes D-008 §2 for steps after the plan, and D-008 §3: the architecture index is in this repository's plan set, and its "For sessions designing or building an item" section in the build set.

**Consequences**: a brief grows by the sections it inlines and the whole-file reads shrink; the run log's `brief_bytes` and input tokens show the trade. A plan that names no `## Read first` leaves later steps with the adapter's set only. Step `reads` (parts of a brief) and item `reads` (sections) share a word; the logical view says which is which.

**Supersedes**: D-008 §2 (for steps after the plan) and §3.

## Verification

- Stage 1: `go test -count=1 ./internal/adapter ./internal/brief ./cmd/factory`; by hand, a temp adapter with a map `read_first` and `bin/factory --json brief <ID> --step build`, parts summing to `bytes`.
- Stage 2: `go test -count=1 ./internal/items ./cmd/factory`.
- Stage 3: `go test ./steps -update`, then `go test -count=1 ./steps ./cmd/factory`; `git diff skills/` shows the sf-plan section bullet and the header sentence.
- Stage 4: `go test -count=1 ./tools/process`; after push, `bin/factory --json brief T-021 --step build` and compare the summed `read_first` bytes with 41,312.
- Every stage: `make check`.

## For the build session

- `docs/gotchas.md` and the docs may hold fenced code blocks; a line starting with `#` inside a fence (a shell comment) is not a heading. The resolver must skip fences, or `docs/process.md`'s ```go block (`docs/process.md:28-30`) and any future shell example will cut sections short.
- GitHub slugs drop punctuation: `## 2. Criteria are named by tests` is `#2-criteria-are-named-by-tests`; existing links already use that form (`process.md#6-decisions`). Test both forms.
- In YAML flow lists `#` after a non-space is not a comment, but `#` after a space is: write entries as `path#frag` without spaces, or in block lists with quotes.
- The brief's `fence` (`internal/brief/brief.go`) is what keeps an inlined section's headings from becoming the brief's; reuse it.
- `T-020`'s `TestBriefSizes` (`cmd/factory/brief_test.go:26`) asserts the part names it knows; a new `section …` part must still tile the text.
- The item says gotchas.md is 16 KB; it is 26 KB at 6492cd0. The AC-5 test compares in the same tree, so growth on either side moves both numbers.
- The item's Notes assume a skill run by hand gets the read list; it gets none (`steps/steps.go:183-217`). Stage 3 adds the pointer sentence; write that into the logical view's skills paragraph.
- Step `reads` and item `reads` share a name; name them apart in the logical view and in process.md §1.
- The plan branch changed nothing outside `docs/work-items`; the stages' doc edits (process.md, CLAUDE.md, the views, D-027, gotchas) are the build's.

## Read first

- `docs/architecture/logical-view.md#steps-skills-and-briefs`
- `docs/architecture/logical-view.md#the-adapter`
- `docs/architecture/logical-view.md#work-items`
- `docs/architecture/scenarios.md#2-a-session-builds-an-item-by-hand-from-its-brief`
- `docs/architecture/development-view.md#test-layers`
- `docs/gotchas.md#steps-and-skills`
- `docs/gotchas.md#writing-tests`
