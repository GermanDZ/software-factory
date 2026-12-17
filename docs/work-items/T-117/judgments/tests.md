---
judge: tests
verdict: pass
sha: 868c0032770764d1d2f92747eb5c910e80d6f968
step_hash: 3a0a46bb10a8
release: v0.3.1-0.20261210132326-9a7f6c39a725
model: opus
effort: medium
---

## Criteria

| AC | Test (file:line) | Result line |
|----|------------------|-------------|
| AC-1 | `tools/process/judgeevalincidents_test.go:486` (`T-117 AC-1: every BUG item from BUG-020 to BUG-046 …`), over the real `evals/judges/tests/` tree, each case's `case.md` body, T-117's Notes and `git log`/`git rev-list` for each added case's merge | `--- PASS` (0.21s); `ok github.com/GermanDZ/software-factory/tools/process 0.228s` with `-run 'TestJudgeEvalIncidents\|TestJudgeEvals'`. On base: red (fails): BUG-020..BUG-046 each unlisted, "0 added incidents and 0 added controls" |
| AC-2 | `tools/process/judgeevalincidents_test.go:562` (`T-117 AC-2: an added incident without a line BUG item …`) | `--- PASS` (0.00s). On base the package is red through AC-1/AC-3; this subtest drives the checker functions the branch adds to the test file itself (`addedProblems`, `pinFor`, the continued `placementProblems`), which is the criterion's subject, so there is no base behaviour to show. Each bad body, a foreign verdict sha, an item outside `testsPassedAt4e0b30f8` and each of the four added cases moved (plus a placed T-074 case moved) is asserted to be a problem naming the case |
| AC-3 | `tools/process/judgeevalincidents_test.go:631` (`T-117 AC-3: evals/judges/README.md states …`), reading the real README | `--- PASS` (0.00s). On base: red (fails): README lacks "D-212", "continue", both body lines, "4e0b30f8" and "30 cases" |
| smoke | `make smoke` | `smoke: pass` |

Checked by hand beyond the tests: BUG-029's fix 4b445bde, blamed at its parent over non-test code lines, gives 3 lines to T-092's 1fc97a1e and 1 to T-031, as the case says; BUG-027's fix (847cf9df) gives 3 to T-061 and 3 to 56b4c3d3 (T-068's testgit), the tie the Notes record. D-128 is not edited; D-212 is a new file that supersedes it for later cases and is accepted by the owner judge. `docs/gotchas.md` and `evals/judges/README.md` are updated with the continued rule.

## Earlier findings

| Finding (round's sha) | Now |
|-----------------------|-----|
| Not checked, Important: 15 of the 20 added cases are skipped by `make judge-eval` (their trees hold `evals/judges/`, D-114 §3); README and D-212 state the runnable counts (323e7e1) | left: no commit since changes `tools/judgeeval/main.go`; the item scopes out running the report and D-114 §3 leaves the clone fix to a later item |
| Not checked, Nit: no incident's `BUG item:` line is checked against D-127's blame on every `make check` (323e7e1) | left: no commit since changes the test; spot-checked by hand above (BUG-029, BUG-027) and the trace matches |

## Findings

- no findings

The one checks path the branch changes, `tools/process/judgeevalincidents_test.go`, is named by D-212 (§1, §3, Consequences) on the branch, and its change extends the check to the new pin and body lines as the decision says.
