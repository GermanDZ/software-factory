---
judge: spec
verdict: pass
sha: 40dca066fe2c82b04b3c7e7122fbb1c858648fdc
---

| Point | Holds | Where |
|---|---|---|
| 1 testable from outside | yes | AC-1 to AC-5: `factory inbox` output, the filed item's `issue:` on its pushed branch, the pull request's body and the issue's comments (a fake `gh`), the run log line, the issue the dashboard opens; AC-3 now tests the `Closes #<N>` line, not GitHub's close, and AC-1 now covers an issue an existing item covers |
| 2 one session's worth | yes | Notes, Size: AC-1 to AC-3 first, AC-4 and AC-5 second, or AC-5 as a follow-up on T-033 |
| 3 scope in and out | yes | Scope, and its "Not in scope" line |
| 4 no open call | yes | Notes: two owner questions (safety, privacy) with recommendations for the questions judge; four draft decisions (close by `Closes`, one comment by marker, the session's input, covered issues); the D-035 supersession is named in Scope |
| 5 within the vision | yes | vision "In scope": GitHub as a forge; D-054 §3 accepted the inbox; Scope updates the vision's "Requests" wording |

## Notes

T-033 still reads `status: pending` on `origin/main`, so `depends_on: [T-033]` holds this item until it ships. The item already allows for that: the plan may drop the dependency and move AC-5 to T-033.
