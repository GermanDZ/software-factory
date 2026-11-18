## Summary

A branch that never saw the base's close of an item (the base says `done` or `parked`, no open pull request carries the branch) no longer overrides the base: the item reads the base's state and `factory status` notes the stale branch (D-077). Gate passed at the head after merging the base; the tests judge's verdict (pass, no findings) holds for this head. No commits outside `docs/work-items` since the verdict's sha, so `/code-review` was not run here.

## Test plan

`factory gate BUG-015` (`make check`, smoke pass); `factory evidence BUG-015`.

Gotchas: the stale rule reads git ancestry of the base's last commit on the item file; with `--offline` or a failed forge lookup the pull request is unchecked and the note says so.

## Not checked

- `factory claim` on an item the base closed, with a stale branch: `Engine.Ref` reading the base is tested (`TestStaleBranch`), but the claim tool's own output on such an item was not run through the binary; it now sees no claiming branch, as for any closed item.
- The extra `gh pr list` per stale candidate (a branch that missed the close of an item the base closed) is memoised per engine but not measured on a repository with many such branches (kaze-webapp); it runs only for those candidates.
- This repository's own `factory status --json` before and after the change (the item's evidence) is left to the ship: its reference moves with every merge.
