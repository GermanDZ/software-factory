## Not checked

- Paths in the Decisions list go through `cell` inside a code span: a decision file named with `|` shows a literal backslash, and one with a backtick breaks the span. Decision files are `D-NNN.md`; left as is.
- The Decisions list has no length cap. A branch adding hundreds of decisions could push the body past GitHub's 65,536-character limit, and `gh` would refuse; no branch here comes close.
- `decisionsSection` repeats `Engine.hasWork`'s `git diff --no-renames --name-status -z` instead of sharing a helper: the plan left `internal/state` alone (`hasWork` is unexported and filters differently). A later change to one should check the other.
- One `git show` per listed decision; fine for the handful a branch adds.
- A renamed decision listed under its new name (D-046 §2) follows from `--no-renames` and has no test of its own.
