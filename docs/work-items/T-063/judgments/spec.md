---
judge: spec
verdict: pass
sha: 24c37731c42f71cf11186eba52da6b43bf4a0573
---

| Point | Holds | Where |
|---|---|---|
| 1 testable from outside | yes | AC-1 and AC-2 are a grep of `docs/gotchas.md` and the bullet's text; AC-3 is a diff listing and `make check` |
| 2 one session's worth | yes | one bullet in `docs/gotchas.md` |
| 3 scope in and out | yes | Scope names the bullet; leaves out code, an engine warning and the plugin lookup |
| 4 no open call | yes | the documentation-not-warning call is drafted in Notes; AC-1 now names both sources (plugin lookup in `withPlugin`, `cmd/factory/main.go:473`; embedded steps, `steps/steps.go:23`), as D-014's Consequences says |
| 5 within the vision | yes | documentation only; no engine check (D-001, D-005) |

## Findings

None. The earlier finding (two sources of steps) is answered in AC-1 and Why.
