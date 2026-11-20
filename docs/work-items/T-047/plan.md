# T-047 plan: The engine carries a passing tests verdict's Nit and Pre-existing findings into the pull request, shows a refuted item's findings by severity, and the ship files the Pre-existing ones

## Owner questions

None.

## Answers taken

- The vocabulary is D-079's three severities, `Important`, `Nit`, `Pre-existing`, and a line with no severity reads as `Important` (D-079 §1, §2). The item's Notes say no decision on it is superseded.
- Only `verdict:` routes. A `pass` with `Nit` or `Pre-existing` lines reads `verified` already (D-079 §3, D-017 §2; `TestFindingsCarryASeverity` T-054 AC-6). The engine reads the severity word the judge wrote and never decides one (D-001). Reading the word to group and label lines is reading, not grading. Nothing here changes a state, a draft flag or an exit code.
- `factory pr` carries the lines, and the ship stops copying them (the item's Notes, agent's choice). This partly supersedes D-079 §4's "the ship copies it under `## Not checked`". The build writes that as a decision (below).
- A refuted verdict is deleted by the build's fix commit (D-017 §6). So a `Nit` or `Pre-existing` line the build leaves goes under `## Not checked` in `ship-notes.md`, and the next judge sees it in `## Earlier rounds` (D-079 §5).
- `pr` never refuses and never drafts for a finding (D-001, D-021 §4, D-024 §1).
- Under the runner, a session files through `sf-item`'s steps in its own session, never through a nested `factory file`, which cannot push. The runner's `pushFiled` pushes and opens each filing after every item step's attempt, the ship's included (T-046, D-121).
- The questions about the duplicate rule, an `Important` line in a `pass`, the severity parse and the note headings are the agent's choice, drafted under Decisions to record. None reaches scope, money, safety, privacy, an irreversible action or anything outside the repository (D-005), so none is an owner question.

## Facts

- `factory pr` reads the tests verdict only in `testsSection` (`internal/tools/pr.go:384`). That function returns `(text, ok, line)`, and the call is at `internal/tools/pr.go:63`. The current-`pass` branch is `internal/tools/pr.go:424`. `v.Findings()` is never read in `pr`: today no verdict line reaches the body except through the ship's hand copy.
- `pr` reads `ship-notes.md` at the head and splits out its `## Not checked` bullets (`internal/tools/pr.go:78`, `splitNotChecked` at `internal/tools/pr.go:445`). Each bullet comes back normalised as `- <text>`. `pr` then puts its own lines first (`mine`, then `notChecked = append(mine, notChecked...)` at `internal/tools/pr.go:101`) and joins them under `## Not checked` (`internal/tools/pr.go:107`).
- `tools.NotChecked` (`internal/tools/pr.go:436`) is the exported wrapper `brief.earlier` uses for `### Left under Not checked`.
- With `forge: none`, `pr` commits the body to `shipped.md` and must leave it unchanged across runs (D-024 §2; the T-013 AC-3 test in `cmd/factory/prtest/pr_test.go:662`). Verdict lines are fixed text, so carrying them keeps that.
- `Verdict.Findings` (`internal/state/state.go:990`) returns every `- ` or `* ` body line without its marker. Nothing in Go parses a severity: `grep -rn 'Pre-existing\|"Nit'` over non-test Go finds only the brief's sentence in `internal/brief/earlier.go:50`.
- A refuted item's notes come from `Engine.tested`'s `fail` case (`internal/state/state.go:1045`). It writes one note, `the tests judge refuted the branch at <sha7>; its findings:`, then `findingNotes` (`internal/state/state.go:1254`), capped at `maxFindingNotes` = 10 (`internal/state/state.go:1005`) plus a line naming the file.
- Those notes reach the build brief as `- Note: <n>` lines (`internal/brief/brief.go:169`) and `factory status` as the detail column joined by `; ` (`cmd/factory/internal/cli/cli.go:871`). `--json` carries them as `notes`. No test asserts the `its findings:` wording (`grep` over `*_test.go` finds none), and `TestFindingsCarryASeverity` T-054 AC-6 (`cmd/factory/statustest/severity_test.go:86`) only checks that the finding's text is some note.
- `steps/build.md:36` says the refuted findings "are the whole job". Its next lines say a `Nit` or `Pre-existing` line "is fixed or left under `## Not checked` with its reason" without naming `ship-notes.md`. Line 108 names `ship-notes.md` for the review's leftovers.
- `steps/ship.md:99-104` tells the ship to "copy there every `Nit` and `Pre-existing` line of the tests verdict, whether it passed or failed, once". The judgment line `steps/ship.md:19` says "the verdict's `Nit` and `Pre-existing` lines are under Not checked". Both go with AC-2.
- `internal/brief/chained_test.go:65` (`TestTheShipChainsTheReviews`, "T-054 AC-4: … copies every Nit and Pre-existing line of the tests verdict there, passing or failing") asserts the very sentence AC-2 removes, in the brief and in `skills/sf-ship/SKILL.md`. It fails the moment `steps/ship.md` changes.
- The pattern for filing from a step under and outside the runner is `steps/judge-owner.md:154-160`: `{{if .Runner}}` covers `sf-item`'s steps (`next-id`, a worktree of its own, `new item`, a commit on `docs/<NEW>-file`, remove the worktree; the runner pushes), and `{{else}}` covers `factory file "<sentence>"`.
- `runner.pushFiled` (`internal/runner/runner.go:1046`) runs after every item step's attempt (`internal/runner/runner.go:1021`), so a ship's filing is pushed with no new runner code.
- Stale text this item makes wrong:
  - `docs/gotchas.md:15`, last sentence: "the ship copies those lines under `ship-notes.md`'s `## Not checked`".
  - `docs/architecture/scenarios/T-054.md:11`, step 5: "copies there every `Nit` and `Pre-existing` line".
  - `docs/decisions/D-079.md:16`, §4. This one is append-only: mark it superseded in part, don't rewrite it.
