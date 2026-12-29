---
judge: tests
verdict: fail
sha: f0b90f5b5f11452e9167a9f5392790f9155e3e07
step_hash: 5def8a236b95
release: v0.4.2-0.20261229162748-fe7f2a0470ed
model: opus
effort: medium
---

## Criteria

| AC | Test (file:line) | Result |
|----|------------------|--------|
| AC-1 | `tools/process/benchreport_test.go:51` | pass at the head, red on the base by its assertion (`the report is missing`). It reads the committed file: `shareshed`, `v0.3.0`, holdout 10 of 10. |
| AC-2 | `tools/process/judgeevalreport_test.go:268` | pass at the head, red on the base by its assertion (`missing`). The expected cases come from git at the tag `v0.3.0`; the report's six names equal `git ls-tree v0.3.0 evals/judges/tests/test/`. |
| AC-3 | `tools/process/retros_test.go:41` | pass at the head, red on the base by its assertion (no retrospective on or after 2026-12-06). It finds `docs/retros/2026-12-17.md`; the tag's commit is dated 2026-12-06. |
| smoke | `make smoke` | `smoke: pass` |

The tests cannot show where a report came from, so that was checked by hand: both committed files have the same `shasum` as `report.json` in `../software-factory-bench/shareshed-v0.3.0-20261229` and `judge-eval-v0.3.0-20261229`, and `v0.3.0-src` is clean at 171d4fa6, the tag's commit. The evidence printed no Mutants column.

## Checks changed

| Path | Named by a decision on the branch |
|------|-----------------------------------|
| `tools/process/benchreport_test.go` | no: D-211 §3 speaks of the tests that read the reports, and names no path |
| `tools/process/judgeevalreport_test.go` | no, as above; the change itself weakens nothing: T-051's assertions are kept, and the landscape check now reads one release's sentence instead of the whole row |
| `tools/process/retros_test.go` | no, and D-211 does not mention a test of the retrospective |

## Other checks

| Check | Result |
|-------|--------|
| Decision log | D-211 and its verdict are new files; no decision on the base is edited |
| Retrospective | its totals were counted again from `factory log --raw` over its span: 162 items, 22 retries, 5 stuck and the cost of every step but build agree; build ($444.13 against $442.06) and the outcome split differ slightly, which the approximate end of the span used here may explain |
| `benchmarks/README.md`, `docs/landscape.md` | the costs, times and counts for `v0.3.0` match the two reports |
| Item status | `in-progress`, no more than the tests show |
| Review rules | none of R-1 to R-7 has a glob that matches this diff |

## Earlier findings

| Finding (round's sha) | Now |
|-----------------------|-----|
| Not checked, Nit: who started the two paid runs (ship notes) | left: the reason is recorded, and D-211 is unchanged since |

## Findings

- Important: tools/process/benchreport_test.go:1, tools/process/judgeevalreport_test.go:14, tools/process/retros_test.go:1: the branch changes three paths under the adapter's `checks:` entry `tools/process/` and no decision on the branch names them or that entry, which D-117 §4 and §6 ask for, so the pull request would read `no decision` for each; add a short new decision (D-211 is accepted, so append rather than edit) that names `tools/process/` or the three files and says why: two new checks, and the landscape check read per release's sentence; ran: git grep -c tools/process HEAD -- docs/decisions/D-211.md docs/decisions/judgments/D-211.md || echo no-match printed no-match
- Nit: docs/architecture/development-view.md:207: the `tools/process` row still describes only the `v0.2.0` judge evaluation report and `TestJudgeEvalReport`; add `TestJudgeEvalReportV030`, `TestShareShedReportV030` and `TestRetroAfterV030`. In the same way docs/architecture/physical-view.md has a row for a release's judge eval report and none for its ShareShed report.
