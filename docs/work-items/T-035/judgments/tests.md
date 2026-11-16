---
judge: tests
verdict: pass
sha: a81fa796d23f958143026fc8a7babed02596e195
---

## Criteria

Every criterion is red on the base (`factory evidence T-035` at a81fa79, On base at 85346ef, the merge base) and green at the head. AC-7's red reads `does not build` because `Result.Held` is new. Its third case would still fail as an assertion on the base: a ship that leaves its pull request open is run once and skipped here, where the base resumes it. Result lines come from `go test -count=1 -run 'MergeSelf|ThisRepository' ./cmd/factory ./internal/runner ./tools/process ./internal/state`, plus the evidence table's head column.

The only change since the last tests verdict (at 34639c8, fail) is `docs/architecture/scenarios.md:28`. The `shipped → done` edge now reads `owner merges, or sf-ship under merge: self`, which answers that verdict's one finding. No code or test changed, so the earlier review of each criterion stands: the tests run the built binary on fixture repositories with a fake `gh` that refuses unknown calls; `Runner.Run` runs with a fake `claude` that pushes a real merge to a bare origin; and AC-9 reads the checkout's real adapter and vision. The branch adds one decision, D-071, as a new file (`A docs/decisions/D-071.md`), and edits no accepted decision. The item's `status: in-progress` claims nothing.

| AC | Test (file:line) | Result line |
|----|------------------|-------------|
| AC-1 | `cmd/factory/mergeself_test.go:205`, `:226` | pass; `ok cmd/factory 23.606s`; On base red (fails) |
| AC-2 | `cmd/factory/mergeself_test.go:248`; `internal/runner/mergeself_test.go:60`, `:84` | pass; `ok internal/runner 4.787s`; On base red (fails) |
| AC-3 | `cmd/factory/mergeself_test.go:137` | pass; On base red (fails) |
| AC-4 | `cmd/factory/mergeself_test.go:108`, `:129` | pass; On base red (fails) |
| AC-5 | `cmd/factory/mergeself_test.go:169`, `:191`, `:238` | pass; On base red (fails) |
| AC-6 | `cmd/factory/mergeself_test.go:305`, `:325`, `:340`; `internal/runner/mergeself_test.go:198` | pass; On base red (fails) |
| AC-7 | `internal/runner/mergeself_test.go:147` | pass; On base red (does not build) |
| AC-8 | `cmd/factory/mergeself_test.go:265`; `internal/runner/mergeself_test.go:74` | pass; On base red (fails) |
| AC-9 | `tools/process/mergeself_test.go:15` | pass; `ok tools/process 2.286s`; On base red (fails) |
| smoke | `make smoke` | `smoke: pass` |

## Findings

- no findings
