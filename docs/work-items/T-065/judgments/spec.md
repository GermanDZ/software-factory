---
judge: spec
verdict: pass
sha: 11771b90c6864b38c4dca1f85f63f8b2ede6da9c
---

| Point | Holds | Where |
|---|---|---|
| 1 testable from outside | yes | AC-1..AC-5 each check text in the rendered skill and brief of the item step, reached through `steps.Render` as `steps/steps_test.go:110` already does for T-003 AC-2; AC-5 adds `make check` passing |
| 2 one session's worth | yes | one step file, its regenerated skill and five tests; chore, built without a plan (`.claude/factory.yml:6`) |
| 3 scope in and out | yes | Scope names `steps/item.md`, the regenerated skill and `steps/steps_test.go`; leaves out `steps/judge-spec.md`, `steps/revise-item.md`, engine code and kaze-webapp's items |
| 4 no open call | yes | Notes draft the copy-vs-template-function call, the read-`skip_plan_kinds`-from-the-adapter call and the kind, each "(agent's choice)" with reasons |
| 5 within the vision | yes | changes a step's text only; aligns it with D-005 §3 and the vision's "Stopping for a human" out-of-scope line (`docs/vision.md:40`) |

## Findings

None. The item's facts hold on the base: `skip_plan_kinds` at `internal/adapter/adapter.go:33` and `.claude/factory.yml:6`, the smoke line run as written at `internal/tools/gate.go:178` with `FACTORY_ID` from `internal/tools/shell.go:36`, `Ctx` with no kind field at `steps/steps.go:126`, `ForgeRule` at `steps/steps.go:150`, step 5's "scope, safety or privacy" at `steps/item.md:64` and judgment line `steps/item.md:17`.
