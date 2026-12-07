---
judge: tests
verdict: pass
sha: 1c8dadb59d6b11fcab56f2a45c175d5d3590b157
step_hash: 3a0a46bb10a8
release: v0.3.1-0.20261207173428-235417bb72f7
model: opus
effort: medium
---

## Criteria

| AC | Test (file:line) | Result line |
|----|------------------|-------------|
| AC-1 | `cmd/factory/statustest/decisions_none_test.go:68` `TestDecisionsNoneJudged` "BUG-029 AC-1: …" | `--- PASS` (0.34s); `ok github.com/GermanDZ/software-factory/cmd/factory/statustest 0.671s`; On base: red (fails, prints "") |
| AC-2 | `cmd/factory/statustest/decisions_none_test.go:99` "BUG-029 AC-2: …" | `--- PASS` (0.33s); On base: red (fails, prints "") |
| AC-3 | `cmd/factory/statustest/decisions_none_test.go:113` "BUG-029 AC-3: …" | `--- PASS` (0.27s); On base: red (fails, prints "") |
| smoke | `make smoke` | `smoke: pass` |

Each test runs `factory decisions` in-process (`factorytest.ShipRun`) on a real bare origin and clone and compares the whole of stdout with what the code printed. The base prints nothing, so the tests fail there with the assertion itself, not with `does not build`. AC-1 runs with and without the owner judge in the adapter. It checks that accepted D-2 is left out, that D-1 and D-10 come in id order, that `--since` gives the same rows, and that `--json` is still `[]`. AC-2 also checks that a date before the last verdict still lists rows with no no-decision line. AC-3 covers a repository with only decided decisions and one with none. T-092's `TestDecisions` was updated for the new line and passes (`go test -count=1 -run TestDecisions ./cmd/factory/statustest/`: `ok`).

Diff checks: D-175 is a new file and edits no existing decision. The development view and the T-092 scenario describe the new output and name the three tests. The item's `status` is `in-progress`, which claims no more than the tests show.

## Earlier findings

| Finding (round's sha) | Now |
|-----------------------|-----|
| Pre-existing: `OwnerCalls` keeps only `judge: owner` verdicts while `DecisionVerdict` reads any (ship-notes, e577d84) | left |
| Pre-existing: `decisionsIn` sorts ids by number only (ship-notes, e577d84) | left |
| Nit: with no decisions directory, the command prints the no-decision line (ship-notes, e577d84) | left |
| Nit: needs-person and branch-judged decisions are not named under the empty list (ship-notes, e577d84) | left |
| Nit: `ProposedDecisions` runs `decisionOf`'s PR lookup online; a failed lookup's note is not printed (ship-notes, e577d84) | left |

## Review rules

| Rule | Holds |
|------|-------|
| R-3 | partly: the test is in `statustest` and calls `t.Parallel()` in the test and each subtest, but its helpers `unjudgedRepo`, `decisionsRun` and `noneLine` share no prefix from its file (Nit below) |
| R-4 | held: `decisionsCmd` writes only to `p.stdout`, with no `os.Stdout`, `os.Getenv` or bare `exec.Command` |

## Findings

- Nit: cmd/factory/statustest/decisions_none_test.go:16,55,64: the helpers `unjudgedRepo`, `decisionsRun` and `noneLine` carry no prefix of their own file, as R-3 asks, so a parallel branch's `decisionsRun` in `statustest` would collide; rename them with one prefix (`dnRepo`, `dnRun`, `dnNoneLine`).
