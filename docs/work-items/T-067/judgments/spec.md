---
judge: spec
verdict: pass
sha: 5ef922e2935d1ee60fe17421e319a9dc56327ff7
---

| Point | Holds | Where |
|---|---|---|
| 1 testable from outside | yes | AC-1 (process counts from a logging `git` wrapper against a baseline constant), AC-2 and AC-3 (golden outputs of `status`, `next`, `brief`), AC-4 (`go test -list`, `git grep`, `make check`) |
| 2 one session's worth | yes | one function, `Engine.overlayBranches` (`internal/state/state.go:340`), one fixture, one view line |
| 3 scope in and out | yes | Scope and "Not part of this item" (cache, pruning merged branches, `gh`, other per-branch calls) |
| 4 no open call | yes | Notes draft the broken-note path on equal blobs (held by AC-3, left out of AC-2's goldens with the reason), the `info` comparison, the whole-segment id rule and the deeper `<ID>.md` path, and AC-1's lower-than-baseline measure |
| 5 within the vision | yes | engine speed only; no judging, no new check or gate (vision "In scope": the engine) |

## Findings

None: the earlier finding (the broken item's note on equal blobs with a different merge-base blob) is now a Notes draft decision, the Scope bullet names the exception, and AC-3 holds the case with its expected note.
