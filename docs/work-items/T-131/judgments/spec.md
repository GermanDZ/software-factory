---
judge: spec
verdict: fail
sha: cceee16cbfeab8d39bc99aca0a7ff934e745a0d4
step_hash: 95d10e9d3084
release: v0.3.1-0.20261218025413-5c8e2477e096
model: opus
effort: medium
---

| Point | Holds | Where |
|---|---|---|
| 1 testable from outside | yes | AC-1 is a command's last line, AC-2 its JSON |
| 2 one session's worth | yes | one line and three fields over `outcome.Rows` |
| 3 scope in and out | yes | `## Scope` |
| 4 no open call | no | AC-1, AC-2 |
| 5 within the vision | yes | M4; answers the vision's second risk |

## Findings

- 4 no open call, AC-1: an item can name both `issue:` and `finding:` (both fields are free on one item), and the item does not say how it counts, so "how many name an issue, how many a study finding and how many neither" may not sum to the shipped items and a test author and a builder will choose differently; state the rule, e.g. "an item naming both counts once, as a finding, so the three counts sum to the items the outcomes list", or add a fourth count "both".
- 4 no open call, AC-1: "the shipped items" is not the set `log --outcomes` lists, which is every item the base holds as `done` (`internal/outcome/outcome.go` `Rows`); and `docs/landscape.md:250`, which the item cites, asks for the share "per release", while the item's one line is a total; say "of the items the outcomes list (every item the base holds done)" and add to Scope or Notes that the count is one total over all of them, not per release (agent's choice), so a later session does not reopen it.
- 4 no open call, AC-2: the JSON names of the three counts are left to the build, while an acceptance test is written from the item and plan before the build; name them in AC-2 (e.g. `origins: {issue, finding, neither}`), or say in Notes that the plan names them.
