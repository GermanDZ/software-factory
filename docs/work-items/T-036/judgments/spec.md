---
judge: spec
verdict: pass
sha: f44ddee65096bdcf59a1e12ea2a6a3ff93fde99d
---

| Point | Holds | Where |
|---|---|---|
| 1 testable from outside | yes | AC-1 to AC-5: `factory adopt`'s output and exit code, the pushed branch and pull request, the run log entry, `factory status --base`, `factory adopt --brief` |
| 2 one session's worth | yes | the Notes' size line splits it into AC-1, AC-2, AC-5 and AC-3, AC-4 |
| 3 scope in and out | yes | Scope's list and its "Not in scope" line |
| 4 no open call | yes | Notes: routing on both paths, `commands.worktree` contract, privacy, safety, branch name, local clone, `--base` flag, person-accepted criteria, the vision measure |
| 5 within the vision | yes | M2 adoption; the PR adds the adapter, the repository's own scripts, items and decisions, no copy of the process; the measure change is a drafted decision the owner judge takes (D-054 §2) |

The earlier findings are answered: AC-4 names the state and next step it expects (`ready`, next `sf-judge-spec`) and the Notes write the whole path a Notes question takes to the owner judge; AC-2 fixes each command to `scripts/<name>` with arguments, so the file check names one file per command. The engine supports both: `work item does not parse` is a status note (`internal/state/state.go:500`), and judges default to all four when an adapter names none (`internal/adapter/adapter.go:269`), so the fake adapter's item reads next `sf-judge-spec` and its proposed decision next `sf-judge-owner`.
