# BUG-040 ship notes

## Summary

`factory run` skips an item whose last run-log line is `stuck` at its current step with its tip unchanged (branch tip, or the item file's blob on the base when there is no branch), naming it and pointing to `factory step <ID>`. A new commit, or a changed item file, brings it back; a stuck line with no recorded tip skips nothing.

Review: the item read `verified` after merging origin/main (already up to date); no commits outside `docs/work-items` since the tests verdict's sha (5540bdd), so `/code-review` and the acceptance reviewer did not run. The tests verdict passed with no findings.

## Test plan

`make check TEST_P=8 TEST_PARALLEL=8`: green.

Gotchas: none.

## Owed checks

None: no criterion is `[tried]`.

## Not checked

- Nit: an interrupted session's stuck line records no tip (`runner.Step`'s `InterruptError` path calls `record`, not `recordStuck`), but no test interrupts a session in `internal/runner`: nothing there sends the runner a signal mid-session, and a fixture for it would be a new harness for one line.
- Nit: a `merge` step's stuck line recording no tip is proved on `Runner.recordStuck` with a written line, not through a judged decision whose merge after tool refused on pending checks: that end-to-end fixture needs a forge fake with check states, which `internal/runner` has no helper for.
