---
judge: spec
verdict: fail
sha: eabd543e9c770d4a5ce082df8a9f2a5c0925e84f
---

| Point | Holds | Where |
|---|---|---|
| 1 testable from outside | yes | AC-1 to AC-5 are reachable with a fake `claude` binary: the run log entry, `factory step`'s exit code and stderr, `factory run`'s output |
| 2 one session's worth | yes | three small changes in `internal/runner/runner.go` (`claude`, `Step`, `Run`) and their tests |
| 3 scope in and out | yes | Scope lists in and out |
| 4 no open call | no | Notes, third bullet |
| 5 within the vision | yes | the runner and the run log are in scope; stopping `factory run` is the runner's own loop, not orchestration |

## Findings

- 4 no open call, Notes third bullet: "Whether an item stuck this way should read stuck at all in `factory status` ... is left to the plan", but BUG-012 is a bug, which goes straight to build with no plan session (`docs/process.md`, sf-plan is for items that are not a bug or chore), so the call is left to nobody and the build session would have to reopen it; the smallest rewrite is to decide it in the item: replace "is left to the plan" with "is not in scope: `factory status` is unchanged, stuck stays a run log outcome and `factory run`'s skip list", and add that line to Scope's "Not in scope".
