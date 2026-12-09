# BUG-036 ship notes

## Not checked

- Nit: `Engine.Ref` now asks the forge (`gh pr list`) for a claimed item's branch, where it read git alone. The answer is memoised per engine with `Of`'s, so a caller that runs `Of` first pays nothing more; a caller that calls `Ref` alone (the runner's filing-branch loop, `internal/runner/runner.go:1209`) pays one lookup per claimed item. T-122, which batches the lookup for every branch, removes the cost; not measured here.
- Pre-existing: a released item whose base copy says `parked` or `done` while the branch's copy does not is still read past the done and parked checks on the branch's copy, as before BUG-036 (`internal/state/state.go`, `Of`'s status switch). The item's scope does not cover it.
