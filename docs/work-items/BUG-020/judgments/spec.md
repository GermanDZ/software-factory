---
judge: spec
verdict: fail
sha: fa9f634389faaf540b75b220fee1b045c36e4a27
step_hash: 39a04210de02
release: v0.2.1-0.20261123074030-45c995d7e9ff
model: opus
effort: medium
---

| Point | Holds | Where |
|---|---|---|
| 1 testable from outside | yes | AC-1..AC-4 each read `origin`'s refs and the run-log entry's tool runs |
| 2 one session's worth | yes | one predicate in `pushFiled`, its two callers, a view and a decision |
| 3 scope in and out | no | Scope's Changes: the rule's "no worktree holds" and "the session's own worktree" clauses have no criterion |
| 4 no open call | yes | three drafted decisions in Notes |
| 5 within the vision | yes | the runner is in scope; the engine adds no check (D-001) |

## Findings

- 3 scope in and out, Scope's Changes ("and that no worktree holds"): every criterion's uncounted item sits on a branch not named `docs/<ID>-file` (`chore/T-9-x` in AC-1, AC-2, AC-4; another name in AC-3), so a build that checks only the branch name passes them all and drops the worktree half of the rule the Changes and the first draft decision state; add an AC such as "AC-5 `runner.Step` on an item whose session runs while another worktree commits T-9 on `docs/T-9-file` and still holds it: after the step, `origin` has no `docs/T-9-file` and the run-log entry holds no tool run for T-9."
- 3 scope in and out, Scope's Changes ("or the branch the session's own worktree holds"): the rule keeps a new item on the item step's own worktree branch as the session's filing, but no criterion reaches it, so a build can drop it unseen; add an AC in which the item step's session commits a new item T-8 on the branch its own worktree holds and, after the step, the run-log entry holds `push` and `open-pr` runs for T-8. If that case cannot arise (the item's own branch already names a known id), drop the clause from the Changes and the first draft decision instead.
