## Summary

T-140 ships an adapter `item_base` key: an item takes its base from a front-matter field, so a group of items ships into one integration branch (claim, gate, pr, merge and status use the item's base; D-207). The base merge was a no-op (origin/main already merged). The tests verdict passes at bca04ed and no commit outside `docs/work-items` has landed since, so `/code-review` and the acceptance reviewer did not run. Earlier findings left are under Not checked.

Test plan: `make check TEST_P=8 TEST_PARALLEL=8` green at this head, including the T-140 AC-1 to AC-5 tests in claimtest, gatetest, prtest and statustest, and `make smoke`.

Gotchas: edit a group item on its group's branch, or before the group's branch is cut; a main-side edit later is not read (see Not checked).

## Owed checks

None: no criterion is marked `[tried]`.

## Not checked

- Important: an item edited on the default branch after its group's branch was cut is read from the group branch's older copy (`state.Engine.sub` takes the default branch's copy only when the group branch has none), and claim commits that older copy onto the item's branch; a `group:` added on main after the cut is then lost on the branch. Left: telling the group's newer copy (a done merged into it) from the default branch's newer copy (an edit) needs the item's history per base; the gotcha says to edit a group item on its branch, or before its group's branch is cut.
- Important: an adapter that overrides `claim` in `tools:` gets the default base as `{base}` for a group item, since `tools.run` skips the swap to the item's engine for `claim` by name (the built-in claim resolves the group itself and may have to make it). Left: no repository here overrides claim; an override that wants the group reads the item's field itself.
- Nit: claim fetches `item_base.create_from` as an exact refspec, so a `create_from` the remote lacks fails the claim's fetch, which is the config's error, said by git.
