---
judge: spec
verdict: pass
sha: 4ada334087461df567e341296d2db09e8f739861
step_hash: 95d10e9d3084
release: v0.4.2-0.20261229210253-23b2b7454037
model: opus
effort: medium
---

| Point | Holds | Where |
|---|---|---|
| 1 testable from outside | yes | AC-1 reads the case repository's refs and the report; AC-2 reads the report's step count and note; AC-3 is `[tried]`, a paid real run, with how to try it |
| 2 one session's worth | yes | `tools/replay/prepare.go`, the loop in `tools/replay/run.go`, one decision and the places Scope names |
| 3 scope in and out | yes | Scope, In and Out |
| 4 no open call | yes | the tag rule, the ship rule and a source with no tags are drafted in Notes as the agent's choice |
| 5 within the vision | yes | the pinned benchmark is a success measure's source; the engine is out of scope |

## Findings

None. Checked in this clone: `v0.2.0` is an ancestor of the bases of all eight cases that hold `tools/process/judgeevalreport_test.go`, and was made before each of them, so AC-1's rule gives every one the tag its gate reads.
