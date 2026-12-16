## Summary

BUG-034: every git command the tools and the runner start runs with `-c core.hooksPath=/dev/null` (the helpers `git`/`gitInput`, the steer's index-file git, `runner.gitOut`), and `cli`'s fetches pass it too. Hooks planted by a session, or the operator's own, never run in a factory commit, merge, worktree add, fetch or push (D-204).

Ship round: the tests judge's verdict held at 7b84e83 (pass); its one Nit (the per-call `-c core.hooksPath=/dev/null` in `merge.go`, `push.go`, `runner.go` doubled by the helper) is fixed. The build's earlier follow-up commit also made `cli`'s three fetches hook-free and updated D-204, the gotcha and the development view. Merging origin/main broke BUG-030's AC-3 test, which raced a claim through a client `pre-push` hook that the claim now rightly never runs; it now races through a `git` wrapper on the binary's PATH. `/code-review` was not run: the commits since the verdict are a one-line-each cleanup, the fetch change and a test.

Ship round 2: the tests judge passed 24f6599 and no commit outside `docs/work-items` has landed since, so `/code-review` and the acceptance reviewer were not run; round 1's Nit is fixed (no per-call `core.hooksPath` remains in `merge.go`, `push.go`, `runner.go`).

Test plan: `make check` (lint, every test, build) after the merge.

Gotchas: a test that needs a client hook to fire during a factory command cannot use one any more; use a `git` wrapper on PATH (`claimtest`'s BUG-030 AC-3) or a hook on origin.

## Not checked

- Important: config other than `core.hooksPath` that makes the tools' git run a program (`core.fsmonitor`, a `filter.<x>` or `merge.<x>.driver` with the branch's `.gitattributes`, `gpg.program` with `commit.gpgsign`, `core.sshCommand`) is not turned off: the item's scope is hooks, and closing these is its own item (D-204 §4), filed from this note.
- Nit: no test plants hooks for the steer's index-file git (`CommitOnRef`, `internal/tools/steer.go`) or the runner's inbox push and study fetches; each goes through the same helper the tested commands use (`noHooks`, `gitOut`), so a rewrite that bypasses the helper would go unseen.
- Nit: AC-3's fake adopt session keeps its own git off hooks by rewriting three commands in `adoptFake`; a git command added to `adoptFake` later would leave a marker of the session's own and fail the test for a reason outside BUG-034. Setting `GIT_CONFIG_COUNT` in the fake instead would clash with the locked environment's own `GIT_CONFIG_COUNT` entries.
- Pre-existing: internal/environ/locked_test.go:74: `TestLocked`'s `quick.Check` property fails on a generated `lockedInput{env: nil}` (seen as `#92: failed on input environ.lockedInput{env:[]string(nil)}`), 4 of 5 runs at HEAD and 1 of 5 at the base f4e0050. `Locked(nil, …)` takes a nil environment as the process's, so plain variables appear that `wantPlain` lacks. This turned the gate at 1b09a8c red. Smallest fix: make the generator never return a nil env (use `[]string{}`), or compare against `os.Environ()` when `in.env` is nil. File it with `factory file`.; filed as T-142
