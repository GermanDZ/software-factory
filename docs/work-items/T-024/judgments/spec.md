---
judge: spec
verdict: fail
sha: 57466370577406110078c8388851db1618527d9a
---

| Point | Holds | Where |
|---|---|---|
| 1 testable from outside | no | AC-1, AC-2, AC-3 |
| 2 one session's worth | yes | a state or note, a status detail and the views; a plan can stage it |
| 3 scope in and out | yes | Scope's last bullet |
| 4 no open call | no | AC-1 against T-023's routes |
| 5 within the vision | yes | |

## Findings

- 4 no open call, AC-1: an open pull request can conflict with the base and also hold unresolved review threads (T-023 AC-1, next sf-build) or a head no passing tests verdict covers (T-023 AC-4, reads built, next sf-judge-tests); AC-1 says the conflict reads next sf-ship and T-023 says otherwise, so a test of either fails on the other and the plan would reopen the order. Rewrite AC-1 to say which wins, the smallest being: "An item that would otherwise read shipped (open pull request, no unresolved thread, head covered by a passing tests verdict or no tests judge) whose branch conflicts with the base's tip reads a state whose next step is sf-ship ...", and add a Notes line saying why: the build and judge rounds end in a ship, whose step 2 merges the base anyway (T-023's openPR, internal/state/state.go on its branch, is where the check sits).
- 1 testable from outside, AC-2: the outcome for an item with an open pull request and no gate record (a pull request opened by hand, or gate.md deleted) is not stated, so a test cannot tell right from wrong there; add "and shows nothing, or says no gate record, when there is none" (pick one).
- 1 testable from outside, AC-3: "sent back when the merge brought code" no longer matches what routes to built: since D-041 a clean base merge keeps the tests verdict current, and only a resolution outside items_dir makes it stale; rewrite as "sent back when the conflict's resolution changed files outside items_dir and the item reads built (with the tests judge running)", so the test sets up the case the engine actually routes.
