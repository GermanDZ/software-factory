# T-118 plan: The owner labels a blind sample of the decisions the owner judge made for them, and the command reports how often they agree

## Owner questions

None.

## Answers taken

- **The population is `state.Engine.OwnerCalls`, the reader `factory decisions` already uses** (D-170 §1, §2, §5): every decision with a `judge: owner` verdict, from its `docs/D-NNN-judge` branch or the base. `--audit` samples from it and `--audit-read` joins the verdicts from it; nothing reads verdicts a second way. A decision an item's branch adds is not in it until it merges (D-170's Consequences), so it is not sampled either.
- **The sample is seeded and the seed is printed; the sheet carries no seed** (the item's Notes, agent's choice, drafted as D-A below).
- **Blind means the decision as proposed: its title, Context and Decision only, from its first version** (the item's Notes, agent's choice, drafted as D-A).
- **The engine grades nothing and routes nothing on the agreement** (D-001, D-005): `--audit-read` is a printed count by string equality, read-only like `factory decisions` (D-170). No owner question reaches D-005's cases: no scope, safety or privacy call; every other call below is a default marked "(agent's choice)" in D-A and D-B.
- The spec judge's two leftovers (its point 4) are settled in D-B: an existing sheet at the path is refused, and `b = 0` prints `agree 0/0 (-)`.

## Facts

- `factory decisions` is a case of `cli.run`'s switch, after `p.newEngine`: one `flag.FlagSet` with `--since` and `--json`, a stray argument printing `Usages["decisions"]`, then `p.decisionsCmd(e, state.OwnerCallsSince(e.OwnerCalls(), *since), …)` (`cmd/factory/internal/cli/cli.go:276-289`). Its usage string is `cmd/factory/internal/cli/cli.go:679`, its one-line help `cmd/factory/internal/cli/help.go:35`, the header comment `cmd/factory/internal/cli/cli.go:13`.
- `decisionsCmd` prints with a `tabwriter` and writes nothing (`cmd/factory/internal/cli/cli.go:1377-1406`).
- `state.OwnerCall` carries `ID`, `Title`, `Verdict` (trimmed, case kept), `Date`, and unexported-in-JSON `Ref` (the judge branch or the base it was read from) and `Path` (`internal/state/judged.go:17-26`). The verdict is `strings.TrimSpace(fm.Verdict)` (`internal/state/judged.go:57`), so `Accept ` reads `Accept` (`internal/state/judged_test.go:16,36`): the comparison at `--audit-read` must be case-insensitive, as AC-4 says.
- `OwnerCalls` reads each base decision's judge branch first (`Engine.judgeBranch`, `internal/state/decisions.go:90-104`), then the base's judgments tree, a path on both listed once (`internal/state/judged.go:73-90`); it sorts newest first by verdict date (`internal/state/judged.go:91-102`), so its order moves when a verdict is rewritten: the sample must not rest on that order.
- The title is `decisionTitleRe` over the decision at the verdict's ref, else `e.Decisions[id].Title` (`internal/state/judged.go:58-63`, regexes `internal/state/decisions.go:27-28`).
- `Engine.Show(ref, path)` reads a blob through the engine's cat-file batch and accepts any revision, a commit sha included (`internal/state/state.go:1126-1136`); `git(e.Root, …)` and `Engine.lastWrite`'s `git log … --end-of-options <ref> -- <path>` are the form for a history read (`internal/state/waiting.go:18-24`).
- An owner verdict's `sha:` is the decision's blob as the judge was given it, before its edit, for a base decision; on an item's branch under `merge: self` it pins the blob after the edit (D-055 §1, D-071 §3; gotchas "A decision's judge branch is exactly…" and "Under `merge: self` a decision an item's branch adds…"). So the verdict's sha is not "as proposed" in every case; the first commit that added the file is.
- Decisions write their sections as `**Field**: text` paragraphs: `**Date**`, `**status**`, `**Accepted by**`, `**Origin**`, `**Context**`, `**Decision**`, `**Consequences**`, `**Supersedes**` (`docs/decisions/D-170.md`). Four of 225 have no `**Context**:` line (D-059, D-060, D-061, D-134: `grep -L '^\*\*Context\*\*:' docs/decisions/D-*.md`); D-059's `**Accepted by**` line runs on with `Origin:` in it (`docs/decisions/D-059.md:7`).
- `cli.Run` gets the working directory as `dir` and the command tests run it in-process (`cmd/factory/internal/factorytest/inproc.go:21-24`); `p.abs` resolves a path against that `dir`, never `os.Getwd` (`cmd/factory/internal/cli/cli.go:81-89`). `factory board --out` is the precedent for a command that writes one file the person names (`cmd/factory/internal/cli/cli.go:1410-1430`).
- The command tests for `factory decisions` live in `cmd/factory/statustest/decisions_test.go`; its fixture `judgedRepo` holds D-1 `accept`, D-2 `supersede`, D-3 `person`, each verdict dated by its own commit, and D-4 accepted with no verdict; its decisions have a `**Decision**:` line but no Context (`cmd/factory/statustest/decisions_test.go:20-78`). `factoryRun` runs a command offline in-process and returns stdout, stderr and the exit code (`cmd/factory/statustest/rounds_test.go:201-204`).
- `internal/state`'s judge-branch fixture is in `TestOwnerCalls` (`internal/state/judged_test.go:8-47`: `newRepo`, `decision`, `ownerVerdict`, a pushed `docs/D-1-judge`).
- The development view's commands table has the `factory decisions` row (`docs/architecture/development-view.md:149`), its package map names `internal/state`'s exported reader names (`docs/architecture/development-view.md:62`), and an invariant reads "The read-only commands have no side effect on the repository they read" (`docs/architecture/development-view.md:253`). The scenario of the command is `docs/architecture/scenarios/T-092.md`. `CLAUDE.md`'s commands paragraph names `bin/factory decisions [--since YYYY-MM-DD]`.
- Go is 1.26 (`go.mod:3`).

