## Summary

`ClaimRepoFiles` (so `ClaimRepo`) and `PlugRepo` now take their repositories from `gitfixture.Built`: a repeated ask for the same key starts no git process. `ShipPRRepoFiles` builds its claim repository directly inside its own builder.

The merge of origin/main was already up to date. The tests judge passed this code at a0ad5b5 and no commit since changes anything outside `docs/work-items`, so the ship ran no `/code-review` and no reviewer.

## Test plan

- `go test -count=1 -v -run 'TestClaimRepoBuiltOnce|TestPlugRepoBuiltOnce' ./cmd/factory/claimtest`: both pass (AC-1, AC-2).
- The gate (`make check`) is the runner's to run after this session.

Gotchas: `make test-fast FAST_PKGS=...` naming `tools/process` turns `TestTestFast` red, because the override reaches that test's own `make` dry run; run that package with plain `go test`.

## Owed checks

- AC-3 [tried]: after the merge, on an idle machine with `TMPDIR` on the factory's scratch volume, compare `make test-times` medians of three runs before and three after, and write down all six figures and both medians.

## Not checked

- Important: `make test-churn` is above its bound of 140,000 files and this change adds to it: 140,811 on the base (74026a66), 143,068 on this branch, one run each at the defaults on 2026-12-28. `/code-review` raised it. Building the claim repository inside `ShipPRRepoFiles`' builder directly took back about 800 of the 3,100 files the first version added. The rest is `gitfixture.Built` copying each build into its snapshot, which the item's Scope leaves out. The bound is not raised (D-252); a later item can have `Built` move the build instead. `make check` does not run `make test-churn`.
- AC-3 is a try after the merge: no `make test-times` comparison was made here.
