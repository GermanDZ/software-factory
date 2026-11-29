---
judge: spec
verdict: fail
sha: 1b1f7031e1c3b431b6c8a297fb664a4c80f3dfcb
step_hash: 39a04210de02
release: v0.2.1-0.20261129093951-989f28a42de1
model: opus
effort: medium
---

| Point | Holds | Where |
|---|---|---|
| 1 testable from outside | yes | AC-1 to AC-3 reach gate.md, the draft, the run log and `factory status`/`next` output; AC-4 is `[tried]`, needing a kaze-webapp branch |
| 2 one session's worth | yes | adapter field, gate tool, pr body, one state note, tests, one view |
| 3 scope in and out | yes | Scope's In and Out |
| 4 no open call | no | AC-3, Notes |
| 5 within the vision | no | AC-3 against vision.md's Out of scope, "Stopping for a human", and the "Items and decisions waiting on a person" measure |

The code claims hold: `internal/tools/gate.go:229-231` returns an error for every non-pass result, `internal/tools/pr.go:150` drafts for a red gate, and `internal/runner/runner.go:483-485` retries until stuck. An open draft already reads shipped (`internal/state/state.go:1136`), so AC-1's state is reachable.

## Findings

- 4 no open call / 5 within the vision, AC-3: the item makes a shipped item wait for the owner to read check-file diffs, and under `merge: self` it stops the factory merging it. That is a new wait on a person. vision.md rules out stopping for a human except D-054 §2's cases (deploying, deleting data, sending, paying, safety/privacy/legal), and it counts waiting items against a success measure, but the item never says how the new wait fits either. This is a bug with no plan, so the build would reopen the call alone. Smallest rewrite: add a Notes line, marked "Agent's choice" and to be drafted as a proposed decision by the build, that picks one reading and says why it keeps the vision's scope. Either (a) the hand-off is the repository's own merge policy for those pull requests, like `merge: owner`, so the factory just declines to merge them; it is not a `needs-person` row and the line goes on; or (b) the owner judge reads the changed check files in the owner's place. Then make AC-3 name the state and next the item reads, for example "reads shipped, next none, DETAIL ...", so the test checks a named route rather than "not picked".
- 4 no open call, AC-3: "until its head changes" does not say what the item reads once its head changes. Smallest rewrite: add to AC-3 that after a new head the item reads what an open pull request reads today (the ship step runs the gate again), so the build does not have to decide whether the hand-off survives a push.