## Stages

### Stage 1: `--audit <n>` with `--seed <k>` and `--out <path>` (AC-1, AC-2, AC-3, AC-6)

Adds:

- `internal/state/proposed.go`: `Engine.AsProposed(c OwnerCall) Proposed`, `type Proposed struct{ ID, Title, Context, Decision string }`. It finds the oldest commit at `c.Ref` that added `<decisions>/<id>.md` (`git log --diff-filter=A --format=%H --end-of-options <ref> -- <path>`, last line), reads the file there with `e.Show`, else the file at `c.Ref`; takes the title from `decisionTitleRe` at that version, else `c.Title`; and cuts the `**Context**:` and `**Decision**:` paragraphs, each from its marker line up to the next line matching `^\*\*[^*]+\*\*:` or `^#`, trimmed. A missing section is "". Nothing else of the file is kept, so status, `Accepted by`, `Origin` and `Supersedes` never reach the output. Unit test `internal/state/proposed_test.go` `TestAsProposed`: on `TestOwnerCalls`' fixture form, a decision proposed on the base and accepted on `docs/D-1-judge` with its Decision text edited there reads the base's first text; a decision with no Context reads Decision alone; a later base commit editing the Decision does not change the result.
- `cmd/factory/internal/cli/audit.go`: `sample(calls []state.OwnerCall, n int, seed uint64) []state.OwnerCall` (each call keyed by `sha256("<seed>:<id>")`, sorted by key, the first n), `writeSheet` (create with `O_EXCL`, one `<id>\t` line each, in the printed order), and `auditCmd`, which prints `seed <k>`, then `sampled <m> of <n> asked` when m < n, then each decision as `<id> — <title>`, its Context, its Decision, a blank line between decisions, and last `sheet <path>`.
- `cmd/factory/internal/cli/cli.go`: in the `decisions` case, `--audit` (int), `--seed` (uint64, "given" read by `df.Visit`) and `--out` (string, default `audit-sheet.tsv`, resolved by `p.abs`); the checks of D-B §5; the usage string and the header comment; `help.go`'s line.
- `cmd/factory/statustest/audit_test.go` `TestDecisionsAudit`, reaching the system as the owner does: `factoryRun(t, dir, "decisions", "--audit", …)` on `judgedRepo` in-process, the sheet read back from disk. `judgedRepo`'s `dec` gains a `**Context**: why <id>.` line before `**Decision**:` and a `**Consequences**: none.` line after it (TestDecisions reads only the command's lines, so it is unaffected); the audit test then commits an edit of D-1's Decision text on main and pushes, as a judge's edit would be, so the test proves the first version is read. Subtests:
  - "T-118 AC-1: …": `--audit 3 --seed 1 --out <tmp>` prints `seed 1` first, each of D-1..D-3 once with its title, `**Context**: why D-n.` and `something.`, never D-1's edited text, `**status**`, `Accepted by`, `Consequences`, `verdict` or any verdict body line (`accept because`, …), and never D-4.
  - "T-118 AC-2: …": two runs with `--seed 7` and different `--out` print the same decision lines in the same order; a run with no `--seed` prints `seed <k>` (`^seed \d+$`) and a rerun with `--seed <k>` prints the same order.
  - "T-118 AC-3: …": the file at `--out` holds exactly `<id>\t` per sampled decision in the printed order and the output names the path; with no `--out` the file is `<dir>/audit-sheet.tsv`; a second run on an existing path exits 1, names the path on stderr, and leaves the file's bytes as they were.
  - "T-118 AC-6: …": `--audit 5` samples D-1..D-3 and prints `sampled 3 of 5 asked`.

