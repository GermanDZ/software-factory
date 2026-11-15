---
judge: spec
verdict: fail
sha: 84df6fcfed7f4dddfc9f60bcd56ea600f8a564e5
---

| Point | Holds | Where |
|---|---|---|
| 1 testable from outside | no | AC-3; AC-1 |
| 2 one session's worth | yes | Notes, Size: AC-1 to AC-3, then AC-4 and AC-5, or AC-5 as a follow-up on T-033 |
| 3 scope in and out | yes | Scope, "Not in scope" |
| 4 no open call | yes | Notes: two owner questions with recommendations, four draft decisions; the D-035 supersession is named in Scope |
| 5 within the vision | yes | vision "In scope": GitHub as a forge; D-054 §3 accepted the inbox |

## Findings

- 1 testable from outside, AC-3: "Once the pull request merges, the issue reads closed" is GitHub's behaviour on merge, not the factory's (the item's own Scope says "Closing is GitHub's ... the engine does not watch merges for it"), and no test of the factory can reach it without a real merge on github.com; drop that sentence, or restate it as the factory's outcome already named earlier in AC-3 ("the pull request's body holds `Closes #<N>`, so GitHub closes the issue on merge") and leave the close itself to the Scope line.
- 1 testable from outside, AC-1: the re-run outcome for an issue `sf-item` judged already covered (it files nothing) is in no criterion, so nothing tests that the inbox stops starting a session for it on every pass (the Notes' `factory:covered` draft decision); add to AC-1: "an issue for which the filing session files nothing, because an existing item covers it, is printed with that item's id and, run again, starts no session", leaving the mechanism (a marker comment, or `issue:` written into the covering item) to the plan as the Notes already say.
