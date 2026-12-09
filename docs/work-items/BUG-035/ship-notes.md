## Summary

`factory gate`, `factory evidence` and `factory pr` now refuse a worktree holding an untracked file git does not ignore (D-190), naming the file. Ignored build output is still allowed. The tests judge passed the head (bc11c25); no commit outside `docs/work-items` since its verdict, so `/code-review` was not run again and the acceptance reviewer was not started.

Test plan: `make check`.

Gotchas: a session that creates a new file must `git add` it before the gate, or the gate refuses.

## Not checked

- Nit: docs/architecture/development-view.md:153: the `factory gate`, `factory evidence` (:155) and `factory pr` (:156) rows, and `docs/architecture/scenarios/17.md:7`, still give the precondition as "no modified tracked file"; left because a fix outside `docs/work-items` would send the branch back to the tests judge for wording only.
