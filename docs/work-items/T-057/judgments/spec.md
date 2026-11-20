---
judge: spec
verdict: fail
sha: 86547379a356017e39da0e5083bea233000d7e0d
---

| Point | Holds | Where |
|---|---|---|
| 1 testable from outside | yes | AC-1 to AC-16 are outcomes in bugbunny-sim's files, its forge statuses, the run log or the pilot record; the Notes leave to the plan which a test here names and which the record states |
| 2 one session's worth | yes | the person starts `factory adopt` and `factory run` (D-084 §3); a plan can split recording the adoption (AC-1 to AC-15) from recording the T-008 run (AC-16) |
| 3 scope in and out | no | Scope, first bullet |
| 4 no open call | no | Notes, "Waits on T-058 in practice"; `depends_on` |
| 5 within the vision | yes | the vision's measures row names bugbunny-sim, adopted by a person (D-084) |

## Findings

- 3 scope in and out, Scope first bullet: it still says `factory run` there "until one GPX import item is merged", while AC-16, the title and the Notes' "The pilot item (2026-11-18)" make bugbunny-sim's T-008 the pilot because the survey filed no GPX import item; a session reading Scope would look for a GPX item. Rewrite the bullet to "... `factory run` there until bugbunny-sim's T-008 is merged", and mark the earlier Notes draft "the pilot is a GPX import item" as replaced (or drop it), so only one pilot is named.
- 4 no open call, Notes "Waits on T-058 in practice" and `depends_on`: the note keeps T-058 out of `depends_on` because "T-038 AC-2 pins to T-038 alone", but that no longer holds: BUG-016 AC-3's test (tools/process/bugbunny_test.go:111, :167) passes on a clone that adds T-058 to T-057's `depends_on`. Without it the engine holds nothing, and a run started now cannot reach AC-16 (a bugbunny-sim session starts with no `.venv` or `app/node_modules` and its gate fails until T-058 ships). Set `depends_on: [T-038, T-058]` and replace the note with one line saying the item waits on T-058 because AC-16's run needs `factory claim` to run `commands.worktree` (D-081 §3).
