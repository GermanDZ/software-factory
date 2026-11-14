---
judge: spec
verdict: pass
sha: 5f0a134a2f763797394dc061b8b78d4f299a9de4
---

| Point | Holds | Where |
|---|---|---|
| 1 testable from outside | yes | every AC-n is a row, a next, a state or notes in `factory status`, `next`, `state`, `brief` (and `--json`), a run-log line, or `factory run`'s exit, given repository fixtures; AC-3 now requires `status: proposed` and AC-14 covers the accepted-after-verdict path |
| 2 one session's worth | yes | a plan can stage AC-1 to AC-7, AC-12 to AC-15 (the decisions) before AC-8 to AC-11 (the needs-owner route and `needs-person`), as Notes' "Size" says |
| 3 scope in and out | yes | verdict path is `<decisions>/judgments/D-NNN.md`; `decisions` unset or one file lists nothing (AC-15); dashboard, pacing, inbox, `merge: self` and the retrospective's sampling are out |
| 4 no open call | yes | Notes draft, as agent's choice, the verdict's place and pin, what accept and supersede write (new decision `accepted`, old `superseded`), the judged-but-unmerged state, the item's owner verdict and `needs-person`, the model, what the judge is given, the `Accepted by` line and money; how a decision's branch is claimed and its pull request opened are plan-level calls |
| 5 within the vision | yes | the out-of-scope line and the owner-time and `needs-owner` measures change in the shipping commit under D-054's Consequences, accepted by the owner |

The previous findings (AC-3 against the judge's own accept edit, what a supersede writes, the adapter's `decisions` directory) are answered by AC-3's `status: proposed`, AC-14, AC-4, AC-15 and the second draft decision in Notes.
