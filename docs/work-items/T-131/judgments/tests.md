---
judge: tests
verdict: pass
sha: 1c13c31f19d9d8c7b3d5b86405dcf581220c9cc6
step_hash: 444dd2d30724
release: v0.3.1-0.20261218025413-5c8e2477e096
model: opus
effort: medium
---

## Criteria

| AC | Test (file:line) | Result line |
|----|------------------|-------------|
| AC-1 | `cmd/factory/mergetest/origins_acceptance_test.go:136` `TestOutcomesOriginsAcceptance/T-131 AC-1 …` (real binary through `shipRun`, `--offline log --outcomes` on temp clones: six done items 3/2/1 with one naming both and T-1's issue added after its merge, three not-done items naming origins left out; the study fixture with the line after STUDY, 0/1/1; an empty base, 0/0/0; sums checked against `--json` rows) | `ok github.com/GermanDZ/software-factory/cmd/factory/mergetest 8.170s`; On base red (fails); mutants 7/7 |
| AC-2 | `cmd/factory/mergetest/origins_acceptance_test.go:178` `TestOutcomesOriginsAcceptance/T-131 AC-2 …` (decodes both `log --outcomes --json` and the global `--json`; `origins` an object of exactly `issue`, `finding`, `neither`, integers, 3/2/1, 0/1/1, and 0/0/0 present when no item is done) | `ok github.com/GermanDZ/software-factory/cmd/factory/mergetest 8.170s`; On base red (fails); mutants 7/7 |
| unit | `internal/outcome/origins_test.go` `TestCountOrigins` | `ok github.com/GermanDZ/software-factory/internal/outcome 0.007s` |
| neighbours | `TestOutcomesStudies` (T-081 AC-5 adjusted to cut the origins line off before its check), `TestOutcomes`, the retro tests in `cmd/factory/mergetest` | `ok` (8.170s, 3.360s) |
| smoke | `make smoke` | `smoke: pass`; no `gate.md` at the head yet |
| by hand | `bin/factory --offline log --outcomes \| tail -1` on this repository | `origins: 2 issue, 14 finding, 158 neither` |

Both tests are written before the build (acceptance.md), reach the built binary over temp git repositories, assert counts derived from fixture items rather than echoed values, and fail on the base. The AC-1 and AC-2 tests assert the same constants per fixture, so the line and the JSON agree.

## Review rules

| Rule | Holds |
|------|-------|
| R-3 | held: the new file is in `mergetest` beside `outcomes_test.go` and `studies_test.go`, helpers prefixed `orig*`, `t.Parallel()` first in the test and each subtest, no process state changed |
| R-4 | held: `outcomesReport` prints on the `out` writer it is given; no `os.Stdout`, `os.Getenv` or `exec.Command` added |

## Diff

| Check | Result |
|-------|--------|
| Decision log | D-233 added and judged by the owner judge; no accepted decision edited |
| Docs | development-view.md (package row, command flow, tests row), scenario 18 step 13 and its test list, landscape.md:250 updated in the same commit |
| Item status | `in-progress`, claiming nothing the tests do not show |
| Plan | every AC-n in a stage, facts with file:line, no owner questions |

## Findings

- no findings
