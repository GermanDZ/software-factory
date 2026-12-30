# BUG-057 ship notes

## Summary

A replay case's repository now gets the tags its base already had, so a gate that reads a release tag can pass, and a ship step that ends stuck on a red gate without changing the work is not run again (D-270, amending D-223). AC-1 and AC-2 are met. AC-3 is `[tried]` and ships open.

At ship, origin/main merged cleanly (only docs and work items). The tests judge passed 333a1c5 with no findings, and no code had changed since, so neither `/code-review` nor the acceptance reviewer was run. The first gate after the done commit then failed one process test: the AC-2 cases are named in a table's fields, which `TestDoneItemsCriteriaAreNamedByTests` does not read. `tools/replay/casegate_test.go` now wraps the table in a `t.Run` that names AC-2. That is a test-only change outside `docs/work-items`, so the branch went back to the tests judge, which passed it at 25a7279 with no findings.

At this ship, `origin/main` was already in the branch and `git log --first-parent --no-merges 25a7279..HEAD` outside `docs/work-items` was empty, so `/code-review` was not run again and no acceptance reviewer was started.

## Test plan

The tests judge ran the AC-1 and AC-2 tests at 25a7279, `make smoke` and the criteria-name tests of `tools/process/` among its checks. The build's hand check is below. The runner's `gate` runs the gate on the merged head after this session.

## Owed checks

- AC-3: the next real `make bench B=replay` run (paid) has at least one case whose base holds `tools/process/judgeevalreport_test.go` (not T-044 or T-048) read `done`, and no case's `gate.log` says `not in this clone`.

Gotchas: a criterion named only in a table's case names fails the gate once the item is `done`; name it in a `t.Run(` or `func Test` line. Also, run `make check` in the replay's old case clones one at a time; with two at once, `internal/runner`'s tests came near Go's 600-second timeout.

## Checked by hand

`go run ./tools/replay -cases benchmarks/replay/cases.yml -out <dir> -factory bin/factory -max 0` prepared all ten cases on 2026-12-30 with no session. T-044 and T-048 hold `v0.1.0`; T-076 and T-092 hold `v0.1.0` and `v0.2.0`; the other six hold `v0.1.0`, `v0.2.0` and `v0.3.0`. `make check` in the clone of each case whose base holds the test that stopped the first run:

| Case | `make check` | Seconds |
|---|---|---|
| T-092 | pass | 416 |
| T-097 | pass | 416 |
| T-107 | pass | 774 |
| T-108 | pass | 772 |
| T-096 | pass | 223 |
| T-112 | pass | 382 |
| T-110 | pass | 399 |
| T-076 | pass | 194 |

No log says `not in this clone`, and no case hid a second cause. The times are not a measure: the first four ran in pairs, and other work ran beside most of them. T-107's and T-108's `internal/runner` tests took about 470 of Go's 600 seconds then, so two old gates at once come near the timeout on this machine.

`make lint test-fast` passes on the branch with `origin/main` merged (11164af3).

`/code-review` ran on 5dc24bf8 against `origin/main`. Two of its three findings are fixed in bf89fca5: a gate that refused to run was read as a red one, and a signed base did not prepare under `log.showSignature`. The third is under Not checked.

## Not checked

- Important: `/code-review` asked that a ship whose session timed out or was refused, and whose gate is then red on unchanged work, be run again. Left as it is: AC-2 stops on a stuck ship with a red gate and names no exception for how the session ended. D-270 §2 first said otherwise and now says "whatever ended the session".
- Nit: `/code-review` was not run again on bf89fca5, its own fixes; each has a test that failed before it.
- Nit: AC-3 is a person's try after the merge, a paid run; none was started here.
