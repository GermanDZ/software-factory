---
judge: spec
verdict: pass
sha: 22d1ba2c616694d4b426f3531bd13d6987bb62cd
---

| Point | Holds | Where |
|---|---|---|
| 1 testable from outside | yes | AC-1 to AC-5 |
| 2 one session's worth | yes | |
| 3 scope in and out | yes | Scope |
| 4 no open call | yes | Notes |
| 5 within the vision | yes | |

The revision answers each finding of the verdict at dacc319. AC-2 now names what a scenario's name may be (a work-item id, optionally with a slug, whose item file exists, or a frozen number) and fails on duplicates: a test reaches it with `go test ./tools/process`. AC-5 fixes its reference point to the base when the item ships and compares heading text, so a later `## 28.` moves with it; its second half (references name the use case meant) is checked by reading each reference against its target's heading, and its one known instance, `docs/architecture/scenarios.md:779` naming 25 for the runner's lists (`## 26.` at e1b3877), is a concrete line the tests judge or a test can read. The Notes now draft how a Read first names a scenario after the move (the whole file, since `brief.entryAt` turns a missing heading into a note) and the `<ID>-<slug>` names for an item that adds more than one scenario. AC-1, AC-3 and AC-4 hold as before: `git merge-tree --write-tree` and `TestScenariosQuoteRealTests` (`tools/process/architecture_test.go:132`) reach them from outside. Point 2 holds: a script moves the sections, one test file changes, two docs change; a plan can split the move and the checks. Point 3 holds: the other views and the engine are out of scope by name. Point 5 holds: a process-doc layout change, inside M1's scope.
