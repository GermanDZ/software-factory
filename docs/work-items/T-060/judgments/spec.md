---
judge: spec
verdict: pass
sha: d4143387a8ba3a3fc4d9bf28a0a37cd0541b83b6
---

| Point | Holds | Where |
|---|---|---|
| 1 testable from outside | yes | |
| 2 one session's worth | yes | |
| 3 scope in and out | yes | |
| 4 no open call | yes | |
| 5 within the vision | yes | |

The last verdict's findings are fixed. Notes now decide that the variables the tool override lines read (`FAKE_DIR`, `FAIL_GATE`, `FAIL_EVIDENCE`, and the `claim` line at `around_test.go:177`) are written into the lines as literals, with no engine change. The adopt tests keep `PATH`, `ADOPT_OUT` and `ADOPT_MODE` as `t.Setenv` calls and stay serial, and AC-3 exempts them by name. The second Scope bullet and AC-2 say that the field reaches only the `claude` child, not the tools (`childEnv`), `shellIn`, `gh` or `git`. I checked the variables in the third Scope bullet against the code: `ARGV` and `Q` (`mergeself_test.go:29`, `:153`) are read only by the fake claude, and `newPaced` (`pace_test.go:55`) sets the `FACTORY_*` variables, which are out of scope, alongside the `FAKE_*` ones it moves. AC-5's `[tried]` mark fits D-085 because the time depends on the hardware. A small drift for the plan: `Runner` starts claude at `runner.go:1091` now, not `:1070`.
