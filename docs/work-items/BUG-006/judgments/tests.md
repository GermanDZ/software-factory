---
judge: tests
verdict: pass
sha: 5efb23969f5f7a74609488cc72a767be4cb267f7
---

## Criteria

| AC | Test (file:line) | Result line |
|----|------------------|-------------|
| AC-1 | internal/state/state_test.go:255 `TestBranchChoice` "BUG-006 AC-1: a merged filing branch does not hide the unmerged branch building the item" | `--- PASS: TestBranchChoice/BUG-006_AC-1:_a_merged_filing_branch_does_not_hide_the_unmerged_branch_building_the_item (0.78s)` |
| AC-2 | internal/state/state_test.go:272 `TestBranchChoice` "BUG-006 AC-2: with only a merged branch named after it, the item is read from the base" | `--- PASS: TestBranchChoice/BUG-006_AC-2:_with_only_a_merged_branch_named_after_it,_the_item_is_read_from_the_base (0.74s)` |

Both run `Engine.Of` (what `factory state` calls) on a real clone with a bare origin, a branch merged with `--no-ff` and a pushed build branch. Their assertions read the state and branch the engine derives from git, not from a fixture. With `e.merged` removed from `claim`, AC-1 would read `docs/BUG-1-file`, which sorts first (offline it claims; online its merged PR releases it and the item reads `ready`), and AC-2 would read `claimed` offline, so both would fail. `go test -count=1 ./internal/state ./cmd/factory ./internal/tools`: all `ok`.

The diff appends D-020 as `proposed` and edits no decision. The logical view, the development view and scenario 5 describe the new rule and the always-commit claim. The item's `status: in-progress` claims no more than the tests show.

## Findings

- no findings
