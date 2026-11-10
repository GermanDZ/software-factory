---
judge: tests
verdict: pass
sha: 67f9dcd67a860c24bd5820abfc9ffef4d5d7f895
---

## Criteria

| AC | Test (file:line) | Result line |
|----|------------------|-------------|
| AC-1 | `cmd/factory/ship_test.go:82` (TestGate) | `--- PASS: TestGate (12.06s)`; `ok github.com/GermanDZ/software-factory/cmd/factory 24.783s` |
| AC-2 | `cmd/factory/ship_test.go:259` (TestEvidence) | `--- PASS: TestEvidence (4.77s)`; `ok github.com/GermanDZ/software-factory/cmd/factory 24.783s` |
| AC-3 | `cmd/factory/ship_test.go:397`, `cmd/factory/ship_test.go:441` (TestPR) | `--- PASS: TestPR (7.11s)`; `ok github.com/GermanDZ/software-factory/cmd/factory 24.783s` |
| AC-4 | `internal/brief/brief_test.go:116` (TestBrief) | `--- PASS: TestBrief/T-013_AC-4:_… (0.23s)`; `ok github.com/GermanDZ/software-factory/internal/brief 4.879s` |

Run with `go test -count=1 -v ./cmd/factory -run 'TestGate|TestEvidence|TestPR'` and `go test -count=1 -v ./internal/brief ./steps`, at the sha above; `go test -count=1 ./tools/... ./internal/...` is green too.

The previous verdict's finding (AC-1's fetch not proved) is answered by 67f9dcd: `shipRepo` resets the clone's `refs/remotes/origin/main` after pushing the later commit (`cmd/factory/ship_test.go:42-45`), AC-1 asserts the clone lacks it before the gate (`:84-87`) and the branch holds it after (`:92-94`), so deleting the fetch at `internal/tools/gate.go:57` now fails the test. Each test runs the real binary (or `brief.Build` on the real-git fixture) and asserts on what the code produced: the merge commit and `gate.md` on the branch, rows found by git grep with the command's exit, a fake `gh`'s logged create then edit, `ls-remote` on the bare origin, `shipped.md` with no second commit, the rendered brief. D-021 is a new `proposed` decision and no accepted decision is edited; process.md §5, gotchas and the views are updated; the item's `status: in-progress` claims nothing beyond the tests; the plan puts every AC-n in a stage with file:line facts and no owner questions.

## Findings

- no findings
