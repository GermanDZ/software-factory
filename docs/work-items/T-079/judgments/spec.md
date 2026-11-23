---
judge: spec
verdict: fail
sha: dce545abc11893da880120a48aa4a73854b5d14d
step_hash: 39a04210de02
release: v0.2.1-0.20261123115756-10af504f1685
model: opus
effort: medium
---

| Point | Holds | Where |
|---|---|---|
| 1 testable from outside | no | AC-3, AC-5 |
| 2 one session's worth | yes | a plan can stage it: the step and skill; the adapter commands and the stage's lifetime; the record, data and commit |
| 3 scope in and out | yes | |
| 4 no open call | no | AC-3 (push, date), AC-5 (failing stage), Notes (D-141 §5) |
| 5 within the vision | yes | vision.md scope line 37, D-140 §5.3 to §5.5 |

## Findings

- 1 testable from outside and 4 no open call, AC-3: "commits, on `docs/study-<date>`" does not say whether the runner pushes that branch, so a test cannot tell a local commit from the result T-080 AC-3 reads from origin, and every sibling runner command (`StudyDesign`, `Retro`) pushes because the session holds no credentials (D-096); nor does it say whose day `<date>` is or where the repeat number is counted from. Rewrite AC-3 to "commits ... and pushes `docs/study-<date>` to origin, `<date>` the runner's local day; a second walk of the same pair that day, after a fetch, writes `J-01.owner.2`", and add a Notes line drafting that the runner commits in a worktree of its own outside the main checkout, as `factory study-design`'s step does.
- 1 testable from outside and 4 no open call, AC-5: what a walk does when `commands.stage` itself exits non-zero is not stated, so a later session has to decide whether a session still starts on a half-built stage. Add to AC-5's list: "or a `commands.stage` that exits non-zero, printing its output", and keep the stop-and-remove clause covering that case.
- 4 no open call, Notes: D-141 §5 says the runner never reads the product directory, and D-143 widened that only for study design's check; `factory walk` reads the journey and the persona from the base (AC-2, AC-5). Add a draft decision to Notes: the walk runner reads the named journey and persona from the base through `internal/product`, for the walk only, as D-143 did for study design.
