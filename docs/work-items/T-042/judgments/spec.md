---
judge: spec
verdict: pass
sha: a0bf118bba9f5a0cce079f7ebea8c0ea51400f97
---

| Point | Holds | Where |
|---|---|---|
| 1 testable from outside | yes | AC-1 to AC-5 |
| 2 one session's worth | yes | |
| 3 scope in and out | yes | Scope |
| 4 no open call | yes | Notes |
| 5 within the vision | yes | |

The last round's finding on AC-1 is answered: AC-1 now states its precondition, a passing gate record and smoke result at the head, the gate run after the done commit, so "opens the pull request ready" agrees with the Notes' first draft decision (the gate record keeps D-041 §4's rule) and with `factory pr`'s draft rule (`internal/tools/pr.go:109`, draft unless gate, smoke and tests verdict are current and the evidence passes). Each criterion is one outcome reached from outside: `factory status` and `--json` states and nexts (AC-1 to AC-4), `factory pr`'s Tests judge and Not checked sections and its draft flag (AC-1), and the exit and message on a bad adapter (AC-5). AC-4 keeps this repository's own reading unchanged. Scope names what is in and out (gate and smoke currency, studiolo's adapter, globs). The three draft decisions in Notes record the calls a later session would reopen (gate rule, exact paths, the name); the per-place choice the plan makes is bounded by the criteria. The list narrows what counts as work and never grades, so it stays within D-001 and the vision. The line numbers the Why cites (`state.go:930`, `:1179`) have moved (`OwnWorkUnchangedSince` is at `state.go:1270`, `hasWork` at `:1520`); the plan should cite current ones, which does not bear on the criteria.
