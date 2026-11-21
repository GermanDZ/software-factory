---
judge: tests
verdict: pass
sha: ce5941510f8db72c87eb5c24e1e618fcab750b3a
step_hash: 3a0a46bb10a8
release: v0.1.1-0.20261120201953-a5c0a13273ca
model: opus
effort: medium
---

## Criteria

| AC | Test (file:line) | Result line |
|----|------------------|-------------|
| AC-1 | `cmd/factory/statustest/flaky_test.go:23` (`TestBuildFlakyAndPropertyTests/T-052 AC-1: …`) | `--- PASS` (0.47s); `ok github.com/GermanDZ/software-factory/cmd/factory/statustest 1.113s`; On base: red (fails) |
| AC-2 | `cmd/factory/statustest/flaky_test.go:35` (`TestBuildFlakyAndPropertyTests/T-052 AC-2: …`) | `--- PASS` (0.11s); `ok github.com/GermanDZ/software-factory/cmd/factory/statustest 1.113s`; On base: red (fails), the base's six judgment bullets have no property-test line |
| smoke | `make smoke` | `smoke: pass`. Run with the judge session's `GIT_CONFIG_COUNT`/`KEY_n`/`VALUE_n` (`remote.origin.pushurl` set to `no-push`) unset, because that environment reaches the smoke's own temporary repository and fails its push with `Error 128`. That is the session's sandbox and not the branch |

Both tests run `factory brief T-1 --step build` through the command (`readFirstBrief`) on a fixture repository. They assert on the rendered step and on the judgment list that the brief prints under `## What good looks like`, not on `Render`'s output. They fail on the base with the branch's test file laid over it, so neither passes without the change. AC-1 also checks that `{{.Items}}/{{.ID}}` renders to `docs/work-items/T-1/ship-notes.md`.

## Review rules

| Rule | Holds |
|------|-------|
| R-2 | held. `steps/build.md` and `skills/sf-build/SKILL.md` change together, and `go test ./steps` passes (no drift). There is no literal `{{` in the step. `{{.Items}}` and `{{.ID}}` are existing `steps.Ctx` fields. The judgment list has 7 bullets. AC-2 reads the judgment from the brief's `What good looks like`, not from `Render` |
| R-3 | partly: the test is in `statustest` (where the brief tests live) and calls `t.Parallel()` first, but its helper `buildBriefParts` is not named with the file's prefix (`flaky…`); see the Nit below |

The docs are not stale: `docs/gotchas.md` gains the "Writing tests" line that the scope names. The item's `status: in-progress` claims no more than the tests show. No decision is edited.

## Findings

- Nit: cmd/factory/statustest/flaky_test.go:11: the helper `buildBriefParts` is not named for its file (`flaky_test.go`), which R-3 asks for so that parallel branches compile together; rename it, for example to `flakyBuildBrief`.
