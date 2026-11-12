---
judge: spec
verdict: fail
sha: acb9658f340faa0b243d3416f3dd73624738bc72
---

| Point | Holds | Where |
|---|---|---|
| 1 testable from outside | no | AC-4 |
| 2 one session's worth | yes | a plan can stage AC-4 (re-judge an open pull request) before AC-1 to AC-3 (threads) |
| 3 scope in and out | yes | Scope |
| 4 no open call | no | AC-1, AC-3, AC-4 |
| 5 within the vision | yes | GitHub is the vision's forge; nothing blocks or orchestrates |

## Findings

- 4 no open call, AC-1 and AC-3: nothing says how the item leaves the review state. A thread answered without a change stays unresolved by AC-3, and a thread answered with a commit stays unresolved too unless the plan has the session resolve it, so after the fix is pushed AC-1 still reads "at least one unresolved thread" and sends the item to sf-build again: the build never reaches `built`, the judge never runs, and `factory step`/`run` retries the build as stuck. Since the owner and the sessions are one account, author cannot tell an answer from a new comment. Smallest rewrite: say in AC-1 which unresolved threads route, for example "an unresolved thread whose last comment is not a session's answer (a reply that names a commit or says why nothing changes, in a form the plan fixes)", and add that a thread whose last comment is such an answer is counted by factory status as answered and does not route; or record in Notes which fact ends the route and leave its form to the plan.
- 4 no open call, AC-1 and AC-4: the item does not say which wins when an open pull request has both unresolved threads and a head no passing tests verdict covers (the common case right after a fix push). Smallest rewrite: add to AC-1 or AC-4 the order, for example "a head no passing verdict covers reads built whatever its threads; threads route only when a passing verdict covers the head".
- 1 testable from outside, AC-4: the outcome after the judge passes is undefined. AC-4 counts the judge step done "at verified", yet an open pull request whose head a passing verdict covers reads `shipped` today and the item does not say it changes; if it reads `shipped`, `verified` is never reached with a pull request open, and the ship step that Scope says runs `factory pr` to update the same pull request (and lift its draft, D-024 §1) never starts. Smallest rewrite: state in AC-4 what that pull request reads, for example "with a passing verdict at the head and the pull request still a draft or its tests-judge section naming an older head, it reads verified, next sf-ship; once factory pr has updated it, shipped", and add `shipped` to what counts the judge step done if that is the intent.
