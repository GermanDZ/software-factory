---
judge: spec
verdict: fail
sha: ef27554ba0198c41bb93bf9e3f160bde2aa4066c
step_hash: 39a04210de02
release: v0.2.1-0.20261206131317-2080dfd5f890
model: opus
effort: medium
---

| Point | Holds | Where |
|---|---|---|
| 1 testable from outside | yes | AC-1 to AC-4 each name a command's output or a page or JSON response |
| 2 one session's worth | yes | one reader, one command, one dashboard change; a plan can stage it |
| 3 scope in and out | yes | Scope's in and out lists |
| 4 no open call | no | AC-1, AC-4 |
| 5 within the vision | yes | read-only over git; the dashboard stays local and stateless (D-064) |

## Findings

- 4 no open call, AC-1: the owner judge's decision verdict can be `accept`, `supersede` or `person` (`steps/judge-owner.md:89`), but AC-1 names only `accept` or `supersede` and nothing says whether a decision the owner judge passed to a person is listed (it was not decided in the owner's place, yet it is waiting on them); the smallest rewrite: say in AC-1 and the Scope whether `person` verdicts are listed (e.g. "its verdict as the file holds it: `accept`, `supersede` or `person`") or left out, and draft that call in Notes.
- 4 no open call, AC-4: the dashboard's verdict list today also holds the item owner verdicts (`docs/work-items/<ID>/judgments/owner.md`, `internal/dashboard/view.go:219-266`), which have no decision title and which Scope leaves out of the command; the item does not say whether the dashboard drops them, keeps them unsorted, or dates and sorts them with the decisions (with which title), and whether `?since=` filters them; that leaves the "one reader, so the two cannot disagree" line open. The smallest rewrite: AC-4 says "the decisions' owner verdicts" and states what happens to the item verdicts on the page (e.g. kept, below the decisions, in their current order and unfiltered, or listed with the item's title and dated the same way), with the call drafted in Notes.
