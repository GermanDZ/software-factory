---
judge: tests
verdict: pass
sha: f234a54b468878cb81674aec25eeff45a97ccc41
---

## Criteria

| AC | Test (file:line) | Result line |
|----|------------------|-------------|
| AC-1 | `cmd/factory/models_test.go:86` (`TestModelOverrides`: the built binary with a `--config` adapter that differs from the base's in `models: {build: {model: sonnet, effort: low}}`; reads `brief --json` stdout and the fake claude's argv after `factory step BUG-1`) | `--- PASS: TestModelOverrides (2.81s)`; `ok github.com/GermanDZ/software-factory/cmd/factory 5.186s`; on base: red (fails) |
| AC-2 | `cmd/factory/models_test.go:124` (`TestJudgesAreNeverWeaker`: `factory step` and `factory run` exit non-zero, stderr names judge-tests, sonnet, build, opus, no claude argv file, no worktrees dir); `steps/order_test.go:11` (`TestCheckOrder`, the step half, steps built in code) | `--- PASS: TestJudgesAreNeverWeaker (2.04s)`; `ok github.com/GermanDZ/software-factory/steps 0.236s`; on base: red (fails) |
| AC-3 | `internal/runner/models_test.go:57` (`TestTheLogRecordsModelAndEffort`: reads every raw line of the real `runs.jsonl` after two `r.Step` attempts, with and without an override, and one `r.File`) | `ok github.com/GermanDZ/software-factory/internal/runner 2.634s`; on base: red (does not build: `Entry` has no `Effort`; the raw-line check for `"effort":"` would fail on the base's log too, which writes no such key) |
| smoke | `make smoke` at f234a54 | `smoke: pass` |

The one commit outside `docs/work-items` since the last verdict (0eea256) adds `judges: [questions, tests]` to both models test adapters, so a ready bug goes to `sf-build` rather than main's spec judge; the assertions are unchanged. Docs (logical, process and scenario views, design.md, gotchas, examples, the inception template) describe the code as built; D-040 is new and proposed; the item reads `in-progress`.

## Findings

- no findings
