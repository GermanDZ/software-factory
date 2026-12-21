---
judge: tests
verdict: fail
sha: 736ed0ca872af63d3a8649f16a36111607a47926
step_hash: 0b668eb10661
release: v0.4.2-0.20261221174808-48e51b118e89
model: opus
effort: medium
---

## Criteria

| AC | Test (file:line) | Result line |
|----|------------------|-------------|
| AC-1 | `tools/churn/acceptance_t144_test.go:99` `TestAcceptanceT144Bound` | `ok github.com/GermanDZ/software-factory/tools/churn 0.160s`; On base red (fails). Mutants 0/10: the test reads `bound` and the decision files, not the changed operators. `make test-churn` was not run again this round: round 2 read 138799 files against the bound of 140000 at the defaults, and the only code changed since is `internal/testgit`'s mutex and its own test. |
| AC-2 | `tools/churn/acceptance_t144_test.go:172` `TestAcceptanceT144ProcessLine`, `tools/process/lint_test.go:125` and `:142` | `ok github.com/GermanDZ/software-factory/tools/churn 0.160s`; the evidence reads pass for all three; On base red (fails); Mutants 7/10. Round 2's `make test-churn` read 2590 files for `tools/process` (bound 5000). |
| AC-3 | `internal/gitfixture/borrow_acceptance_test.go:219` `TestAcceptanceT144Borrow` | `ok github.com/GermanDZ/software-factory/internal/gitfixture 0.998s`; On base red (fails); Mutants 3/10. |
| AC-4 | `tools/process/sharedbin_acceptance_test.go:97` `TestAcceptanceT144SharedBinary` | `ok github.com/GermanDZ/software-factory/tools/process 1.186s`; On base red (does not build); its assertions (recipes without the variable, two builds logged) would fail there too. Mutants 7/10. |
| AC-5 | none, `[tried]` | waiting for a try: a wall-clock comparison on an idle machine after the merge (D-152). The mark stands. |
| smoke | `make smoke` | `smoke: pass`; gate.md's `## Smoke` at ecdc911 also reads pass |
| gate | `make check`, gate.md at ecdc911 | fail, exit 2: `--- FAIL: TestChurn (60.02s)`, the only failing test (finding below) |

## Earlier findings

| Finding (round's sha) | Now |
|-----------------------|-----|
| Important: AC-1 not built after the criteria were revised: `bound` 173000, no decision superseding D-236, `t144Ceiling` 86,500 (132b33c) | fixed in a7b2f4c6: `bound` is 140000, D-247 supersedes D-236, `t144Ceiling` is 150000 |
| Nit: `tools/churn/acceptance_t144_test.go:24` changed after the build with no decision naming it (80e14ef) | fixed in ae5d11c2: the ship notes' `## Acceptance tests changed` names the file, the change and its reason |
| Nit: `acceptance.md`'s AC-1 line describes the old ceilings (80e14ef) | fixed in ae5d11c2 |
| Not checked: AC-5 `[tried]` | left |
| Not checked, Nit: `lintEdited` runs the lint tests' `make lint` one after another under one lock | left: no commit since changed `tools/process/lint_test.go`; the package took 51.9 s in the gate |

## The one commit since round 2

`ecdc9112` changes `TestChurnChild` from a fixed sleep to a poll, and adds a mutex to the counter. The gate it was meant to turn green failed again on the same test. The cause is not load. Go 1.26's `t.TempDir` makes its directory under `GOTMPDIR` when that is set, and the gate sets it (`internal/tools/shell.go:78`, BUG-049). `startChurn` moves only `TMPDIR`, so the child's files are never under the directory the counter walks. Without `GOTMPDIR` the test passes, also under `-race`.

`origin/main`'s own `TestChurn` fails the same way with `GOTMPDIR` set (`churn counted 1 files`), so the gap in `startChurn` was already on the base. It is still a finding here: the branch cannot pass its gate, and the branch adds a fix and a gotcha that name the wrong cause.

## Review rules

| Rule | Result |
|------|--------|
| Decision log appended, not edited | Holds: no decision changed since round 2, which found it so |
| Docs the change affects | The gotcha added at `docs/gotchas.md:130` is wrong (finding below); the rest as round 2 found |
| Checks changed | Unchanged since round 2: `Makefile` and the `tools/process` tests are covered by D-243, D-244 and D-247 |
| Acceptance tests changed | `tools/churn/acceptance_t144_test.go` follows the revised AC-1 (a7bd447a) and is stricter; the ship notes say so |
| Status vs tests | `done`, with every untried criterion's test passing; the gate is red for the finding below |

## Findings

- Important: internal/testgit/testgit.go:143 (startChurn) and internal/testgit/testgit_test.go:233: TestChurn fails whenever GOTMPDIR is set outside the counter's directory, as the gate sets it (internal/tools/shell.go:78), so the gate is red at this head. Go 1.26's t.TempDir creates under GOTMPDIR, startChurn moves only TMPDIR, so the counter never sees a file made under t.TempDir and make test-churn would undercount there too. ecdc9112 took this for load: its poll now waits a full minute and then fails, and docs/gotchas.md:130 and the ship notes' Gate fix record the wrong cause; have startChurn point GOTMPDIR at the counter's directory (or unset it) with TMPDIR and stopChurn put it back, make TestChurn also run its child with GOTMPDIR set to a directory outside its TMPDIR so the case is held in any environment, and correct the gotcha and the ship notes to name GOTMPDIR; ran: GOTMPDIR=$TMPDIR go test -count=1 -run '^TestChurn$' ./internal/testgit printed testgit_test.go:235: the counter saw 0 of the 3 files under /Volumes/FactoryScratch/tmp/factory-session-1163064752/TestChurnChild1996516904/001 in a minute
