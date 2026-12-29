---
judge: spec
verdict: pass
sha: 1078f43d362001bb792b4760ac6528ae371b900a
step_hash: 95d10e9d3084
release: v0.4.2-0.20261228125553-74026a66532a
model: opus
effort: medium
---

| Point | Holds | Where |
|---|---|---|
| 1 testable from outside | yes | AC-1: whether the file exists, and whether a fork can begin, seen by the helper's caller through the standard library's exported `syscall.ForkLock`; AC-2: the test's output on a seeded example and on the repository; AC-3 `[tried]`: needs a Linux machine and the lock taken out by hand, which the gate on the owner's Mac cannot do |
| 2 one session's worth | yes | one helper, two tests, two doc edits, and about 110 mechanical call-site edits in one commit |
| 3 scope in and out | yes | Scope takes the helper, the call sites and the tests; it leaves out the engine, what the fakes do, `check.yml` and files another process writes |
| 4 no open call | yes | Notes draft the lock, the helper's package and AC-2's place in the fix, with the rejected alternatives |
| 5 within the vision | yes | a repair to this repository's own tests; the engine gains no check, retry or gate |

## Notes for the build

The cause fits the go1.26.7 source: `forkExec` takes `ForkLock` for writing, and on Linux the child is made with `CLONE_VFORK`. The cited lines of `internal/runner/split_test.go` check out. The Actions runs were not read here. BUG-053's gotcha is at `docs/gotchas.md:280`, not 279.

The Notes' list of forms a search misses is not complete. A mode copied from the source file is another: `tools/stage/stage_test.go:71`, `tools/process/lint_test.go:94` and `cmd/factory/mergetest/walkstage_test.go:55` (written plain, then `os.Chmod`). They copy this repository's executable scripts, so Scope's "every place" covers them, and AC-2's test should not pass them only because the mode is not a literal.

Several `os.Chmod` cases have no `os.WriteFile` beside them: the write is in a wrapper (`write`, `plugWrite`). A test that only pairs the two calls in one function would miss them, so seed that form too.

Directories are also made `0755` or `0555` with `os.Chmod` in `internal/gitfixture/built.go:116,124,127` and `internal/testgit/testgit.go:193`, beyond the two places the Notes name. AC-2's test must not name these either.

`internal/gitfixture/built.go:153` copies fixture trees with `os.CopyFS`, which keeps modes. It is neither of AC-2's two forms; check whether a fixture holds an executable, such as a git hook, that is run after the copy, and if so copy it under the same lock.

`tools/process/` holds call sites, so the pull request will be the owner's to merge (D-254), and D-117 asks for a decision naming the changed `checks:` paths.
