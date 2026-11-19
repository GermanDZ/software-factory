---
judge: spec
verdict: fail
sha: 126c8d2cbc667f15601f19f9fd551f0190fd755f
---

| Point | Holds | Where |
|---|---|---|
| 1 testable from outside | no | AC-2, AC-1 |
| 2 one session's worth | yes | a plan can stage the move by command group |
| 3 scope in and out | yes | |
| 4 no open call | yes | Notes draft the split, the per-package build and the name scan |
| 5 within the vision | yes | |

## Findings

- 1 testable from outside, AC-2: its last clause, "no done item reads `unnamed` after the change" in `factory status`, can never fail: `internal/state/state.go:584` returns `done` for a done item before `e.missing` is consulted (`state.go:623`), so a moved test that lost its `<ID> AC-n` name would still read done; replace the clause with an outcome that sees the name, e.g. "for every `<ID> AC-n` that a `*_test.go` file on `origin/main` names, `git grep -E '<ID> AC-n([^0-9]|$)' -- '*_test.go'` at the branch's tip still finds it (the pattern `state.CriterionPattern` builds)", or split it into its own AC-n so AC-2 holds one outcome.
- 1 testable from outside, AC-1: the `go list -f '{{.ImportPath}} {{len .TestGoFiles}} {{len .XTestGoFiles}}'` output it names shows packages and test-file counts, not which packages "hold tests running the built `factory` binary", so the stated command cannot decide the criterion; say what the output must show instead, e.g. "names at least four packages under `cmd/factory/` other than `cmd/factory` itself with a non-zero test-file count, and `go test -count=1 ./cmd/factory/<pkg>` passes for each run alone", leaving which tests go where to the plan.