- The brief tests render steps both ways. `steps/*_test.go` builds `steps.Ctx{…, Runner: true}` (for example `steps/review_test.go:28`), while `internal/brief`'s `Build` renders the by-hand text (`internal/brief/chained_test.go:13`). The `judge` fixture (`internal/brief/brief_test.go:445`) writes one finding line.

## Stages

### Stage 1: `factory pr` carries a current pass's finding lines (AC-1)

- **Add `state.Severity(finding string) string`** in a new `internal/state/severity.go`, beside `Verdict.Findings`.
  - It returns `Important`, `Nit` or `Pre-existing` from the line's leading word, read case-insensitively. The word may be wrapped in `**` and must be followed by `:`.
  - Anything else returns `Important`, matching D-079 §2's "no severity reads as Important".
  - Unit tests go in `internal/state/severity_test.go`: each word, lower case, bold, no colon, and no severity.
- **`testsSection` also returns the current pass's finding lines.** Change it to a small struct or add a fourth return value, the build's choice. On the current-`pass` branch only, it returns `v.Findings()`. A stale verdict, a fail, a missing verdict or one with no tests judge carries none: it no longer covers the head, and the ship notes and earlier rounds hold those lines.
- **In `Run`, after the ship-notes bullets, merge each carried finding `f` with severity `S`:**
  - If a ship-notes bullet already contains `f`'s text (a substring match on the trimmed text), that bullet stands for it. `pr` adds ` (tests judge: S)` to the bullet unless it already contains `tests judge: `, and prints no second line. This keeps the filed id the ship wrote beside a `Pre-existing` line (AC-4).
  - Otherwise `pr` appends `- f (tests judge: S)`.
  - Each finding prints once. Order: `mine`, then the ship-notes bullets, then the verdict lines not already there.
  - The draft flag, the gate status and `shipped.md`'s stability are untouched.
- **Test** in `cmd/factory/prtest/severity_test.go`, `TestPRCarriesTheVerdictsFindings`, with a subtest naming `T-047 AC-1`. It reaches the system through the binary: the `factorytest.ShipPRRepo…` fixtures and `factorytest.ShipGH`'s fake `gh`, which records the body. `ShipVerdict` writes a table-only body today: write the verdict with finding lines directly, or add a variant.
  - A current `pass` with `- Nit: a/one.go:1: name it` and `- Pre-existing: b.go:2: nil map; init it` reads `verified`, next `sf-ship` (`factory --json state T-1`).
  - The body's `## Not checked` holds `- Nit: a/one.go:1: name it (tests judge: Nit)` and the Pre-existing line with `(tests judge: Pre-existing)`, each exactly once (`strings.Count`).
  - Run again with a `ship-notes.md` whose `## Not checked` already holds `- Nit: a/one.go:1: name it`: still exactly once.
  - With `forge: none`, a second run adds no commit.
  - A stale `pass` carries nothing.
