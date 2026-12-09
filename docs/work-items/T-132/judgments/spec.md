---
judge: spec
verdict: fail
sha: 843b8822fc972bd1650410d22569bba19eac3404
step_hash: 39a04210de02
release: v0.3.1-0.20261209095840-bbb2f6b7ee40
model: opus
effort: medium
---

| Point | Holds | Where |
|---|---|---|
| 1 testable from outside | no | AC-3 |
| 2 one session's worth | yes | a plan can stage it: the renderer and `View`'s extension, the charts, the command and the views |
| 3 scope in and out | no | Scope "Not changed" against Notes' first draft decision |
| 4 no open call | no | Notes' first draft decision; AC-3 |
| 5 within the vision | yes | a local file, not a hosted dashboard (vision, Out of scope) |

## Findings

- 3 scope in and out / 4 no open call, Scope and Notes: the Scope says `factory dashboard`'s routes are not changed, while the first draft decision in Notes has "the dashboard serves the same page at a route linked from its page", which adds a route and a link to the dashboard's page; a plan would have to reopen which one holds. Smallest rewrite: either drop "and the dashboard serves the same page at a route linked from its page" from the Note (keeping the shared renderer over `View`), or move the new route into Scope's "Changes" with a criterion that reaches it (a request to the route answered with the same page as `factory board` writes) and drop "routes" from "Not changed".
- 1 testable from outside / 4 no open call, AC-3: "the latest merged items" and "the latest decisions the owner judge judged" name no count or window, so a test cannot say whether the page holds the right rows and the plan would have to choose; state it, e.g. "the 10 latest merged items, newest first" and "the 10 latest decisions `factory decisions` lists, in its order" (or every one since a date), and draft the number as an agent's choice in Notes.
