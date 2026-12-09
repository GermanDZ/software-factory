## Summary

An item's dependencies are read from the base (`Engine.BaseItems`), not from the branch overlay, so a dependency done only on its branch holds its dependents `blocked`, with a note saying so (D-188).

## Not checked

- Pre-existing: a `depends_on` id no item has, a dependency cycle, or a dependency whose base file does not parse blocks the item with only `waits on: <id>` and no note saying why; the item puts these out of scope, and they were the same before this change.
