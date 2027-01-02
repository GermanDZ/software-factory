# BUG-059: ship notes

## Not checked

- Nit: for a branch whose pull request was squash-merged or closed, the note says the branch claims the item, though the state reads it as released. Left: `Engine.Ref` names that branch on purpose, for the item's next stage (BUG-036), the brief's own `Branch:` line and `factory claim` name it too, and the runner works on it.
- Nit: the printed command does not run the adapter's `commands.worktree`, which fills a worktree `factory claim` makes. Left: AC-1 asks for one command that makes the worktree; D-293 says so under its consequences.
