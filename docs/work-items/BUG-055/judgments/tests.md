---
judge: tests
verdict: pass
sha: 3bba1c794bd1189a9f32b2541ae9a580b4a90e68
step_hash: 5def8a236b95
release: v0.4.2-0.20261228125553-74026a66532a
model: opus
effort: medium
---

## Criteria

| AC | Test (file:line) | Result |
|----|------------------|--------|
| AC-1 | internal/runner/held_test.go:286 | pass at the head; red on the base by assertion (`0 sessions, want 1`, and the held line printed); mutants 8/19 |
| AC-2 | internal/runner/held_test.go:318 | pass at the head; red on the base by assertion (`BUG-1 is held by pid 37088, a live factory run in this clone; no session started`); mutants 4/19 |
| AC-3 | internal/runner/held_test.go:331 | pass at the head; red on the base by assertion (`the done BUG-1 is said to be held`); mutants 2/19 |
| AC-4 | cmd/factory/sessiontest/runtmp_test.go:261 | pass at the head; red on the base by assertion (`a killed run's cache whose pid another process took, is still there`); mutants 7/19 |
| AC-5 | internal/dashboard/dashboard_test.go:241 | pass at the head; red on the base by assertion (T-2 listed under running, no orphan on the timeline); mutants 4/19 |
| smoke | `make smoke` | `smoke: pass` |

`factory evidence BUG-055` gave no table: it was still running its mutants when this session's time limit stopped it after 20 minutes. The results above are the judge's own runs, `go test -count=1 -v -run` on the tests named. The base column is a scratch copy of the merge-base with the branch's test files laid over it, without `internal/runner/procstart_test.go`, which calls symbols the base lacks. The mutants are the 19 of `tools/mutants -max 60` (38 written) in the shared, macOS-built and non-Linux lines: every one but those in `procstart_linux.go` and `procstart_other.go`, which this machine does not build. Only the five criteria's tests ran against them.

Seven of the 19 survive all five criteria. Reading them: 031 (a gone pid read as live) is behaviour the base had, asserted by `TestProcessStart` and T-033 AC-1; 029, 034, 035 and 036 differ only for pid 0, pid 1 or a name with no number; 002 and 004 differ only when the sysctl fails or answers for another pid. None shows a criterion's assertion to be empty.

The tests reach the system: a real `sleep` as the other process, a run log on disk, the fake `claude`'s session count, the built binary for AC-4 and `/api/state` through the handler for AC-5.

## Checks changed

| Path | Named by |
|------|----------|
| `go.mod` | D-266 §4: `golang.org/x/sys` v0.48.0 goes from indirect to direct, same version, `go.sum` unchanged; the reason holds |

## Earlier findings

| Finding (round's sha) | Now |
|-----------------------|-----|
| Not checked, Important: on Linux a clock set forward under a live run makes it read as gone (ship-notes) | left: no commit since changed `internal/runner/procstart_linux.go`; D-266's Consequences state it and the owner judge accepted it |
| Not checked, Nit: the Linux reader was compiled and vetted, not run (ship-notes) | left: no commit since changed it; `GOOS=linux go vet ./internal/runner` is clean here, and this machine is macOS too |

There is no earlier tests verdict on this branch.

## Review rules

| Rule | Holds |
|------|-------|
| R-3 | held: the AC-4 test is in `sessiontest`, calls `t.Parallel()`, adds no shared helper |
| R-4 | held: the new code under `internal/runner` prints through `r.logf`, reads no environment variable and starts no child |

## Documents

D-194 and D-241 gain only a `Superseded in part by` line; D-266 supersedes them and is accepted. The process and logical views, scenarios BUG-039, BUG-049 and T-033, and the gotchas state the new rule. The item's status is `in-progress`, no more than the tests show.

## Findings

- no findings
