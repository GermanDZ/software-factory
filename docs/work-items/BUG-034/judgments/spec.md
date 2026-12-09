---
judge: spec
verdict: fail
sha: b333f844081c6c4ad6eed3e8443df55621271725
step_hash: 39a04210de02
release: v0.3.1-0.20261209132903-0fa239a69517
model: opus
effort: medium
---

| Point | Holds | Where |
|---|---|---|
| 1 testable from outside | no | AC-3; Why's cited lines |
| 2 one session's worth | yes | |
| 3 scope in and out | yes | |
| 4 no open call | yes | Notes draft decision |
| 5 within the vision | yes | |

## Findings

- 1 testable from outside, AC-3: "that repository" is AC-1's, which carries an adapter on its base (AC-2 claims a ready item there), and `factory adopt` refuses a repository with an adapter on origin's default branch (`adoptRefusal`, `internal/runner/adopt.go:121-126`) before its `worktree add` at `:89`, so AC-3 passes with the bug unfixed; rewrite it as "AC-3 `factory adopt --offline` in a repository with the same `core.hooksPath` and no adapter on origin's default branch, whose session pushes `chore/adopt-factory`, leaves no marker (its worktree adds at `internal/runner/adopt.go:89` and `:252`)".
- 1 testable from outside, Why: three cited lines still point at the wrong code (the Notes say they were updated): the gate's merge of the base is `internal/tools/gate.go:165` (not `:159`, the fetch's error return), its amend commit is `:236` (not `:230`, a `writeFile`), and `claim`'s commit is `internal/tools/claim.go:180` (not `:171`, a closing brace), with its pushes at `:105` and `:184`; correct them so the build reads the right places.
