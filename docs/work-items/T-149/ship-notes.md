# T-149 ship notes

## Not checked

- Nit: the plan's check by hand against this repository's real issues (the listing's time under 10 seconds, and a real thread in a brief) was not run, since a session holds no `gh` credentials. AC-5's try covers it.
- Nit: two `factory` processes of one clone that take the same reply within the same moment can still collide: the hold is read again right before the discussion's worktree is replaced, but between that read and the other's start line (one `git worktree add`) nothing locks it. Items have the same window (BUG-039).
- Nit: the step by hand, `factory step <ID> --step discuss`, answers the lowest-numbered issue that owes a reply; an id with several takes one call each.
