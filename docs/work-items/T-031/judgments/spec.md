---
judge: spec
verdict: fail
sha: b1d7fc9f8ac1d5801e2c3783a9493f0baf5c8b21
---

| Point | Holds | Where |
|---|---|---|
| 1 testable from outside | yes | each AC names a command's output, a file on the base or a run-log line |
| 2 one session's worth | yes | a plan can stage AC-1 to AC-7 and AC-12 before AC-8 to AC-11, as Notes' "Size" says |
| 3 scope in and out | yes | |
| 4 no open call | no | AC-1, AC-2, AC-10; Notes "a decision as a unit of work" |
| 5 within the vision | yes | the out-of-scope line and measures change under D-054's Consequences, accepted by the owner; the dashboard stays out |

## Findings

- 4 no open call, AC-1, AC-2, AC-10 and Notes "a decision as a unit of work": the judge works on a branch `docs/D-NNN-judge`, but the criteria read a decision's verdict only "on the base", and nothing says what a decision reads between the judge pushing its branch and the owner merging it (`merge: owner` still holds until D-054 §6); as written `factory next` keeps listing it with next `sf-judge-owner` and `factory run` re-spends an opus session on it each pass, and the plan would have to invent the state; add a draft decision "(agent's choice)" naming where the engine reads a decision's verdict (the base and the decision's pushed `docs/D-NNN-judge` branch, as an item is read from its branch) and the state and next of a decision whose judge branch holds a current verdict but is not merged (e.g. the item states the ship path already uses, or a named state whose next is the merge), name the state a listed decision reads in AC-1 (e.g. `proposed`, next `sf-judge-owner`), and add one criterion, e.g. "AC-n once `docs/D-NNN-judge` with a current `accept` verdict is pushed, `factory next` no longer lists the decision with next `sf-judge-owner`".
