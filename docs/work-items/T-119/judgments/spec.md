---
judge: spec
verdict: pass
sha: 62378a5930049ecce3de1c437e6eaac667b7abbe
step_hash: 95d10e9d3084
release: v0.4.2-0.20261228125553-74026a66532a
model: opus
effort: medium
---

| Point | Holds | Where |
|---|---|---|
| 1 testable from outside | yes | AC-1 is read from the adapter file, as the item step asks for an effect the engine reads from the base, and fails today: `.claude/factory.yml` has no `observe:`. AC-2 is that effect, `[tried] after the merge`: no test on the branch can reach it, and it names the two groups and the three numbers to read |
| 2 one session's worth | yes | one adapter line with its comment, one test in `tools/process`, one decision; the comparison is a later retrospective's |
| 3 scope in and out | yes | Scope leaves out other repositories and the tests judge |
| 4 no open call | yes | the trial's length and reach are drafted in Notes; what an observed verdict does and which merged items count as observed are D-126 §3 and §6; whether the judge routes again is AC-2's own decision, after the trial |
| 5 within the vision | yes | D-019 §5's measuring of judges; the engine gains nothing |

Observed, not failed, for the build's decision to take into account. Thirty items a side can show a large difference in cost, but not one like 14% against 18% refuted, which is about one item in thirty; the Notes' "enough to see a difference of the size the run log hints at" holds at most for the cost, so the decision should not claim more. An observed spec `owner` verdict also routes as a pass (D-126 §3), so during the trial that judge sends no item to the owner judge. The Notes cite D-117 for the `checks:` path; since D-254 this pull request is also a draft the owner merges. The list of observable judges is now at `internal/adapter/adapter.go:674`, not 482. The review of 2026-12-09 counts 120 items with 58 failed at least once, 75 fails in all, so "173 items" in Why reads as 173 verdicts; no criterion rests on it.

## Findings

None.
