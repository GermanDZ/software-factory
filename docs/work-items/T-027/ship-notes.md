## Summary

`factory pr` and `shipped.md` now carry a `## Decisions` section: the decision files the branch adds or changes against the merge-base, the proposed ones first, never drafting the pull request (D-046, proposed). The tests judge passed 5e7b7f9 with no findings; the branch has no commits of its own outside `docs/work-items` since, so `/code-review` was not run again here.

## Test plan

`factory gate T-027` (make check and smoke pass at 9a6d228); `factory evidence T-027`: AC-1 to AC-3 pass at the head, red on the base.

Gotchas: write a decision before `factory gate`; one added after makes the gate stale and the pull request a draft.

## Not checked

- Paths in the Decisions list go through `cell` inside a code span: a decision file named with `|` shows a literal backslash, and one with a backtick breaks the span. Decision files are `D-NNN.md`; left as is.
- The Decisions list has no length cap. A branch adding hundreds of decisions could push the body past GitHub's 65,536-character limit, and `gh` would refuse; no branch here comes close.
- `decisionsSection` repeats `Engine.hasWork`'s `git diff --no-renames --name-status -z` instead of sharing a helper: the plan left `internal/state` alone (`hasWork` is unexported and filters differently). A later change to one should check the other.
- One `git show` per listed decision; fine for the handful a branch adds.
- A renamed decision listed under its new name (D-046 §2) follows from `--no-renames` and has no test of its own.
