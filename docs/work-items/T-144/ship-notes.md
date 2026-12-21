# T-144 ship notes

## Summary

The tests judge passed this head (80e14ef, round 2); origin/main is already merged, and no commit outside `docs/work-items` since the verdict, so `/code-review` did not run here. `make test-churn` at the defaults is bounded at 140,000 files (D-247, superseding D-236), `tools/process` at 5,000; writing tests borrow the fixture's objects by alternates (D-245); the factory binary is built once per run (D-243). The two round-2 nits are handled: the AC-1 line of `acceptance.md` now states the 150,000 ceiling, and the acceptance-test change is recorded below.

## Test plan

`make check` (lint, test, race, build) at the shipped head; `make test-churn` three times at the defaults, earlier rounds.

## Gotchas

A churn figure is measured at `make test`'s defaults, three runs, scratch-volume `TMPDIR`: D-236's 173,000 was at other flags.

## Gate fix

The runner's gate at ef0bec2 failed on `TestChurn` (`internal/testgit`): its child kept three files for a fixed 100 ms and counted on the 25 ms walk seeing them, which a loaded machine does not promise (removing the sleep gives the same `churn counted 1 files`). The child now waits until the counter has recorded the three files, and a mutex guards what the counter has seen. This is code the tests judge has not seen, so the branch goes back to it.

## Owed checks

AC-5 `[tried]`: a person runs `make test-times` three times before and after the merge and compares medians.

## Acceptance tests changed

- `tools/churn/acceptance_t144_test.go`: `t144Ceiling` is 150,000 (was 86,500), `t144Target` is gone, and its table cases follow, as the revised AC-1 (a7bd447a) and the tests judge's finding at 132b33c ask: every bound needs a decision superseding D-236 that records it, and a bound above 150,000 fails whatever a decision says.

## Not checked

- AC-5 `[tried]`: the wall-clock try after the merge is a person's.
- Nit: `/code-review` (high) flagged that `lintEdited` runs the lint tests' `make lint` runs one after another under one lock, which could slow `tools/process` toward its package timeout. Left as is. Measured at the defaults: `tools/process` alone took 46.5 s, against 45.0 s before the change. It passed inside three full `make test-churn` runs and `make test`, far below the 10-minute timeout. AC-5's try measures the suite's wall clock.
