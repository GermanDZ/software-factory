---
judge: spec
verdict: fail
sha: e0b46c6863c40556d71a9db7e5459d8ec6ec9696
---

| Point | Holds | Where |
|---|---|---|
| 1 testable from outside | no | AC-2, AC-6 |
| 2 one session's worth | yes | a plan can stage the graph and owner-judge rows, the brief and runner, then the adapter and docs switch |
| 3 scope in and out | yes | |
| 4 no open call | no | AC-1, AC-5, AC-6 |
| 5 within the vision | yes | vision changes are D-054's accepted call, listed in Scope and AC-9 |

## Findings

- 4 no open call, AC-1 and AC-5: the owner judge's verdicts are `accept`, `supersede` or `person` (`internal/state/decisions.go`, a `person` verdict is `needs-person`), and AC-1 and AC-5 count any current owner-judge verdict, so a branch decision the judge sent to a person (one of D-054 §2's cases) would let the item read next `sf-ship` and be merged; say in AC-1 "adds no `proposed` decision lacking a current `accept` or `supersede` owner-judge verdict", and add to AC-5 that a current `person` verdict on a branch decision makes the item read `needs-person` (next `person`), not `sf-ship`, and no brief tells a session to merge it.
- 1 testable from outside, AC-6: "reads as a pull request the factory merges" names no output a test can check: neither the next step `factory status` prints for a `judged` row under `merge: self` nor which step `factory brief` renders for it; name it (for example: "`factory status` reads the row next `sf-judge-owner` (or the step the plan names) instead of `merge`, and `factory brief D-NNN` for it tells the session to merge `docs/D-NNN-judge` with `gh pr merge --merge`").
- 4 no open call, AC-6: a `docs/D-NNN-judge` pull request carries no gate and no evidence, and the item does not say whether the factory merges it with or without a green `factory/gate` at its head, nor what it reads when that pull request no longer merges into the base; draft the call in Notes (for example: merged once its checks are green, a conflict sends it back to `sf-judge-owner`) and name it in AC-6.
- 1 testable from outside, AC-2: "only after the gate has run on the base's current tip" reads as T-025's `factory gate --base` run on the base, not the branch's gate run with the base's current tip merged in, which is what AC-7 means; reword to "only after the gate has run on the branch merged with the base's current tip, so its head's `factory/gate` is `success` and the base has not moved since".
