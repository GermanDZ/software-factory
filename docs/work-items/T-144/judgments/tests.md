---
judge: tests
verdict: fail
sha: fc2c5461d65bc8da435c6fe3f69e4eb1bd81c993
step_hash: 0b668eb10661
release: v0.4.2-0.20261221174808-48e51b118e89
model: opus
effort: medium
---

## Criteria

| AC | Test (file:line) | Result line |
|----|------------------|-------------|
| AC-1 | `tools/churn/acceptance_t144_test.go:99` (TestAcceptanceT144Bound) | pass: `ok github.com/GermanDZ/software-factory/tools/churn 0.147s`. On base red (fails), at 173,000. Mutants 0/10: the criterion's subject is a constant and decision files, which the mutants do not touch. `make test-churn` run once at this head, at the defaults: `total 138802 files (bound 140000; ...)`, no package failed. D-247 supersedes D-236, records 140000 and says what stays and why. |
| AC-2 | `tools/churn/acceptance_t144_test.go:172` (TestAcceptanceT144ProcessLine) | pass: same `ok` line. On base red (fails). Mutants 8/10. Measured at this head: `2595 github.com/GermanDZ/software-factory/tools/process (bound 5000)`. |
| AC-3 | `internal/gitfixture/borrow_acceptance_test.go:219` (TestAcceptanceT144Borrow) | pass: `ok github.com/GermanDZ/software-factory/internal/gitfixture 0.798s`. On base red (fails). Mutants 3/10. Real git repositories, two callers writing at once, the shared objects listed before and after. |
| AC-4 | `tools/process/sharedbin_acceptance_test.go:97` (TestAcceptanceT144SharedBinary) | pass: `ok github.com/GermanDZ/software-factory/tools/process 22.068s`, run with the lint and Makefile dry-run tests. On base red (does not build), and the assertion fails there too: 2 builds started, no shared binary. Mutants 8/10. |
| AC-5 [tried] | none | waiting for a try: wall-clock time on an idle machine, rightly marked (D-152). |
| smoke | `make smoke` | `smoke: pass` |
| suite | `make test-churn` | every package's tests pass at this head. `make test-race` was not run here. |

## Earlier findings

| Finding (round's sha) | Now |
|-----------------------|-----|
| AC-1 not built after the revision, `bound` still 173000 (132b33c) | fixed in a7b2f4c: `bound` 140000, D-247, D-236 marked superseded |
| Nit: acceptance test changed with no decision naming it (80e14ef) | answered: the ship notes record it, and the revised item's Notes ask for 86,500 to become 150,000 |
| Nit: acceptance.md's AC-1 line describes the old rule (80e14ef) | fixed in ae5d11c |
| TestChurn fails whenever GOTMPDIR is set outside the counter's directory (736ed0c) | fixed in 4534300 and fc2c546: the counter unsets GOTMPDIR and puts it back, TestChurn has a case with it set, and the gotcha and ship notes name the cause. `go test -run '^TestChurn' ./internal/testgit` with GOTMPDIR set outside passes: `ok github.com/GermanDZ/software-factory/internal/testgit 0.117s` |
| Not checked: AC-5's try | left |
| Not checked: `lintEdited` runs `make lint` one after another | left |
| Not checked: TestChurnChild keeps its files for 100 ms only | left: its file changed since round 3, but only back to the base's sleep, and it passed alone and in the full run |

## Checks changed

| Path | Decision |
|------|----------|
| `Makefile`, `tools/process/testfast_test.go`, `testload_test.go`, `sharedbin_acceptance_test.go` | D-243: the dry-run tests keep their claims with the wrapping taken off, and the new test holds the wrapping |
| `tools/process/lint_test.go`, `deadcode_test.go`, `bugbunny_test.go`, `testmain_test.go` | D-244 and D-247 §3: one copy of the lint inputs per process, shared clones; `testmain_test.go` is not named but only removes that copy |

No review rule of `docs/review.md` is listed in the brief for this diff.

## Findings

- Important: tools/process/testmain_test.go:12 and tools/mutants/main_test.go:16: with FACTORY_TEST_BIN_DIR unset (a lone go test, as the adapter's test command runs it), testbin.Factory builds into a factory-testbin directory of the process's own and neither TestMain calls testbin.Cleanup, so each run leaves a 15.8 MB binary in TMPDIR; on the base both built under t.TempDir, which was removed, and D-243 §1 says Cleanup removes it; call testbin.Cleanup() after testgit.Main in both TestMains, as internal/dashboard and factorytest.Main do; ran: d=$(mktemp -d); env -u FACTORY_TEST_BIN_DIR -u GOTMPDIR TMPDIR=$d go test -count=1 -run TestBugbunnySim ./tools/process; find $d -type f printed $d/factory-testbin4142431931/bin/factory (15780002 bytes; tools/mutants with -run TestRepositoryMutants left the same)
- Nit: Makefile:34 (BINRUN): macOS's mktemp -d with no template ignores TMPDIR, so the run's binary directory is made under /var/folders even when TMPDIR names the scratch volume or the gate's own directory; pass a template under ${TMPDIR:-/tmp}. test-churn's older mktemp -d has the same fault, so the files D-247 counts with TMPDIR on the scratch volume were in fact made under /var/folders; the counts do not depend on it.
- Nit: docs/architecture/development-view.md, Test layers, the row for the real binary against real git: it still says plugBuild's callers build their own binary, and the package map's factorytest row says Main builds cmd/factory into a temp directory; both now take internal/testbin's shared one.
- Nit: tools/process/lint_test.go:125 and :142: these name T-144 AC-2 only in comments, and no test asserts that a second asker of the shared lint copy creates no file, as the plan's stage 2 asked; the churn bound catches it only when a person runs make test-churn.
