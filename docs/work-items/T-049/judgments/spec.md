---
judge: spec
verdict: fail
sha: 490cf7dca7043297afa09f7c0b4f8a0109088d20
step_hash: 39a04210de02
release: v0.1.1-0.20261120193738-af0f4a895945
model: opus
effort: medium
---

| Point | Holds | Where |
|---|---|---|
| 1 testable from outside | no | AC-1 |
| 2 one session's worth | yes | |
| 3 scope in and out | yes | |
| 4 no open call | no | AC-1, Notes |
| 5 within the vision | yes | |

The earlier findings are fixed: the AC now names the whole base, the merged head, D-021 §4's currency rule for `gate`, D-025 §5's rule for `tests`, and how no-item merges count toward rework. The Notes draft the per-merge table, the id match and the `<items_dir>/<ID>/` lookup.

## Findings

- 1 testable from outside, AC-1: `verify` holds for "a `## Verify` section of the ship-notes whose last non-empty line ends in the word `pass`, as `factory pr` reads T-048's section", but `factory pr` (`verifySection`, internal/tools/pr.go:522, D-123 §4) passes a section when its first line is `result: pass` (`verifyResultRe`) and keeps only the last `## Verify` section (`splitSection`). The two rules disagree on real ship-notes (`result: pass` followed by what was seen), so a test cannot use both. Rewrite the clause as "for a `## Verify` section of the ship-notes, the last one when there are several, whose first line reads `result: pass`, the rule `factory pr` applies to T-048's section (D-123 §4, §5)".
- 4 no open call, Notes: the Notes say the build reuses `factory pr`'s reader "so the two cannot disagree", but AC-1 states a different rule. Once AC-1 is rewritten as above, make the Notes line name `verifySection`'s rule too, so the plan does not have to choose between the AC and the reader.
