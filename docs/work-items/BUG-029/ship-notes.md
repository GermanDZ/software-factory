# BUG-029 ship notes

## Summary

`factory decisions` with an empty list now prints a no-decision line (with the `--since` date when given) and one line per decision still proposed; `--json` is unchanged. The tests judge passed this head (1c8dadb); no commit outside `docs/work-items` since its verdict, so `/code-review` and the acceptance reviewer did not run again. The merge of origin/main was a no-op.

Test plan: `make check` green after the merge.

Gotchas: none.

## Not checked

- Pre-existing: `OwnerCalls` (`internal/state/judged.go`) keeps only verdict files with `judge: owner`, while `DecisionVerdict` reads any verdict file at the path, so a proposed decision whose verdict file lacks `judge: owner` reads needs-person yet `factory decisions` says none was judged and does not list it. The two readers' rule predates this item; aligning them is its own change.
- Pre-existing: `decisionsIn` sorts ids by number only, so `D-01.md` and `D-1.md` on one base print in map order; the sort predates this item (`decisionRows`), and two files with one number are not a layout this repository or its adopters use.
- Nit: with no decisions directory (unset, a single file, or missing on the base) the command prints the no-decision line, not that nothing could be read. The item scopes the message to an empty list whatever the cause; a distinct line for an unread directory would be a new item.
- Nit: decisions waiting on a person (needs-person) or judged on an unmerged branch are not named under the empty list; the item names only those whose derived state is proposed (D-175), and AC-2's fixture shows D-3 left out.
- Nit: online with a forge, `ProposedDecisions` runs `decisionOf`'s pull request lookup for each unmerged judge branch, as `factory status` does, and a failed lookup's note is not printed here. Same reader as status by D-175; not changed.
