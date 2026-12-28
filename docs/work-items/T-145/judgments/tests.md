---
judge: tests
verdict: pass
sha: 771ee0e120590461779342caa1bef99202ee9c79
step_hash: 5def8a236b95
release: v0.4.2-0.20261228125553-74026a66532a
model: opus
effort: medium
---

## Criteria

| AC | Test (file:line) | Result |
|----|------------------|--------|
| AC-1 | `tools/replay/joined_acceptance_test.go:47` | pass; on base red by assertion; mutants 6/7. Reads arm files on disk through `evalcase.LoadArmsFor`, the call `make check` makes, the repository's own `joined.md` included; 13 malformed arms are each one problem naming the file and the joining; the built tool exits 2 before any session. |
| AC-2 | `tools/replay/joined_acceptance_test.go:139` | pass; on base red by assertion; mutants 6/7. Runs the Makefile's bench line with a fake `claude`; sessions, briefs, states, models and caps are read from the fake's log, `plan.md` from each case's `origin.git`, the held-out counts from `report.json`. The feature runs one build session where the baseline runs plan then build; the bug case matches the baseline. |
| AC-3 | `tools/replay/joined_acceptance_test.go:287` | pass; on base red by assertion; mutants 6/7. Per case and in total, held-out counts, sessions, cost and seconds are checked in `report.json` and in the printed table; a resumed session counts once; a run cut short by the budget shows in `cases` and in a `note:` line. |
| AC-4 | none: `[tried]` | waiting for a try. The mark is right: it needs a real paid run after the merge and the owner's decision on its result. |
| smoke | `make smoke` | `smoke: pass` |
| unit and conformance tests | `go test -count=1` on `./tools/judgeeval/evalcase`, `./steps`, `./tools/process` (`TestReplayCasesPinned`, `TestJudgeEvalArms`, `TestPackageDependencies`, `TestScenarios`) and `./tools/replay` (`TestJoinedSessionSplits`, `TestAcceptanceT145*`) | ok, all four packages |
| decisions and docs | D-258 is new and no earlier decision is edited; `benchmarks/README.md`, the development and physical views, scenarios T-128 and T-145 and `docs/gotchas.md` follow the change; the item's status is `in-progress` | nothing stale found |

## Findings

- no findings