Leaves alone: `decisionsCmd`'s list and `--json`, `OwnerCalls` and its order, the dashboard, every route.

Docs in the same commit: the development view's `factory decisions` row (the flags, the sheet written, the reader `Engine.AsProposed`) and `internal/state`'s row (`Engine.AsProposed`, `Proposed`); the invariant row on read-only commands gets "`factory decisions --audit` writes only its sheet, a file outside git's view of the repository" or the row's wording extended (D-B §6); a new scenario `docs/architecture/scenarios/T-118.md`; `CLAUDE.md`'s commands paragraph; the two decisions.

### Stage 2: `--audit-read <sheet>` (AC-4, AC-5)

Adds:

- `cmd/factory/internal/cli/audit.go`: `readSheet` and `agreement(calls, lines)`, per D-B §2-4, and `auditReadCmd`, which prints `agree <a>/<b> (<p>%)` (`agree 0/0 (-)` when b is 0), then one `differ <id> owner=<label> judge=<verdict>` per counted line that differs, in the sheet's order, the label as the owner wrote it (trimmed) and the verdict as `OwnerCall.Verdict` holds it, then `skipped <s>`; exit 0. A sheet that cannot be read is an error, exit 1.
- `cmd/factory/internal/cli/cli.go`: `--audit-read` (string, resolved by `p.abs`) and its checks (D-B §5); the usage string.
- `cmd/factory/statustest/audit_test.go` `TestDecisionsAuditRead`, on `judgedRepo` with a sheet the test writes in `t.TempDir()`: `D-1\tAccept`, `D-2\tperson`, `D-3\tperson`, `D-4\taccept` (judged by none), `D-9\taccept` (no such decision), `D-1\t` (blank), `D-2\tmaybe` (unknown), and an empty line.
  - "T-118 AC-4: …": prints `agree 2/3 (67%)` (D-1 case-insensitive agree, D-3 agree, D-2 differs).
  - "T-118 AC-5: …": prints exactly one `differ D-2 owner=person judge=supersede` and `skipped 4`, exit 0; a sheet of only blank labels prints `agree 0/0 (-)` and exit 0.

Leaves alone: stage 1's code but the shared flag checks; every route; nothing is written.

Docs in the same commit: the development view's row and the T-118 scenario gain `--audit-read`; `CLAUDE.md`'s commands paragraph.

## Decisions to record

The build takes the ids with `make next-id P=D` (D-228 was free at planning) and writes both as `proposed`.

### D-A — `factory decisions --audit` samples the owner judge's calls by a printed seed and shows each decision as proposed

**Origin**: T-118's item Notes and plan; the agent's choice under D-005.

