# Ship notes

Summary: the base merged cleanly (already up to date); `factory state BUG-021` reads verified, so the tests verdict at 95e1d26 holds for this head. No commits outside `docs/work-items` since that sha, so no `/code-review` and no acceptance reviewer ran here.

Test plan: `make check`.

Gotchas: a failed `gh` makes an item done only on its branch read before ship, with the lookup's reason as its detail; `done` comes from the base.

## Not checked

- Important: a failed `gh` during an online `factory run` sends a done branch whose pull request the owner closed to `sf-ship` (code review). AC-1 asks for exactly that read on a failed lookup; the risk and why it is taken are in D-137's consequences. No test drives a ship through a closed pull request after a failed lookup.
- Nit: a failed lookup gives two notes, the lookup's own "pull request lookup failed: <err>" and "done on its branch, not yet in <base>: pull request lookup failed" (code review). Kept: the first is every item's, the second says why this one is not done.
- Nit: offline, a branch whose pull request was closed unmerged and never deleted reads verified, next `sf-ship`, in `make roadmap` until someone deletes it (code review). D-137 §2 records it; online reads still say done.
- Nit: cmd/factory/mergetest/doneunasked_test.go:12-49 helpers `failingFakeGH`, `doneOnBranch`, `failingGH`, `statusRow` are unprefixed (tests judge, round 1). Left: renaming is a code change that sends the branch back to the tests judge for a name-only risk of a compile collision.
