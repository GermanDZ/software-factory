---
judge: spec
verdict: pass
sha: 0f43b3081af70fc9a53dd4ac1947d7e2249be75c
step_hash: 39a04210de02
release: v0.3.1-0.20261207173428-235417bb72f7
model: opus
effort: medium
---

| Point | Holds | Where |
|---|---|---|
| 1 testable from outside | yes | AC-1 to AC-4: exit codes, printed output, the origin's branches and the blobs of one commit, `status --all` rows, `--help` text, each on a fixture repository |
| 2 one session's worth | yes | one command over the dashboard's existing overrule body (`internal/dashboard/steer.go:217-259`), moved into `internal/tools` per the Notes' draft decision |
| 3 scope in and out | yes | Scope lists the command, its refusals, the help and the architecture view; leaves out a different overrule for accepted decisions, merging the branch and the owner judge |
| 4 no open call | yes | Notes draft the three calls (one shared overrule in `tools`, the `Accepted by` line, the branch name) as the agent's choice, for the build to write as proposed decisions |
| 5 within the vision | yes | vision's out-of-scope line: "The owner re-steers afterwards by superseding any decision"; D-054 §4, D-065 §2 and §4 |

## Findings

None. The pull request half of the Scope (forge `github`) has no criterion of its own; it reuses `tools.OpenPR`, which the dashboard already calls, and the fixture's forge `none` path is what AC-1 reaches, so it is not a gap that blocks planning or building.
