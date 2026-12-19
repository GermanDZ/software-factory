---
judge: spec
verdict: pass
sha: fa724b2199997c69f66f23c12491b2cd11f6b5f6
step_hash: 95d10e9d3084
release: v0.3.1-0.20261218025413-5c8e2477e096
model: opus
effort: medium
---

| Point | Holds | Where |
|---|---|---|
| 1 testable from outside | yes | AC-1 a target's output and exit code; AC-2 a source test naming file and line; AC-3 files under `TMPDIR` and what another test reads; AC-4 and AC-5 `[tried]` for timing and `fseventsd` CPU, which no test can take reliably |
| 2 one session's worth | yes | Notes: a plan splits it into four stages (fixture and sharing, helpers, tests by package, measure and bound), each one build session |
| 3 scope in and out | yes | Scope names what changes; Not in scope names BUG-049, the engine's own git use, and `tools/bench`/`tools/judgeeval`; AC-5 no longer reaches into BUG-049 |
| 4 no open call | yes | Notes draft four decisions (how the churn is counted, the bound and its recorded fallback, cheap writable copies, `test-churn` outside `make check`); AC-1 now allows a higher bound only through a decision, matching the Notes |
| 5 within the vision | yes | test-only change, no engine check or gate added (D-001) |

The previous verdict's three findings are met: AC-5 dropped the `TMPDIR` clause; AC-2 names `internal/gitfixture`'s non-test files as the only code allowed to run `git init`/`git clone` and exempts `internal/gitfixture/built_test.go` and `internal/testgit/testgit_test.go`; AC-1's bound reads "a tenth … unless a decision records a higher figure and why". The cited lines hold: `claim.go:34`, `plugin.go:54`, `ownerjudge.go:21` and `parity.go:130` each run `git init --bare`, and `internal/gitfixture/gitfixture.go:121-122` runs `git init` without `--template=`.

A note for the plan, not a finding: the baseline AC-1 measures (counting in place, no sharing yet) counts only repositories the fixture materializes, so if the helpers still bypass the fixture at that stage the baseline undercounts and the tenth is stricter, not looser; the plan should say at which stage the baseline is taken.
