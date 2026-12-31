# T-150 ship notes

## Summary

An agreed change in an item's or a decision's discussion is now applied and recorded as the owner's: on an unclaimed item through a `docs/discuss-*` pull request the factory merges, on a claimed item as a commit on its branch, on a done item as a new item, and on a decision as a new accepted one. A change that touches anything outside the items and decisions directories is not applied, and the thread is told why.

The tests judge passed the branch at 93c0eaf. No commit outside `docs/work-items` came after it, so the ship ran neither `/code-review` nor the acceptance reviewer. The verdict has one Nit (no test covers a non-regular file in the two directories), left as it is: the judge found nothing wrong is applied, and a new test would send the branch back to the judge. It has no `Pre-existing` line, so no item was filed.

## Test plan

- `origin/main` (3e8ad5f) was already merged at ship; nothing to resolve.
- The tests judge's runs at 93c0eaf: every AC test passes and fails on the base, `make smoke` passes, `make lint` is clean, and the `tools/process`, `steps`, `internal/state`, `internal/tools` and `internal/brief` tests pass.
- The ship session ran no test. The gate and the smoke at the shipped head are the runner's `gate`, after this session.

Gotchas: the traps found are in `docs/gotchas.md`, "Decisions, steering and the dashboard".

## Not checked

- Nit: the acceptance test file names package-level helpers without a prefix of its own (`sameLines`, `agreed`, `inFlight`, `built`, `newItem` and others), against R-3 of `docs/review.md`. It is not the build's to change; they compile together today.
- Nit: that a real session reads agreement rightly from plain words is the step's judgment; the fake session is told what to write.
- Nit: GitHub's own timing of `mergeable` and of a pull request's first check. A run leaves a change under 15 s old alone (D-282), then reads no reported check as green; a forge slower than that merges before its checks start. `factory merge` typed by hand does not wait.
- Nit: a session on another clone of the repository is not seen before a commit on the item's branch. The push is never forced, so the later of the two is refused.
