Build sessions are asked for every stage the plan has left, and every brief says the end of the turn ends the session and checks run in the foreground (D-034). Gate passed; the tests judge passed ade569b.

Test plan: `factory gate BUG-010` (`make check`) green; `/code-review` run on the branch; the criteria tests (`cmd/factory/turn_test.go`, `internal/runner/runner_test.go`) pass.

Gotchas: `brief.TurnEnds` is in every `factory brief`, interactive use included.

The review's fixes after the judge's verdict (named stage keeps "only that stage" in `steps/build.md`; gotchas spacing) are not seen by the tests judge; the item goes back to it.

## Not checked

- Bash timeout is only a prompt sentence; the runner sets no `BASH_DEFAULT_TIMEOUT_MS` for `claude` (`internal/runner/runner.go`). Left: a runner env change is a decision of its own.
- `steps/plan.md` still sizes each stage to "fit one session" while build runs all stages in one session under one budget cap. Left: sizing is the planner's call; watch for `error_max_budget_usd`.
- `TurnEnds` is unconditional, so an interactive session reading `factory brief` sees it. Left: `brief.Build` cannot tell a headless run (D-034 §2).
- No fallback is named for a check longer than 600000 ms, and "nobody answers a question" has no recovery path for owner questions (D-005 says decide and record). Left as follow-ups.
