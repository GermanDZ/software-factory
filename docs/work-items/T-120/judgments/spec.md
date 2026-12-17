---
judge: spec
verdict: pass
sha: cf0416f0f5893f06c0550bb3ef0ec597d562f8da
step_hash: 39a04210de02
release: v0.3.1-0.20261210132326-9a7f6c39a725
model: opus
effort: medium
---

| Point | Holds | Where |
|---|---|---|
| 1 testable from outside | yes | AC-1 to AC-4 read from `factory evidence`'s output on a fixture repository with a fixture mutants command; AC-5 from `factory evidence` on this repository's adapter and a branch changing an operator line; AC-6 from `factory brief <ID> --step judge-tests`'s output |
| 2 one session's worth | yes | a plan can stage it: the `commands.mutants` contract and the column (AC-1 to AC-4), the Go mutator and the adapter line (AC-5), the brief (AC-6) |
| 3 scope in and out | yes | Scope names the three pieces, each now with a criterion (AC-1 to AC-4, AC-5, AC-6); a threshold, a state and routing on the number are out |
| 4 no open call | yes | the earlier findings are closed: AC-4 keeps the default of 10 and Notes say a measured value goes into the adapter's own `mutants_max`; Notes draft the contract (`mutants_max` a top-level key, `{base}`, `{max}`, `{out}`, one `git apply` patch per mutant, exit 0, not-building mutants skipped) and who makes the mutants |
| 5 within the vision | yes | a report column with no threshold, state or routing keeps vision.md's "the engine judging quality" out of scope (D-001); the adapter contract is in scope |

## Findings

None.
