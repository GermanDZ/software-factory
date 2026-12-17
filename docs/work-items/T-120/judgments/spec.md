---
judge: spec
verdict: fail
sha: 3ab43ab61d9b4027728f260fe2bbaf06cf142496
step_hash: 39a04210de02
release: v0.3.1-0.20261210132326-9a7f6c39a725
model: opus
effort: medium
---

| Point | Holds | Where |
|---|---|---|
| 1 testable from outside | yes | AC-1 to AC-4 each read from `factory evidence`'s output on a fixture repository |
| 2 one session's worth | yes | a plan can stage it: the adapter command and column, then the Go mutator, then the brief |
| 3 scope in and out | no | Scope: the Go mutator and the tests judge's brief have no criterion |
| 4 no open call | no | AC-4 against Notes on the default of ten; where `mutants.max` lives |
| 5 within the vision | yes | a report column with no threshold, state or routing keeps D-001 and the vision's "the engine judging quality" out of scope |

## Findings

- 3 scope in and out, Scope: two of the three things the item says it covers have no criterion, so a build that meets AC-1 to AC-4 could ship with no mutator for this repository and no column in the tests judge's brief, and the Why (the tests judge and the reader see the number) would not happen here; add "AC-5 On this repository, `.claude/factory.yml` sets `commands.mutants`, and `factory evidence` on a branch that changes a Go line with one of the Notes' operators prints a `Mutants` cell whose tried count is above 0" and "AC-6 With `commands.mutants` set, `factory brief <ID> --step judge-tests` carries the `Mutants` column", or move either one to Not in scope.
- 4 no open call, AC-4 and Notes: AC-4 fixes the default at 10 while the Notes say "the plan measures a real item before it fixes the default of ten", so the plan would have to reopen a criterion it cannot rewrite; either keep 10 in AC-4 and drop the Notes' sentence (the plan's measurement then only informs the adapter's own `max`), or write AC-4 as "at most `mutants.max` mutants an item, with the default the plan records as a decision".
- 4 no open call, AC-4: `mutants.max` names no place, beside `commands.mutants`, which is one string in the adapter's `commands` map (`internal/adapter/adapter.go:45`); say where it is set (an adapter key such as `mutants: {max: N}`, or an argument the command receives) in AC-4 or as a drafted decision in Notes, together with what the command is given (the base, the changed lines) and what it returns (one patch per mutant), the contract D-007's swappable tools need.
