---
judge: spec
verdict: pass
sha: 86839da61ef215ad69c5100d707c41957017a8d5
---

| Point | Holds | Where |
|---|---|---|
| 1 testable from outside | yes | AC-1 counts `git` processes through a logging wrapper on `PATH` against a baseline constant naming `origin/main`'s sha, and compares output to a golden file; `status` and `next` with `--offline` and no run log print no time-dependent column values (`cmd/factory/main.go:747`, `internal/runner/start.go:75`); AC-2 is `go test -list`, `-v` and `git grep` output; AC-3 is `make check` |
| 2 one session's worth | yes | one change, batched git reads in `internal/state` and `internal/adapter`; the in-process change is split off to a later item in Notes |
| 3 scope in and out | yes | Scope, and "Not part of this item" |
| 4 no open call | yes | Notes draft the split, one `cat-file --batch` per engine with no cross-command cache, the relative bound and its fallback decision, and where the baseline, golden file and timings go |
| 5 within the vision | yes | the engine is in scope (vision.md "In scope") |

## Findings

None: the previous verdict's four findings (chore with no plan, calls left to a plan, AC-1's "same output as what", AC-4's unreachable naming clause) are each fixed in this revision.
