---
judge: tests
verdict: fail
sha: 34639c812d755d54cdc6af5b0d4db3e66301493f
---

## Criteria

Every criterion is red on the base (`factory evidence T-035`, On base at 85346ef). AC-7's red reads `does not build` (`Result.Held` is new), but its third case, a ship left open run once and skipped, would fail as an assertion on the base, which resumes it. Result lines are from `go test -count=1 -run 'MergeSelf|ThisRepository' -v` on the four packages. The evidence table's head column read `fail` for AC-2, AC-6, AC-7 and AC-8 because `internal/runner` failed as a package on `TestFactoryRunWaitsOnA429` (T-032 AC-2, the `resets 8am` case, `Reset` nil) in two runs at 08:11 to 08:13 CET. That test passes alone at 08:15 and on `origin/main`, and the whole package passed when run again (`ok internal/runner 77.300s`). The branch does not touch `pace.go`, so this reads as a time-of-day flake in T-032's test near the 8am reset, not a T-035 failure.

| AC | Test (file:line) | Result line |
|----|------------------|-------------|
| AC-1 | `cmd/factory/mergeself_test.go:205`, `:226` | `--- PASS` both; `ok cmd/factory 23.232s` |
| AC-2 | `cmd/factory/mergeself_test.go:248`; `internal/runner/mergeself_test.go:60`, `:84` | `--- PASS` all three; `ok internal/runner 4.272s` |
| AC-3 | `cmd/factory/mergeself_test.go:137` | `--- PASS` |
| AC-4 | `cmd/factory/mergeself_test.go:108`, `:129` | `--- PASS` both |
| AC-5 | `cmd/factory/mergeself_test.go:169`, `:191`, `:238` | `--- PASS` all three |
| AC-6 | `cmd/factory/mergeself_test.go:305`, `:325`, `:340`; `internal/runner/mergeself_test.go:198` | `--- PASS` all four |
| AC-7 | `internal/runner/mergeself_test.go:147` | `--- PASS (2.96s)` |
| AC-8 | `cmd/factory/mergeself_test.go:265`; `internal/runner/mergeself_test.go:74` | `--- PASS` both |
| AC-9 | `tools/process/mergeself_test.go:15` | `--- PASS`; `ok tools/process 2.041s` |
| smoke | `make smoke` | `smoke: pass` |

The tests reach the system: the built binary on fixture repositories with a fake `gh` that refuses unknown calls, `Runner.Run` with a fake `claude` that pushes a real merge to a bare origin, and the checkout's real adapter and vision. The decision added, D-071, is a new file, and no accepted decision is edited. The item's `status: in-progress` claims nothing.

## Findings

- docs/architecture/scenarios.md:28: the state diagram still labels `shipped → done` as `owner merges`, which is stale now that this repository is `merge: self` and the item's Scope names the scenarios "where they show the merge"; relabel the edge `owner merges, or sf-ship under merge: self` (or add a `SH -->|sf-ship, merge: self| DN` edge).
