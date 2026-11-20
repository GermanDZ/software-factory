# T-070 ship notes

A build that finds the item's criteria or scope contradict the code writes `stop.md` (`kind: spec-mismatch`); the engine reads a current one as `unready`, next `sf-revise-item`. The tests judge passed fb45d3a; no commit outside `docs/work-items` since, so `/code-review` and the acceptance reviewer did not run. origin/main was already merged (the fetch could not reach the forge, so the local `origin/main` was used).

Test plan: `make check` green at this head (lint, every test, build).

Gotchas: the stop is read from the local branch until the revise step pushes it; a stale stop stays as a note until the branch merges (docs/gotchas.md).

## Not checked

- Nit: `docs/decisions/D-116.md`'s Origin line names the plan's draft as "decision D-NNN", as D-114 names its drafts; left, since it names the plan's heading, not a decision id.
- Nit: the build stop's sha is taken with `git hash-object` on the worktree file (as the spec judge does, D-036 §3), so an uncommitted edit to the item makes the stop stale from the start; the step text says to take it once every edit is committed, and the note says why the stop counts as none. `git rev-parse HEAD:<path>` would avoid it, but the criterion (AC-3) names `git hash-object`.
- Nit: "the build stop is stale" is noted for any later edit to the item file (a ship's `status: done` on a branch with an open pull request included), not only a revise; the step text says "most often rewritten from the stop".
- Nit: build stops are not counted toward `judge_rounds` (D-116 §7, out of the item's scope); written as a known limit in the logical view.
- Nit: `steps/buildstop_test.go:20`: AC-3 names the brief `factory brief <ID>` renders, but the test renders the step with a hand-built `Ctx{Runner: false}`; it reaches a rendered step, so no behaviour changes; a later test could run the binary's `brief` and look for "push the branch" (tests verdict, round 1).
