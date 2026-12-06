---
judge: spec
verdict: pass
sha: c26ae1e8efbbf7789d947b14d19136ac1d57417d
step_hash: 39a04210de02
release: v0.2.1-0.20261206131317-2080dfd5f890
model: opus
effort: medium
---

| Point | Holds | Where |
|---|---|---|
| 1 testable from outside | yes | AC-1 to AC-3 are `factory decisions` output and exit codes on fixture repositories with dated verdict commits; AC-4 is the page and `/api/state` (`internal/dashboard/dashboard.go:51`) answered with and without `?since=` |
| 2 one session's worth | yes | one shared reader, one read-only command, one dashboard change; a plan can stage reader+command, then dashboard |
| 3 scope in and out | yes | Scope's in and out lists; item verdicts, remembering the last look and the verdict format are out |
| 4 no open call | yes | Notes draft the date source and its fallback, `--since` exclusive, `person` listed, item verdicts kept unchanged, the reader leaving `internal/dashboard`; the last verdict's two findings are answered in AC-1, AC-4 and Notes |
| 5 within the vision | yes | read-only over git; the dashboard stays local and stateless (D-064, vision.md Out of scope) |

The last verdict's findings (`person` verdicts, the item owner verdicts on the page) are both closed: AC-1 names `accept`, `supersede` or `person`, and AC-4 keeps the item verdicts below the decisions, unsorted and unfiltered, with both calls drafted in Notes.
