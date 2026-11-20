---
judge: spec
verdict: pass
sha: 4eedb772bf56a39f66d744faa299d5454f9508ed
---

| Point | Holds | Where |
|---|---|---|
| 1 testable from outside | yes | AC-1 to AC-16 are outcomes in bugbunny-sim's files, its forge statuses, the run log or the pilot record; the Notes leave to the plan which a test here names and which the record states |
| 2 one session's worth | yes | the person starts `factory adopt` and `factory run` (D-084 §3); a plan can split recording the adoption (AC-1 to AC-15) from recording the T-008 run (AC-16) |
| 3 scope in and out | yes | Scope's first bullet now names bugbunny-sim's T-008, matching the title, AC-16 and the Notes; the GPX draft is marked replaced; "Not in scope" names what is left out |
| 4 no open call | yes | the person-starts call and the row-to-item, privacy and pilot-item calls are drafted in Notes for the plan; `depends_on: [T-038, T-058]` holds the item until T-058 ships, and BUG-016's test in tools/process passes with it |
| 5 within the vision | yes | the vision's measures row names bugbunny-sim, adopted with `factory adopt` started by a person (D-084) |

## Findings

None. The two findings of the earlier verdict (Scope naming a GPX item, T-058 missing from `depends_on`) are fixed in 76a728c.