- **Changes:** `internal/state/severity.go` (new), `internal/tools/pr.go`, the new tests. Then update the docs:
  - `docs/architecture/logical-view.md`'s verdict row: findings reach the pull request through `pr`, and their severity is read by `state.Severity`.
  - `docs/architecture/process-view.md`, if it describes `pr`'s body.
  - A new scenario, `docs/architecture/scenarios/T-047.md`, covering this stage's path.
- **Leaves alone:** `Engine.tested`'s routing, `CoversHead`'s text (the engine reads it back, see the gotcha at `docs/gotchas.md:19`), and `steps/ship.md`.

### Stage 2: a refuted item's notes put the build's job first (AC-3)

- **In `Engine.tested`'s `fail` case** (`internal/state/state.go:1045`), split `v.Findings()` with `state.Severity` into two groups:
  - **The job:** `Important` lines and lines with no severity.
  - **The rest:** `Nit` and `Pre-existing` lines.
- **Notes, in order:**
  1. `the tests judge refuted the branch at <sha7>; the build's job, its Important findings:` then the job's lines through `findingNotes`. Only when there are any.
  2. `its Nit and Pre-existing findings: fix each, or leave it under ## Not checked in <items_dir>/<ID>/ship-notes.md with its reason:` then those lines through `findingNotes`. Only when there are any.
  3. When no group has lines, the existing "its findings are in …" note stays.
  - Each group is capped at `maxFindingNotes` on its own. When there are no job lines, the first heading still names the refutation, so the opening clause is kept on whichever note comes first.
- **`steps/build.md:36-44`:** the `Important` lines (and those with no severity) are the whole job. The `Nit` and `Pre-existing` lines, under their own heading in the notes, are fixed or left under `## Not checked` in `{{.Items}}/{{.ID}}/ship-notes.md` with the reason. Then `go test ./steps -update`.
- **Test** in `cmd/factory/statustest/severity_test.go`, a new subtest naming `T-047 AC-3`, reusing `builtClone` and `verdictAt`, through the binary. The verdict is a `fail` with, in this order, a `Nit` line, an `Important` line, a line with no severity and a `Pre-existing` line.
  - In `factory --json state T-7`'s notes, the job heading comes first, then the `Important` and no-severity lines, then the second heading, then the `Nit` and `Pre-existing` lines.
  - `factory status` prints them in that order in one row.
  - `factory brief T-7 --step build` holds the same order as `- Note:` lines and the step's sentence about `ship-notes.md`.
  - T-054 AC-6's subtest stays green: its no-severity line is a job note.
- **Changes:** `internal/state/state.go`, `steps/build.md`, `skills/sf-build/SKILL.md` (generated), the test, and the T-047 scenario's refuted path.
- **Leaves alone:** the spec, owner and decision findings (also `findingNotes`; out of scope), and `Engine.rounds`.

### Stage 3: the ship stops copying and files the Pre-existing lines (AC-2, AC-4)

- **In `steps/ship.md`:**
  - Drop "and copy there every `Nit` and `Pre-existing` line of the tests verdict, whether it passed or failed, once: a line already there is not copied again. The verdict keeps them, and only the pull request shows them." Replace it with: `factory pr` carries the tests verdict's finding lines into Not checked itself, and the ship does not copy them. Keep "List there too each earlier round's finding you leave unfixed, with its reason".
  - Add: file each `Pre-existing` line of the tests verdict as its own item. `{{if .Runner}}`: by `sf-item`'s steps in this session, as `steps/judge-owner.md:154-160` words it, since a nested `factory file` cannot push here, and the runner pushes it after. `{{else}}`: `factory file "<the line>"`. Name the filed id beside the line under `## Not checked` in `ship-notes.md`, as `- Pre-existing: <the line>; filed as <ID>`.
  - Don't file a line whose `## Not checked` bullet already names a filed id: a ship that runs again files nothing twice (the spec judge's build note). Both renderings must contain the literal `factory file`.
  - Reword judgment line 19 to "… and the verdict's `Pre-existing` lines are filed and named with their id under Not checked; none is dropped".
