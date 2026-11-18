---
judge: spec
verdict: pass
sha: 340170175cd342c2e281578723d7734d4bec8520
---

| Point | Holds | Where |
|---|---|---|
| 1 testable from outside | yes | AC-1 to AC-7 each reach a fake `claude` on `PATH`, a bare origin, a fake forge, the run log or `factory brief`. AC-1 names only `factory step` and `factory run`; Scope also puts `factory file` and `factory retro` sessions (`runner.go:959`, `retro.go:71`) under the same rule, so the plan should let AC-1's test cover them too, since `adopt` and `inception` share `runner.claude` and stay excepted |
| 2 one session's worth | yes | large, but the Notes' split (ship's AC-5 and its part of AC-6 to a follow-up) and the per-step after lists let a plan stage it |
| 3 scope in and out | yes | covers `step`, `run`, `file`, `retro`; adopt a named exception, inception an owner question with a recommendation; hand-run skills, dashboard, the engine's read-only forge calls and OS sandboxing out |
| 4 no open call | yes | the last verdict's three findings are fixed: push timing kept (AC-3, D-024 §4, D-042 §4), claims move to `before:` (AC-4), thread replies become a file and a `replies` tool (AC-7); the mechanism, `--allow-cmd gh`, a failed push, adopt and merge are draft decisions in Notes |
| 5 within the vision | yes | how the runner starts sessions; no check or grade added (D-001) |
