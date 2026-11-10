---
judge: tests
verdict: pass
sha: f86aab40dfc0f937d811d7d8f0ee4a8aadbae703
---

## Criteria

| AC | Test (file:line) | Result line |
|----|------------------|-------------|
| AC-1 | internal/state/state_test.go:255 `TestBranchChoice` "BUG-006 AC-1: a merged filing branch does not hide the unmerged branch building the item" | `--- PASS: TestBranchChoice/BUG-006_AC-1:_a_merged_filing_branch_does_not_hide_the_unmerged_branch_building_the_item (1.34s)` |
| AC-2 | internal/state/state_test.go:272 `TestBranchChoice` "BUG-006 AC-2: with only a merged branch named after it, the item is read from the base" | `--- PASS: TestBranchChoice/BUG-006_AC-2:_with_only_a_merged_branch_named_after_it,_the_item_is_read_from_the_base (1.37s)` |

Both run `Engine.Of` (what `factory state` calls) on a real clone with a bare origin, a branch merged with `--no-ff` and a pushed build branch; their assertions read the state, branch and ref the engine derives from git, not a fixture value.

Mutations, run on a copy of HEAD outside the worktree: with the code reverted to origin/main's rule (no `e.merged` skip and no `preferWork`), AC-1 fails offline (`claimed` on `docs/BUG-1-file`) and online (`ready`), and AC-2 fails (`claimed`). With only `e.merged` removed, AC-1 still passes, because `preferWork` also picks the branch with work (a merged branch has no commits beyond the base), while AC-2 and the D-020 tip test fail. With only `preferWork` disabled, both pass through `e.merged`. So AC-1 is held by either mechanism and AC-2 holds the merged rule; the earlier verdict's claim that removing `e.merged` alone fails AC-1 was wrong, but no criterion goes untested.

f86aab4 adds the item-file pathspec to the `--allow-empty` claim commit; `cmd/factory/claim_test.go` `TestClaim` "an item the base already says is in-progress is claimed with a commit of its own…" checks on the real binary that the empty commit takes no staged file and that the claim survives the base moving on: `--- PASS`. `go test -count=1 ./...`: every package `ok`; `make lint` clean.

The diff appends D-020 as `proposed` and edits no decision. The logical view, the development view (claim row, updated for the pathspec) and scenario 5 describe the new rule and the always-commit claim, and the scenario's test names match the declarations. The item's `status: done` claims no more than the passing tests show.

## Findings

- no findings
