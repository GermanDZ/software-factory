## Summary

Stage 1 routes a planned feature to `sf-acceptance` under `acceptance_author` and keeps the acceptance record's files out of `hasWork` (D-219, D-220). Stage 2 gives the build's brief `## Acceptance tests`. Stage 3 reports a build's change to one under `## Acceptance tests changed` in evidence, the pull request and the tests judge's brief (D-221), and turns the field on for this repository.

## Not checked

- Important: a base merged into the branch after the acceptance commit that touches a recorded path shows in `## Acceptance tests changed` as the build's change (`Engine.AcceptanceChanged` diffs the record's commit against the head). D-221 §5 takes this as rare, since the paths are the branch's new files; a test file the acceptance session only appended to is the case that reaches it.
- Important: after a build stop and a revise that rewrites a criterion, the item keeps its acceptance record, so it routes `sf-build` with the old tests, and does not go back to `sf-acceptance`. Re-routing on a changed item file is a design call for the ten-feature trial D-220 runs; the revise can delete the record to send it back.
- Nit: the record's parse and edge cases are proved through the binary in `cmd/factory/prtest/acceptance_test.go`; there is no unit test in `internal/state` for them, as the plan suggested.
- Important: a record whose first version does not parse is read at the branch's head (D-219 §2), so whoever mends it, the build included, decides its list. The other way, the item routed to `sf-acceptance` forever; the build's edit of an acceptance test is still reported, since `## Acceptance tests changed` then diffs from that head's record commit. Restricting the mend to a `test(<ID>)` commit is a call for the trial.
- Important: a record the base holds (an earlier stage's merge) routes the next stage to `sf-build`, but `Engine.AcceptanceChanged` reads only a record added on the branch, so a later stage's edit of a base-held acceptance test is not reported under `## Acceptance tests changed`. It still makes the tests verdict stale, because `WorkPathspec` is unchanged.
