---
judge: tests
verdict: pass
sha: 7e58a19eb40ae38f4d8be772924fab4f0513c4de
---

## Criteria

| AC | Test (file:line) | Result line |
|----|------------------|-------------|
| AC-1 | `cmd/factory/ship_test.go:769`, `cmd/factory/ship_test.go:820` (TestPR "BUG-008 AC-1: …") | `ok  github.com/GermanDZ/software-factory/cmd/factory 13.791s`; On base: red (fails) |
| AC-2 | `cmd/factory/ship_test.go:870` (TestPR "BUG-008 AC-2: …") | `ok  github.com/GermanDZ/software-factory/cmd/factory 13.791s`; On base: red (fails) |
| AC-3 | `steps/steps_test.go:90` (TestTheShipStepSendsAnUnjudgedFixBack), `internal/runner/runner_test.go:397` and `:441` (TestASessionThatSendsTheItemBack) | `ok  github.com/GermanDZ/software-factory/steps 0.386s`; `ok  github.com/GermanDZ/software-factory/internal/runner 3.256s`; On base: red (fails) |

Notes on the review (not findings):

AC-1 runs the real `factory` binary against a git repository and a fake `gh`. It checks that a pass at the head is not a draft, and that after a fix and a fresh gate the PR becomes a draft (`pr ready --undo`). The Not checked line has to name the fix commit's sha and subject, and must not name the ship-notes commit inside items_dir. The table cases cover no verdict, a current fail, a base merge that brings code (named by the base commit's subject), and no tests judge. Each assertion matches output that `testsSection` (`internal/tools/pr.go:533`) produced.
AC-2 reads the sha from the committed verdict, not from a constant. It checks the "covers" wording before a fix and the "does not cover" wording after one. The pushed head is named by its last commit outside items_dir, as D-024 §2 says.
AC-3: `runner_test.go:397` drives `Runner.Run` with a fake claude. The ship goes from verified to built, is logged `sent back`, and the judge then runs on the same item. `runner_test.go:441` (a ship from built that ends at built is retried) guards behaviour the base already had, which is the point of that test. The red On base comes from the package with `:397`. `internal/brief/brief_test.go:571` names "BUG-008 AC-3" only in an error message inside a T-009 subtest, not in a declaration, so it does not count here. The declared tests above cover the criterion without it.
Diff checks: D-024 is new and `proposed`, and it supersedes part of D-017 §6 explicitly. No decision file was edited. The architecture views, design.md, gotchas.md and the regenerated `skills/sf-ship/SKILL.md` are updated. The item reads `status: in-progress`, which the tests do not contradict.

## Findings

- no findings
