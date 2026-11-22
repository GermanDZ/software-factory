---
judge: tests
verdict: pass
sha: e278aaaf136c7995803e8940e550f760c474c714
step_hash: 3a0a46bb10a8
release: v0.1.1-0.20261122123413-0d363c3c4c96
model: opus
effort: medium
---

## Criteria

| AC | Test (file:line) | Result line |
|----|------------------|-------------|
| AC-1 | `tools/process/judgeevalincidents_test.go:215` (`TestJudgeEvalIncidents/T-074 AC-1`) | `ok  github.com/GermanDZ/software-factory/tools/process 0.467s`; On base red (fails: `0 new incidents`) |
| AC-2 | `tools/process/judgeevalincidents_test.go:261` (`TestJudgeEvalIncidents/T-074 AC-2`) | `ok  github.com/GermanDZ/software-factory/tools/process 0.467s`; On base the package is red, but this subtest alone passes there (see Findings) |
| AC-3 | `tools/process/judgeevalincidents_test.go:296` (`TestJudgeEvalIncidents/T-074 AC-3`) | `ok  github.com/GermanDZ/software-factory/tools/process 0.467s`; On base red (fails: `holds 4 cases, want more than the 4 seeded`); `make check` exit 0 at e278aaa |
| smoke | `make smoke` | `smoke: pass` |

What I checked beyond the tests:

- AC-1: the six new case commits are ancestors of 867947a and `git ls-tree <sha> evals/judges` is empty for each one. Each commit equals the `sha:` of its item's `judgments/tests.md`, and each of those verdicts reads `pass`.
- AC-1: the defect lines named in the answer keys are present at their commits: `57b7e6f:internal/runner/runner.go:393`, `f1e116d:cmd/factory/main.go:160-162` and `67f9dcd:internal/tools/pr.go:90`.
- AC-1: in a scratch clone at 867947a, `factory --offline log --outcomes` printed the same 72 TESTS `pass` ids, in the same order, as `testsPassedAt867947a`.
- Checks changed: the only changed path the adapter's `checks:` names is `tools/process/judgeevalincidents_test.go`. D-128 names that file as the holder of the rule, and the owner judge accepted D-128.
- Decisions: D-127 and D-128 are new files, not edits to existing ones.
- Docs: `evals/judges/README.md` and `docs/gotchas.md` were updated. `docs/work-items/BUG-014.md` and `docs/work-items/BUG-018.md` gained only an appended Notes line each.
- The item's `status: in-progress` claims no more than the tests show.

## Earlier findings

| Finding (round's sha) | Now |
|-----------------------|-----|
| Nit: `docs/architecture/development-view.md` "Known limits" still lists the BUG-003 run-log gap (ship notes, 677867b) | left |
| Nit: the optional `go test -race` replay at 57b7e6f was not run (ship notes, 677867b) | left |

## Findings

- Nit: tools/process/judgeevalincidents_test.go:261: the AC-2 subtest passes on the base. There, with no new cases and each set at 1 control to 1 incident, the placement rule holds trivially, which is the base behaviour that passes it. The placement is pinned only because AC-1 requires new cases and because the subtest's in-memory fixtures fail on a misplaced case. Smallest fix: also assert in the AC-2 subtest that `newCases` holds at least one incident and one control, so it cannot pass on a tree with none.
