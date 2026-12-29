---
judge: tests
verdict: pass
sha: c37bd8e83fe62b717de661e3c83cfd71c5a08bd8
step_hash: 5def8a236b95
release: v0.4.2-0.20261229162748-fe7f2a0470ed
model: opus
effort: medium
---

## Criteria

| AC | Test (file:line) | Result |
|----|------------------|--------|
| AC-1 | `tools/process/benchreport_test.go:51` | pass at the head, red on the base by its assertion (`the report is missing`). It reads the committed file: `shareshed`, `v0.3.0`, holdout 10 of 10. |
| AC-2 | `tools/process/judgeevalreport_test.go:268` | pass at the head, red on the base by its assertion (`missing`). The expected cases come from git at the tag, and the report's six names equal `git ls-tree v0.3.0:evals/judges/tests/test`. |
| AC-3 | `tools/process/retros_test.go:41` | pass at the head, red on the base by its assertion (only `2026-11-13.md` there). It finds `docs/retros/2026-12-17.md`, a full retrospective. |
| smoke | `make smoke` | `smoke: pass` |

The tests cannot show where a report came from, so that was checked by hand: each committed file has the same `shasum` as `report.json` in its run directory (`shareshed-v0.3.0-20261229`, `judge-eval-v0.3.0-20261229`), and `v0.3.0-src` is clean at 171d4fa6, the tag's commit. The evidence's Mutants column reads 0/0 for each criterion: the tool made no mutants, since the branch changes no Go code outside tests, so it says nothing either way.

## Checks changed

| Path | Named by a decision on the branch |
|------|-----------------------------------|
| `tools/process/benchreport_test.go` | D-269 §1, and the test does what it says, a low score accepted included |
| `tools/process/retros_test.go` | D-269 §2, and the test does what it says |
| `tools/process/judgeevalreport_test.go` | D-269 §3: T-051's assertions are kept, and the landscape check reads one release's sentence, so it is stricter |

## Other checks

| Check | Result |
|-------|--------|
| Changes since the last round | the merge of `origin/main` (8c843ff), whose one hand resolution is the `tools/process/` row of the development view, and the gate record; the row names the three new tests |
| Gate | `gate.md` reads fail, exit 3, at 8c843ff, but its log says `make check passed`: exit 3 leaves the merge to the owner, since paths under `checks:` change (D-254) |
| Decision log | D-211, D-269 and their verdicts are new files; no decision on the base is edited |
| Docs | the README's costs, the landscape's counts and both views match the reports and the tests |
| Item status | `in-progress`, no more than the tests show |
| Review rules | none of R-1 to R-7 has a glob that matches this diff |

## Earlier findings

| Finding (round's sha) | Now |
|-----------------------|-----|
| Important: no decision names the three changed paths under `tools/process/` (f0b90f5) | fixed in 1a92662: D-269 names all three with reasons, accepted in 2854170 |
| Nit: the development view's `tools/process` row and the physical view's missing ShareShed report row (f0b90f5) | fixed in 1a92662, and kept through the merge in 8c843ff |
| Not checked, Nit: who started the two paid runs (ship notes) | left: the reason is recorded, and D-211 is unchanged since |

## Findings

- no findings
