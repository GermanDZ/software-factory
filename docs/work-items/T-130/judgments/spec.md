---
judge: spec
verdict: owner
sha: 2815f50dd3830423c116c1da9538612b84867ac9
step_hash: 95d10e9d3084
release: v0.3.1-0.20261218025413-5c8e2477e096
model: opus
effort: medium
---

| Point | Holds | Where |
|---|---|---|
| 1 testable from outside | yes | a chore with `acceptance: []`; the outputs (a read in `docs/landscape.md` in the form of the others, a row in its differential at `docs/landscape.md:41`, a proposed decision) are files a reader can check |
| 2 one session's worth | yes | Scope: one read, one row, one decision; no code |
| 3 scope in and out | yes | Scope: in (the read, the row, the decision); out (any change to the runner) |
| 4 no open call | yes | the one open call, whether and where a trial runs, is drafted in Notes as an owner question with a recommendation |
| 5 within the vision | yes | `docs/vision.md` Risks, "The factory mostly works on itself"; landscape reads are how the factory compares itself with the field |

## Findings

- owner (D-005 §3, an action that reaches outside the repository, and money beyond the adapter's budgets), Notes "Owner question": the title makes the read "from a trial on one repository", and a trial installs the Claude GitHub App on a repository and needs a Team or Enterprise plan. No decision or review answers it (`docs/reviews/2026-12-09.md:178` files it as "owner's question"). The owner decides whether a trial may run and where; the item's recommendation is a scratch repository with three pull requests replayed from this one (one clean, one with a red check, one with a conflict), in observe mode only. If the owner declines the trial, the item's title and Scope should say the read is from the published sources alone (the two URLs in Notes), and the read should say so.
