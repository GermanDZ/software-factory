---
judge: spec
verdict: pass
sha: 66e5620da537545cc64473179619e29f46e644b6
---

| Point | Holds | Where |
|---|---|---|
| 1 testable from outside | yes | AC-1 to AC-7 each end in a command's output (`factory status`, `--json`, `evidence`, `brief`), an exit code, `make check`'s conformance test, a pull request opened ready, or a file on a branch; all from the user's side |
| 2 one session's worth | yes | Notes, "Size": AC-1 to AC-5 (needs T-031) as one stage, AC-6 and AC-7 (the dashboard actions, needs T-033) as another; both dependencies are done |
| 3 scope in and out | yes | Scope, now naming docs/vision.md's two lines and docs/process.md §2 as the build's work, with its "Not in scope" line |
| 4 no open call | yes | Notes: both former owner questions read "Answer taken" with the exact rewrites and a draft decision each (owner verdict judgments/owner.md); the `[tried]` prefix, the `tried/AC-n.md` record, merging with marks open and superseding D-082 §3 are drafted as agent's choices |
| 5 within the vision | yes | The vision changes this needs (docs/vision.md "Stopping for a human" and the "Items and decisions waiting on a person" measure) were answered by the owner judge under D-054 §2 and are scoped as the build's edits in the commits that ship AC-1 and AC-5; nothing else contradicts the vision's scope |

## Findings

None. The item can be planned as it stands; the plan reads docs/decisions/D-082.md and steps/adopt.md, as Notes' ordering line says, and records the four draft decisions and the two owner-judge answers as decisions in the build.
