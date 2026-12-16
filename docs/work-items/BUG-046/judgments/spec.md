---
judge: spec
verdict: pass
sha: 3282c18c2d11206e5af6584aa4daacbeed44d56c
step_hash: 39a04210de02
release: v0.3.1-0.20261210132326-9a7f6c39a725
model: opus
effort: medium
---

| Point | Holds | Where |
|---|---|---|
| 1 testable from outside | yes | AC-1..AC-4 each read from `factory state B` or `factory next` on a fixture repository with a pushed branch |
| 2 one session's worth | yes | one switch in `state.Of` (`internal/state/state.go:1286-1320`), its tests and the logical view's `blocked` row |
| 3 scope in and out | yes | Scope names the change and leaves out work-holding branches, `filing`, the unclaimed path and BUG-032's rule |
| 4 no open call | yes | Notes draft the three calls (fix in the state, `!work` only, a stop with open dependencies reads blocked) for the build to write |
| 5 within the vision | yes | the engine's state graph is in scope; no check, gate or grade is added |

## Notes

The code matches the item's reading: `s.Waiting` is collected for every item but decides `Blocked` only when `ref == ""`. `docs/architecture/logical-view.md:115` says `blocked` is "no branch, and a dependency is not done on the base"; the build updates that row, as Scope says.
