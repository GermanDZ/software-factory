---
judge: spec
verdict: pass
sha: 42cc9bd31e05cedd8594ce1d2df30fee6d325ce0
---

| Point | Holds | Where |
|---|---|---|
| 1 testable from outside | yes | AC-1 to AC-4: `factory status` output and notes, `factory step` output and the run log entry |
| 2 one session's worth | yes | one case in `internal/state/state.go`'s done switch (line 423), tests through the runner |
| 3 scope in and out | yes | Scope: changed and not changed, closed-unmerged pull request left out |
| 4 no open call | yes | Notes: three drafted decisions (state before ship, tests verdict coverage, closed pull request) |
| 5 within the vision | yes | derived state reporting what git and the forge hold; no gate (D-001) |

## Notes for the build

AC-1's governing rule is "the state and next step it read before ship"; with an adapter that runs no tests judge that is built with next `sf-ship` (`nextStep`, `state.go:56`), which the rule covers though the parenthetical names only the tests-judge case. AC-2's "not advanced" is met by `retry`, `stuck` or `sent back` (ship's `back: [built]`), and the runner's existing "reads verified, not shipped or done" line is one way to print that the item is not shipped.
