# T-048 plan: An adapter can name a verify skill that drives the running application as a user would; the build runs it before its last commit, the tests judge runs it again, and what it saw is evidence in the pull request

## Owner questions

None.

## Answers taken

- The verify skill is named by a path in the adapter, read from the base like every adapter field and like `review:` (D-010, T-044, T-045): `adapter.FromBase` already reads the whole adapter from the base, and the `SKILL.md` is checked with `Engine.Show(Adapter.Base, …)`, never the branch or the checkout. A branch that edits its verify skill is judged by the base's copy (the item's Notes, agent's choice, drafted as D-A §1).
- A `fail`, or `not run` with `verify:` declared, makes the pull request a draft with a Not checked line and never stops it opening; `none declared` is neither. This is D-033 §4's rule for smoke, applied to verify (the item's Notes, D-A §5).
- `adapter.Parse` refuses a `verify:` that is empty-after-trim, `.`, absolute or holds `..`, with errors shaped like `review:`'s (T-045, the item's Notes, D-A §2).
- The engine runs no verify skill and grades nothing (D-001, D-005): the build and the tests judge run it, as the tests judge runs the smoke (D-033 §5); the engine only reads `ship-notes.md` at the head in `factory pr`.
- Out of scope, per the item: writing a repository's verify skill (inception and adoption stay unchanged), screenshots as files, `[tried]` work (T-037), any change to `smoke` (D-033).
- How `pr` tells `pass` from `fail` in ship-notes' `## Verify`: the first line of the section reading `result: pass` or `result: fail` (case-insensitive, spaces around allowed). A section with neither reads `verify: no result line` and counts as `fail` for the draft rule (agent's choice, D-A §4). The criteria say the session writes `pass` or `fail`; they do not say how, and a fixed line is the only thing a tool can read without grading prose.
- This repository declares no `verify:`: it is a CLI whose `make smoke` already runs the built binary against a temporary repository (D-033 §7), and there is no screen to drive (agent's choice, D-A §7).

## Facts

- The adapter's newest path field, `Review`, is a plain string with its rule in a doc comment: `internal/adapter/adapter.go:94-100`. Its check, `checkReview`, refuses spaces around it or `.`, an absolute path and `..`, and cleans the rest: `internal/adapter/adapter.go:164-181`. `Parse` calls the checks in order: `internal/adapter/adapter.go:371-373`. Its test: `internal/adapter/review_test.go:8-33`.
- `brief.Build` reads the review rules only for a step that `wants` `review`, with a `review:` set and an item on a branch, and collects `notes`: `internal/brief/brief.go:102-107`. It sets `ctx.Checks` and `ctx.ReviewRules` before `st.Render(ctx)`: `internal/brief/brief.go:108-115`. `wants` is `slices.Contains(st.Reads, part)`: `internal/brief/brief.go:641`.
- `reviewSection` reads the review file at the base with `e.Show(a.Base, a.Review)` and returns the note "`<path>` is not at <base>, so no rule is given" when it is missing: `internal/brief/review.go:192-198`.
- `Brief.Notes` is documented as "the review entries it could not read (T-045)": `internal/brief/brief.go:40-42`. `factory brief` prints every note with the fixed prefix `factory: review rules: ` on stderr: `cmd/factory/internal/cli/cli.go:414-418`; `--json` carries them as `notes`: `cmd/factory/internal/cli/cli.go:432`. `TestReviewRulesSkipped` counts stderr lines starting `factory: review rules:`: `cmd/factory/statustest/rules_test.go:197-205`.
- `brief.Ctx` copies the adapter's `Review` into `steps.Ctx.Review`: `internal/brief/brief.go:609`. `steps.Ctx` holds `Checks`, `ReviewRules` and `Review`: `steps/steps.go:174-183`; `SkillCtx` sets `Checks` and `ReviewRules` true so a skill carries the sentence always: `steps/steps.go:230-231`.
- The build step reads `[item, plan, decisions, items, read_first, missing, review]`: `steps/build.md:12`. Its `/code-review` paragraph, with the `{{if .ReviewRules}}` block, comes just before "Update the docs": `steps/build.md:99-111`. Commit order: the build commits as each stage goes green and writes `## Not checked` to ship-notes and commits it: `steps/build.md:107-111`.
- The tests judge reads `[item, plan, decisions, read_first, earlier, checks, review, tried]`: `steps/judge-tests.md:10`; its smoke paragraph (run it, a `smoke` row in the Criteria table, a failing smoke is a finding unless the plan or item says why) is `steps/judge-tests.md:38-43`; a judgment bullet names the smoke row: `steps/judge-tests.md:20`. It says "Use Bash only to read and to run tests, never to change a file. The one file you write is the verdict": `steps/judge-tests.md:25-27`.
- `factory pr` reads ship-notes at the head, takes `## Not checked` out with `splitNotChecked` and copies the rest of the notes into the body above `## Decisions`: `internal/tools/pr.go:78-84`. `splitNotChecked` is the pattern for pulling one `## ` section out: `internal/tools/pr.go:478-500`.
- The body is one concatenation, `## Smoke` then `## Tests judge`: `internal/tools/pr.go:108`; the draft flag is `!gateOK || !smokeOK || !testsOK || ev.NotPassing() > 0`: `internal/tools/pr.go:119`; the Not checked lines the tool adds (`mine`) come before the notes' own: `internal/tools/pr.go:86-102`; the stdout draft reason names "the gate, the smoke, the tests judge or a criterion": `internal/tools/pr.go:134`.
- `smokeSection` returns `(text, ok, line)`, `ok` with a Not checked line for none declared ("- The running application: no smoke command is declared"): `internal/tools/pr.go:243-299`.
- `TestPRSmokeAndForges` checks the order `## Evidence`, `## Gate`, `## Smoke`, `## Tests judge` by index: `cmd/factory/prtest/pr_test.go:568`, `:595`.
- The logical view's adapter table has a row per field (`review` at `docs/architecture/logical-view.md:188`), and its brief paragraph names `Ctx.ReviewRules` and `Ctx.Review` and `Brief.Notes`: `docs/architecture/logical-view.md:158`. The development view describes `factory pr`'s body section by section: `docs/architecture/development-view.md:135`. The extension point "An adapter field": `docs/architecture/development-view.md:222` and `docs/architecture/logical-view.md:242`.
- The landscape already lists the take: `docs/landscape.md:184` ("Verification means running the change: a `verify` skill drives the app … T-048").
- Sessions get tools only through `session.allowed_tools`: `internal/adapter/adapter.go:335-337`, applied by the runner at `internal/runner/runner.go:1389`. A verify skill that drives a browser or simulator through an MCP server needs that server's tools there; the engine does not add them.

## Stages

### Stage 1: the adapter's `verify:` and the build's and tests judge's briefs (AC-1, AC-2, AC-4, AC-5)

Changes:

- `internal/adapter/adapter.go`: a `Verify string `yaml:"verify"`` field after `Review`, doc comment saying it names a directory holding `SKILL.md`, read at Base; `checkVerify` beside `checkReview` (same refusals, cleaned), called from `Parse`.
- `internal/adapter/verify_test.go` (new): `TestVerify`, beside `review_test.go`'s, on the cleaned path, unset, and each refused entry (not an AC).
- `internal/brief/verify.go` (new): `verifySkill(e, st) (path string, note string)`. For a step whose `reads` holds `verify` and an adapter with `Verify` set, it returns the path when `e.Show(a.Base, a.Verify+"/SKILL.md")` finds the file, else `""` and one note: "verify: `<path>/SKILL.md` is not at <base>, so no verify skill is named". It reads nothing on the branch.
- `internal/brief/brief.go`: call it beside `reviewSection`; set `ctx.Verify` to the path (empty when unset or missing). Notes become self-labelled: `reviewSection`'s notes gain the prefix `review rules: `, the verify note carries `verify: `, and `cli.go` prints `factory: <note>`. The stderr text of review notes stays byte-for-byte the same; `--json`'s `notes` gain the label (check `cmd/factory/statustest/rules_test.go` and any `--json` notes assertion still passes).
- `steps/steps.go`: `Ctx.Verify string` (the adapter's verify skill directory, empty when none is usable); `SkillCtx.Verify` a placeholder such as `<verify>` with the step text guarded so a skill says "if the adapter names a `verify:` skill" (the skill holds the sentence always, as for `ReviewRules`).
- `steps/build.md`: add `verify` to `reads`; a `{{if .Verify}}` paragraph before the `/code-review` paragraph: run the skill at `{{.Verify}}` (its `SKILL.md`) against the running change before the last commit; write under `## Verify` in `{{.Items}}/{{.ID}}/ship-notes.md` what it drove, what it saw, and a line `result: pass` or `result: fail`; commit it with the ship notes; a verify run again after a later fix replaces the section.
- `steps/judge-tests.md`: add `verify` to `reads`; a `{{if .Verify}}` paragraph after the smoke paragraph: run the skill at `{{.Verify}}` from the worktree (running it is allowed like running the smoke; it changes no tracked file), read the build's `## Verify` in ship-notes, put a `verify` row in the Criteria table with what it saw and `pass` or `fail`; a failing verify is a finding unless the plan or the item says why it fails. Add a judgment bullet only if it can be conditional; otherwise leave the bullets alone (judgment bullets are not templated, so a bullet would show in every brief and break AC-5).
- `go test ./steps -update` (or `make skills`) regenerates `skills/sf-build/SKILL.md` and `skills/sf-judge-tests/SKILL.md`.
- `cmd/factory/statustest/verify_test.go` (new): the real binary on a clone whose base holds `.claude/factory.yml` with `verify: .claude/skills/verify` and `.claude/skills/verify/SKILL.md`, and an item on a branch.
  - "T-048 AC-1: …": `factory brief <ID> --step build` names `.claude/skills/verify`, says to run it before the last commit and to write what it drove, what it saw and pass or fail under `## Verify` in `<items_dir>/<ID>/ship-notes.md`.
  - "T-048 AC-2: …": `--step judge-tests` names the same path, a `verify` row in the Criteria table, and the "finding unless the plan or the item says why" sentence.
  - "T-048 AC-4: …": the base's adapter names a path with no `SKILL.md` (and the branch adds one, to prove the base is read): stderr has exactly one `factory:` line naming the path, exit 0, and neither brief names the path or a verify paragraph.
  - "T-048 AC-5: …": two clones of one fixture, identical but for the base adapter: one with no `verify:`, one whose `verify:` names a directory with a `SKILL.md`. The no-`verify:` clone's build and judge-tests briefs hold no `## Verify` or verify-skill sentence and no `factory: verify` note, and its `## The step` sections are byte-equal to the step bodies rendered (`steps.Get(...).Render`) with the same `Ctx` and `Verify: ""`. The comparison with the declaring clone shows the verify text is the only difference, so a leak of the paragraph into the unset case fails the test.

Leaves alone: `pr` (stage 2), the ship step, inception and adopt steps, the smoke.

### Stage 2: the pull request's `## Verify` section (AC-3)

Changes:

- `internal/tools/pr.go`: `verifySection(env, notes string) (text string, ok bool, line string)`, beside `smokeSection`. With no `a.Verify`: text `verify: none declared`, ok, no line. With `a.Verify` set and no `## Verify` section in ship-notes at the head (or no ship-notes): text `verify: not run`, not ok, line `- The verify skill `<path>`: not run`. With a section: its text as written (heading dropped), and the result from its first `result: pass|fail` line; `pass` ok with no line, `fail` not ok with `- The verify skill `<path>`: fail (see Verify)`, no result line not ok with `- The verify skill `<path>`: no result line (see Verify)`.
- Ship-notes' `## Verify` is taken out of the copied notes, as `## Not checked` is (a `splitSection(notes, "verify")` generalising `splitNotChecked`'s regexp, or a sibling), so the body never prints it twice.
- The body gains `"\n## Verify\n\n" + verifyText` between Smoke and Tests judge; `Draft` gains `|| !verifyOK`; the line joins `mine` after the smoke's; the stdout reason names "the verify".
- `cmd/factory/prtest/verify_test.go` (new): `factory pr` with the fake `gh` of `pr_test.go` on a clone whose base adapter names `verify:` (and one without), ship-notes with a `## Verify` section reading `result: pass`, one with `result: fail`, none. "T-048 AC-3: …" asserts the section's place (index between `## Smoke` and `## Tests judge`), its text, the copy not repeating it above `## Decisions`, the Not checked line and `--draft` in the recorded `gh` arguments for `fail` and `not run`, and neither for `pass` and `none declared`.

Leaves alone: the gate record, `smokeSection`, `carryFindings`, `shipped.md`'s stability (the section names no sha or date).

## Decisions to record

### D-A (take the id with `factory next-id D` in stage 1): An adapter's `verify:` names a skill the build and the tests judge run against the running change, read from the base, and its result is pull-request evidence, not a gate

**Context**: `smoke` (D-033) is a script: it checks what was written down before and cannot look at a screen. The Claude Code team keeps a `verify` skill per repository that boots, drives and inspects the app and runs it before committing (landscape, fifth read; T-048).

**Decision**:

1. `verify:` in the adapter is a repository-relative directory holding `SKILL.md`, read from the base like the whole adapter (D-010); its `SKILL.md` is checked at the base, never on the branch or the checkout, so a branch cannot weaken the verify that judges it (agent's choice).
2. `adapter.Parse` refuses a `verify:` with spaces around it, `.`, absolute, or holding `..`, naming `verify`, as for `review:` (agent's choice).
3. The build's and the tests judge's briefs (their steps' `reads` hold `verify`) name the skill when its `SKILL.md` is at the base. The build runs it before its last commit and writes what it drove, what it saw and a line `result: pass` or `result: fail` under `## Verify` in `<items_dir>/<ID>/ship-notes.md`. The judge runs it again and puts a `verify` row in its verdict's Criteria table; a failing verify is a finding unless the plan or the item says why. A `verify:` whose `SKILL.md` is not at the base prints one `factory: verify:` note on stderr and the briefs name no skill. `Brief.Notes` entries are labelled by their source (`review rules: `, `verify: `) and `factory brief` prints each as `factory: <note>` (agent's choice).
4. `factory pr` reads the result from the section's first `result: pass` or `result: fail` line; a section with neither reads "no result line" and counts as a fail (agent's choice).
5. The body has `## Verify` between `## Smoke` and `## Tests judge`, holding the section's text, `verify: not run` when declared and absent, `verify: none declared` when not declared; `fail`, no result line and `not run` add a Not checked line and make the pull request a draft; `pass` and `none declared` do neither. It never stops the pull request opening (as D-033 §4).
6. The engine runs no verify skill, sets no timeout and routes no state on it (D-001); a session that runs it needs the tools it uses in `session.allowed_tools`.
7. This repository declares no `verify:` (its `make smoke` runs the built binary; it has no screen); inception and adoption do not write one yet (agent's choice).

**Consequences**: an adopting repository with a UI (bugbunny-sim, kaze-webapp) gets end-to-end evidence in every pull request once it writes the skill; until then nothing changes. The build's own `## Verify` is self-reported: the judge's rerun is what checks it.

**Supersedes**: nothing; it extends D-033 §4 and §5 to verify.

## Verification

- Stage 1: `go test -count=1 ./internal/adapter ./internal/brief ./steps ./cmd/factory/statustest`; `go test ./steps -update` leaves `git status` showing only the two regenerated skills; manual: in a scratch clone with `verify: .claude/skills/verify` on the base, `bin/factory brief <ID> --step build` and `--step judge-tests` name the path; delete the `SKILL.md` on the base and see one `factory: verify: …` line on stderr; `bin/factory brief T-048 --step build` on this repository (no `verify:`) prints no verify text and still prints `factory: review rules:` notes as before.
- Stage 2: `go test -count=1 ./internal/tools ./cmd/factory/prtest`; manual: read the body `factory pr` writes in the prtest fixture (or `shipped.md` with `forge: none`) for each of the four cases.
- Both: `make test-fast` while working, `make check` before the ship.

## For the build session

- `factory brief` prints every note with a hard-coded `factory: review rules: ` prefix (`cmd/factory/internal/cli/cli.go:416-418`); a verify note under it would be mislabelled. Label notes at their source and keep the review notes' stderr bytes unchanged, since `TestReviewRulesSkipped` counts `factory: review rules:` lines.
- `Brief.Notes`'s doc comment (`internal/brief/brief.go:40-42`) and the logical view's brief paragraph (`docs/architecture/logical-view.md:158`, "factory brief prints each as a `factory: review rules:` line") go stale with the label change; fix both in stage 1.
- Judgment bullets are plain YAML strings, not templates: a verify bullet in `judge-tests.md`'s `judgment:` would print in every brief and break AC-5. Keep the rule in the body under `{{if .Verify}}`.
- `judge-tests.md` says "Use Bash only to read and to run tests, never to change a file"; the verify paragraph must say running the verify skill is allowed, as the smoke is, or the judge will refuse to run it.
- `pr` copies all of ship-notes except `## Not checked` into the body above `## Decisions` (`internal/tools/pr.go:78-84`); take `## Verify` out of that copy too, or it prints twice.
- The architecture views to update: the adapter table (`docs/architecture/logical-view.md:188`, add a `verify` row), the `reads` row (`:150`, add `verify`), the brief paragraph (`:158`, `Ctx.Verify`), the development view's `factory pr` row (`docs/architecture/development-view.md:135`, the `## Verify` section) and its test-layer table (`:154` adapter tests, `:175` tools), and a new scenario `docs/architecture/scenarios/T-048.md` listing the tests. `examples/*.factory.yml` per the "An adapter field" extension point: a commented `# verify: .claude/skills/verify` line in `kaze.factory.yml` is enough, or say in the view why none is set.
- `docs/landscape.md:184`'s row (columns Idea, From, Here) already names T-048 in Here; once built, Here can read `verify:` (T-048, D-A).
- The draft reason printed on stdout (`internal/tools/pr.go:134`) may be matched by a test; grep `is not green; see Not checked` in `cmd/factory` before rewording it.

## Read first

- `docs/architecture/logical-view.md#the-adapter`
- `docs/architecture/logical-view.md#steps-skills-and-briefs`
- `docs/architecture/development-view.md#for-the-next-milestones`
- `docs/architecture/scenarios/T-045.md`
- `docs/architecture/scenarios/17.md`
- `docs/gotchas.md#steps-and-skills`
- `docs/gotchas.md#writing-tests`
- `docs/decisions/D-033.md`
