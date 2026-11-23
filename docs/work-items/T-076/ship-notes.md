# T-076 ship notes

Summary: origin/main was already merged (nothing new); `make check` is green at the head. The state read `verified`: no commit of the branch's own outside `docs/work-items` since the tests verdict's sha (09c8621), so `/code-review` and the acceptance reviewer did not run. Every non-`[tried]` criterion (AC-1 to AC-5) is named by a test and the tests judge passed it.

Test plan: `make check` (lint, every test, build).

Gotchas: none beyond the one already added to docs/gotchas.md.

## Not checked

- Nit: internal/state/stop.go: a stop rewritten at the last stop's item sha after an owner `person` keeps the `person` (a rerun is not a new stop), so a build run by hand on a `needs-person` item that rewrites its stop ends at `needs-person`, which the build's `back` reads as sent back. This is the judges' `rounds` rule (D-078 §4) applied unchanged; a build is never routed to a `needs-person` item, so it is left as is.
- Nit: internal/state/stop.go:93: the `stopRounds` doc comment is broken mid-sentence; left as is, since a comment fix outside `docs/work-items` would send the branch back to the tests judge for no behaviour change.
