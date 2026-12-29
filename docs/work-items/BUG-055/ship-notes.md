# BUG-055: ship notes

## Summary

A pid now counts as the run that wrote it only when its process started no more than a minute after the hold's start line, or the cache directory's modification time (D-266). `factory run`, `factory step`, the dashboard's running list and the sweep of `factory-gocache-<pid>` use that rule, and a done item is no longer reported as held.

origin/main was merged cleanly. The tests judge passed the branch at 3bba1c7 with no findings, and no commit outside `docs/work-items` since then is the branch's own, so neither the acceptance reviewer nor `/code-review` ran in the ship.

`go.mod` moves `golang.org/x/sys` from indirect to direct at the same version (D-266 §4). The tests verdict lists it under Checks changed.

## Test plan

- The tests judge ran the five criteria's tests at 3bba1c7 (all pass, each red on the base) and `make smoke`.
- After the merge: `go test -count=1 ./tools/process` passes. The full gate and smoke are the runner's `gate`.

## Owed checks

None: no criterion is marked `[tried]`. The behaviour a user sees (AC-1 to AC-3, AC-5) is covered by tests that run real processes. The Linux run owed is under Not checked.

## Not checked

- Important: on Linux, a wall clock set forward by more than a minute while a run is alive (a paused virtual machine, a late first time sync) makes the live run read as gone, so a second `factory run` in that clone could start a second session on its item and remove its cache (`internal/runner/procstart_linux.go`, found by code review). Left, not fixed: the fix records the process's boot id and ticks in the start line and beside the cache, a new run log field, and the item's Notes rejected recording the start. D-266's Consequences state the limit for the owner judge; it was read from how `btime` is computed, not reproduced.
- Nit: the Linux reader of a process's start time was compiled and vetted (`GOOS=linux go vet ./internal/runner`) but not run: this machine is macOS with no container runtime. `TestProcessStart` runs it in the `check` workflow on Ubuntu, which starts on a push to `main` or by hand, so after the merge unless someone starts it.
