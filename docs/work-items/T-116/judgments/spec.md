---
judge: spec
verdict: owner
sha: 5146fd21e6bb1840607e95d169105086f22f265c
step_hash: 39a04210de02
release: v0.3.1-0.20261210132326-9a7f6c39a725
model: opus
effort: medium
---

| Point | Holds | Where |
|---|---|---|
| 1 testable from outside | no | AC-1, AC-2 |
| 2 one session's worth | no | Scope, Notes |
| 3 scope in and out | yes | Scope |
| 4 no open call | no | Notes (owner question; who runs the runs) |
| 5 within the vision | yes | `docs/vision.md:56` reads the benchmark per release |

Owner case: D-005 §3 case 2, money beyond the adapter's budgets. The item's own Notes put the ShareShed run at about 32.13 USD (`v0.1.0`) and the judge evaluation at about 6.57 USD (`v0.2.0`), above `max_budget_usd: 10` per session, and the owner question "Run all three for `v0.3.0`?" is unanswered: no decision or owner verdict on the branch approves the spend (T-051's approval, its owner verdict of 2026-11-21, covered `v0.2.0` only). The item cannot go on until the owner approves or declines that spend. Recommendation, as the item gives it: approve, with BUDGET=80 for `make bench B=shareshed` (D-030 §4's default) and BUDGET=20 for `make judge-eval J=tests SET=test`, and the other findings below fixed by the revise that follows.

## Findings

- 4 no open call, Notes: the owner question on spending about 40 USD beyond `max_budget_usd: 10` is open (D-005 §3 case 2); record the owner's answer as a decision or an owner verdict, naming the BUDGET for each run, and cite it in Notes.
- 1 testable from outside, AC-1: no check in `tools/process` reads a benchmark report (`TestBenchmarksAreWellFormed`, `tools/process/benchmarks_test.go:334`, checks each benchmark directory for `brief.md` and `holdout/run` and skips `reports/`), so "passes the checks tools/process makes of a benchmark report" names no test; state the outcome itself, e.g. "AC-1 `benchmarks/shareshed/reports/v0.3.0.json` is `make bench B=shareshed`'s report run at the tag `v0.3.0`: it parses as JSON, its release field reads `v0.3.0`, and it holds the holdout pass count", with the field names read from `v0.1.0.json`.
- 1 testable from outside, AC-2: the judge evaluation checks are pinned to `v0.2.0` (`evalTag` and `evalReport`, `tools/process/judgeevalreport_test.go:16-17`), so a `v0.3.0` file passes none of them as written; state the outcome, e.g. "AC-2 `benchmarks/judge-eval/reports/v0.3.0.json` is the tests judge's test-set report stamped `release: v0.3.0`, and its cases are every case under `evals/judges/tests/test/` at the tag `v0.3.0`".
- 2 one session's worth, Scope: no session can make either report: T-051's Notes found the judge evaluation takes 27 to 35 minutes in one command against the 600000 ms foreground limit, and a ShareShed run (up to 200 steps) is longer still; add to Notes that a person runs `make bench` and `make judge-eval` from a detached worktree at `v0.3.0` outside the checkout and commits each `report.json` on the item's branch (as T-051 and D-030 do), and that the build session writes the retrospective, starts the checks, and stops with that reason while the reports are missing.
- 4 no open call, Notes: whether a session or a person runs the two paid runs is not recorded; draft it in Notes as "(agent's choice)" per the finding above, citing T-051's draft decision, so the build does not stop on it again.
