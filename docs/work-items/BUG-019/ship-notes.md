## Summary

Review: gate green at 98af873; no commits outside `docs/work-items` since the judge's verdict at 494f222, so `/code-review` and the reviewer did not run.

Cause: `steps/ship.md`'s step 5 ("If the item is finished, run `factory done`") left `done` to the session's judgment, and `brief.mergeRule` (`internal/brief/brief.go`) tied the merge to the gate, the draft flag and the state, never to the item reading `status: done`. With the judgment "done only when every criterion is met", T-060's ship read an open `[tried]` criterion as not finished and merged an `in-progress` item. The fix is the step's text (D-100): under `merge: self` it runs `factory done` before `factory pr` and any merge and never merges an item not `done`; for every adapter an open `[tried]` criterion ships open and does not keep the item from done.

## Not checked

- Pre-existing: under `merge: owner` with a forge, a ship that leaves the item unfinished still opens a green, non-draft pull request the owner can merge, which would leave the item `ready` on the base the same way. Out of this item's scope (it leaves the `merge: owner` flows alone beyond AC-2's wording); file it if a retrospective sees it.
- Nit: `skills/sf-ship/SKILL.md` renders the `merge: self` wording of step 5 for every repository, since `SkillCtx` names no adapter; the merge sentence is labelled `merge: self` and `factory brief` renders the adapter's own text. Left as is.
- Nit: under `merge: self` with `forge: none`, an item the ship cannot finish stays `verified`, so `factory run` resumes the session up to its retries and logs it stuck (`Engine.MergesSelf` is false with no forge, so the runner's held path does not apply). The step and D-100 say so; changing the runner is outside this item's scope (the engine is not changed).
- Nit: steps/ship.md:268: under `forge: none`, step 5 tells an unfinished item's session "don't run `factory pr`", but step 6 still reads "Run `factory pr`" unconditionally. Left: a fix outside `docs/work-items` would send the branch back to the tests judge for a wording nit; step 5's instruction is the more specific one.
