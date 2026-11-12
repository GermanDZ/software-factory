---
judge: spec
verdict: pass
sha: 90d97daf1d95eefd926574076a057e399409b50f
---

| Point | Holds | Where |
|---|---|---|
| 1 testable from outside | yes | AC-1 to AC-3: the body `factory pr` writes, read from a fake forge or from `shipped.md` with forge none; AC-2 now names both texts (no decision changed, the repository declares no decisions) |
| 2 one session's worth | yes | one more body section in `internal/tools/pr.go` beside `## Tests judge`, from one `git diff --name-status`; AC-3 adds nothing to `Draft` |
| 3 scope in and out | yes | Scope's bullets; the last names what is left out (accepting a decision, a model's summary, drafting for a proposed decision, the one-file form) |
| 4 no open call | yes | Notes draft the diff's base side (`base...head`, as `state.Engine.hasWork`), `A` and `M` only, and the one-file `decisions` form (lists nothing, says the form is not read), each as agent's choice |
| 5 within the vision | yes | the pr tool, GitHub and forge none (vision "In scope"); derived, ungraded, blocks nothing (D-001, D-005 §4, D-029 §6) |

The previous verdict's three findings are answered: AC-2 splits the two "none" texts, Scope's first bullet fixes the merge-base diff and the `A`/`M` entries, and the Notes draft the one-file form. Every decision under `docs/decisions/` carries a `**status**` line, so AC-1's status and AC-3's proposed split can be read from each file.
