# T-045 ship notes

## Summary

Ship on a verified head: the base was already merged (no change), `make check` green, no commit outside `docs/work-items` since the tests verdict at 28a3ba2, so no `/code-review` ran. The tests judge's pass and its one Nit are carried below. Test plan: `make check`. Gotchas: `git fetch` failed here (no forge credentials), so origin/main is as last fetched.

## Not checked

- Nit: the runner (`factory step`, `factory run`) does not print or log `Brief.Notes`, so a review entry left out for a missing `paths:` or `from:` line shows only on `factory brief`'s stderr; D-118 §5 chose this, and `tools/process/review_test.go` holds this repository's file whole. A later item can log the notes if a left-out rule goes unnoticed.
- Nit: the build's and the judge's whole-branch diff includes `items_dir`, while the ship's diff since a verdict excludes it (D-039 §2), so a rule whose glob covers `docs/work-items/**` triggers for the judge and not for a verified ship; this is the difference in what each step reviews, not a mismatch in the section the same diff gives.
- Nit: cmd/factory/statustest/rules_test.go:280: AC-3's "matched against the paths of the commits it reviews" is tested at the brief only on its negative side (a verified ship with only `items_dir` commits since gets no section); `internal/state/changedpaths_test.go` covers `ChangedPathsSince`, so this is coverage, not behaviour; a later test could add the positive case (tests verdict, round 1).
