---
judge: spec
verdict: pass
sha: cf889717359e2ead3eeb8d5ef6ec1d6eb9d8249e
step_hash: 95d10e9d3084
release: v0.4.2-0.20261228125553-74026a66532a
model: opus
effort: medium
---

| Point | Holds | Where |
|---|---|---|
| 1 testable from outside | yes | AC-1, AC-2: a test's failure on an oversized view, and its pass on this tree |
| 2 one session's worth | yes | a feature; the Notes stage it by view, the development view first |
| 3 scope in and out | yes | `## Scope`: the three views in; the physical view, scenarios, gotchas, design and landscape out |
| 4 no open call | yes | both numbers, the kind and the dependency are draft decisions in the Notes; how a section is measured and raised is D-260 |
| 5 within the vision | yes | a test of this repository's own docs, not an engine check (D-001) |

## Findings

None.

For the plan, not a reason to fail: the item's sizes are from `57623848`. At the claim commit seven sections are over 12,000 bytes, not six: the package map (42.5 KB), package dependencies (30.7 KB) and test layers (38.9 KB) of the development view, and the adapter (24.9 KB), states (15.4 KB), steps (15.1 KB) and work items (13.4 KB) of the logical view. The process view still passes, its largest section being 11.8 KB. T-134 has landed, and most of the package dependencies section is now its `### Commands and the code behind them` table, not the imports table its test reads. The package map has 34 rows, so AC-1 holds them to about 350 bytes on average, tighter than AC-2's 600 for one row.
