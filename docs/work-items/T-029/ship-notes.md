# T-029 ship notes

A clean merge of the base now keeps a passing tests verdict current (`Engine.OwnWorkUnchangedSince`, D-041), so the gate's merge neither sends the branch back to the judge nor drafts its pull request. A commit of the branch's own, or a conflict resolved outside `items_dir`, still reads stale. The gate and smoke records keep their stricter rule.

The tests judge passed 57b8872 with no findings; no commit outside `docs/work-items` has come since, so no `/code-review` or acceptance reviewer ran in the ship.

Test plan: `factory gate T-029` (`make check` and `make smoke` green at 103d504), `factory evidence T-029`.

Gotchas: comparing two diffs as text cannot tell a clean merge from an own change when both touch one file; the verdict's check rebuilds the merge with `git merge-tree` (git 2.38 or later).

## Not checked

- Nothing left unchecked beyond the build's own lines: the real `gh` (tests use a fake) and the owner's keep-or-change call on D-021's old rule, taken as D-041.