- **Then** run `go test ./steps -update`.
- **Tests** in `internal/brief/chained_test.go`, `TestTheShipChainsTheReviews`. They reach the system through `brief.Build` on a verified fixture (`chainedShip`), as the T-054 tests do, plus `skills/sf-ship/SKILL.md`.
  - `T-047 AC-2`: the brief no longer contains "copy there every `Nit` and `Pre-existing` line". It still contains "List there too each earlier round's finding you leave unfixed, with its reason".
  - `T-047 AC-4`: the brief tells the ship to file each `Pre-existing` line with `factory file` and to name the filed id beside it under `## Not checked`.
  - Also render with `Runner: true` through `steps` (as `steps/review_test.go:28` does) and assert the `sf-item` path and the literal `factory file`.
  - The T-054 AC-4 subtest is narrowed: keep its name (T-054's criterion must stay named) and its still-true assertions, and drop the copy sentence, citing the new decision in a comment.
- **Changes:**
  - `steps/ship.md` and `skills/sf-ship/SKILL.md` (generated).
  - The tests.
  - `docs/gotchas.md:15`'s last sentence: `factory pr` carries a current pass's lines, and the ship files the `Pre-existing` ones.
  - `docs/architecture/scenarios/T-054.md` step 5.
  - The T-047 scenario.
  - The new decision file, and D-079's `Supersedes`/status note marking §4 superseded in part (the only edit allowed on an accepted decision).
- **Leaves alone:** `steps/judge-tests.md` and `agents/sf-ac-reviewer.md`. They must stay word for word (D-017 §5), and nothing here changes the rubric.

Order: 1, 2, 3. Stage 3 alone, before stage 1, would drop the lines from the pull request, so it merges last. Stage 2 is independent of both.

## Decisions to record

**D-NNN: `factory pr` carries a current passing tests verdict's finding lines into Not checked, a refuted item's notes put the Important lines first, and the ship files each Pre-existing line** (take the id with `factory next-id D` in the build; status `proposed`).

- **Context:** D-079 §4 had the ship copy a verdict's `Nit` and `Pre-existing` lines into `ship-notes.md` by hand, so a ship that forgot dropped them. A refuted item's notes listed every line as one job, and a `Pre-existing` defect was named but never filed (T-047).
- **Decision:**
  1. With the tests judge running and a current `pass` covering the head, `factory pr` lists every finding line of the verdict under `## Not checked` with ` (tests judge: <Severity>)`. That includes an `Important` line a judge left in a pass (agent's choice: the engine never re-grades the judge, and dropping a line hides it). A stale, failing or missing verdict carries none: it does not cover the head.
  2. A `## Not checked` bullet of `ship-notes.md` that contains a finding's text stands for it. `pr` adds the reason to it unless it already names `tests judge: `, and prints no second line, so a finding shows once and keeps what the ship wrote beside it (agent's choice: substring, not equality, so `; filed as T-NNN` survives).
  3. The severity is the line's leading word, `Important`, `Nit` or `Pre-existing`, read case-insensitively, optionally bold, before a `:` (`state.Severity`). Anything else is `Important` (D-079 §2). This is reading the judge's word, not grading (D-001).
  4. A refuted item's notes list the `Important` lines and those with no severity first, as the build's job, then the `Nit` and `Pre-existing` lines under their own note heading with the instruction to fix each or leave it under `## Not checked` in `ship-notes.md`. Each group is capped at ten (agent's choice).
  5. The ship no longer copies verdict lines. It files each `Pre-existing` line as its own item (under the runner by `sf-item`'s steps, by hand with `factory file`) and names the filed id beside it under `## Not checked`. A line that already names an id is not filed again.
- **Consequences:** a finding reaches the pull request without a session remembering it. Every ship with a `Pre-existing` line spends one filing, and the runner pushes it after the session. A judge that writes its severity some other way (`[Nit]`) is read as `Important`: grouped as the build's job, labelled so in the pull request, never routed differently.
- **Supersedes:** D-079 §4 in part: "the ship copies it under `ship-notes.md`'s `## Not checked`".

## Verification

- `make test-fast` after each stage, and `make check` before ship.
- Stage 1:
  - Run `go test -count=1 ./internal/state -run Severity` and `go test -count=1 ./cmd/factory/prtest -run 'TestPRCarriesTheVerdictsFindings|TestPR'`. The existing pr tests must stay green: the T-013 AC-3 body tests and the T-023 AC-6 `CoversHead` test.
  - Manual: `bin/factory pr T-047 --help` is unchanged. On a scratch fixture with `forge: none`, `shipped.md`'s Not checked shows each line once.
- Stage 2:
  - Run `go test -count=1 ./cmd/factory/statustest -run TestFindingsCarryASeverity` and `go test -count=1 ./internal/state`.
  - Manual: `bin/factory brief <a refuted fixture> --step build` shows the two headings in order.
- Stage 3:
  - Run `go test ./steps -update`, then `go test -count=1 ./steps ./internal/brief -run 'TestTheShipChainsTheReviews|Skill'`.
  - Run `bin/factory brief T-047 --step ship` and check there is no copy sentence and that the filing sentence is present.
- Every stage: `rg 'T-047 AC-[1-4]'` names each criterion in exactly the test the stage adds, and `bin/factory state T-047` reads `building` after stage 1 and `built` after stage 3.

## For the build session

- **Stage 3 breaks an existing test.** `internal/brief/chained_test.go:65`'s T-054 AC-4 subtest asserts the copy sentence in the brief and in `skills/sf-ship/SKILL.md`. Narrow it in the same commit, and keep the subtest name: T-054's criterion must still be named.
- **Don't file through a nested `factory file` under the runner.** It inherits the locked environment and cannot push (D-121; `docs/architecture/process-view.md` "Where new runtime pieces plug in"). Word the runner branch like `steps/judge-owner.md:154-160`. Keep the filing on its own `docs/<NEW>-file` branch in a worktree of its own, never a commit on the item's branch. The item's branch would merge the new item's file with this pull request, and a worktree left behind would also show up in `next-id`.
- **The ship's filing must be clean before the runner's `gate`.** The gate refuses a dirty item worktree. Remove the filing's worktree before ending.
- **`factory pr`'s output must stay byte-stable across runs** for `forge: none` (D-024 §2). Keep the carried lines in verdict order and don't add a sha or date to them.
- **Don't reword the `## Tests judge` section's pass text.** The engine reads `state.CoversHead` back from it (`docs/gotchas.md:19`).
- **`steps/judge-tests.md` and `agents/sf-ac-reviewer.md` must not drift** (`TestTheTestsJudgeCarriesTheReviewersRubric`). This item changes neither.
- **Stale docs to fix in the stage that makes them stale:**
  - `docs/gotchas.md:15`'s last sentence.
  - `docs/architecture/scenarios/T-054.md` step 5.
  - D-079 §4: a superseded-in-part note only, since accepted decisions are append-only.
  - The logical view's verdict row (`Verdict.Findings` → notes, and now `pr` and `state.Severity`).
- **Write the decision file before `factory gate`.** A decision added after makes the gate record stale (`docs/gotchas.md`, Decisions section gotcha). Under `merge: self` the owner judge judges it on this branch (T-035, D-071 §3).
- **Add a gotcha in stage 1:** a severity written other than `Word:` at the start of the line (`[Nit]`, `Nit -`) reads as `Important` in the notes and in the pull request's reason, though it never changes the route.

## Read first

- `docs/decisions/D-079.md`
- `docs/decisions/D-024.md`
- `docs/architecture/logical-view.md#for-the-next-milestones`
- `docs/architecture/process-view.md#for-the-next-milestones`
- `docs/architecture/scenarios/T-054.md`
- `docs/architecture/scenarios/T-046.md`
- `docs/gotchas.md#the-engine-reads-git-not-your-checkout`
- `docs/gotchas.md#steps-and-skills`
- `docs/gotchas.md#writing-tests`
