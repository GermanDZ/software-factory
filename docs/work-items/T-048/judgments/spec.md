---
judge: spec
verdict: fail
sha: 1d67ba1af8bd642f713228df6e0a1fdb7b394c9e
step_hash: 39a04210de02
release: v0.1.1-0.20261120180711-0577980bafec
model: opus
effort: medium
---

| Point | Holds | Where |
|---|---|---|
| 1 testable from outside | no | AC-3 |
| 2 one session's worth | yes | |
| 3 scope in and out | yes | |
| 4 no open call | no | AC-3; adapter `verify:` parsing |
| 5 within the vision | yes | M3 names "a verify skill runs the change end to end" |

## Findings

- 1 testable from outside, AC-3: `factory pr` already copies all of ship-notes.md except `## Not checked` into the body (internal/tools/pr.go:78-84), so "copies ship-notes' `## Verify` section into the pull request's body" holds on today's code and a test cannot tell the change apart; and "it prints `verify: not run`" does not say whether that is pr's stdout or the body. Rewrite: "the pull request's body has a `## Verify` section between `## Smoke` and `## Tests judge` holding ship-notes' `## Verify` text; with a `verify:` and no such section that section reads `verify: not run`; with no `verify:` it reads `verify: none declared`".
- 4 no open call, AC-3: whether a verify that reads `fail`, or `not run` with a `verify:` declared, makes the pull request a draft with a Not checked line (as D-033 §4 does for a failing or missing smoke) is left open, and the build would have to make that call. Record it in Notes as a drafted decision (agent's choice) and state the outcome in AC-3, e.g. "a `fail` or `not run` verify adds a Not checked line and makes the pull request a draft; `none declared` does neither".
- 4 no open call, Notes: what the adapter's parse does with a `verify:` that is absolute, holds `..`, or is empty is not said; `review:` (T-045) and `checks:` (T-044) both refuse such a path at parse. Add to the Notes' drafted decision that Parse refuses those as it does for `review:`, or say it does not and why.
