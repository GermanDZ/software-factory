---
judge: tests
verdict: pass
sha: 237686e426d358d922ad25fc39bcca7f6b02af48
---

## Criteria

| AC | Test (file:line) | Result line |
|----|------------------|-------------|
| AC-1 | `internal/runner/around_test.go:121` | `--- PASS: TestBeforeTools/T-014_AC-1…` (`ok internal/runner 15.189s`); On base: red (does not build). Without the before list the fake session runs detached with no branch, so the branch, origin-ref and brief assertions would fail too |
| AC-2 | `internal/runner/around_test.go:146`, `cmd/factory/around_test.go:82` | `--- PASS: TestBeforeTools/T-014_AC-2…`; `cmd/factory` evidence: pass; On base: red (fails). The real binary exits non-zero with `factory: tool claim: exit status 3: nope` on stderr and one stuck, 0-turn log line |
| AC-3 | `internal/runner/around_test.go:222` | `--- PASS: TestAfterTools/T-014_AC-3…`; On base: red (does not build). The order file is written by the override tools, so `session gate evidence pr` would not appear without the runner |
| AC-4 | `internal/runner/around_test.go:241` | `--- PASS: TestAfterTools/T-014_AC-4…`; On base: red (does not build). The progress output asserted is `Runner.Out`, which `factory step` sets to stderr (`cmd/factory/main.go:74`) |
| AC-5 | `internal/runner/around_test.go:263` | `--- PASS: TestAfterTools/T-014_AC-5…/retry` and `…/advanced`; On base: red (does not build) |
| AC-6 | `internal/runner/around_test.go:300` | `--- PASS: TestAfterTools/T-014_AC-6…`; On base: red (does not build). It compares against the same run without tools, through `runner.Report` over the written log |
| AC-7 | `steps/steps_test.go:395` | `--- PASS: TestStepToolsAreKnown/T-014_AC-7…` (`ok steps 0.334s`); On base: red (does not build) |
| AC-8 | `cmd/factory/around_test.go:51` | evidence: pass; On base: red (fails). The real binary on a ready feature claims before the plan session, the prompt shows the branch, and `skills/sf-plan/SKILL.md` holds `factory claim $0` |
| smoke | `make smoke` | `smoke: pass` |

`go test -count=1 ./internal/runner`: `ok … 66.668s`. An earlier run of the same package sat idle past its 10m timeout with no child process while the machine's load average was about 32. Rerun on its own, it passed, so this verdict does not hold it against the branch.

Docs: the logical, process, development and physical views, scenarios, design.md and gotchas now describe the built behaviour, with no T-014 "planned" wording left. The only decision change adds D-047, as `proposed`. The item's status is `in-progress`. The plan puts every AC-n in a stage, cites facts as file:line and asks the owner nothing.

## Findings

- no findings
