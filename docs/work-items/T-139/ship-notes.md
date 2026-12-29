# T-139 ship notes

## Summary

The build step now tells a bug-fixing session to revert what a refuted cause motivated, to ship no guard for a cause it did not reproduce, and to write the cause (two sentences, file:line) in the fix commit's body. `steps/build.md` and the generated skill changed. The base merged cleanly (already up to date). The tests judge passed 8af4b43. The one commit outside `docs/work-items` before that verdict, 335e5b4, is a test-only rename of the subtests in `cmd/factory/statustest/refutedcause_test.go` (one `t.Run` per criterion, same assertions); none has landed since, so `/code-review` and the acceptance reviewer did not run here.

## Test plan

`make check` (lint, test, `-race` on runner and state, build): green after the base merge.

Gotchas: the conformance test reads criterion names from the `t.Run(` line itself, so a table of names does not count; the gate failed on that once the item read done, and the test now has one `t.Run` per criterion with the same assertions.

## Not checked

None. The tests verdict had no findings.
