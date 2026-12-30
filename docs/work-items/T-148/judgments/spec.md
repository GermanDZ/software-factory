---
judge: spec
verdict: fail
sha: eb323f9131f66c3335817d61bc4d9e9dc3001e3c
step_hash: 95d10e9d3084
release: v0.4.2-0.20261230153810-7cd9b0e416af
model: opus
effort: medium
---

| Point | Holds | Where |
|---|---|---|
| 1 testable from outside | no | AC-5; AC-1 to AC-4 hold (command output, `report.json`, exit codes) |
| 2 one session's worth | yes | a plan splits it: the format, score and command first, then the 36 criteria in groups of cases |
| 3 scope in and out | yes | Scope's In and Out |
| 4 no open call | no | Notes, third draft decision: where the other correct builds come from when the 2026-12-29 run is not at hand |
| 5 within the vision | yes | tests run by a tool score the build; the engine and the judges are out of scope |

## Findings

- 1 testable from outside, AC-5: it is marked `[tried]`, but nothing in it needs a person: it is a command with no session and no spend, judged by its exit code and by two counts, which a test can read (D-085 allows the mark only where a test cannot reach). Left until after the merge, it also lets the ten cases' checks merge without ever having been tried on their three trees. Drop the mark and "after the merge", for example: "AC-5 AC-2's command over the ten cases in `benchmarks/replay/cases.yml` exits 0, and `make check` fails when the counts of checked and dropped criteria that `benchmarks/README.md` states are not the pins' own." If the run over the real cases is too slow for `make check`, say in Notes that its test is opt-in and that the build runs it before its last commit and records the output in `ship-notes.md`.
- 4 no open call, Notes, third draft decision ("the other correct builds come from the 2026-12-29 run"): the item says those builds exist only on the owner's machine, and `../software-factory-bench` does not exist on the machine this judge ran on, so a session there cannot read them. A correct build written by hand is allowed only when both builds miss a criterion, so such a session has no recorded way to meet AC-2 and AC-3. Add one sentence to that draft decision saying what a session does when the directory is absent: either it writes the small correct build by hand from the criterion and says so in the pin, or the builds' needed parts are committed to a named path first and the item waits for that.

## Notes for the rewrite, not findings

1. Scope's bug-test change (those no result can compile leave the score, the report says how many, the rest are reported apart from the criteria) is in no criterion. A clause in AC-1 would keep it from being dropped.
2. Checked and right: the ten items hold 36 criteria at their merges' first parents, and `tools/replay/score.go` behaves as Causes says.
3. Criteria that ask for what the base already does (T-044 AC-4's first half, T-048 AC-5) pass on the first parent, so under the fairness rule they are dropped with that reason.
