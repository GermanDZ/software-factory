---
judge: tests
verdict: pass
sha: 374623f65ccea62871a44d924034c796947ea2b0
---

## Criteria

| AC | Test (file:line) | Result line |
|----|------------------|-------------|
| AC-1 | `cmd/factory/outcomes_test.go:183` (forge rows, filing PR no row), `cmd/factory/outcomes_test.go:205` (offline, forge none, gh fails) | `ok github.com/GermanDZ/software-factory/cmd/factory 8.169s` (`--- PASS: TestOutcomes`); On base: red (fails: `flag provided but not defined: -outcomes`) |
| AC-2 | `internal/outcome/outcome_test.go:8` (whole-segment matcher), `cmd/factory/outcomes_test.go:246` (real binary: T-15 reworked by the base fix, T-1 not by T-15's, ST-1's, a feat or its own pre-merge fix) | `ok github.com/GermanDZ/software-factory/internal/outcome 0.284s` (`--- PASS: TestReworks`), `--- PASS: TestOutcomes`; On base: red (outcome: does not build; cmd/factory: fails on the assertion) |
| AC-3 | `internal/outcome/outcome_test.go:34` (`Sum` split), `cmd/factory/outcomes_test.go:262` (totals lines asserted exactly, offline dash) | `--- PASS: TestSum`, `--- PASS: TestOutcomes`; On base: red (fails) |
| AC-4 | `cmd/factory/outcomes_test.go:286` (JSON decoded, compared with the table's numbers, global `--json` identical, `"rows": []`) | `--- PASS: TestOutcomes`; On base: red (fails) |

Every test runs the real binary `TestMain` built over a temp clone of a bare origin, with a fake `gh` that answers only `api graphql --paginate` and fails on anything else, so dashes cannot pass for forge data; hours, after-opening counts, rework shas and the split are computed by the code from the fixture's git history and timestamps, not echoed. `make check` is green at the head. By hand on this repository, `bin/factory log --outcomes` exits 0 with 18 done items, T-001 reworked by `4713978` and T-015 by `a72f944` and no other row reworked, BUG-006, T-013, T-017 and T-022 reading `pass`; `--offline` prints dashes and `merged as opened  -`, exit 0.

The diff appends D-025 (proposed) and edits no other decision; its §3 records the move from the plan's `gh pr list` to `gh api graphql`, with the reason in gotchas.md. The architecture views, scenarios (scenario 18, the planned row removed) and gotchas are updated; process-view.md:13's "no adapter, no engine" stays true of plain `log`. The item's `status: in-progress` claims no more than the tests show.

## Findings

- no findings
