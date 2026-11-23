---
judge: spec
verdict: fail
sha: b0e953a956963c5e54338228032bc47f8427691b
step_hash: 39a04210de02
release: v0.2.1-0.20261123085422-a21c4ab079ee
model: opus
effort: medium
---

| Point | Holds | Where |
|---|---|---|
| 1 testable from outside | no | AC-1 |
| 2 one session's worth | yes | a plan can stage it: the stop history and its count, the route and note, the brief part and the owner step text, the decision and views |
| 3 scope in and out | yes | Scope's In and Out |
| 4 no open call | yes | Notes draft the three calls (what counts as unchanged, reusing `judge_rounds`, an `answered` restarting the count) |
| 5 within the vision | yes | the engine compares data and grades nothing (vision's Out of scope, D-001); the route goes to the owner judge, not a person |

## Findings

- 1 testable from outside, AC-1: "three `spec-mismatch` build stops, each answered by a revise commit" makes the third stop stale too: the revise's edit to the item file stales the stop (`internal/state/stop.go:72-73`), so a fixture built as written reads `sf-build` under D-116 §6, not `needs-owner`. That contradicts Scope's "a current stop routes `needs-owner`", and AC-1's "after only two such stops reads `unready`, next `sf-revise-item`" has the same flaw (the second stop answered is stale, so it reads `sf-build`). A test writer could build either fixture. The smallest rewrite: "a branch whose `stop.md` history holds three `spec-mismatch` build stops, the first two each followed by a revise commit that leaves the item's `acceptance` list unchanged and the third current (no revise after it), reads `needs-owner` …; the same branch with only two such stops, the second current, reads `unready`, next `sf-revise-item`, as today." Write AC-2 and AC-3's stops the same way (the last stop current).
