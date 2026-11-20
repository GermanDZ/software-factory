---
judge: spec
verdict: pass
sha: a9eec4eb98190cb1e6de04c74008f92f659c49fa
---

| Point | Holds | Where |
|---|---|---|
| 1 testable from outside | yes | AC-1 to AC-4 are command outputs (`go list`, `go test -list`/`-v`, `git grep` with `state.CriterionPattern`'s pattern, `make check`); AC-5 is a timing on named hardware, marked `[tried]` with how to try it (D-085) |
| 2 one session's worth | yes | a mechanical move of test files; a plan can stage it by command group |
| 3 scope in and out | yes | Scope and "Not part of this item" |
| 4 no open call | yes | Notes draft the split by package, the per-package build and the name scan; group boundaries are left to the plan from measured timings |
| 5 within the vision | yes | test layout only; no engine behaviour changes |

## Findings

None. The previous verdict's two findings are answered: AC-1 now says what the `go list` output must show, and the name check is AC-3, a `git grep` that sees the name (`internal/state/state.go:1350`, `:1357`). For the plan, not the spec: a shared helper package outside `test_globs` reads "does not build" in the evidence's on-base column (docs/gotchas.md, `factory evidence`).
