---
judge: spec
verdict: fail
sha: 0f549693a1ef765de717744dedeb8dfa1b0bcfaa
step_hash: 39a04210de02
release: v0.3.1-0.20261210132326-9a7f6c39a725
model: opus
effort: medium
---

| Point | Holds | Where |
|---|---|---|
| 1 testable from outside | yes | AC-1 is `make lint`'s exit on a tree with an unused function and on this tree; AC-2 is what `make check` runs (`make -n check`) and its exit |
| 2 one session's worth | yes | a Makefile change, a `tool` line in `go.mod`, and fixes or line silences for today's staticcheck findings |
| 3 scope in and out | yes | Scope names the Makefile, go.mod and today's findings; `govulncheck` is out |
| 4 no open call | no | Notes' race fallback against AC-2 |
| 5 within the vision | yes | the gate of this repository's own development is in scope (vision.md "In scope") |

## Findings

- 4 no open call, AC-2 and Notes' first bullet: the draft decision leaves the race run's packages conditional ("if the race run adds more than a minute to the gate, it narrows to `internal/runner` and `internal/state`"), but AC-2 fixes them as "the packages `make test-fast` runs"; a build that measures more than a minute must either break AC-2 or ignore the decision, so it reopens the call. Make the call in the item: either drop the fallback from the Notes (race on the fast packages, whatever it costs, with `make test-times` before and after recorded in the notes), or write AC-2 as "`make check` runs `internal/runner` and `internal/state` under `-race`, once, and passes" and move the fast-packages choice to Not taken; or keep the fallback but state the one-minute measurement as the build's first step and write AC-2 so both outcomes satisfy it ("`make check` runs under `-race`, once, at least `internal/runner` and `internal/state`, and passes").
