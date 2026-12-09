---
judge: spec
verdict: fail
sha: 297b70b8f624993718c2721648d2216cb289f199
step_hash: 39a04210de02
release: v0.3.1-0.20261209132903-0fa239a69517
model: opus
effort: medium
---

| Point | Holds | Where |
|---|---|---|
| 1 testable from outside | yes | AC-1, AC-2: a second `factory run`'s output and the run log, on a fixture repository |
| 2 one session's worth | yes | one change to how `factory run` picks, plus the tip on the stuck line |
| 3 scope in and out | yes | Scope: in, the skip across runs; out, the number of retries |
| 4 no open call | no | Scope, Notes: an item stuck with no branch, and stuck lines without a tip |
| 5 within the vision | yes | pacing within `factory run`, M2 |

## Findings

- 4 no open call, Scope and AC-2: the rule keys on "its branch tip unchanged", but an item can end stuck with no branch: a ready item whose before tool (the claim) failed is logged `stuck` before any branch exists (`internal/runner/runner.go:884`, D-047 §2, and the `around_test.go` case whose error names "claimed"). Nothing says whether such an item is skipped on the next run, nor what change brings it back; add to the Notes a drafted call (for example: with no branch, the item file's blob on the base stands in for the tip, so an edit to the item on the base brings it back) and an AC-3 that names it from outside: "AC-3 After a `factory run` that logged ready item Y `stuck` with no branch, a second `factory run` starts no session on Y until <the change the call names>."
- 4 no open call, Notes: the draft decision says "the stuck line records the tip it stuck at", but run log lines written before this fix carry no tip (`Entry`, `internal/runner/runner.go:179`). Say in the Notes whether a last `stuck` line with no tip skips the item or not (the smallest call: it does not, so the old log changes nothing), so the build does not have to decide it.
- 4 no open call, Why: the line references are stale since BUG-039 merged: the `skip` map is made at `internal/runner/runner.go:705` and set at `:884` and `:891`, not `:664`, `:824` and `:831`, and `:950` is now `leaveHeld`; update them so the build reads the right lines.
