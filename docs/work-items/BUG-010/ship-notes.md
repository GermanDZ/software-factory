Build sessions are asked for every stage the plan has left, and every brief says the end of the turn ends the session and checks run in the foreground (D-034). Gate passed; the tests judge passed 48aed95, the head before the gate's record.

Test plan: `factory gate BUG-010` (`make check`) green; `/code-review` run on the branch; the criteria tests (`cmd/factory/turn_test.go`, `internal/runner/runner_test.go`) pass.

Gotchas: `brief.TurnEnds` is in every `factory brief`, interactive use included.


## Not checked

- Bash timeout is only a prompt sentence; the runner sets no `BASH_DEFAULT_TIMEOUT_MS` for `claude` (`internal/runner/runner.go`). Left: a runner env change is a decision of its own.
- `steps/plan.md` still sizes each stage to "fit one session" while build runs all stages in one session under one budget cap. Left: sizing is the planner's call; watch for `error_max_budget_usd`.
- `TurnEnds` is unconditional, so an interactive session reading `factory brief` sees it. Left: `brief.Build` cannot tell a headless run (D-034 §2).
- No fallback is named for a check longer than 600000 ms, and "nobody answers a question" has no recovery path for owner questions (D-005 says decide and record). Left as follow-ups.
- `steps/ship.md` starts `sf-ac-reviewer` and `/code-review` without saying to run them in the foreground; `TurnEnds` names only Bash, background tasks and Monitor. Left: a fix outside `docs/work-items` sends the branch back to the judge; a follow-up.
- The AC-1 test briefs a `planned` item only, not `building`; the step text has no state branch. `turn_test.go` helpers `stagedItem`/`stagedPlan` lack a per-file prefix and the development view's list has no `turn*`. Wording: the brief does not say the Bash tool's `timeout` parameter by name; `steps/build.md` repeats the named-stage rule and wraps raggedly. All left as follow-ups.
