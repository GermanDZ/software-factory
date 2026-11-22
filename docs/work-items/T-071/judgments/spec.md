---
judge: spec
verdict: pass
sha: e2b08d60b2db74919aa78ff98088940db701a7ca
step_hash: 39a04210de02
release: v0.2.1-0.20261122182420-54c13180d79d
model: opus
effort: medium
---

| Point | Holds | Where |
|---|---|---|
| 1 testable from outside | yes | AC-1 and AC-2 fail a tools/process test on named malformed files; AC-3's report numbers and spent budget are reached with a stand-in session command; AC-4 is now the tool's own grade from `points_at:`, before any grader session, reached with a stand-in build session for a deleted file, a removed name, a narrowed name and a kept one |
| 2 one session's worth | yes | a plan can stage the arm and build-case formats (AC-1, AC-2), the arms run and report (AC-3), and the decline grading (AC-4) |
| 3 scope in and out | yes | `## Scope` In and Out: adopting an arm, any engine read or gate, other steps and judges, and `make check` runs are out |
| 4 no open call | yes | Notes draft the one-overlay-per-arm rule, same-run baseline, tool-decided regression (grader only on `fix` cases), the refuted-tests-verdict route with the case's `item`, `BUDGET` over the whole run with unrun cases named per arm, and `build` joining `evalcase.Problems`'s names (`tools/process`, `adapter.KnownJudges`) |
| 5 within the vision | yes | M3 verification (D-076); a person starts the run, as `make bench` (D-032), and the engine reads no report (D-001) |

The three findings of the earlier verdict (at 22010bb) are answered by the revision: `points_at:` and the tool's grade in AC-2 and AC-4, the `item` and the refuted route in AC-2 and Notes, and the `BUDGET` draft in AC-3 and Notes.
