---
judge: spec
verdict: pass
sha: ede3ff3c728c10eecaac1d66157df66b419c17f0
step_hash: 39a04210de02
release: v0.1.1-0.20261120170743-87e5f4066114
model: opus
effort: medium
---

| Point | Holds | Where |
|---|---|---|
| 1 testable from outside | yes | AC-1 to AC-3 |
| 2 one session's worth | yes | |
| 3 scope in and out | yes | |
| 4 no open call | yes | Notes (two draft decisions) |
| 5 within the vision | yes | |

The rewrite answers each of the last round's findings.

AC-3 now names `built`. That is the state the engine derives once the split deletes `tests.md`: `Engine.tested` (`internal/state/state.go:1014`) returns `Built` when there is no tests verdict at the head, before `roundsRoute` is read. So the rounds that sent the item to `needs-owner` no longer apply. This holds when every narrowed criterion is named by a test, which the fixture sets up.

The second draft decision now settles the two open points. It deletes `tests.md`, as D-017 §6 has a fix do. It files each later slice through `factory file` on its own `docs/<ID>-file` branch (D-035 §3), so the engine lists it at once.

AC-2 reads through `Engine.Item`'s `parked` case (`state.go:786`), which comes before every derived state. AC-1 is the brief's text for the owner judge's step, which is what Scope says the item changes. AC-2 and AC-3 check that a park and a split read through states the engine already derives, so the item adds no state, field or check (D-001). Nothing here touches the vision's scope, money, or a D-005 §3 case.

## Findings

None.
