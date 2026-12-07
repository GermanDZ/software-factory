# BUG-030 ship notes

## Not checked

- Pre-existing: a clone whose fetch refspec leaves out the origin's item branches (`--single-branch`) is told to run `factory claim <ID>` again after a lost race, and the rerun cannot see the holder. Claim's fetch and the engine's branch reading are outside this item's scope (the fetch and re-read stay as they are); D-173's consequences name it.
- Pre-existing: undo's own git errors are dropped (`_, _ = git(...)` in `internal/tools/claim.go`), so a `worktree remove` that fails still reads as put back. Out of scope: the item keeps the cleanup as it is. The message now says "its worktree put back" instead of "removed", which also covers the runner's detached worktree, switched back rather than removed.
- Nit: against a hanging host the ls-remote after a failed push waits as long as the push did; it runs only on that failure path, and a timeout would be a new knob the item does not ask for.
- Nit: `remoteHead`'s exact-ref match (an origin holding `refs/backup/refs/heads/<branch>` and not `refs/heads/<branch>`) has no test of its own; the three criteria's tests and the kept-claim test go through it with origins holding only `refs/heads/`.
- Nit: the lookup-fails path of `pushFailed` (fetch URL broken after the fetch) has no test; it differs from the no-branch path only in a clause naming ls-remote's error.
