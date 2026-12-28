---
judge: spec
verdict: pass
sha: 97be0c887dce8491103ff683b1100d26f2f6be79
step_hash: 95d10e9d3084
release: v0.4.2-0.20261228125553-74026a66532a
model: opus
effort: medium
---

| Point | Holds | Where |
|---|---|---|
| 1 testable from outside | yes | AC-1 and AC-2 are counts of git starts; a throwaway probe in `cmd/factory/claimtest` read 10 and 5 on every ask on this branch. AC-3 is a timing on an idle machine, rightly `[tried]`, with commits, runs, flags and threshold named |
| 2 one session's worth | yes | two helpers and their tests, using `gitfixture.Built` as `ShipPRRepoFiles` does |
| 3 scope in and out | yes | Scope names the two helpers, and leaves out the other `gitfixture.Init` callers and what T-144 delivered |
| 4 no open call | yes | the missing timing target, keeping the item and the fixture key are drafted in the Notes |
| 5 within the vision | yes | test helpers only; the engine gains nothing |

The suite-wide figures in Why (73,261 git starts, 232 and 106 calls) were not measured again; their arithmetic agrees, and no criterion rests on them.

## Findings

None.
