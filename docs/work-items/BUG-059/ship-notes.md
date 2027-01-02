# BUG-059: ship notes

`factory brief`, run from a checkout that is not on the item's branch, now says so in a `worktree: ` note (stderr, and `notes` in `--json`) and says how to get there; the brief's text is unchanged (D-293).

No `/code-review` or acceptance reviewer ran at ship: the tests judge passed b1ff565, and the branch has no commit since outside `docs/work-items`. `origin/main` was already in the branch.

Test plan: the tests judge's runs at b1ff565 (its verdict file): the criteria's tests in `cmd/factory/statustest/briefwhere_test.go`, red on the base; `make smoke`; `go test` on the command-test packages, `internal/tools`, `internal/brief` and `tools/process`; and the note tried by hand. The ship session ran no test; the gate and smoke run after it.

Gotchas: most test fixtures clone on `main`, so `factory brief` there writes a `worktree:` line on stderr (`docs/gotchas.md`).

## Not checked

- Nit: for a branch whose pull request was squash-merged or closed, the note says the branch claims the item, though the state reads it as released. Left: `Engine.Ref` names that branch on purpose, for the item's next stage (BUG-036), the brief's own `Branch:` line and `factory claim` name it too, and the runner works on it.
- Nit: the printed command does not run the adapter's `commands.worktree`, which fills a worktree `factory claim` makes. Left: AC-1 asks for one command that makes the worktree; D-293 says so under its consequences.
