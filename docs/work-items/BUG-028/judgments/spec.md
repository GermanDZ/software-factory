---
judge: spec
verdict: pass
sha: 78be2171c6b694f98b4a21803fb362fbe6601b1c
step_hash: 39a04210de02
release: v0.3.1-0.20261207173428-235417bb72f7
model: opus
effort: medium
---

| Point | Holds | Where |
|---|---|---|
| 1 testable from outside | yes | AC-1..AC-4 each read a command's output (table, `--json`, `state`, `brief`) or a recording fake `gh` on PATH, on a fixture repository with `forge: none` |
| 2 one session's worth | yes | one change at `newEngine` (`cmd/factory/internal/cli/cli.go:1077-1081`) plus command tests beside `statustest` |
| 3 scope in and out | yes | Scope names forge none's change and keeps forge github's failing-lookup note, `--offline`, review threads and done/merged/stale reading unchanged |
| 4 no open call | yes | Notes draft the decision (nil `PRLookup` under forge none, agent's choice) with reasons, and settle `internal/tools/replies.go:136` |
| 5 within the vision | yes | vision.md names plain git with no forge as a supported forge; the fix keeps state derived from the repository |

## Findings

None. The cited code matches: `newEngine` passes `state.GitHubPR` whenever not offline (cli.go:1079), the item note at `internal/state/state.go:963`, the decision note at `internal/state/decisions.go:139-140`, and the `noForge` case before the `e.LookupPR == nil` case in the done switch (state.go:995-1002).
