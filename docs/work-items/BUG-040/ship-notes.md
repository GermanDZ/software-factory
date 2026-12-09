# BUG-040 ship notes

## Not checked

- Nit: an interrupted session's stuck line records no tip (`runner.Step`'s `InterruptError` path calls `record`, not `recordStuck`), but no test interrupts a session in `internal/runner`: nothing there sends the runner a signal mid-session, and a fixture for it would be a new harness for one line.
- Nit: a `merge` step's stuck line recording no tip is proved on `Runner.recordStuck` with a written line, not through a judged decision whose merge after tool refused on pending checks: that end-to-end fixture needs a forge fake with check states, which `internal/runner` has no helper for.
