---
kind: spec-mismatch
sha: ae242ed850d07ae51d7fb4f0bf83c6d786bdf2c3
---

# BUG-020: build stopped

The cause, as the item states it and the code confirms: `pushFiled` (`internal/runner/runner.go:1046`) counts as a session's filing every id the engine reads that it did not read before the first attempt, with no test beyond "a local branch holds it" for an item step (`internal/runner/runner.go:1057-1065`) and none for `factory file` (`local` false, `internal/runner/runner.go:1021`). So an item another worktree of the same clone commits on any local branch is pushed and given `open-pr` (`internal/runner/runner.go:1084-1085`).

AC-1 to AC-5 can be built as written. AC-6, and the own-worktree clause of the scope it reaches, cannot.

## Findings

- AC-6 contradicts the engine: a new item T-8 committed on the item's own branch (`feat/T-7-x` for T-7) is never read, so `pushFiled` can never see it, whatever its rule. The branch overlay reads from a branch only the item the branch is named after (`internal/state/state.go:373`, `continue // only the item the branch is named after`), and `claim` matches an id only as a whole segment of the branch name (`internal/state/state.go:453`). A scratch test on `splitRepo` (`internal/runner/split_test.go:23`) that commits `docs/work-items/T-8.md` on `feat/T-7-x` in a worktree reads `e.Items["T-8"]` absent and `e.Broken["T-8"]` absent. Today's code already gives T-8 no run there, so AC-6's "the run-log entry holds `push` and `open-pr` runs for T-8" could only hold by changing what the engine reads, which is outside this bug's scope (`internal/state` is not in Scope's "Changes").
- Why stopped: building AC-6 means either widening the engine's overlay to read items on a branch not named after them (a state-derivation change, a decision of its own, and it would turn every branch carrying a stray item file into a claim), or making `pushFiled` read branch trees itself, a parallel path beside the engine (D-001: the engine reads git; the runner reads the engine). Neither is what the item says.
- Recommended rewrite: drop AC-6 and the own-worktree clause. The rule becomes "a session's filing is a new item the engine reads whose branch is `docs/<ID>-file` and that no worktree of the clone holds" (the session's own worktree included: `sf-item` files from a worktree it removes). The item's own branch is already pushed by the step's `after` list (`push`), which carries any file the session committed there; a new item it holds is not read by the engine until it sits on a branch named after it, which is then a `docs/<ID>-file` filing or someone's claim. If the reviser wants a sixth criterion for the boundary, it can be: "`runner.Step` on an item whose session commits a new item T-8 on the item's own branch: after the step, the run-log entry holds only the after list's tool runs, and `origin`'s `feat/T-7-x` holds `docs/work-items/T-8.md`" (what the code does today, kept).
- A side effect the rewrite should name: `TestFileReadsANewItem`'s fake (`internal/runner/file_test.go:19`) leaves its `../filing` worktree in place, so its `local` mode (T-041 AC-3, `internal/runner/file_test.go:98`) would stop being pushed under the new rule; the build will make that fake remove its worktree, as `sf-item`'s steps do, and the item's Notes can say so.
