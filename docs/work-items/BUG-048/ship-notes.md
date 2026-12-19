# BUG-048 ship notes

## Cause found

AC-1 and AC-2: `factory run`'s pick read the item with an `sf-` next step, `runner.Step`'s fresh engine read it with next `none` (BUG-041's failed pull request lookup, `internal/state/state.go:1213-1218`), so `brief.Build` refused with a plain error (`internal/brief/brief.go:79-89`) that the run loop returned, ending the run (`internal/runner/runner.go:1051-1054`). The fixture in `internal/runner/leftpass_test.go` reproduces the exact message, `BUG-1 is claimed: it waits on none, not on a session`, from a lookup that answers the pick and fails the step's read.

AC-3: the cause is the listing, not a ref. `factory merge`'s fresh engine read the forge's one-command listing as complete (`internal/state/state.go:1089`), so a branch the listing did not hold yet read with no pull request, `verified`, and was never asked on its own; the fake forge of `cmd/factory/mergetest/listinglag_test.go` reproduced `T-1 reads verified, not shipped; not merged`. The merge tool now reads its listing as not complete, so such a branch is asked with `gh pr list --head <branch>`.

Whether the 2026-12-17 run met a failed lookup or a lagging listing is still not proven from its log; both paths now go on.

## Not checked
