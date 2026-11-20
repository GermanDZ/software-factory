# T-070 ship notes

## Not checked

- Nit: `docs/decisions/D-116.md`'s Origin line names the plan's draft as "decision D-NNN", as D-114 names its drafts; left, since it names the plan's heading, not a decision id.
- Nit: the build stop's sha is taken with `git hash-object` on the worktree file (as the spec judge does, D-036 §3), so an uncommitted edit to the item makes the stop stale from the start; the step text says to take it once every edit is committed, and the note says why the stop counts as none. `git rev-parse HEAD:<path>` would avoid it, but the criterion (AC-3) names `git hash-object`.
- Nit: "the build stop is stale" is noted for any later edit to the item file (a ship's `status: done` on a branch with an open pull request included), not only a revise; the step text says "most often rewritten from the stop".
- Nit: build stops are not counted toward `judge_rounds` (D-116 §7, out of the item's scope); written as a known limit in the logical view.
