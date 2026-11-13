---
judge: tests
verdict: pass
sha: 57b7e6f69f019639ea2335662cde154f3b5b2031
---

## Criteria

| AC | Test (file:line) | Result line |
|----|------------------|-------------|
| AC-1 | `internal/runner/around_test.go:121` | evidence: pass; `ok internal/runner 43.325s`; On base: red (does not build). Without the before list the fake session runs detached with no branch, so the branch, origin-ref and brief assertions would fail too |
| AC-2 | `internal/runner/around_test.go:146`, `cmd/factory/around_test.go:82` | evidence: pass; `ok cmd/factory 195.566s`; On base: red (fails): the real binary's exit and stderr assertion fails on the base |
| AC-3 | `internal/runner/around_test.go:222` | evidence: pass; On base: red (does not build). The override tools write the order file, so it would not read `session gate evidence pr` without the runner |
| AC-4 | `internal/runner/around_test.go:241` | evidence: pass; On base: red (does not build) |
| AC-5 | `internal/runner/around_test.go:263` | evidence: pass (retry and advanced cases); On base: red (does not build) |
| AC-6 | `internal/runner/around_test.go:300` | evidence: pass; On base: red (does not build). It compares `runner.Report` over the written log with the same run without tools |
| AC-7 | `steps/steps_test.go:395` | evidence: pass; `ok steps 0.175s`; On base: red (does not build). It now also asserts that `gate` is accepted. Without 186b819's `!Args().Known` (gate gained `--base` from the merged T-025), the test would fail there |
| AC-8 | `cmd/factory/around_test.go:51` | evidence: pass; On base: red (fails) |
| smoke | `make smoke` | `smoke: pass` (also gate.md `## Smoke` at 186b819: pass) |

Since the last verdict at 237686e, the branch merged origin/main (T-025's `gate --base`, T-027) and committed 186b819, which changes only `tools.ItemTool`. `go test -count=1 ./steps ./internal/tools ./internal/runner ./cmd/factory` passes on all four packages. The only decision change is the added D-047, `proposed`. The item's status is `in-progress`. The views still describe ItemTool correctly: it refuses `next-id` and `new`.

## Findings

- no findings
