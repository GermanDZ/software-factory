# T-150 ship notes

## Not checked

- Nit: the acceptance test file names package-level helpers without a prefix of its own (`sameLines`, `agreed`, `inFlight`, `built`, `newItem` and others), against R-3 of `docs/review.md`. It is not the build's to change; they compile together today.
- Nit: that a real session reads agreement rightly from plain words is the step's judgment; the fake session is told what to write.
- Nit: GitHub's own timing of `mergeable` and of a pull request's first check. A run leaves a change under 15 s old alone (D-282), then reads no reported check as green; a forge slower than that merges before its checks start. `factory merge` typed by hand does not wait.
- Nit: a session on another clone of the repository is not seen before a commit on the item's branch. The push is never forced, so the later of the two is refused.
