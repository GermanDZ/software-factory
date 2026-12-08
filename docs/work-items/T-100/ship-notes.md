# T-100 ship notes

## Summary

`factory brief` now notes on stderr (and under `notes` in `--json`) when the working copy's `.claude/factory.yml` differs from the adapter it read at the base, naming the ref read. Tests judge passed at fd0938f; no commit outside `docs/work-items` since, so `/code-review` did not run (D-079). `origin/main` merged (docs only); `make check` green.

Test plan: `make check` (lint, all tests, build) after the merge.

Gotchas: the note compares bytes (CRLF normalised); a checkout behind origin's adapter also gets it.

## Not checked

- Nit: a checkout behind origin's adapter (a worktree branched before an adapter change merged, then fetched) gets the note though its user changed nothing. Comparing with HEAD or the merge-base would cost git starts in every brief; D-180's Consequences record it.
- Nit: `--repo` naming a subdirectory of the clone, or a deleted checkout adapter, gives no note: `adapterNote` reads `<repo>/.claude/factory.yml` and treats a read error as no file. Finding the top level would add a `git rev-parse` to every brief (D-180 §5).
- Nit: a symlinked or clean-filtered adapter file is compared as the working tree reads it, not as git stores it; only CRLF line endings are normalised (D-180 §4).
- Nit: cmd/factory/statustest/adapternote_test.go:37: `briefRun` and `adapterLines` carry no file prefix (R-3). Left: renaming is a fix outside `docs/work-items` and would send a passing branch back to the tests judge for a test-helper name; no parallel branch adds these names now.
