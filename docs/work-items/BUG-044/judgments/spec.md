---
judge: spec
verdict: pass
sha: fcd9a2435188f175406210cb24df397f30adad8e
step_hash: 39a04210de02
release: v0.3.1-0.20261209132903-0fa239a69517
model: opus
effort: medium
---

| Point | Holds | Where |
|---|---|---|
| 1 testable from outside | yes | AC-1 to AC-3 name the error, turns and cost a fake session returns and what the run log line's `tools` list shows; ship lists `after: [gate, pr, merge]` and no before tools (`steps/ship.md:11`), so AC-1's empty list is reachable |
| 2 one session's worth | yes | one test before `r.runTools(id, st.After)` in `internal/runner/runner.go` and its tests |
| 3 scope in and out | yes | Scope: sessions ended in an `*APIError` after at most one turn and zero cost in; `session.timeout` (T-110) out |
| 4 no open call | yes | Notes' draft decision defines "never ran" and says it is narrower than `runner.IsRefused` (`internal/runner/report.go:86-93`, D-051 §2), so AC-3's 4-turn 429 runs its tools; the earlier finding is fixed, and Why and Notes agree on 46 |
| 5 within the vision | yes | an engine runner fix within M2; adds no check or gate (D-001) |
