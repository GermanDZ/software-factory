---
judge: spec
verdict: pass
sha: a53972c26daf773bceea1f3f49660b0f6ea870ba
step_hash: 95d10e9d3084
release: v0.4.2-0.20261231094349-4311c2a29f5f
model: opus
effort: medium
---

| Point | Holds | Where |
|---|---|---|
| 1 testable from outside | yes | AC-1 to AC-5 on the fake forge, through `factory inbox`, `factory status`, the discuss step and the comments posted |
| 2 one session's worth | yes | one link function for the inbox and discussions, the body as owed, one comment, two documents |
| 3 scope in and out | yes | |
| 4 no open call | yes | D-289, accepted by the owner; how a body is marked read is left to the plan with one way named |
| 5 within the vision | yes | discussions on a GitHub issue are in scope (T-149); no new gate or stored state |

## Findings

None.

## Beside the verdict

For the plan; none is a reason to fail.

A question or a proposal in reply to a body alone: `discussionOf` reads `asked` only when `Newest` is above 0, so with no person's comment the row would read `settled` and the wait on the owner would not show. The body has to count there too. `tools/discuss.go` also refuses a reply whose `Read` is not an unread or a person's comment, and `runner/discuss.go` and `runner/runner.go` tell a reply was made by `Answered` growing, which a marker naming 0 does not do.

D-289 has two points no criterion says: the id is read in any case (§1), and with the inbox off the reply says what the issue is about (§6). The build keeps both, each with a test.

AC-3's comment: `CommentOnce` looks for its marker in any trusted comment and edits the one it finds, so the marker must tell one id's comment from another's. If it is a `factory:covered` marker, a title later changed to name no id leaves the issue linked by it; the plan says whether that is meant.

AC-2's "once" holds across a change of title: the body answered under one id is not owed again under the next.

An issue with a `factory:covered` comment and a title that starts with an id is linked by the title (D-289 §3), so the first pass after the update can owe a reply to the body of one long open. The process doc's line on what turning discussions on owes should say so.

`inboxScan` skips an issue by `inbox.label` and `inbox.authors` before it looks for a marker. AC-1 makes no exception for either, so a title-linked issue without the label is still a discussion; the plan says whether AC-3's comment is made on it.

`BoardRequest` titles an issue with the card's own words and gives it no covered marker, so a request card that starts `T-153: ` opens a discussion and files nothing. That follows from D-289; the bridge should not wait for an item from it.
