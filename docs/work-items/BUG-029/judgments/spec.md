---
judge: spec
verdict: pass
sha: 7e2a1ed4416b3f0f29e8532445c30862b4f366fb
step_hash: 39a04210de02
release: v0.3.1-0.20261207173428-235417bb72f7
model: opus
effort: medium
---

| Point | Holds | Where |
|---|---|---|
| 1 testable from outside | yes | AC-1, AC-2 and AC-3 each run `factory decisions` on a fixture repository and read its stdout and exit code; all three fail on the base, where `decisionsCmd` (cmd/factory/internal/cli/cli.go:1212-1229) prints nothing for an empty list |
| 2 one session's worth | yes | one text-mode branch in `decisionsCmd` and a read of `e.Decisions` through `decisionOf`; three fixture tests in T-092's pattern |
| 3 scope in and out | yes | Scope lists what is in, and leaves out `--json`, a non-empty list, J-10.owner.1's run and the dashboard |
| 4 no open call | yes | Notes draft three agent's-choice decisions: the source of the proposed lines (`decisionOf`, whatever the adapter runs), stdout in text mode only, and proposed lines only under an empty list; wording is left to the build with a suggestion |
| 5 within the vision | yes | a message on an existing M2 command's empty output; nothing touches vision.md's scope |

## Findings

None.
