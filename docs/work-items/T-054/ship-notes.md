# T-054 ship notes

## Not checked

- Nit: internal/brief/earlier.go: `### Left under Not checked` prints each line without the round or commit that left it, so "unless a commit since that round changed the file" is judged from `git log -p` of `ship-notes.md`, not from the brief; left, since attributing lines needs a blame walk the plan did not ask for.
- Nit: cmd/factory/earlier_test.go, internal/brief/earlier_test.go, chained_test.go: each cuts the `earlier` part with its own loop rather than one shared helper over `Brief.Parts`; left, test-only and readable.
- Nit: internal/brief/brief.go: the ship's brief walks the tests verdict's history even when the adapter's `judges` leaves out the tests judge; left, since the walk is bounded to the branch's own commits since the base and the Not checked lines still matter there.
