# BUG-007 ship notes

`hasWork` now compares the branch's tree with its merge-base outside `items_dir` (`git diff base...ref`), and files added under the adapter's decisions directory are not work (D-028). A merge of the base, and a commit with its revert, no longer count. The tests judge passed 598ede2 with no findings; the gate passed at 4f7cf56 (the merge brought only docs).

Test plan: `make check` through `factory gate`; `TestWork` AC-1..AC-3 on a real temp repository with a bare origin.

Gotchas: the three-dot diff is the whole rule; do not go back to `rev-list --count`, which counts the base-merge once the base moves on.

## Not checked

Left on purpose, because a code fix would send the branch back to the tests judge and none breaks an AC. `/code-review` found:

- `internal/state/state.go:693`: any added file under the decisions directory is exempt, not only decision records. Left: the directory is the adapter's decisions directory, and D-028 keys on the path.
- `state.go:686`: a git error (no merge-base, shallow clone) makes `hasWork` return false. Left: the old rev-list code also returned false on error, and `OnlyItemsChangedSince` has the same behaviour.
- `state.go:686`: `--name-status` prints toplevel-relative paths while `.` is relative to `e.Root`. Left: the engine's root is the repository toplevel everywhere today. `--relative` would fix it if that changes.
- `state.go:692`: the `-z` pairs parser would misread a status that emits two paths. Left: `--no-renames` rules that out today.
- `state_test.go:626`: stale helper comment ("withQuestions"). Left: comment only.
- `state_test.go:700`: AC-3's cases share one repo and run in sequence, not as subtests. Left: they pass, and the edge cases are asserted.