**Context**: the owner judge judged 140 decisions in a month; a call read beside its verdict is easy to agree with, and no number says how often the judge decides as the owner would (T-118's Why).

**Decision**:

1. `factory decisions --audit <n>` samples from `state.Engine.OwnerCalls` (D-170), cut by `--since` when given. Each call is keyed by the SHA-256 of `<seed>:<id>`, the calls sorted by key, the first n taken. The key does not rest on `OwnerCalls`' date order, which moves when a verdict is rewritten, nor on Go's `math/rand` streams, so a seed gives the same sample on every run and release over the same decisions, and a decision judged later never reorders the others (agent's choice).
2. `--seed <k>` takes a whole number from 0 to 2^64-1; without it the command picks one at random and prints it; the first line is always `seed <k>`. The sheet carries no seed.
3. With fewer judged calls than n it samples them all and prints `sampled <m> of <n> asked` after the seed line.
4. Blind is the decision as proposed: the version the oldest commit that added `<decisions>/<id>.md` holds at the verdict's ref (`state.Engine.AsProposed`), else the file at that ref. From it only the title and the `**Context**:` and `**Decision**:` paragraphs are printed, each up to the next `**Field**:` line or heading; a missing Context prints nothing for it. Status, `Accepted by`, `Origin`, `Consequences`, `Supersedes` and the verdict are never printed. A decision squash-merged after its judge edited it on an item's branch (D-071 §3) has no proposed version left on the base, and its first base version is shown, cut the same way (agent's choice).

**Consequences**: one `git log` per sampled decision. The printed sections are only as blind as the judge left Context and Decision; a judge that rewrote them in a squash-merged branch shows its own words.

**Supersedes**: nothing.

### D-B — The audit sheet is a tab-separated file the command writes once and reads by string equality

**Origin**: T-118's item and plan, answering the spec judge's point 4; the agent's choice under D-005.

**Decision**:

1. `--audit` writes the sheet at `--out <path>`, resolved against the command's directory, default `audit-sheet.tsv`: one line `<id>\t` per sampled decision, in the printed order, then prints `sheet <path>` last. An existing file at the path is refused, exit 1, nothing printed but the error: the sheet holds the owner's labels, and a rerun must not erase them (agent's choice).
2. `--audit-read <sheet>` reads every non-empty line, the id before the first tab and the label after it, both trimmed; a line with no tab has a blank label. Blank lines are not counted (agent's choice).
3. A line counts when its label is `accept`, `supersede` or `person` (case-insensitive) and its id has an owner verdict in `OwnerCalls` (the whole list, no `--since`); it agrees when the label equals the verdict case-insensitively. Every other non-empty line is skipped. A duplicate id counts once per line (agent's choice).
4. It prints `agree <a>/<b> (<p>%)`, p = a/b rounded half up to a whole number, and `agree 0/0 (-)` when b is 0 (agent's choice); then `differ <id> owner=<label> judge=<verdict>` per differing counted line in the sheet's order; then `skipped <s>`; exit 0. A sheet it cannot read exits 1.
5. Flags: `--audit` takes n ≥ 1; `--seed` and `--out` only with `--audit`; `--audit` and `--audit-read` not together; `--json` (its own or the global) and `--since` not with `--audit-read`, `--json` not with `--audit`; each refusal prints the usage, exit 1 (agent's choice).
6. Nothing else is written and nothing routes on the share (D-001): the sheet is the one file the command writes, outside git's view unless the owner commits it.

**Consequences**: `factory decisions` is no longer write-free with `--audit`; the development view's read-only invariant names the exception. The agreement is a string match: a label the owner misspells is skipped, not counted against the judge.

**Supersedes**: nothing.

## Verification

- Stage 1: `go test -count=1 -run 'TestAsProposed|TestOwnerCalls' ./internal/state`; `go test -count=1 -run 'TestDecisions' ./cmd/factory/statustest` (TestDecisions still passes with the Context lines added); `make test-fast`; `make check` before pushing.
- Stage 2: `go test -count=1 -run 'TestDecisionsAuditRead' ./cmd/factory/statustest`; `make check`.
- Manual, on this repository after `make build`: `bin/factory decisions --audit 5 --out /tmp/a.tsv` prints `seed <k>`, five decisions with Context and Decision and no status, then `sheet /tmp/a.tsv`; rerun with `--seed <k> --out /tmp/b.tsv`, and `diff /tmp/a.tsv /tmp/b.tsv` is empty; rerun with `--out /tmp/a.tsv` is refused; label `/tmp/a.tsv` by hand and `bin/factory decisions --audit-read /tmp/a.tsv` prints the agree, differ and skipped lines. Check a sampled id whose judge edited it (any accepted one) shows its proposed text: compare with `git log --diff-filter=A -p -- docs/decisions/<id>.md`.

## For the build session

- **Resolve `--out`, the default `audit-sheet.tsv` and `--audit-read` with `p.abs`, never `os.Getwd` or a bare relative path**: the command tests run `cli.Run` in-process with their own `dir` (`factorytest/inproc.go:21`), so a bare relative path would write into the package directory and race across parallel tests. Write the gotcha into `gotchas.md` if it bites.
- **Detect a given `--seed` with `df.Visit`**, since 0 is a valid seed; the same for `--audit 0`, which is refused, not read as "not asked".
- **Do not sample from `OwnerCalls`' order or with `math/rand`**: the order is by verdict date and `math/rand/v2`'s generators are not promised stable across Go releases for `Shuffle`; D-A §1's hash key is what AC-2 rests on.
- **The verdict word can appear in a decision's own text** ("accept" is common): AC-1's test checks the verdict file's body lines and the absence of a verdict column, not the bare word.
- **D-059-style `**Accepted by**` lines run on to `Origin:` on one line**: cutting at the next `**Field**:` line keeps them out, since neither Context nor Decision starts there; four decisions have no Context at all, and the command must print their Decision alone, not fail.
- **`judgedRepo` is shared by `TestDecisions`' parallel subtests**: the audit test calls `judgedRepo(t)` for its own clone before committing the edit to D-1, never edits a repository another test reads.
- The development view's invariant "The read-only commands have no side effect on the repository they read" (`development-view.md:253`) becomes stale with `--audit`'s sheet: extend it in stage 1's commit (D-B §6). `CLAUDE.md`'s commands paragraph names `bin/factory decisions [--since YYYY-MM-DD]`: add the audit flags there.

## Read first

- `docs/architecture/scenarios/T-092.md`
- `docs/architecture/development-view.md#commands-and-the-code-behind-them`
- `docs/architecture/development-view.md#for-the-next-milestones`
- `docs/decisions/D-170.md`
- `docs/decisions/D-055.md`
