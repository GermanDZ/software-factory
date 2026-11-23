# BUG-020 ship notes

## Not checked

- Important: a filing branch the session's own worktree or the main checkout still holds (a session that ends before `git worktree remove`, or that filed with `git checkout -b` in place) is not pushed. Left as it is: the item's scope and D-136 §1 count the session's own worktree on purpose, since `sf-item` files from a worktree it removes; the branch stays local and claims the id for the operator to push.
- Important: under `factory file`, a filing that exists only on origin (pushed by the session, its local branch deleted) gets no `open-pr` run now. Left: a runner session holds no credentials and cannot push (D-096), so the case does not arise under the runner; by hand, `factory pr` opens it.
- Important: when the new id also matches another branch the engine prefers (`Engine.Ref` picks `feat/T-8-x` with code over `docs/T-8-file`), the filing is not pushed. Left on purpose: the `push` tool pushes the branch `Engine.Ref` names, so accepting the filing there would push someone else's branch, the defect this item fixes.
- Nit: when `pushFiled` passes over a held or misnamed filing, `factory file` ends with "T-2 is on no branch pushed to origin" without saying why. Left: D-136 §3 passes such an item over silently; the gotcha in `docs/gotchas.md` names the rule.
