---
judge: spec
verdict: fail
sha: 4a9228bd971e8a465b76eaa141875e94f1f5b7e5
---

| Point | Holds | Where |
|---|---|---|
| 1 testable from outside | yes | every AC-n is a state, a status line, a brief or a rendered step, reachable with a fake gh |
| 2 one session's worth | yes | a plan can stage AC-5 and AC-6 (re-judge an open pull request) before AC-1 to AC-4 (threads) |
| 3 scope in and out | no | Scope bullet 2, Notes bullet 3 |
| 4 no open call | no | AC-4, AC-6 |
| 5 within the vision | yes | GitHub is the vision's forge; nothing blocks, gates or orchestrates |

The earlier findings (how the route ends, which wins between threads and an uncovered head, what a covered open pull request reads) are answered by AC-2, AC-5 and AC-6.

## Findings

- 4 no open call, AC-4 and AC-6: AC-6 says where the judge step counts done, but not the two other steps the new state changes, and `runner.Step` resumes and then calls stuck any step that ends at a state outside its `to` and `back` (internal/runner/runner.go:222-239). A build started at the review state whose session answers every thread with "nothing changes" (AC-2, AC-4) ends at `shipped`, not `built` (`steps/build.md` `to: [built]`), and a ship started at `verified` that ends at the review state (AC-6, a thread written meanwhile) is outside `steps/ship.md`'s `to: [shipped, done]`; `factory run` would retry both as stuck. Smallest rewrite: add to AC-6 (or a new AC-7) "factory step <ID> from the review state counts the build done at built or shipped, and from verified counts the ship done at shipped or the review state", or draft in Notes which steps' `to`/`back` gain which states and leave the names to the plan.
- 3 scope in and out, Scope bullet 2 and Notes bullet 3: both still cite AC-3 for what the build step tells the session ("says what to do with a thread (AC-3)", "AC-3 is prose for the session, never a check in the engine"), but after the revision that criterion is AC-4 and AC-3 is the brief. Smallest rewrite: change both references to AC-4.
