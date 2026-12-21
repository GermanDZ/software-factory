# T-144 ship notes

## Summary

The tests judge passed 80e14ef (round 2) and refuted 736ed0c (round 3) for a gate red on `TestChurn`; see Gate fix. `make test-churn` at the defaults is bounded at 140,000 files (D-247, superseding D-236), `tools/process` at 5,000; writing tests borrow the fixture's objects by alternates (D-245); the factory binary is built once per run (D-243). The two round-2 nits are handled: the AC-1 line of `acceptance.md` now states the 150,000 ceiling, and the acceptance-test change is recorded below.

The judge's last verdict (round 5, pass at 64276da, no findings) holds for the shipped code: no commit outside `docs/work-items` follows it, so the ship ran neither `/code-review` nor the acceptance reviewer. `origin/main` had no commit the branch lacked.

## Test plan

`make check` (lint, test, race, build) passed at c504b51 in the ship session; `make test-churn` three times at the defaults in earlier rounds, and once by the judge at 64276da (138,974 files, bound 140,000).

## Gotchas

A churn figure is measured at `make test`'s defaults, three runs, scratch-volume `TMPDIR`: D-236's 173,000 was at other flags.

## Gate fix

The gate at ef0bec2 and ecdc911 failed on `TestChurn` (`internal/testgit`). The cause is `GOTMPDIR`, not load: the gate sets it beside `TMPDIR` (`internal/tools/shell.go:78`), Go 1.26's `t.TempDir` and `go build` prefer it, and `startChurn` moved only `TMPDIR`, so the counter walked a directory the test's files never reached. The counter now unsets `GOTMPDIR` while it counts and puts both variables back after; `TestChurn` runs its child with `GOTMPDIR` set outside its `TMPDIR` too, whatever environment it runs in. ecdc9112's poll and mutex, written for the wrong cause (load), are reverted. This is code the tests judge has not seen, so the branch goes back to it.

## Binary fix

The tests judge refuted fc2c546 (round 4): a lone `go test` of `tools/process` or `tools/mutants` left the factory binary it built in `TMPDIR`, since neither `TestMain` called `testbin.Cleanup`. Both do now, and `testbin.CheckRemoved` holds it there and in `internal/dashboard`. Its three nits are fixed too: the Makefile's directories are made under `TMPDIR` (`TestRunDirsUnderTMPDIR`), the development view says who builds the binary, and `TestLintTreeShared` holds that a second asker of the lint copy creates no file.

## Owed checks

AC-5 `[tried]`: a person runs `make test-times` three times before and after the merge and compares medians.

## Acceptance tests changed

- `tools/churn/acceptance_t144_test.go`: `t144Ceiling` is 150,000 (was 86,500), `t144Target` is gone, and its table cases follow, as the revised AC-1 (a7bd447a) and the tests judge's finding at 132b33c ask: every bound needs a decision superseding D-236 that records it, and a bound above 150,000 fails whatever a decision says.

## Not checked

- AC-5 `[tried]`: the wall-clock try after the merge is a person's.
- Nit: `/code-review` (high) flagged that `lintEdited` runs the lint tests' `make lint` runs one after another under one lock, which could slow `tools/process` toward its package timeout. Left as is. Measured at the defaults: `tools/process` alone took 46.5 s, against 45.0 s before the change. It passed inside three full `make test-churn` runs and `make test`, far below the 10-minute timeout. AC-5's try measures the suite's wall clock.
- Important (`/code-review`, high), not reproduced: `TestChurnChild` keeps its files for four counter intervals (100 ms), as on the base, so a machine that starves the counter's walk that long could still fail it. Never seen: both gate failures were `GOTMPDIR`, so ecdc9112's guard against it was reverted rather than kept for a cause nobody reproduced.
