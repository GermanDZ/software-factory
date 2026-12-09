# BUG-036 ship notes

Summary: BUG-036 releases a branch whose pull request is not open only when its tip is that pull request's head or behind it; `Ref` agrees with `Of`; a released item's brief prints the base's copy. The base merged cleanly (T-132 only); `make check` is green. The tests verdict at 92f5b95 holds and no commit outside `docs/work-items` came after it, so `/code-review` and the acceptance reviewer did not run.

Test plan: `make check` after merging origin/main.

Gotchas: none.

## Not checked

- Nit: cmd/factory/statustest/released_test.go:196: the helper `itemHeading` and the type `released` carry no file prefix (the tests verdict's nit); left, since a fix outside `docs/work-items` would send the branch back to the judge for a rename.

- Nit: `Engine.Ref` now asks the forge (`gh pr list`) for a claimed item's branch, where it read git alone. The answer is memoised per engine with `Of`'s, so a caller that runs `Of` first pays nothing more; a caller that calls `Ref` alone (the runner's filing-branch loop, `internal/runner/runner.go:1209`) pays one lookup per claimed item. T-122, which batches the lookup for every branch, removes the cost; not measured here.
- Pre-existing: a released item whose base copy says `parked` or `done` while the branch's copy does not is still read past the done and parked checks on the branch's copy, as before BUG-036 (`internal/state/state.go`, `Of`'s status switch). The item's scope does not cover it.
