## Summary

Stage 1 routes a planned feature to `sf-acceptance` under `acceptance_author` and keeps the acceptance record's files out of `hasWork` (D-219, D-220). Stage 2 gives the build's brief `## Acceptance tests`. Stage 3 reports a build's change to one under `## Acceptance tests changed` in evidence, the pull request and the tests judge's brief (D-221), and turns the field on for this repository.

## Not checked

- Important: a base merged into the branch after the acceptance commit that touches a recorded path shows in `## Acceptance tests changed` as the build's change (`Engine.AcceptanceChanged` diffs the record's commit against the head). D-221 §5 takes this as rare, since the paths are the branch's new files; a test file the acceptance session only appended to is the case that reaches it.
- Important: after a build stop and a revise that rewrites a criterion, the item keeps its acceptance record, so it routes `sf-build` with the old tests, and does not go back to `sf-acceptance`. Re-routing on a changed item file is a design call for the ten-feature trial D-220 runs; the revise can delete the record to send it back.
- Nit: the record's parse and edge cases are proved through the binary in `cmd/factory/prtest/acceptance_test.go`; there is no unit test in `internal/state` for them, as the plan suggested.
