---
judge: tests
verdict: pass
sha: 64276da0aaea561e9bb363414c1681e53ff38879
step_hash: 0b668eb10661
release: v0.4.2-0.20261221174808-48e51b118e89
model: opus
effort: medium
---

## Criteria

| AC | Test (file:line) | Result line |
|----|------------------|-------------|
| AC-1 | `tools/churn/acceptance_t144_test.go:99` (TestAcceptanceT144Bound) | pass: `ok github.com/GermanDZ/software-factory/tools/churn 0.243s`. On base red (fails). Mutants 0/10: the test reads a constant and the decision files, which no mutant touches. `make test-churn` run once at this head, at the defaults, `TMPDIR` on the scratch volume: exit 0, `total 138974 files (bound 140000; ...)`. D-247 supersedes D-236, records 140000 and says what stays and why. |
| AC-2 | `tools/churn/acceptance_t144_test.go:172` (TestAcceptanceT144ProcessLine); `tools/process/linttree_test.go:34` (TestLintTreeShared) | pass: `ok github.com/GermanDZ/software-factory/tools/churn 0.243s`, `ok github.com/GermanDZ/software-factory/tools/process 22.187s`. On base red (fails). Mutants 6/8. The full run's line reads `2595 github.com/GermanDZ/software-factory/tools/process (bound 5000)`. |
| AC-3 | `internal/gitfixture/borrow_acceptance_test.go:219` (TestAcceptanceT144Borrow) | pass: `ok github.com/GermanDZ/software-factory/internal/gitfixture 1.036s`. On base red (fails). Mutants 3/10; the assertions read real git repositories written by two callers at once, and list the shared objects before and after. |
| AC-4 | `tools/process/sharedbin_acceptance_test.go:97` (TestAcceptanceT144SharedBinary); `tools/process/runtmp_test.go:18`; `testbin_test.go:10` in `tools/process`, `tools/mutants` and `internal/dashboard` | pass: `ok github.com/GermanDZ/software-factory/tools/process 22.187s`, `ok github.com/GermanDZ/software-factory/tools/mutants 0.031s`, `ok github.com/GermanDZ/software-factory/internal/dashboard 0.037s`. On base red (does not build), since `internal/testbin` is new; read against the base, the assertions fail there too: its Makefile sets no FACTORY_TEST_BIN_DIR and each package builds its own binary. Mutants 6/8. |
| AC-5 [tried] | none | waiting for a try: wall-clock time on an idle machine, rightly marked (D-152). |
| smoke | `make smoke` | `smoke: pass` |
| suite | `make test-churn` | every package's tests pass at this head (exit 0). `make test-race` was not run here, and gate.md is from an earlier head (ecdc911): the ship's gate runs again. |

## Earlier findings

| Finding (round's sha) | Now |
|-----------------------|-----|
| AC-1 not built after the revision (132b33c) | fixed in a7b2f4c |
| Nit: acceptance test changed with no decision naming it (80e14ef) | answered: the ship notes record it, and the revised item's Notes ask for 86,500 to become 150,000; unchanged since |
| Nit: acceptance.md's AC-1 line describes the old rule (80e14ef) | fixed in ae5d11c |
| TestChurn fails with GOTMPDIR set outside the counter's directory (736ed0c) | fixed in 4534300 and fc2c546; run again with GOTMPDIR set: `ok github.com/GermanDZ/software-factory/internal/testgit 0.127s` |
| A lone go test of tools/process or tools/mutants leaves the factory binary in TMPDIR (fc2c546) | fixed in cd64b25: both TestMains call `testbin.Cleanup`; the round's command run again for both packages leaves no file, and `testbin.CheckRemoved` holds it |
| Nit: BINRUN's mktemp ignores TMPDIR on macOS (fc2c546) | fixed in cd64b25: a template under TMPDIR, held by TestRunDirsUnderTMPDIR for the four targets |
| Nit: the development view says the packages build their own binary (fc2c546) | fixed in cd64b25: both rows name `internal/testbin` |
| Nit: no test holds that a second asker of the lint copy creates no file (fc2c546) | fixed in cd64b25: TestLintTreeShared |
| Not checked: AC-5's try | left |
| Not checked: `lintEdited` runs `make lint` one after another | left: 64276da changed the file, but only moved the module download into the shared copy's first ask; the package's lint and T-144 tests took 22 s together |
| Not checked: TestChurnChild keeps its files for 100 ms only | left |

## Checks changed

| Path | Decision |
|------|----------|
| `Makefile`, `tools/process/testfast_test.go`, `testload_test.go`, `sharedbin_acceptance_test.go`, `runtmp_test.go`, `testbin_test.go`, `testmain_test.go` | D-243: the run's directory, the dry-run tests' unwrapping, and the cleanup; the last four files are covered by its subject, not by their names |
| `tools/process/lint_test.go`, `deadcode_test.go`, `linttree_test.go`, `bugbunny_test.go` | D-244 and D-247 §3: one copy of the lint inputs per process, shared clones; the assertions of T-113, T-135, T-038 and BUG-016 are kept |

No review rule of `docs/review.md` is listed in the brief for this diff.

## Findings

- no findings
