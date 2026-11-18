# T-055 ship notes

## Summary

A spec or tests judge's `judge_rounds`-th failed round in a row (3 by default, `0` for no limit) now reads `needs-owner`, with every round's findings in `State.Rounds` and the owner judge's brief. The tests judge passed the head (3418e26). The branch has no commit of its own outside `docs/work-items` since that verdict, so `/code-review` was not run here (the build ran it before the judge). Test plan: `factory gate T-055` (make check and smoke, pass at fa337fd).

Gotchas: a round counts only at a new sha; deleting a verdict does not reset the count, a `pass` or an owner `answered` does.

## Not checked

- The history walk (`Engine.rounds`) reads the whole first-parent history of the two verdict files on every `Engine.Of` of an item with a current `fail`, not only the tail since the last restart. Left as is: it runs only for items whose verdict is a current `fail`, and `bin/factory --offline status` on this repository took about 7 s after the change, not timed before it (no item here reads a current fail, so none walks history). Reading newest first and stopping at a restart is a later optimisation if kaze's history makes it slow.
- `sf-revise-item` does not read `owner.md`, so an owner judge that answers a spec loop without rewriting the item hands the reviser nothing new. The owner judge's step tells it to rewrite the item itself for the spec loop, which makes the spec verdict stale; a reads change to `revise-item` is not made here.
- The owner judge's brief shows the last round's findings twice, as notes and under `## The rounds`; kept, since the notes are what `factory status` shows and the rounds part is the brief's alone.
- Three sha-truncation helpers (`state.short7`, `brief.short`, `tools`' `short7`) and `adapter.Rounds` handling a nil `JudgeRounds` that `defaults()` already fills (it serves adapters built in code): small duplications the review named, left for a cleanup.
- `git` older than 2.31 lacks `--diff-merges=first-parent`; the walk then fails, and the item carries a note saying its rounds could not be read and routes as under the limit. The engine already needs 2.38 for `merge-tree --write-tree`.
