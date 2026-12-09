## Summary

An item's dependencies are read from the base (`Engine.BaseItems`), not from the branch overlay, so a dependency done only on its branch holds its dependents `blocked`, with a note saying so (D-188).

Ship review: the state was `verified` at c70b432 and the branch has no commits outside `docs/work-items` since the verdict, so `/code-review` and the acceptance reviewer did not run. `origin/main` merged cleanly (already up to date).

Test plan: `make check` (run by the runner's gate after the merge); tests judge passed.

Gotchas: none.

## Not checked

- Nit: cmd/factory/statustest/depbase_test.go:12,57: helpers `prFakeGH` and `stateLine` lack the file's prefix (R-3); left, because a fix outside `docs/work-items` would send the branch back to the tests judge for a naming nit.

- Pre-existing: a `depends_on` id no item has, a dependency cycle, or a dependency whose base file does not parse blocks the item with only `waits on: <id>` and no note saying why; the item puts these out of scope, and they were the same before this change.
