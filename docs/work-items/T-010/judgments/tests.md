---
judge: tests
verdict: pass
sha: 45d6acfe691e4835569f66e136fe9daaa85cf26e
---

## Criteria

| AC | Test (file:line) | Result line |
|----|------------------|-------------|
| AC-1 | `cmd/factory/models_test.go:86` (`TestModelOverrides`: the built binary with `--config` adapter `models: {build: {model: sonnet, effort: low}}`; reads `brief --json` stdout and the fake claude's argv) | `--- PASS: TestModelOverrides (6.45s)`; `ok github.com/GermanDZ/software-factory/cmd/factory 11.339s`; on base: red (fails: `--model "opus", want "sonnet"`) |
| AC-2 | `cmd/factory/models_test.go:124` (`TestJudgesAreNeverWeaker`: `factory step` and `factory run` exit non-zero naming judge-tests, sonnet, build, opus; no args file, no worktrees dir); `steps/order_test.go:11` (`TestCheckOrder`, the step half, steps built in code) | `--- PASS: TestJudgesAreNeverWeaker (4.11s)`; `ok github.com/GermanDZ/software-factory/steps 0.197s`; on base: red (fails: step and run "succeeded"; steps: does not build, `CheckOrder` undefined) |
| AC-3 | `internal/runner/models_test.go:57` (`TestTheLogRecordsModelAndEffort`: reads every line of the real `runs.jsonl` after two `r.Step` attempts and one `r.File`, with and without an override) | `ok github.com/GermanDZ/software-factory/internal/runner 44.434s`; on base: red (does not build: `Entry` has no `Effort`; the assertion on `"effort":"` in each raw line would fail on the base's log too, which writes no such key) |
| smoke | `make smoke` | `smoke: pass` |

## Findings

- no findings
