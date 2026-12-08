# T-100 ship notes

## Not checked

- Nit: a checkout behind origin's adapter (a worktree branched before an adapter change merged, then fetched) gets the note though its user changed nothing. Comparing with HEAD or the merge-base would cost git starts in every brief; D-180's Consequences record it.
- Nit: `--repo` naming a subdirectory of the clone, or a deleted checkout adapter, gives no note: `adapterNote` reads `<repo>/.claude/factory.yml` and treats a read error as no file. Finding the top level would add a `git rev-parse` to every brief (D-180 §5).
- Nit: a symlinked or clean-filtered adapter file is compared as the working tree reads it, not as git stores it; only CRLF line endings are normalised (D-180 §4).
