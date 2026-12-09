---
judge: spec
verdict: pass
sha: 7f07cb0341e9f432fbf2ee58c97ed167e555d69c
step_hash: 39a04210de02
release: v0.3.1-0.20261209132903-0fa239a69517
model: opus
effort: medium
---

| Point | Holds | Where |
|---|---|---|
| 1 testable from outside | yes | AC-1 to AC-3: each is what a command run by `factory gate`, `factory evidence` or `factory pr` prints or sees, under an environment a test sets |
| 2 one session's worth | yes | three call sites (`internal/tools/gate.go:113`, `evidence.go:258`, `onbase.go:98`) moved to the locked environment, which moves out of `internal/runner` |
| 3 scope in and out | yes | Scope: gate, smoke and evidence commands in; forge tools, adapter `tools:` entries and PATH tools keep the operator's environment; network and file system left to T-126 |
| 4 no open call | yes | Notes draft the two calls (a hand-run gate is locked; no pass-through list at first) as the agent's choice, for the build to write as decisions |
| 5 within the vision | yes | the runner and its tools are in scope (vision, In scope); it extends D-096's known limit and adds no check or grade (D-001) |

## Findings

None. For the plan or build, not a finding: the line numbers the Why cites in `internal/runner/runner.go` have moved (`credentialVars` is now at line 1947), and `factory gate --base` posts `factory/gate` to the forge itself, so only the commands it runs, not that post, take the locked environment.
