---
judge: spec
verdict: pass
sha: e86a810ef303f39d4f74919887c7d951c1c8541c
step_hash: 39a04210de02
release: v0.2.1-0.20261206112256-123946df34f7
model: opus
effort: medium
---

| Point | Holds | Where |
|---|---|---|
| 1 testable from outside | yes | AC-1 and AC-2 read `factory status` table and `--json` output on fixture repositories whose commit dates a test sets; AC-3 reads the dashboard's JSON and its server-rendered page (`internal/dashboard/page.html` is a Go template, so a `GET` reaches the age); AC-4 reads `docs/vision.md`'s measures table, as `tools/process` tests already read the vision |
| 2 one session's worth | yes | four small changes over `cmd/factory/internal/cli`, `internal/state` (the moment read from git), `internal/dashboard` and the vision; a plan can stage status before the dashboard |
| 3 scope in and out | yes | Scope names the two moments, the two views and the measure; Not changed names row order of non-person rows, closing a try (T-037), routing and any flag past the target (D-001) |
| 4 no open call | yes | the target age is an owner question routed through a proposed decision to the owner judge (D-054 §1, §2: a success measure is the owner judge's), with a recommendation of 7 days; commit dates, the `waiting: <N>d` detail, the sort and leaving `needs-owner` out are drafted in Notes |
| 5 within the vision | yes | shows an age and nothing more; changes a measure's target, which the item routes as D-054 §2 requires |

## Findings

None. A note for the plan, not a finding: `needs-person` rows can be decisions (`D-NNN` with a person verdict under `docs/decisions/judgments/`) as well as items; the Scope's rule ("from the commit that wrote the owner verdict the engine reads") covers both, and the plan should age both though AC-2 names an item.
