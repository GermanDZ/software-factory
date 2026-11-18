# T-054 ship notes

Summary: the tests judge passed this head (verdict at b1cdcf3, no findings; its earlier Nits are the lines below). No commit outside `docs/work-items` since the verdict's sha, so no `/code-review` ran at ship and no reviewer agent. Test plan: `factory gate T-054` (make check and make smoke, both green at d0d03f3), `factory evidence T-054`.

Gotchas: the judge's earlier-findings block is a table, because every `- ` line of a verdict is read as a finding.

## Not checked

- Nit: internal/brief/earlier.go: `### Left under Not checked` prints each line without the round or commit that left it, so "unless a commit since that round changed the file" is judged from `git log -p` of `ship-notes.md`, not from the brief; left, since attributing lines needs a blame walk the plan did not ask for.
- Nit: cmd/factory/earlier_test.go, internal/brief/earlier_test.go, chained_test.go: each cuts the `earlier` part with its own loop rather than one shared helper over `Brief.Parts`; left, test-only and readable.
- Nit: internal/brief/brief.go: the ship's brief walks the tests verdict's history even when the adapter's `judges` leaves out the tests judge; left, since the walk is bounded to the branch's own commits since the base and the Not checked lines still matter there.
