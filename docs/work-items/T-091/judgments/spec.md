---
judge: spec
verdict: pass
sha: 4f46b1943044951c1fe1ee40e3cdaa7d0c92cc58
step_hash: 39a04210de02
release: v0.2.1-0.20261206112256-123946df34f7
model: opus
effort: medium
---

| Point | Holds | Where |
|---|---|---|
| 1 testable from outside | yes | AC-1 reads the rendered step; AC-2 and AC-4 are `factory status` output and `--json` on fixtures (a state row already carries `notes`, `internal/state/state.go:118`); AC-3 is the dashboard's JSON and page; AC-5 is `[tried]` with how to try it, and only a person can say a row is answerable without opening another file |
| 2 one session's worth | yes | four parts (step, status, dashboard, `also`) a plan can stage; Notes allow splitting AC-4 off |
| 3 scope in and out | yes | Scope lists in and out (no grading, T-089, T-090, old verdicts) |
| 4 no open call | yes | section format, engine-reports/step-requires, `also` with its note placement, and one feature are drafted in Notes; D-087's amendment is named as a decision |
| 5 within the vision | yes | the person's queue of D-054 §2 (`docs/vision.md:42`); the engine grades nothing |

The last verdict's two findings are fixed: AC-4 now names where the bad-entry note is printed (under the done item's row, and in that row's `notes` in `--json`), and AC-5 has dropped the T-085/T-086 timing try, which is now a Notes line.
