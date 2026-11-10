---
judge: tests
verdict: pass
sha: c410490a6e555e00153f9b72d52264d7b54b5200
---

## Criteria

| AC | Test (file:line) | Result line |
|----|------------------|-------------|
| AC-1 | `cmd/factory/outcomes_test.go:183` (forge rows; the filing pull request is no row), `cmd/factory/outcomes_test.go:205` (offline, forge none, gh fails: dashes, exit 0, no gh call) | `ok github.com/GermanDZ/software-factory/cmd/factory 8.012s` (`--- PASS: TestOutcomes`); On base: red (fails: `flag provided but not defined: -outcomes`) |
| AC-2 | `internal/outcome/outcome_test.go:8` (whole-segment matcher), `cmd/factory/outcomes_test.go:246` (real binary: T-15 reworked by the base's fix, named by sha and subject; T-1 not reworked by T-15's fix, ST-1's, a feat or its own pre-merge fix) | `ok github.com/GermanDZ/software-factory/internal/outcome 0.131s` (`--- PASS: TestReworks`), `--- PASS: TestOutcomes`; On base: red (outcome: does not build, since `Reworks` is undefined and the assertion cannot run without the package; cmd/factory: fails) |
| AC-3 | `internal/outcome/outcome_test.go:34` (`Sum` split), `cmd/factory/outcomes_test.go:262` (totals lines asserted exactly; offline merged as opened is a dash) | `--- PASS: TestSum`, `--- PASS: TestOutcomes`; On base: red (fails) |
| AC-4 | `cmd/factory/outcomes_test.go:286` (JSON decoded and compared with the table's numbers; the global `--json` gives the same bytes; `"rows": []` with no done item) | `--- PASS: TestOutcomes`; On base: red (fails) |

The verdict at 374623f went stale only because of the base merge `fdac007` (BUG-008, PR #28). The branch's own diff against its merge base, outside `docs/work-items`, is the same at 374623f and at the head except for hunk offsets in `cmd/factory/main.go` and the views. The merge's change to `main.go` (`report`'s `sent back` case) does not touch `log --outcomes`. Every test runs the real binary over a clone of a bare origin. The fake `gh` answers only `api graphql --paginate` and fails on anything else. The test asserts hours (3.5, 12.0), commits after opening, rework shas and the split. The code computes each of them from the fixture's commits and timestamps; none is echoed back. The gate record at fdac007 is a pass, and the head adds only that record.

The diff adds D-025 (proposed), which takes the next id after main's D-024, and it edits no accepted decision. The development, process, physical and logical views, the scenarios (the planned row is gone) and gotchas.md all describe `log --outcomes`. Main's BUG-008 edits to the same files merged in without contradicting them. The item's `status: in-progress` claims no more than the tests show.

## Findings

- no findings
