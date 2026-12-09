---
judge: spec
verdict: pass
sha: b86cae590ed4e823e7dc8475f0c0166a5ecc2273
step_hash: 39a04210de02
release: v0.3.1-0.20261209132903-0fa239a69517
model: opus
effort: medium
---

| Point | Holds | Where |
|---|---|---|
| 1 testable from outside | yes | AC-1: claim's stdout (`claimed: <branch>`) and the clone's branches, worktrees and the origin's refs after the run, on a fixture `--single-branch` clone |
| 2 one session's worth | yes | one fetch change in `internal/tools/claim.go` (`claim.Run`'s fetch) and its test |
| 3 scope in and out | yes | Scope: in, claim's fetch; out, the push-failure message, the engine's branch reading, the clone's git config |
| 4 no open call | yes | Notes: draft decision names one mechanism, four one-wildcard refspecs (`git check-ref-format --refspec-pattern 'refs/heads/fix/T-107-*'` exits 0), and what it leaves unseen; the status/state gap is a later item |
| 5 within the vision | yes | a fix to an M2 tool's existing behaviour; no scope change |
