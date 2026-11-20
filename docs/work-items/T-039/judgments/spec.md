---
judge: spec
verdict: pass
sha: 4705eee5ca0a7cca1a88652b807503583f59003d
---

| Point | Holds | Where |
|---|---|---|
| 1 testable from outside | yes | AC-1 brief text and `--json`; AC-2 verdict file against the run log line (a fake session in `cmd/factory/sessiontest`); AC-3 `factory status` at base vs branch; AC-4 `factory status --json` |
| 2 one session's worth | yes | brief rendering, `state.Verdict` fields, status JSON, four step files and skills, logical view; a plan can stage brief/steps then status |
| 3 scope in and out | yes | Scope: In and Out (no routing on the fields, no calibration, no rewrite of old verdicts) |
| 4 no open call | yes | Notes draft who supplies the values, what `step_hash` and `release` are, that the fields are informational, and the owner judge's decision verdicts |
| 5 within the vision | yes | informational fields only; the engine still never grades (vision "Out of scope", D-001, D-005) |

## Findings

None. Two small points for the plan, not failures: the Notes say `factory --version` but the command is `factory version` (`cmd/factory/internal/cli/version.go`); and `step_hash`'s prefix length ("a short hex prefix like sha") is the plan's to fix, with a number.
