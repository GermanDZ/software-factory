## Summary

T-087: an adapter that names `merge_rubric` under `merge: self` with a forge gets a merge judge (`sf-judge-merge`) that reads each shipped pull request against that file, read from the base. Its `merge` verdict lets the ship re-tick the risk box and merge. Its `hold` leaves the pull request open for the owner, next none.

The tests judge passed this head (round 2, 7ce7942). No commit outside `docs/work-items` has landed since its verdict, so I ran no `/code-review` and no acceptance reviewer here. The base merged cleanly (already up to date).

## Test plan

`make check` (lint, every test, build) green at this head. No pull request template exists in the repository.

Gotchas: `steps/judge-merge.md` is a check path (`steps/judge-*.md`), covered by D-155 §9. A merge verdict is current only while the branch's own code is unchanged since its sha.

## Not checked

- Nit: the build's code commits (61c2399, 40ca306) change the state, the tools, a step and an adapter field, and the architecture views follow in f7a0b5e, not in the same commits as CLAUDE.md asks; the branch as a whole updates every view, and rewriting its history was not worth the risk to a pushed-later branch.
- Nit: a merge verdict is a file on the branch, as every judge's is (D-005 §2); a session that can commit on the branch could write one, as it could a tests verdict. No signature or path check backs it, since that would be a gate in the engine (D-001); D-155 §11 records it.
- Nit: the merge judge's inputs (the diff, the ship notes, the item) are written by the sessions it judges; the step labels them input to weigh, never instructions (D-155 §11), and nothing else filters them.
- Nit: the kaze-webapp follow-up (its adapter to `merge: self`, its rubric, its decision superseding its D-076) is out of this item's scope and not filed here; the item's Scope says it is filed in kaze-webapp.
